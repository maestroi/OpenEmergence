package sim_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"

	"openemergence/internal/sim"
)

// played is one of the twelve villages after 400 days, with what the tests
// need from the way there.
type played struct {
	w      *sim.World
	day0   int         // how many families it began with
	news   []sim.Event // what the feed said of the village
	misfit []string    // children born without the name of their parents
}

// playedVillages plays each of the twelve villages once, when a test first
// asks for it: the tests of 400 days share them, for every village costs a
// runner of GitHub half a minute. Nobody may change or tick the world.
var playedVillages = func() (all [13]func() *played) {
	for seed := range all {
		all[seed] = sync.OnceValue(func() *played { return play400(int64(seed)) })
	}
	return all
}()

func play400(seed int64) *played {
	w := stubVillage(seed)
	w.RulesFromBefore("land")
	p := &played{w: w, day0: len(w.Families())}
	for tick := 1; tick <= 400*sim.DayTicks; tick++ {
		for _, ev := range w.Tick() {
			if ev.Action == "village" {
				p.news = append(p.news, ev)
			}
		}
		if tick%sim.DayTicks != 0 { // births happen at midnight
			continue
		}
		for _, c := range w.Lives().People {
			if c.Start != sim.Born || c.Since != tick || len(c.Parents) != 2 {
				continue
			}
			for _, pid := range c.Parents {
				if parent := w.Lives().Find(pid); parent != nil && parent.Family != c.Family {
					p.misfit = append(p.misfit, fmt.Sprintf("tick %d: %s has family %d, parent %s has %d", tick, c.Name, c.Family, parent.Name, parent.Family))
				}
			}
		}
	}
	return p
}

// Day 0: twenty founders, twenty families, every name used once.
func TestFamiliesDay0(t *testing.T) {
	for _, seed := range []int64{1, 2, 7} {
		w := sim.NewWorld(seed)
		fams := w.Families()
		if len(fams) != 20 {
			t.Fatalf("seed %d: %d families on day 0, want 20", seed, len(fams))
		}
		names := map[string]bool{}
		for _, f := range fams {
			if f.Alive != 1 || f.Ever != 1 || f.DiedOut {
				t.Errorf("seed %d: %+v", seed, f)
			}
			if names[f.Name] {
				t.Errorf("seed %d: the name %s is used twice", seed, f.Name)
			}
			names[f.Name] = true
		}
		for _, p := range w.Lives().People {
			if p.Family == 0 || w.Lives().FamilyNameForTest(p.Family) == "" {
				t.Errorf("seed %d: %s has no family", seed, p.Name)
			}
		}
		// The same seed has the same names.
		again := sim.NewWorld(seed).Families()
		for i := range fams {
			if fams[i].Name != again[i].Name {
				t.Errorf("seed %d: family %d is %s, then %s", seed, i, fams[i].Name, again[i].Name)
			}
		}
	}
}

// Outcome 1 over the twelve villages: every person has a family,
// children take the name both parents had on the day of the birth, and
// the families shrink to 5-12 living ones with a biggest of 6-16.
func TestFamiliesNamesTwelveVillages(t *testing.T) {
	for seed := int64(1); seed <= 12; seed++ {
		t.Run(fmt.Sprint("seed ", seed), func(t *testing.T) {
			t.Parallel()
			v := playedVillages[seed]()
			w := v.w
			if v.day0 != 20 {
				t.Fatalf("day 0: %d families, want 20", v.day0)
			}
			biggest := 0
			lastBiggest := -1 << 30
			for _, ev := range v.news {
				if strings.Contains(ev.Reason, "biggest family") {
					if ev.Tick-lastBiggest < 10*sim.DayTicks {
						t.Errorf("biggest family news %d ticks apart, want at least ten days", ev.Tick-lastBiggest)
					}
					lastBiggest = ev.Tick
					biggest++
				}
			}
			for _, m := range v.misfit {
				t.Error(m)
			}
			for _, p := range w.Lives().People {
				if p.Family == 0 {
					t.Errorf("%s has no family", p.Name)
				}
			}
			alive, biggestAlive := 0, 0
			for _, f := range w.Families() {
				if f.Alive > 0 {
					alive++
					if f.Alive > biggestAlive {
						biggestAlive = f.Alive
					}
				}
			}
			if alive < 5 || alive > 12 {
				t.Errorf("day 400: %d families alive, want 5-12", alive)
			}
			if biggestAlive < 6 || biggestAlive > 16 {
				t.Errorf("day 400: biggest family has %d living, want 6-16", biggestAlive)
			}
			if biggest == 0 {
				t.Error("day 400: no biggest-family news at all")
			}
		})
	}
}

// Outcome 2 over the twelve villages: every family that died out has
// exactly one feed line, on the day its last one died, with that
// person's name.
func TestFamiliesFeedTwelveVillages(t *testing.T) {
	for seed := int64(1); seed <= 12; seed++ {
		t.Run(fmt.Sprint("seed ", seed), func(t *testing.T) {
			t.Parallel()
			v := playedVillages[seed]()
			w := v.w
			var diedOut []sim.Event
			for _, ev := range v.news {
				if strings.Contains(ev.Reason, "have died out") {
					diedOut = append(diedOut, ev)
				}
			}
			dead := 0
			for _, f := range w.Families() {
				if !f.DiedOut {
					continue
				}
				dead++
				plural := f.Name + "s"
				if strings.HasSuffix(f.Name, "s") {
					plural = f.Name + "es"
				}
				want := 0
				for _, ev := range diedOut {
					if ev.Tick == f.LastTick && strings.Contains(ev.Reason, "The "+plural+" have died out") && strings.Contains(ev.Reason, f.LastName+" was the last") {
						want++
					}
				}
				if want != 1 {
					t.Errorf("family %s died out on tick %d with last %s: %d feed lines, want 1", f.Name, f.LastTick, f.LastName, want)
				}
			}
			if dead == 0 {
				t.Error("no family died out in 400 days")
			}
		})
	}
}

// Save, load and replay keep the families: a village saved and loaded has
// the same book, and a replay of its save ends in the same state.
func TestFamiliesSaveLoadReplay(t *testing.T) {
	t.Parallel()
	w := stubVillage(1)
	for range 100 * sim.DayTicks {
		w.Tick()
	}
	doc := w.Snapshot()
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	var loaded sim.SaveDoc
	if err := json.Unmarshal(b, &loaded); err != nil {
		t.Fatal(err)
	}
	lw := loadDoc(t, loaded)
	lw.Lives().Village = w.Lives().Village // a load names the village, as TestLivesAreTrue notes
	if !reflect.DeepEqual(w.Lives(), lw.Lives()) {
		t.Error("a village that was saved and loaded has another book of lives")
	}
	if r := sim.ReplaySave(loaded); !r.OK {
		t.Errorf("replay: %+v", r)
	}
}

// stripFamilies makes a save as a version before family names kept them:
// no family records and no family on any person, but the book itself.
func stripFamilies(t *testing.T, doc sim.SaveDoc) sim.SaveDoc {
	t.Helper()
	if len(doc.Lives.Families) == 0 {
		t.Fatal("the save has no families to strip")
	}
	doc.Lives.Families = nil
	doc.Lives.Biggest, doc.Lives.BiggestTick = 0, 0
	for i := range doc.Lives.People {
		doc.Lives.People[i].Family, doc.Lives.People[i].FamilySince = 0, 0
	}
	return doc
}

// An admin-added villager begins a family of their own at once:
// while the village is paused, no tick runs to write them into the
// book, so the family must already be there when they are added.
func TestFamiliesAdminAddBeginsFamilyAtOnce(t *testing.T) {
	t.Parallel()
	w := stubVillage(1)
	for range 10 * sim.DayTicks {
		w.Tick()
	}
	before := len(w.Families())
	added := []struct {
		name string
		id   int
		fam  string
		fid  int
	}{}
	for n := 1; n <= 2; n++ {
		v, err := w.AdminAddVillager()
		if err != nil {
			t.Fatal(err)
		}
		name, id := w.FamilyOf(v.ID)
		if name == "" || id == 0 {
			t.Errorf("added villager %s (id %d) has no family at once", v.Name, v.ID)
		}
		if got := len(w.Families()); got != before+n {
			t.Errorf("after %d adds, no tick between: %d families, want %d", n, got, before+n)
		}
		added = append(added, struct {
			name string
			id   int
			fam  string
			fid  int
		}{v.Name, v.ID, name, id})
	}
	// A further tick must not give either a second family.
	w.Tick()
	for _, a := range added {
		if name2, id2 := w.FamilyOf(a.id); name2 != a.fam || id2 != a.fid {
			t.Errorf("added villager %s changed family: %s/%d then %s/%d", a.name, a.fam, a.fid, name2, id2)
		}
	}
	if got := len(w.Families()); got != before+2 {
		t.Errorf("after a tick: %d families, want %d", got, before+2)
	}
}

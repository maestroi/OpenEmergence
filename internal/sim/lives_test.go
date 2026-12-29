package sim_test

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func stubVillage(seed int64) *sim.World {
	w := sim.NewWorld(seed)
	w.SetBrain(llm.NewStub(seed))
	return w
}

// The hashes are the merged tree's (fires, tidy and life stories together)
// at day 130 with the default rules; the four worlds are healthy there
// (45-59 alive, 1-4 fires each, our build — re-recorded at the merge of
// origin/main, the pre-merge pins were main's and our branch's at once).
func TestLivesChangeNothing(t *testing.T) {
	for seed, want := range map[int64]uint64{1: 0x4bef8f35f0032735, 2: 0x7a945f5b214b5e58, 3: 0x99263c23caabb83a, 512: 0xea6cdea41929a9ed} {
		t.Run(fmt.Sprint("seed ", seed), func(t *testing.T) {
			t.Parallel()
			w := stubVillage(seed)
			w.SetRule("writing", 0)    // the pins are the ones from before writing
			w.SetRule("land", 0)       // and from before land
			w.SetRule("care", 0)       // and long lives
			w.SetRule("real_names", 0) // and old seed names
			w.SetRule("go_home", 0)    // and from before go_home
			w.SetRule("life_days", 120)
			w.SetRule("child_days", 12)
			for range 130 * sim.DayTicks {
				w.Tick()
			}
			if got := w.StateHash(); got != want {
				t.Errorf("day 130 is %#x, it was %#x", got, want)
			}
		})
	}
	for name, want := range map[string]struct{ loaded, later, replayed uint64 }{
		"save-0.8.0": {0xed118c9995eabead, 0x13ae2503ba9f39fa, 0xdfd0a77d8c857e79},
		"save-0.9.0": {0xa064af52e0bc44d0, 0x286cc89f8308c70a, 0x37c5b4818f476833},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			doc := oldSave(t, name)
			if r := sim.ReplaySave(doc); !r.OK || r.Hash != want.replayed {
				t.Errorf("replay: %+v, want %#x", r, want.replayed)
			}
			w := loadDoc(t, doc)
			if got := w.StateHash(); got != want.loaded {
				t.Errorf("loads as %#x, it was %#x", got, want.loaded)
			}
			if l := w.Lives(); l.From != doc.Tick || l.Village == "" || l.Village != loadDoc(t, doc).Lives().Village {
				t.Errorf("the book of an old save begins at %d, village %q", l.From, l.Village)
			}
			for _, p := range w.Lives().People {
				if _, dead := p.Death(); p.Start != sim.Known || !dead && len(p.Events) > 0 {
					t.Errorf("made up about %s: %+v", p.Name, p)
				}
			}
			w.SetBrain(llm.NewStub(doc.Seed))
			for range 20 * sim.DayTicks {
				w.Tick()
			}
			if got := w.StateHash(); got != want.later {
				t.Errorf("20 days on it is %#x, it was %#x", got, want.later)
			}
			if !slices.ContainsFunc(w.Lives().People, func(p sim.Life) bool { return p.Start == sim.Born && len(p.Parents) == 2 }) {
				t.Error("nobody born since is in the book")
			}
		})
	}
}

func oldSave(t *testing.T, name string) (doc sim.SaveDoc) {
	t.Helper()
	f, err := os.Open("testdata/" + name + ".json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.NewDecoder(z).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func loadDoc(t *testing.T, doc sim.SaveDoc) *sim.World {
	t.Helper()
	w, err := sim.LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// The book against what the ticks themselves reported, and a village that is saved
// and loaded every ten days or so against one that never was.
func TestLivesAreTrue(t *testing.T) {
	t.Parallel()
	w, saved := stubVillage(1), stubVillage(1)
	born, couples := map[string]int{}, 0
	for tick := 1; tick <= 170*sim.DayTicks; tick++ {
		for _, e := range w.Tick() {
			switch e.Action {
			case "birth":
				born[e.Villager] = e.Tick
			case "couple":
				couples++
			}
		}
		saved.Tick()
		if tick%1471 == 0 { // at another time of the day each time
			b, err := json.Marshal(saved.Snapshot())
			if err != nil {
				t.Fatal(err)
			}
			var doc sim.SaveDoc
			if err := json.Unmarshal(b, &doc); err != nil {
				t.Fatal(err)
			}
			saved = loadDoc(t, doc)
			saved.SetBrain(llm.NewStub(1))
		}
	}
	l := w.Lives()
	saved.Lives().Village = l.Village
	if !reflect.DeepEqual(l, saved.Lives()) {
		t.Error("a village that was saved and loaded has another book")
	}
	kinds, deaths := map[string]int{}, map[string]sim.LifeEvent{}
	for i, p := range l.People {
		if p.Start == sim.Born {
			if born[p.Name] != p.Since || len(p.Parents) != 2 {
				t.Errorf("%s: born at %d, the feed says %d; parents %v", p.Name, p.Since, born[p.Name], p.Parents)
			}
			delete(born, p.Name)
			for _, parent := range p.Parents {
				if !slices.ContainsFunc(l.Find(parent).Events, func(e sim.LifeEvent) bool { return e.Kind == sim.LifeChild && e.Who == p.ID }) {
					t.Errorf("a parent of %s doesn't know", p.Name)
				}
			}
		}
		if e, dead := p.Death(); dead {
			deaths[p.Name] = e
		}
		for k, e := range p.Events {
			kinds[e.Kind]++
			if e.Kind == sim.LifeDied && k != len(p.Events)-1 || k > 0 && e.Tick < p.Events[k-1].Tick || e.Tick < p.Since {
				t.Errorf("%s: out of order: %v", p.Name, p.Events)
			}
			if e.Kind == sim.LifeLost {
				if end, dead := l.Find(e.Who).Death(); !dead || end.Tick != e.Tick {
					t.Errorf("%s lost %d, who died %v", p.Name, e.Who, end)
				}
			}
		}
		if i > 0 && l.People[i-1].ID >= p.ID {
			t.Error("the numbers are not in order")
		}
	}
	if len(born) > 0 || kinds[sim.LifeCouple] != 2*couples || couples == 0 {
		t.Errorf("births that are missing: %v; %d couples in the feed, %d halves in the book", born, couples, kinds[sim.LifeCouple])
	}
	for _, d := range w.Deaths() {
		if e := deaths[d.Name]; e.Tick != d.Tick || e.What != d.Cause || e.N != d.Age {
			t.Errorf("%+v is in the book as %+v", d, e)
		}
		delete(deaths, d.Name)
	}
	if len(deaths) > 0 {
		t.Errorf("in the book they are dead: %v", deaths)
	}
	for _, kind := range []string{sim.LifeGrown, sim.LifeSkill, sim.LifeHome, sim.LifeLost, sim.LifeDied} {
		if kinds[kind] == 0 {
			t.Errorf("170 days without %q", kind)
		}
	}
}

// Somebody new with the name and the place of a dead one is somebody else.
func TestLivesSameName(t *testing.T) {
	w := stubVillage(7)
	w.Tick()
	l := w.Lives()
	old := l.Places[3]
	name := l.Find(old).Name
	w.Kill(3)
	w.Tick()
	if e, dead := l.Find(old).Death(); !dead || e.What != "starved" {
		t.Fatalf("not dead of hunger: %+v", l.Find(old))
	}
	w.Succeed(3, 0, 1)
	child := l.Find(l.Places[3])
	if child.ID == old || child.Name != name || child.Start != sim.Born || !slices.Equal(child.Parents, []int{l.Places[0], l.Places[1]}) || len(child.Events) > 0 {
		t.Fatalf("the child is %+v", child)
	}
	before := len(l.Find(old).Events)
	w.Kill(3)
	w.Tick()
	if len(l.Find(old).Events) != before || len(l.Find(child.ID).Events) != 1 {
		t.Error("the death of the second went to the first")
	}
}

func TestLivesForgetOld(t *testing.T) {
	l := &sim.Lives{}
	for i := range 100 {
		p := sim.Life{ID: i + 1}
		if i%2 == 0 {
			p.Events = []sim.LifeEvent{{Tick: 1000 - i, Kind: sim.LifeDied}} // the first born dies last
		}
		l.People = append(l.People, p)
	}
	l.ForgetOldForTest(10)
	if len(l.People) != 60 || l.Find(1) == nil || l.Find(99) != nil || l.Find(100) == nil {
		t.Errorf("%d people left", len(l.People))
	}
}

func TestLifeEventText(t *testing.T) {
	for _, e := range []sim.LifeEvent{{12, "home", 0, 0, "stone house", ""}, {3, "died", 0, -1, "old age", ""}, {4, "child", 7, 0, "", ""}, {9, "learned", 99, 0, "farmer", "Mira"}} {
		b, _ := e.MarshalText()
		var back sim.LifeEvent
		if err := back.UnmarshalText(b); err != nil || back != e {
			t.Errorf("%q: %+v, %v", b, back, err)
		}
	}
	for _, bad := range []string{"", "x", "1 died", "1 died x 0"} {
		if new(sim.LifeEvent).UnmarshalText([]byte(bad)) == nil {
			t.Errorf("%q is taken", bad)
		}
	}
}

// What the book costs. LIVES=1 go test ./internal/sim -run TestLivesCost -v
func TestLivesCost(t *testing.T) {
	if os.Getenv("LIVES") == "" {
		t.Skip("LIVES=1 measures")
	}
	for seed := int64(1); seed <= 2; seed++ { // one after the other, or the times say nothing
		w := stubVillage(seed)
		var book, all time.Duration
		for i := range 300 * sim.DayTicks {
			start := time.Now()
			book += w.TickTimed()
			all += time.Since(start)
			if i%sim.DayTicks == 36 {
				w.TrimLogs(w.CurrentTick()) // as after an autosave
			}
		}
		doc := w.Snapshot()
		with, _ := json.MarshalIndent(doc, "", " ") // as cmd writes it
		start := time.Now()
		json.MarshalIndent(doc.Lives, "", " ")
		write := time.Since(start)
		doc.Lives = nil
		without, _ := json.MarshalIndent(doc, "", " ")
		events, most := 0, 0
		for _, p := range w.Lives().People {
			events, most = events+len(p.Events), max(most, len(p.Events))
		}
		t.Logf("seed %d, day 300: %d alive, %d people in the book, %d events, at most %d for one; save %d KB, of it the book %d KB; a day %v, of it the book %v, and %v to write it",
			seed, w.Survivors(), len(w.Lives().People), events, most, len(with)/1000, (len(with)-len(without))/1000,
			(all / 300).Round(time.Microsecond), (book / 300).Round(time.Microsecond), write.Round(time.Microsecond))
	}
}

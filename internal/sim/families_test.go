package sim_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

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

// Outcomes 1 and 2 over the twelve villages: every person has a family,
// children take the name both parents had on the day of the birth, the
// families shrink to 5-12 living ones with a biggest of 6-16, and every
// family that died out has exactly one feed line on the day its last one
// died, with that person's name.
func TestFamiliesTwelveVillages(t *testing.T) {
	for seed := int64(1); seed <= 12; seed++ {
		t.Run(fmt.Sprint("seed ", seed), func(t *testing.T) {
			t.Parallel()
			w := stubVillage(seed)
			if n := len(w.Families()); n != 20 {
				t.Fatalf("day 0: %d families, want 20", n)
			}
			var diedOut, biggest []sim.Event
			lastBiggest := -1 << 30
			for tick := 1; tick <= 400*sim.DayTicks; tick++ {
				for _, ev := range w.Tick() {
					if ev.Action != "village" {
						continue
					}
					if strings.Contains(ev.Reason, "have died out") {
						diedOut = append(diedOut, ev)
					} else if strings.Contains(ev.Reason, "biggest family") {
						if tick-lastBiggest < 10*sim.DayTicks {
							t.Errorf("biggest family news %d ticks apart, want at least ten days", tick-lastBiggest)
						}
						lastBiggest = tick
						biggest = append(biggest, ev)
					}
				}
				if tick%sim.DayTicks == 0 { // births happen at midnight
					for _, p := range w.Lives().People {
						if p.Start != sim.Born || p.Since != tick || len(p.Parents) != 2 {
							continue
						}
						for _, pid := range p.Parents {
							if parent := w.Lives().Find(pid); parent != nil && parent.Family != p.Family {
								t.Errorf("tick %d: %s has family %d, parent %s has %d", tick, p.Name, p.Family, parent.Name, parent.Family)
							}
						}
					}
				}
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
				if f.DiedOut {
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
			}
			if alive < 5 || alive > 12 {
				t.Errorf("day 400: %d families alive, want 5-12", alive)
			}
			if biggestAlive < 6 || biggestAlive > 16 {
				t.Errorf("day 400: biggest family has %d living, want 6-16", biggestAlive)
			}
			if len(biggest) == 0 {
				t.Error("day 400: no biggest-family news at all")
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

// A save from before family names loads: its people get names as far as
// the book still knows, a couple and its children share one, and it goes
// on from there.
func TestFamiliesOldSave(t *testing.T) {
	for _, name := range []string{"save-0.8.0", "save-0.9.0"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := loadDoc(t, oldSave(t, name))
			l := w.Lives()
			for _, p := range l.People {
				if p.Family == 0 {
					t.Errorf("%s has no family", p.Name)
				}
			}
			for i := range w.Villagers() {
				v := w.Villagers()[i]
				if v.Dead {
					continue
				}
				if partner := w.Shift(i).Partner; partner > 0 && partner-1 < len(w.Villagers()) && !w.Villagers()[partner-1].Dead {
					a, _ := w.FamilyOf(i)
					b, _ := w.FamilyOf(partner - 1)
					if a == "" || a != b {
						t.Errorf("couple %s and %s have families %q and %q", v.Name, w.Villagers()[partner-1].Name, a, b)
					}
				}
			}
			w.SetBrain(llm.NewStub(w.Seed()))
			for range 20 * sim.DayTicks {
				w.Tick()
			}
			for _, p := range w.Lives().People {
				if p.Family == 0 {
					t.Errorf("after 20 days %s has no family", p.Name)
				}
			}
			if n := len(w.Families()); n == 0 {
				t.Error("no families after 20 days on an old save")
			}
		})
	}
}

package sim_test

import (
	"fmt"
	"os"
	"slices"
	"sync"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestVisitsProof measures what visits (react.go) and long ways to work
// (canMake in shift.go) cost and bring. By hand:
// VISITS_PROOF="1 12 60" go test -run TestVisitsProof -v ./internal/sim
// with the first seed, how many, and people_max; 400 days each. Hunger deaths
// come by cause: a famine (less than a bite for everybody in store), a visit
// (on one in the last day), and the rest, mostly work too far away.
func TestVisitsProof(t *testing.T) {
	var first, seeds, most int
	if fmt.Sscan(os.Getenv("VISITS_PROOF"), &first, &seeds, &most); seeds == 0 {
		t.Skip(`by hand: VISITS_PROOF=1`)
	}
	type sums struct {
		starved, famine, visit, famines, setOut, arrived, events, visited, people, food int
		spent, stone, houses, towns, asked                                              int // ticks walked at energy 0, stone brought in, and what stands at the end
	}
	all := make([]sums, seeds)
	var wg sync.WaitGroup
	for k := range all {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, seed := &all[k], int64(first+k)
			w := sim.NewWorldSized(seed, 20, 1, 64)
			if err := w.SetRule("people_max", most); err != nil {
				t.Error(err)
			}
			w.SetBrain(llm.NewStub(seed))
			trip, there, dead, last := map[int]int{}, map[int]bool{}, map[int]bool{}, -1000
			for range 400 * sim.DayTicks {
				w.Tick()
				for i, v := range w.Villagers() {
					if v.Dead {
						if d := w.Deaths(); !dead[i] && slices.ContainsFunc(d, func(d sim.Death) bool {
							return d.Name == v.Name && d.Tick >= w.CurrentTick()-1 && d.Cause == "starved"
						}) {
							r.starved++
							food, _, _, fish := w.Stock()
							at, ok := trip[i]
							switch {
							case food+fish < w.Survivors():
								r.famine++
								if w.CurrentTick()-last > 20*sim.DayTicks {
									r.famines++
								}
								last = w.CurrentTick()
							case ok && w.CurrentTick()-at < sim.DayTicks:
								r.visit++
							}
						}
						dead[i] = true
						continue
					}
					if v.Energy == 0 && w.Walking(i) {
						r.spent++
					}
					if w.Reacting(i) {
						trip[i] = w.CurrentTick()
					}
					if w.VisitArrived(i) && !there[i] {
						r.arrived++
					}
					there[i] = w.VisitArrived(i)
				}
			}
			for _, d := range w.DayStats() {
				r.stone += d.StoneIn
				if d.Day >= 300 {
					r.people += d.Population
					r.food += d.Stock.Food + d.Stock.Fish
				}
			}
			rows := w.DayStats()
			r.houses = rows[len(rows)-1].Buildings["house"]
			if stage, _, _ := w.Stage(); stage == "town" {
				r.towns = 1
			}
			r.asked = w.AskCounts()["decision"]
			r.events, _, _, r.visited, _, _, r.setOut, _ = w.ReactStats()
		}()
	}
	wg.Wait()
	var a sums
	for _, r := range all {
		a.starved, a.famine, a.visit, a.famines = a.starved+r.starved, a.famine+r.famine, a.visit+r.visit, a.famines+r.famines
		a.setOut, a.arrived = a.setOut+r.setOut, a.arrived+r.arrived
		a.events, a.visited, a.people, a.food = a.events+r.events, a.visited+r.visited, a.people+r.people, a.food+r.food
		a.spent, a.stone, a.houses, a.towns = a.spent+r.spent, a.stone+r.stone, a.houses+r.houses, a.towns+r.towns
		a.asked += r.asked
	}
	fmt.Printf("| seeds | people_max | starved | in a famine (how many) | on or after a visit | otherwise | events | with a visitor on the way | set out | arrived | people | food each | ticks walked at energy 0 | stone brought in | houses | towns | questions |\n")
	fmt.Printf("| %d-%d | %d | %d | %d (%d) | %d | %d | %d | %d | %d | %d | %.1f | %.2f | %d | %d | %d | %d | %d |\n", first, first+seeds-1, most, a.starved, a.famine, a.famines, a.visit, a.starved-a.famine-a.visit,
		a.events, a.visited, a.setOut, a.arrived, float64(a.people)/float64(100*seeds), float64(a.food)/float64(a.people), a.spent, a.stone, a.houses, a.towns, a.asked)
}

// The state hash keeps one sum for each event (hashReaction). It is the one it
// would work out now, in every tick of a village with births and deaths.
func TestReactKeptSums(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	for range 120 * sim.DayTicks {
		w.Tick()
		if stale := w.StaleHash(); stale != "" {
			t.Fatal(stale)
		}
	}
	if _, _, _, _, _, _, trips, _ := w.ReactStats(); trips == 0 {
		t.Error("nobody went anywhere, so this test saw nothing")
	}
}

// A village saved while somebody has broken off a visit to eat or sleep goes on
// like one that was never saved, and it replays.
func TestReactSavesBrokenOff(t *testing.T) {
	w := peopled(t, 1, 64, nil)
	waits := func() bool {
		for i, v := range w.Villagers() {
			if !v.Dead && w.VisitWaits(i) {
				return true
			}
		}
		return false
	}
	for range 3 {
		for !waits() {
			if w.Tick(); w.CurrentTick() > 200*sim.DayTicks {
				t.Fatal("nobody broke off a visit in 200 days")
			}
		}
		doc := w.Snapshot()
		loaded := load(t, doc)
		for range 3 * sim.DayTicks {
			w.Tick()
			if loaded.Tick(); w.StateHash() != loaded.StateHash() {
				t.Fatalf("tick %d: the loaded village differs from the one that was never saved", w.CurrentTick())
			}
		}
		if r := sim.ReplaySave(roundTrip(t, doc)); !r.OK {
			t.Errorf("replay differs at tick %d (%v)", r.DifferTick, r.Err)
		}
	}
}

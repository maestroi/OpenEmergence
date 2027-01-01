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

// TestVisitsProof measures what visits (react.go) cost and bring. By hand:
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
				if d.Day >= 300 {
					r.people += d.Population
					r.food += d.Stock.Food + d.Stock.Fish
				}
			}
			r.events, _, _, r.visited, _, _, r.setOut, _ = w.ReactStats()
		}()
	}
	wg.Wait()
	var a sums
	for _, r := range all {
		a.starved, a.famine, a.visit, a.famines = a.starved+r.starved, a.famine+r.famine, a.visit+r.visit, a.famines+r.famines
		a.setOut, a.arrived = a.setOut+r.setOut, a.arrived+r.arrived
		a.events, a.visited, a.people, a.food = a.events+r.events, a.visited+r.visited, a.people+r.people, a.food+r.food
	}
	fmt.Printf("| seeds | people_max | starved | in a famine (how many) | on or after a visit | otherwise | events | with a visitor on the way | set out | arrived | people | food each |\n")
	fmt.Printf("| %d-%d | %d | %d | %d (%d) | %d | %d | %d | %d | %d | %d | %.1f | %.2f |\n", first, first+seeds-1, most, a.starved, a.famine, a.famines, a.visit, a.starved-a.famine-a.visit,
		a.events, a.visited, a.setOut, a.arrived, float64(a.people)/float64(100*seeds), float64(a.food)/float64(a.people))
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

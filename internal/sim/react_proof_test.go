package sim_test

import (
	"fmt"
	"os"
	"sync"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestVisitsProof measures what visits (react.go) cost and bring. By hand:
// VISITS_PROOF="1 12 60" go test -run TestVisitsProof -v ./internal/sim
// with the first seed, how many, and people_max; 400 days each.
func TestVisitsProof(t *testing.T) {
	var first, seeds, most int
	if fmt.Sscan(os.Getenv("VISITS_PROOF"), &first, &seeds, &most); seeds == 0 {
		t.Skip(`by hand: VISITS_PROOF=1`)
	}
	type sums struct {
		starved, afterTrip, setOut, arrived, events, visited, people, food int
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
			trip, there := map[string]int{}, map[int]bool{}
			for range 400 * sim.DayTicks {
				w.Tick()
				for i, v := range w.Villagers() {
					if v.Dead {
						continue
					}
					if w.Reacting(i) {
						trip[v.Name] = w.CurrentTick()
					}
					if w.VisitArrived(i) && !there[i] {
						r.arrived++
					}
					there[i] = w.VisitArrived(i)
				}
			}
			for _, d := range w.Deaths() {
				if d.Cause == "starved" {
					r.starved++
					if at, ok := trip[d.Name]; ok && d.Tick-at < sim.DayTicks {
						r.afterTrip++
					}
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
		a.starved, a.afterTrip, a.setOut, a.arrived = a.starved+r.starved, a.afterTrip+r.afterTrip, a.setOut+r.setOut, a.arrived+r.arrived
		a.events, a.visited, a.people, a.food = a.events+r.events, a.visited+r.visited, a.people+r.people, a.food+r.food
	}
	fmt.Printf("| seeds | people_max | starved | within a day of a visit | events | with a visitor on the way | set out | arrived | people | food each |\n")
	fmt.Printf("| %d-%d | %d | %d | %d | %d | %d | %d | %d | %.1f | %.2f |\n", first, first+seeds-1, most, a.starved, a.afterTrip,
		a.events, a.visited, a.setOut, a.arrived, float64(a.people)/float64(100*seeds), float64(a.food)/float64(a.people))
}

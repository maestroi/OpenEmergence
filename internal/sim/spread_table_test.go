package sim_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestSpreadDayTable200(t *testing.T) {
	type row struct {
		seed                   int
		on                     bool
		deaths, people, hungry int
		stage                  map[string]int
	}
	results := make([]row, 24)
	var wg sync.WaitGroup
	idx := 0
	for s := 1; s <= 12; s++ {
		for _, on := range []bool{true, false} {
			wg.Add(1)
			go func(s int, on bool, slot int) {
				defer wg.Done()
				w := sim.NewWorld(int64(s))
				if !on {
					if err := w.SetRule("spread_day", 0); err != nil {
						t.Error(err)
					}
				}
				w.SetBrain(llm.NewStub(int64(s)))
				r := row{seed: s, on: on, stage: map[string]int{}}
				for day := 0; day < 200; day++ {
					for range sim.DayTicks {
						w.Tick()
						for _, v := range w.Villagers() {
							if !v.Dead && v.Hunger > 90 {
								r.hungry++
								break
							}
						}
					}
					if name, _, _ := w.Stage(); r.stage[name] == 0 {
						r.stage[name] = day + 1
					}
				}
				r.deaths = len(w.Deaths())
				r.people = w.Survivors()
				results[slot] = r
			}(s, on, idx)
			idx++
		}
	}
	wg.Wait()
	var b strings.Builder
	b.WriteString("| seed | rule | deaths | people | ticks hunger>90 | wooden camp | stone village | town |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|\n")
	for _, r := range results {
		rule := "on"
		if !r.on {
			rule = "off"
		}
		fmt.Fprintf(&b, "| %d | %s | %d | %d | %d | %d | %d | %d |\n",
			r.seed, rule, r.deaths, r.people, r.hungry,
			r.stage["wooden camp"], r.stage["stone village"], r.stage["town"])
	}
	t.Log("\n" + b.String())
}

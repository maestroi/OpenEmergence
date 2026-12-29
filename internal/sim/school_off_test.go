package sim_test

import (
	"fmt"
	"sync"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestSchoolOffIsTheOldGame is GOAL outcome 7 with the school rule off:
// `run -seed 1 -ticks 14400` ends in the state of the version before this
// goal. The hashes were recorded on the untouched tree with default rules
// and the built-in brain; `school` is the only rule set to 0 here.
func TestSchoolOffIsTheOldGame(t *testing.T) {
	for seed, want := range map[int64]uint64{
		1: 0x0c3681977970e78a,
		2: 0xcd396b28c7bae567,
		3: 0x335639846bf26d88,
	} {
		t.Run(fmt.Sprintf("seed%d", seed), func(t *testing.T) {
			t.Parallel()
			w := peopled(t, seed, 64, map[string]int{"school": 0})
			w.SetSafetyNet(true)
			ticks(w, 14400)
			if got := w.StateHash(); got != want {
				t.Errorf("state %016x after 14400 ticks with school off, want %016x", got, want)
			}
		})
	}
}

// TestSchoolSomebodyWritesByDay200 is the half of GOAL outcome 1 that part 1
// can hold: with default rules and the built-in brain, somebody in every
// village of seeds 1 to 12 can write by day 200 — the deadline idea lands
// at most forty days after the first workshop.
func TestSchoolSomebodyWritesByDay200(t *testing.T) {
	results := make([]bool, 12)
	var wg sync.WaitGroup
	for s := 1; s <= 12; s++ {
		wg.Add(1)
		go func(s int) {
			defer wg.Done()
			w := sim.NewWorld(int64(s))
			w.SetBrain(llm.NewStub(int64(s)))
			w.SetSafetyNet(true) // run's default (--safety-net on)
			for day := 0; day < 200 && !anyCanWrite(w); day++ {
				ticks(w, sim.DayTicks)
			}
			results[s-1] = anyCanWrite(w)
		}(s)
	}
	wg.Wait()
	for s, ok := range results {
		if !ok {
			t.Errorf("seed %d: nobody can write by day 200", s+1)
		}
	}
}

func anyCanWrite(w *sim.World) bool {
	for _, v := range w.Villagers() {
		if !v.Dead && v.CanWrite {
			return true
		}
	}
	return false
}

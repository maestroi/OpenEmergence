package sim_test

import (
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestReactOutcome5NoMoreQuestions is GOAL outcome 5: with the built-in
// brain, default rules, seeds 1 to 3, no tick has more questions than
// without the rule, and the five-a-tick spread cap holds with reactions.
func TestReactOutcome5NoMoreQuestions(t *testing.T) {
	run := func(seed int64, on bool) int {
		w := sim.NewWorld(seed)
		w.SetRule("own_plans", 0) // pinning the reaction goal's game, before own plans
		if !on {
			if err := w.SetRule("day_talk", 0); err != nil {
				t.Fatal(err)
			}
		}
		w.SetBrain(llm.NewStub(seed))
		for day := 0; day < 100; day++ {
			for range sim.DayTicks {
				w.Tick()
			}
		}
		perTick := map[int]int{}
		max := 0
		for _, d := range w.Decisions() {
			if perTick[d.Tick]++; perTick[d.Tick] > max {
				max = perTick[d.Tick]
			}
		}
		return max
	}
	for _, seed := range []int64{1, 2, 3} {
		off := run(seed, false)
		on := run(seed, true)
		if on > 5 {
			t.Errorf("seed %d: %d questions in one tick with reactions, want at most 5", seed, on)
		}
		if on > off {
			t.Errorf("seed %d: %d questions in one tick with reactions, %d without", seed, on, off)
		}
	}
}

// TestReactOutcome9StaysFast is GOAL outcome 9: a village of 300 days
// takes at most 5% longer with the rule on than with it off. Each
// setting runs twice, interleaved, and the faster time counts: a
// single wall-clock run on a shared machine measures the machine as
// much as the rule, and the two worlds diverge, so one run each is
// luck. The bound itself is unchanged.
func TestReactOutcome9StaysFast(t *testing.T) {
	run := func(on bool) time.Duration {
		w := sim.NewWorld(1)
		w.SetRule("own_plans", 0) // pinning the reaction goal's game, before own plans
		if !on {
			if err := w.SetRule("day_talk", 0); err != nil {
				t.Fatal(err)
			}
		}
		w.SetBrain(llm.NewStub(1))
		start := cpuTime(t)
		for day := 0; day < 300; day++ {
			for range sim.DayTicks {
				w.Tick()
			}
		}
		return cpuTime(t) - start
	}
	off, on := run(false), run(true)
	if d := run(false); d < off {
		off = d
	}
	if d := run(true); d < on {
		on = d
	}
	if float64(on) > 1.05*float64(off) {
		t.Errorf("300 days: %v with reactions, %v without (best of two each, want at most 5%% longer)", on, off)
	}
}

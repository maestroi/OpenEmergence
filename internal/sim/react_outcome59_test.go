package sim_test

import (
	"testing"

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

// TestReactOutcome9StaysFast is GOAL outcome 9: reactions and talks by day make
// a village of 300 days at most 5% slower. It measures what their own code takes
// (costShare).
func TestReactOutcome9StaysFast(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetRule("own_plans", 0) // pinning the reaction goal's game, before own plans
	w.SetBrain(llm.NewStub(1))
	share := costShare(t, `/react\.go|/daytalk\.go|/talk\.go`, func() { ticks(w, 300*sim.DayTicks) })
	t.Logf("reactions and talks take %.1f%% of the time of 300 days", share)
	if share > 5 {
		t.Errorf("reactions and talks take %.1f%% of the time, want at most 5%%", share)
	}
}

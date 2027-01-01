package sim_test

import (
	"fmt"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// TestOwnPlansOffIsTheOldGame is GOAL outcome 8: with own_plans 0,
// seeds 1 to 3 for 14400 ticks end in the state the current rules
// produce with it off (families' own houses, the fisher cap on a
// site only, household beds on a finished house and the couple
// housing fix changed the villages).
func TestOwnPlansOffIsTheOldGame(t *testing.T) {
	for seed, want := range map[int64]uint64{
		1: 0x781d89ffe1c695c6,
		2: 0x9d726472175c52df,
		3: 0xd6638833ef012ce2,
	} {
		t.Run(fmt.Sprintf("seed%d", seed), func(t *testing.T) {
			t.Parallel()
			w := peopled(t, seed, 64, map[string]int{"own_plans": 0})
			w.SetSafetyNet(true)
			ticks(w, 14400)
			if got := w.StateHash(); got != want {
				t.Errorf("state %016x after 14400 ticks with own_plans 0, want %016x", got, want)
			}
		})
	}
}

// maxPerTick is the largest number of decisions recorded in one tick.
func maxPerTick(w *sim.World) int {
	perTick := map[int]int{}
	max := 0
	for _, d := range w.Decisions() {
		if perTick[d.Tick]++; perTick[d.Tick] > max {
			max = perTick[d.Tick]
		}
	}
	return max
}

func isPlanDecision(d sim.SaveDecision) bool {
	return d.Action == "no plan" || d.Action == "teach" || strings.HasPrefix(d.Action, "trade:") || strings.HasPrefix(d.Action, "closer:") || strings.HasPrefix(d.Action, "near:")
}

// TestOwnPlansOutcome5 is GOAL outcome 5 for part 1: with the built-in
// brain, default rules, seeds 1 to 3, no tick has more questions with
// own_plans than without it, and nobody is asked about a plan more
// than once in three days.
func TestOwnPlansOutcome5(t *testing.T) {
	for _, seed := range []int64{1, 2, 3} {
		run := func(on bool) *sim.World {
			rules := map[string]int{}
			if !on {
				rules["own_plans"] = 0
			}
			w := peopled(t, seed, 64, rules)
			w.SetSafetyNet(true)
			ticks(w, 100*sim.DayTicks)
			return w
		}
		off, on := run(false), run(true)
		if m := maxPerTick(on); m > 5 {
			t.Errorf("seed %d: %d questions in one tick with own_plans, over the five-a-tick cap", seed, m)
		}
		if m, mo := maxPerTick(on), maxPerTick(off); m > mo {
			t.Errorf("seed %d: %d questions in one tick with own_plans, %d without", seed, m, mo)
		}
		lastAsk := map[string]int{}
		for _, d := range on.Decisions() {
			if !isPlanDecision(d) {
				continue
			}
			if prev, ok := lastAsk[d.Villager]; ok && d.Tick-prev < 3*sim.DayTicks {
				t.Errorf("seed %d: %s asked about a plan %d ticks after the last, under three days", seed, d.Villager, d.Tick-prev)
			}
			lastAsk[d.Villager] = d.Tick
		}
	}
}

// TestOwnPlansSaveLoadReplay is GOAL outcome 9 for part 1: a world
// with own_plans on, saved in the middle of plans, loads and continues
// exactly, and replays exactly.
func TestOwnPlansSaveLoadReplay(t *testing.T) {
	w := peopled(t, 1, 64, nil)
	w.SetSafetyNet(true)
	ticks(w, 2000)
	if begun, _, _ := w.OwnPlanStats(); begun == 0 {
		t.Fatal("no plans begun in 2000 ticks: the test would not save mid-plan")
	}
	doc := w.Snapshot()
	restored := load(t, doc)
	ticks(w, 200)
	ticks(restored, 200)
	if got, want := restored.StateHash(), w.StateHash(); got != want {
		t.Errorf("loaded world state %016x, want %016x", got, want)
	}
	if res := sim.ReplaySave(doc); !res.OK {
		t.Errorf("replay of the own_plans save differs at tick %d (%v)", res.DifferTick, res.Err)
	}
}

// TestOwnPlansPart2KindsBegin is GOAL outcome 1, part 2: in real runs
// with the built-in brain, all four kinds of plan are begun — a
// trade, the teacher, live near and get closer.
func TestOwnPlansPart2KindsBegin(t *testing.T) {
	total := map[string]int{}
	for _, seed := range []int64{1, 2, 3} {
		w := peopled(t, seed, 64, nil)
		w.SetSafetyNet(true)
		ticks(w, 100*sim.DayTicks)
		for kind, n := range w.OwnPlanBegunByKind() {
			total[kind] += n
		}
		t.Logf("seed %d: plans begun by kind %v", seed, w.OwnPlanBegunByKind())
	}
	for _, kind := range []string{"trade", "teacher", "near", "closer"} {
		if total[kind] == 0 {
			t.Errorf("no %s plan begun over seeds 1 to 3 in 100 days: %v", kind, total)
		}
	}
}

// TestOwnPlansPanelLineExists: grown-ups hold plans in a real run, so
// the panel line has something to show.
func TestOwnPlansPanelLineExists(t *testing.T) {
	w := peopled(t, 1, 64, nil)
	w.SetSafetyNet(true)
	ticks(w, 2880)
	held := 0
	for i, v := range w.Villagers() {
		_ = v
		if w.OwnPlanLine(i) != "" {
			held++
		}
	}
	if held == 0 {
		t.Errorf("no villager holds a plan after 20 days; begun %d", func() int { b, _, _ := w.OwnPlanStats(); return b }())
	}
}

package sim_test

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// A run saved and loaded half way ends as one run in one go, with
// spread_day on: the shift is derived, so nothing extra rides the save.
func TestSpreadSaveLoadParity(t *testing.T) {
	w := peopled(t, 1, 64, map[string]int{"spread_day": 1})
	ticks(w, 2000)
	loaded := load(t, w.Snapshot())
	ticks(w, 1000)
	ticks(loaded, 1000)
	if w.StateHash() != loaded.StateHash() {
		t.Fatalf("loaded run state %016x, continuous run %016x", loaded.StateHash(), w.StateHash())
	}
}

// askCounter counts the AI questions (choices) by tick.
type askCounter struct {
	*llm.Stub
	byTick map[int]int
}

func (a *askCounter) Choose(v sim.ChoiceView) (sim.Choice, error) {
	a.byTick[v.Tick]++
	return a.Stub.Choose(v)
}

// The largest number of questions in one tick falls by at least half
// with spread_day on: seed 1 for 200 days, the worst tick off against
// the worst tick on.
func TestSpreadAsksHalved(t *testing.T) {
	worst := func(on int) int {
		w := sim.NewWorldSized(1, 20, 1, 64)
		if err := w.SetRule("spread_day", on); err != nil {
			t.Fatal(err)
		}
		if err := w.SetRule("day_talk", 0); err != nil { // this test is about spread_day alone
			t.Fatal(err)
		}
		a := &askCounter{Stub: llm.NewStub(1), byTick: map[int]int{}}
		w.SetBrain(a)
		for range 28800 {
			w.Tick()
		}
		m := 0
		for _, n := range a.byTick {
			if n > m {
				m = n
			}
		}
		return m
	}
	if got, want := worst(1), worst(0); got*2 > want {
		t.Fatalf("worst tick with spread on asks %d, with it off %d: not halved", got, want)
	}
}

// With spread_day 0 the game is the one before spread: seed 1 for 100
// days ends in the state the current rules produce with it off.
func TestSpreadOffIsTheOldGame(t *testing.T) {
	w := peopled(t, 1, 64, map[string]int{"spread_day": 0, "day_talk": 0, "own_plans": 0})
	ticks(w, 14400)
	if got := w.StateHash(); got != 0x9309c4086f8179af {
		t.Errorf("state %016x after 14400 ticks with spread_day 0, want 9309c4086f8179af", got)
	}
}

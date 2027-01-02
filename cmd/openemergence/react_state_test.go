package main

import (
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// The page reads the reaction from /api/state: a visitor's `react` is
// the kind of event it walks to, and a villager's `mind` is the panel
// line for what is on its mind.
func TestReactStateCarriesKindAndMind(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetRule("own_plans", 0) // pinning the reaction goal's game
	w.SetSafetyNet(true)      // the run's default
	w.SetBrain(llm.NewStub(1))
	// somebody walks to a birth, and somebody is happy about one, at a moment
	// that differs with every change to how villages live
	reacting, mind := 0, ""
	for tick := 0; tick < 100*sim.DayTicks && (reacting == 0 || mind == ""); tick += 4 {
		for range 4 {
			w.Tick()
		}
		reacting, mind = 0, ""
		for _, v := range stateOf(w, nil).Villagers {
			if v.React == "birth" {
				reacting++
			}
			if strings.HasPrefix(v.Mind, "Happy ·") {
				mind = v.Mind
			}
		}
	}
	if reacting == 0 || mind == "" {
		t.Errorf("in 100 days no moment with react=birth (%d) and a Happy mind line (%q)", reacting, mind)
	}
}

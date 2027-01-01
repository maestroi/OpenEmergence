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
	for range 1390 {
		w.Tick()
	}
	st := stateOf(w, nil)
	reacting, mind := 0, ""
	for _, v := range st.Villagers {
		if v.React == "birth" {
			reacting++
		}
		if strings.HasPrefix(v.Mind, "Happy ·") {
			mind = v.Mind
		}
	}
	if reacting == 0 {
		t.Errorf("no villager with react=birth at tick 1390 in %+v", st.Villagers)
	}
	if mind == "" {
		t.Errorf("no villager with a Happy mind line at tick 1390")
	}
}

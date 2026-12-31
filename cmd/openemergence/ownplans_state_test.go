package main

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// The page reads the plan of their own from /api/state: a villager's
// own_plan is the panel line, what it wants, why and how far it is.
func TestOwnPlanStateCarriesLine(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetSafetyNet(true) // the run's default
	w.SetBrain(llm.NewStub(1))
	for range 2880 {
		w.Tick()
	}
	st := stateOf(w, nil)
	held := 0
	for _, v := range st.Villagers {
		if v.OwnPlan != "" {
			held++
		}
	}
	if held == 0 {
		t.Errorf("no villager carries an own_plan line at tick 2880")
	}
}

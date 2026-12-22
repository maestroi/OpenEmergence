package llm

// TestStubChildNeverWorks pins goal-4 M1d's child rule (GOAL "Families and
// births"): a child eats and sleeps but never works — every decision the stub
// gives a child view is eat, sleep or idle, whatever the view offers (a bush
// beside it, a field to tend, a site to raise).

import (
	"testing"

	"openemergence/internal/sim"
)

func TestStubChildNeverWork(t *testing.T) {
	s := NewStub(1)
	views := []sim.VillagerView{
		{Name: "Kid", IsChild: true, Hunger: 0, Energy: 90},                                      // idle day
		{Name: "Kid", IsChild: true, Hunger: 80, Energy: 90, AdjacentBush: true},                 // hungry beside a bush
		{Name: "Kid", IsChild: true, Hunger: 0, Energy: 90, OnField: true, FieldRipe: true},      // ripe field underfoot
		{Name: "Kid", IsChild: true, Hunger: 0, Energy: 10, Night: true},                         // sleepy night
		{Name: "Kid", IsChild: true, Hunger: 80, Energy: 90, Carry: 2, AdjacentStorehouse: true}, // fed beside the storehouse
	}
	for _, v := range views {
		d, err := s.Decide(v)
		if err != nil {
			t.Fatalf("Decide: %v", err)
		}
		switch d.Action {
		case "eat", "sleep", "idle":
		default:
			t.Errorf("a child decided %q (reason %q) — a child never works (GOAL)", d.Action, d.Reason)
		}
		// the day plan says the same
		p, err := s.Plan(v)
		if err != nil {
			t.Fatalf("Plan: %v", err)
		}
		for _, st := range p.Steps {
			switch st.Action {
			case "eat", "sleep", "idle":
			default:
				t.Errorf("a child's plan step %q breaks 'eats, never works' (GOAL)", st.Action)
			}
		}
	}
}

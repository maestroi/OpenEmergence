package llm

// M1a (GOAL "Stub"): the stub makes day plans from the same rules it already
// follows — gather when food is low, farm when the field is ready, visit a
// friend — and self-preservation first (eat when hungry, sleep at night).
// Expected values are GOAL.md's own shapes: a plan is a goal and 3-6 steps,
// each step an allowed action (GOAL "Day plan reply").

import (
	"testing"

	"openemergence/internal/sim"
)

func checkPlanShape(t *testing.T, name string, p sim.Plan) {
	t.Helper()
	if p.Goal == "" {
		t.Errorf("%s: plan needs a goal", name)
	}
	if len(p.Steps) < 3 || len(p.Steps) > 6 {
		t.Errorf("%s: plan needs 3-6 steps, got %d", name, len(p.Steps))
	}
	for i, s := range p.Steps {
		allowed := false
		for _, n := range sim.ActionNames {
			if n == s.Action {
				allowed = true
			}
		}
		if !allowed {
			t.Errorf("%s: step %d action %q is not allowed", name, i, s.Action)
		}
		if s.Why == "" {
			t.Errorf("%s: step %d needs a why", name, i)
		}
	}
	if p.Source != "stub" {
		t.Errorf("%s: plan source %q, want stub", name, p.Source)
	}
}

func hasAction(p sim.Plan, a string) bool {
	for _, s := range p.Steps {
		if s.Action == a {
			return true
		}
	}
	return false
}

// TestStubDayPlans pins the stub's day-plan rules: the shape GOAL gives, and
// the three named rules (gather when food is low, farm when the field is
// ready, visit a friend) plus self-preservation.
func TestStubDayPlans(t *testing.T) {
	s := NewStub(1)

	// Food low: a plan that gathers (walks to a bush when none is adjacent).
	low := sim.VillagerView{Hunger: 40, Energy: 80, Carry: 1, NearestBushX: 10, NearestBushY: 10}
	p, err := s.Plan(low)
	if err != nil {
		t.Fatalf("Plan errored: %v", err)
	}
	checkPlanShape(t, "food low", p)
	if !hasAction(p, "gather") && !hasAction(p, "move_to") {
		t.Errorf("food low must gather: %+v", p)
	}

	// Hungry: self-preservation first — eat when food is carried.
	hungry := sim.VillagerView{Hunger: 75, Energy: 80, Carry: 3}
	p, _ = s.Plan(hungry)
	checkPlanShape(t, "hungry", p)
	if !hasAction(p, "eat") {
		t.Errorf("hungry with food must eat: %+v", p)
	}

	// Night: sleep first (the spawn-night rule).
	night := sim.VillagerView{Hunger: 40, Energy: 80, Night: true}
	p, _ = s.Plan(night)
	checkPlanShape(t, "night", p)
	if p.Steps[0].Action != "sleep" {
		t.Errorf("night plan must start with sleep: %+v", p)
	}

	// Field ready: farm the field (move to the nearest actionable tile, then
	// plant or harvest). The goal-4 resource coordinates are -1,-1 (none
	// reachable — the view's convention) so the field rule is what fires.
	field := sim.VillagerView{Hunger: 40, Energy: 80, Carry: 5, NearestFieldX: 30, NearestFieldY: 30,
		NearestWaterX: -1, NearestWaterY: -1, NearestStorehouseX: -1, NearestStorehouseY: -1}
	p, _ = s.Plan(field)
	checkPlanShape(t, "field ready", p)
	if !hasAction(p, "plant") && !hasAction(p, "harvest") {
		t.Errorf("field ready must farm: %+v", p)
	}

	// A hungry friend adjacent: share (give), per the stub's give rule.
	friend := sim.VillagerView{Hunger: 40, Energy: 80, Carry: 3, AdjacentFriendHunger: 75}
	p, _ = s.Plan(friend)
	checkPlanShape(t, "hungry friend", p)
	if !hasAction(p, "give") {
		t.Errorf("hungry friend with carry 3 must give: %+v", p)
	}

	// Nothing urgent: a valid plan anyway (visit/patrol). The field, bush and
	// goal-4 resource coordinates are -1,-1 (none reachable — the view's
	// convention) so the visit rule is what fires.
	idle := sim.VillagerView{Hunger: 40, Energy: 80, Carry: 5,
		NearestBushX: -1, NearestBushY: -1, NearestFieldX: -1, NearestFieldY: -1,
		NearestWaterX: -1, NearestWaterY: -1, NearestStorehouseX: -1, NearestStorehouseY: -1,
		AdjacentVillager: 0, AdjacentName: "Tomas"}
	p, _ = s.Plan(idle)
	checkPlanShape(t, "visit", p)
	if !hasAction(p, "talk") {
		t.Errorf("an adjacent villager must be visited: %+v", p)
	}
}

package sim

// M1a (GOAL "Day plan" / ACCEPTANCE M1): the engine holds each villager's day
// plan (goal + 3-6 steps), runs its steps in order, skips a refused step and
// notes it in the feed, and asks again when a step fails or the plan is done;
// the metrics count the four action classes and the two ask kinds. Expected
// values are GOAL.md's own shapes ("Mira plans: <goal>", steps refused are
// skipped and noted), taken through a scripted Planner — never the llm stub —
// so the engine contract is pinned independently of any brain.

import "testing"

// planScriptBrain hands each villager the plans in order (the last one
// repeatedly) and answers decisions with a fixed idle — the engine's decision
// path is only reached when a plan is invalid or the brain is not a Planner.
type planScriptBrain struct {
	plans  []Plan
	byName map[string]int
	called int
}

func (b *planScriptBrain) Plan(v VillagerView) (Plan, error) {
	if b.byName == nil {
		b.byName = map[string]int{}
	}
	n := b.byName[v.Name]
	b.byName[v.Name] = n + 1
	b.called++
	p := b.plans[len(b.plans)-1] // the last plan repeats
	if n < len(b.plans) {
		p = b.plans[n]
	}
	return p, nil
}

func (b *planScriptBrain) Decide(v VillagerView) (Decision, error) {
	return Decision{Action: "idle", Reason: "script idle", Source: "stub"}, nil
}

func fieldSteps() []PlanStep {
	return []PlanStep{
		{Action: "move_to", Target: "30,30", Why: "to the field"},
		{Action: "plant", Why: "sow the tile"},
		{Action: "move_to", Target: "31,30", Why: "on to the next tile"},
	}
}

// TestPlanSteps pins the engine's plan loop (GOAL: a day plan is a goal and
// 3-6 steps run in order; a refused step is skipped and noted; a finished
// plan is asked again).
func TestPlanSteps(t *testing.T) {
	// (a) the engine holds the plan and runs its steps in order. The first
	// plan walks to the field and sows; a re-asked plan (the arrival re-ask,
	// GOAL.md L27) starts where the walk ended — a planner never targets the
	// tile it stands on.
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	b := &planScriptBrain{plans: []Plan{
		{Goal: "test goal", Steps: fieldSteps()},
		{Goal: "test goal", Steps: []PlanStep{
			{Action: "plant", Why: "sow the tile"},
			{Action: "move_to", Target: "31,30", Why: "on to the next tile"},
			{Action: "talk", Why: "good company"},
		}},
	}}
	w.SetBrain(b)
	w.Tick() // the spawn ask: the plan lands and its first step runs
	p, cur := w.Plan(0)
	if p.Goal != "test goal" {
		t.Errorf("villager 0 must hold the plan: goal %q, want %q", p.Goal, "test goal")
	}
	if len(p.Steps) != 3 || cur < 1 {
		t.Errorf("plan must carry 3 steps with the first step consumed: %+v cur %d", p, cur)
	}
	for i := 0; i < 39; i++ {
		w.Tick()
	}
	var sawPlans, sawMove, sawPlant bool
	for _, e := range w.Feed() {
		if e.Action == "plans" && e.Reason == "test goal" {
			sawPlans = true
		}
	}
	for _, d := range w.Decisions() {
		if d.Action == "move_to" && d.Target == "30,30" {
			sawMove = true
		}
		if d.Action == "plant" {
			sawPlant = true
		}
	}
	if !sawPlans {
		t.Error("the plan ask must print a feed line (Name plans: goal)")
	}
	if !sawMove || !sawPlant {
		t.Errorf("steps must run in order (move_to then plant): move %v plant %v", sawMove, sawPlant)
	}
	if w.Classes()["plan_step"] == 0 {
		t.Error("plan-step actions must be counted in the classes")
	}
	if w.AskCounts()["plan"] == 0 {
		t.Error("plan asks must be counted")
	}

	// (b) a refused step is skipped and noted in the feed. Harvest off the
	// field is always refused (the spawn is off the field), so the first step
	// of this plan is refused for sure.
	w2 := NewWorld(1)
	w2.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	b2 := &planScriptBrain{plans: []Plan{{Goal: "skip", Steps: []PlanStep{
		{Action: "harvest", Why: "grab a crop"},
		{Action: "move_to", Target: "30,30", Why: "to the field"},
		{Action: "move_to", Target: "31,30", Why: "on"},
	}}}}
	w2.SetBrain(b2)
	w2.Tick() // the spawn ask: plan + refused harvest + skip note
	var sawSkip bool
	for _, e := range w2.Feed() {
		if e.Action == "skipped harvest" {
			sawSkip = true
		}
	}
	if !sawSkip {
		t.Error("a refused step must be skipped and noted in the feed")
	}
	if _, cur := w2.Plan(0); cur != 1 {
		t.Errorf("a refused step must advance past it: current %d, want 1", cur)
	}

	// (c) a finished plan is cleared and answered by a decision (GOAL M1b-2:
	// the plan is finished, a decision — not a fresh plan); the next plan
	// arrives at 06:00. Three short walks finish the first plan (a decision is
	// recorded); at tick 40 (past the 06:00 re-plan) every villager has been
	// re-planned.
	w3 := NewWorld(1)
	w3.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	b3 := &planScriptBrain{plans: []Plan{
		{Goal: "first", Steps: []PlanStep{
			{Action: "move_to", Target: "30,30"}, {Action: "move_to", Target: "31,30"}, {Action: "move_to", Target: "32,30"},
		}},
		{Goal: "second", Steps: []PlanStep{
			{Action: "move_to", Target: "30,30"}, {Action: "move_to", Target: "31,30"}, {Action: "move_to", Target: "32,30"},
		}},
	}}
	w3.SetBrain(b3)
	for i := 0; i < 40; i++ {
		w3.Tick()
	}
	if w3.AskCounts()["decision"] == 0 {
		t.Error("a finished plan must be answered by a decision (GOAL M1b-2)")
	}
	if b3.called < 20 {
		t.Errorf("06:00 must re-plan every villager: %d plan asks over 40 ticks, want >= 20", b3.called)
	}

	// (d) an invalid plan (too few steps) triggers a decision instead, and a
	// non-Planner brain's decisions count as the decision class.
	w4 := NewWorld(1)
	w4.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	b4 := &planScriptBrain{plans: []Plan{{Goal: "short", Steps: []PlanStep{{Action: "idle"}}}}}
	w4.SetBrain(b4)
	w4.Tick()
	for _, e := range w4.Feed() {
		if e.Action == "plans" {
			t.Error("an invalid plan must not print a plans line — a decision replaces it")
		}
	}
	if w4.AskCounts()["decision"] == 0 {
		t.Error("an invalid plan must trigger a decision ask")
	}
	if w4.Classes()["decision"] == 0 {
		t.Error("decision actions must be counted")
	}
	for _, k := range []string{"plan_step", "routine", "decision", "fallback"} {
		if _, ok := w4.Classes()[k]; !ok {
			t.Errorf("classes must carry %q", k)
		}
	}
}

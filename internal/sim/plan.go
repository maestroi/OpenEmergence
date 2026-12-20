package sim

import "errors"

// M1a (GOAL "Day plan"): a villager's day plan — a goal and 3 to 6 steps —
// and the engine's counters for the metrics classes (GOAL outcome 2) and
// asks (GOAL outcome 1). The engine holds the plan and runs its steps; the
// brains answer them (llm's stub and, from M2 on, the model).

// PlanStep is one step of a day plan: an allowed action, a target and the
// why the step exists (GOAL "Day plan reply": steps carry action/target/why).
type PlanStep struct{ Action, Target, Why string }

// Plan is a villager's day plan (GOAL: "a goal for the day ... and 3 to 6
// steps"). Source names where the plan came from (stub/model), as a decision's
// does (PLAN save contract: decisions[].source).
type Plan struct {
	Goal   string
	Steps  []PlanStep
	Source string
}

// Planner is a Brain that answers day plans. The engine asks a Planner for a
// plan when the villager holds none (GOAL: at 06:00 or when it wakes — M1b
// pins the full ask rules) and runs the steps in order; a brain that is not a
// Planner keeps goal 2's single-decision path untouched.
type Planner interface {
	Brain
	Plan(v VillagerView) (Plan, error)
}

// PlanArrival is one landed day-plan reply from a backgrounded plan ask
// (serve's async brain, M2a). OK is false when the plan ask failed or was
// invalid — the engine then asks a decision instead (GOAL "Day plan reply").
type PlanArrival struct {
	Name string
	Plan Plan
	OK   bool
}

// ErrPlanPending reports a plan ask that is still in flight: the engine
// keeps the villager's current action, records nothing and waits for the
// PlanArrival at a later tick (GOAL: the clock keeps going while the model
// thinks; a villager waiting for the model keeps its current action).
var ErrPlanPending = errors.New("plan ask pending")

// planAsyncBrain is the optional interface of an AsyncBrain whose plan asks
// also run in the background (serve's asyncBrain): the engine collects the
// landed plans at the start of its next Tick.
type planAsyncBrain interface {
	PlanArrivals() []PlanArrival
}

// isPlanner reports whether b answers day plans. A non-Planner brain (a
// replay's, a serve's) holds no plan, so the engine's plan-flow never runs for
// it — the ask paths that would re-plan instead consume the recorded decisions
// (M6 replay parity) without inventing a fresh plan.
func isPlanner(b Brain) bool {
	_, ok := b.(Planner)
	return ok
}

// validPlan reports whether p is a day plan the engine can run: a goal and
// 3-6 steps, each an allowed action (GOAL "Day plan reply"). An empty or
// invalid plan triggers a decision instead.
func validPlan(p Plan) bool {
	if p.Goal == "" || len(p.Steps) < PlanStepsMin || len(p.Steps) > PlanStepsMax {
		return false
	}
	for _, s := range p.Steps {
		allowed := false
		for _, n := range ActionNames {
			if n == s.Action {
				allowed = true
			}
		}
		if !allowed {
			return false
		}
	}
	return true
}

// Plan returns villager i's day plan and the index of the step being run
// (-1 when the villager holds no plan).
func (w *World) Plan(i int) (Plan, int) {
	v := &w.villagers[i]
	if v.plan == nil || v.planIdx < 0 || v.planIdx >= len(v.plan.Steps) {
		return Plan{}, -1
	}
	return *v.plan, v.planIdx
}

// Classes reports the run totals of the four action classes (GOAL outcome 2:
// the metrics count plan step, routine, decision and fallback actions). The
// four keys are always present.
func (w *World) Classes() map[string]int {
	out := map[string]int{"plan_step": 0, "routine": 0, "decision": 0, "fallback": 0}
	for k, n := range w.classCounts {
		out[k] = n
	}
	return out
}

// AskCounts reports how often the world asked its brain for a decision or a
// plan (GOAL outcome 1's asks). The two keys are always present.
func (w *World) AskCounts() map[string]int {
	out := map[string]int{"decision": 0, "plan": 0}
	for k, n := range w.askCounts {
		out[k] = n
	}
	return out
}

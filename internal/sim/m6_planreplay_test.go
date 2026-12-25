package sim

// M6 replay parity under goal-3's plan asks (GOAL outcome 9: "a save records
// every plan and decision with its tick, so a replay never calls a model";
// goal-2 M6 yardstick checks/M6.sh): serve's plan asks are backgrounded too,
// and an invalid landed plan asks a decision instead — the ask-slot the
// pending plan ask and the decision ask it triggers hold keeps the routine
// layer off the villager. A save that records no plan arrivals cannot
// reproduce that: the replay's routine sleeps the villager one tick before
// the recorded decision lands ("tick 2 differs" — checks/M6.sh, 2026-12-20).
// The save must carry the plan arrivals so the replay runs the same handler.

import "testing"

// invalidPlanLagBrain is serve's async shape under checks/M6.sh's fake: every
// ask (plan or decision) lands exactly one tick later, and the plan ask lands
// invalid (the fake answers plan asks with decision JSON — GOAL "Day plan
// reply": an invalid plan triggers a decision instead).
type invalidPlanLagBrain struct {
	queued  []Arrival
	plans   []PlanArrival
	waiting map[string]bool
}

func (b *invalidPlanLagBrain) Decide(v VillagerView) (Decision, error) {
	b.queued = append(b.queued, Arrival{Name: v.Name,
		Decision: Decision{Action: "idle", Reason: "model said so", Source: "model"}})
	b.waiting[v.Name] = true
	return Decision{}, nil // pending: the reply lands next tick
}

func (b *invalidPlanLagBrain) Arrivals() []Arrival {
	out := b.queued
	b.queued = nil
	for _, a := range out {
		delete(b.waiting, a.Name)
	}
	return out
}

func (b *invalidPlanLagBrain) Waiting(name string) bool { return b.waiting[name] }

func (b *invalidPlanLagBrain) Plan(v VillagerView) (Plan, error) {
	b.plans = append(b.plans, PlanArrival{Name: v.Name, OK: false})
	b.waiting[v.Name] = true
	return Plan{}, ErrPlanPending
}

func (b *invalidPlanLagBrain) PlanArrivals() []PlanArrival {
	out := b.plans
	b.plans = nil
	for _, a := range out {
		delete(b.waiting, a.Name)
	}
	return out
}

// TestM6ReplayOfLaggedPlanAskRun: a serve save whose plan asks landed invalid
// (the M6.sh fake) replays to the same state hash — the pending decision ask
// the invalid plan triggered keeps the routine off the villager on both
// sides, so the night's sleep does not fire a tick early in the replay.
func TestM6ReplayOfLaggedPlanAskRun(t *testing.T) {
	w := NewWorld(1)
	w.SetRule("shifts", 0) // T3a (recorded: the replay rebuilds the world from its defaults): the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(&invalidPlanLagBrain{waiting: map[string]bool{}})
	for i := 0; i < 50; i++ {
		w.Tick()
	}
	doc := w.Snapshot()
	if len(doc.Decisions) == 0 {
		t.Fatal("the lagged run must record decisions")
	}
	res := ReplaySave(doc)
	if res.Err != nil {
		t.Fatalf("replay error: %v", res.Err)
	}
	if !res.OK {
		t.Fatalf("a serve save with invalid plan asks must replay exactly, got differ at tick %d", res.DifferTick)
	}
}

// validPlanLagBrain is the same lagged shape with VALID plans (3 steps each),
// so the replay must re-run the plan flow from the recorded arrivals.
type validPlanLagBrain struct {
	queued  []Arrival
	plans   []PlanArrival
	waiting map[string]bool
}

func (b *validPlanLagBrain) Plan(v VillagerView) (Plan, error) {
	b.plans = append(b.plans, PlanArrival{Name: v.Name, OK: true, Plan: Plan{
		Goal: "stock up", Source: "model",
		Steps: []PlanStep{
			{Action: "gather", Target: "bush", Why: "food"},
			{Action: "move_to", Target: "field", Why: "farm"},
			{Action: "talk", Target: "Mira", Why: "social"},
		},
	}})
	b.waiting[v.Name] = true
	return Plan{}, ErrPlanPending
}

func (b *validPlanLagBrain) Arrivals() []Arrival { return b.drainArrivals() }

func (b *validPlanLagBrain) drainArrivals() []Arrival {
	out := b.queued
	b.queued = nil
	for _, a := range out {
		delete(b.waiting, a.Name)
	}
	return out
}

func (b *validPlanLagBrain) Decide(v VillagerView) (Decision, error) {
	b.queued = append(b.queued, Arrival{Name: v.Name,
		Decision: Decision{Action: "idle", Reason: "model said so", Source: "model"}})
	b.waiting[v.Name] = true
	return Decision{}, nil
}

func (b *validPlanLagBrain) Waiting(name string) bool { return b.waiting[name] }

func (b *validPlanLagBrain) PlanArrivals() []PlanArrival {
	out := b.plans
	b.plans = nil
	for _, a := range out {
		delete(b.waiting, a.Name)
	}
	return out
}

// TestM6ReplayOfValidLaggedPlanRun: a serve save whose plans landed valid
// replays exactly too — the replay sets the plan at the recorded arrival tick
// and runs the same steps, so the plan-step decisions and the world state
// match tick for tick.
func TestM6ReplayOfValidLaggedPlanRun(t *testing.T) {
	w := NewWorld(1)
	w.SetRule("shifts", 0) // T3a (recorded: the replay rebuilds the world from its defaults): the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(&validPlanLagBrain{waiting: map[string]bool{}})
	for i := 0; i < 60; i++ {
		w.Tick()
	}
	doc := w.Snapshot()
	if len(doc.Decisions) == 0 {
		t.Fatal("the lagged run must record decisions")
	}
	res := ReplaySave(doc)
	if res.Err != nil {
		t.Fatalf("replay error: %v", res.Err)
	}
	if !res.OK {
		t.Fatalf("a serve save with valid plan asks must replay exactly, got differ at tick %d", res.DifferTick)
	}
}

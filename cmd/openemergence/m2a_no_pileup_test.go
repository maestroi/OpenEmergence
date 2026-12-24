package main

// M2a (GOAL "How a person uses it" + outcome 5): a villager whose day-plan
// or decision ask is still in flight is not asked again at the next 06:00.
// Without this, a slow model is asked another plan for every villager each
// game day (10 more asks every 72 s at 1x, every 4.5 s at 16x), piling up
// behind the gate and starving the decision (checks/M5.sh).

import (
	"sync/atomic"
	"testing"
	"time"

	"openemergence/internal/sim"
)

// holdBrain is a Planner whose asks stay in flight until release is closed.
type holdBrain struct {
	release chan struct{}
	plans   atomic.Int32
}

func (b *holdBrain) Decide(v sim.VillagerView) (sim.Decision, error) {
	<-b.release
	return sim.Decision{Action: "idle", Reason: "held", Source: "model"}, nil
}

func (b *holdBrain) Plan(v sim.VillagerView) (sim.Plan, error) {
	b.plans.Add(1)
	<-b.release
	return sim.Plan{Goal: "held", Steps: []sim.PlanStep{
		{Action: "idle", Why: "wait"},
		{Action: "idle", Why: "wait"},
		{Action: "idle", Why: "wait"},
	}}, nil
}

func TestNoPileupOfPlanAsks(t *testing.T) {
	inner := &holdBrain{release: make(chan struct{})}
	tracker := newAskTracker()
	b := newAsyncBrain(inner, tracker)
	w := sim.NewWorldScaled(1, 10, 1) // the one-ask-per-villager golden rides the 10-villager world (stock is 20 per GOAL-4)
	w.Rules().Set("shifts", 0)        // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(b)

	w.Tick() // spawn: 10 day-plan asks, all held by the slow model
	deadline := time.Now().Add(2 * time.Second)
	for inner.plans.Load() < 10 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if n := inner.plans.Load(); n != 10 {
		t.Fatalf("the spawn plan ask must reach the model for all 10 villagers: got %d", n)
	}

	// Tick to the next 06:00 (tick 36) while every plan ask is still in
	// flight: no villager may be asked a second plan.
	for i := 0; i < 40; i++ {
		w.Tick()
	}
	deadline = time.Now().Add(150 * time.Millisecond)
	for time.Now().Before(deadline) {
		if inner.plans.Load() > 10 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if n := inner.plans.Load(); n != 10 {
		t.Fatalf("villagers were asked again while their plan ask was in flight: got %d plan asks, want 10", n)
	}
	close(inner.release)
}

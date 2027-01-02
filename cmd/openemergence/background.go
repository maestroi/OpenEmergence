package main

// M5 (GOAL.md "Model requests"): requests run in the background. asyncBrain
// is serve's Brain: each Decide starts the ask in a goroutine and returns
// immediately with an empty Decision, so the pacing loop never waits on the
// model and the clock keeps its 2 ticks/s against a slow server (GOAL
// outcome 5). The llm client's own --llm-parallel gate bounds how many
// requests are open at once — asks beyond the bound wait for a slot, and
// their villagers wait too (GOAL: "other villagers that need a decision wait
// their turn and keep their current action meanwhile"). A landed reply queues
// until the world's next tick applies it at that tick (sim.AsyncBrain);
// villagers with an ask in flight are the askTracker's `thinking…` set.
//
// Headless run does not use this brain: GOAL.md L12 — "In headless run, the
// world waits for each reply instead, so a run gives the same result however
// fast the model is."

import (
	"errors"
	"sync"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

type asyncBrain struct {
	inner        sim.Brain
	tracker      *askTracker
	mu           sync.Mutex
	arrived      []sim.Arrival
	plans        []sim.PlanArrival // M2a: landed day plans (the plan ask is backgrounded too)
	inflight     int
	planInflight int
	choices      []sim.ChoiceArrival // landed choices (sim/shift.go)
	choosing     int
	expected     map[string]string // who is still thinking -> the job they will probably take
}

// Choose backgrounds a villager's choice for the day or the evening.
func (b *asyncBrain) Choose(v sim.ChoiceView) (sim.Choice, error) {
	ch, ok := b.inner.(sim.Chooser)
	if !ok {
		return sim.Choice{}, errors.New("no chooser")
	}
	b.mu.Lock()
	b.choosing++
	if v.Slot != "evening" && v.Slot != "invent" {
		// Many are asked in the same tick. Count the others as if they chose
		// what the village needs, or all of them fill the same gap.
		for _, job := range b.expected {
			v.Jobs[job]++
		}
		b.expected[v.Name] = llm.NeededJob(v)
	}
	b.mu.Unlock()
	b.tracker.begin(v.Name)
	go func() {
		c, err := ch.Choose(v)
		b.tracker.end(v.Name) // clear before the arrival is visible
		b.mu.Lock()
		defer b.mu.Unlock()
		b.choosing--
		delete(b.expected, v.Name)
		if err == nil { // else the choice stays due and is asked again
			b.choices = append(b.choices, sim.ChoiceArrival{Name: v.Name, Choice: c})
		}
	}()
	return sim.Choice{}, sim.ErrChoicePending
}

// ChoiceArrivals hands the engine the choices that landed since the last call.
func (b *asyncBrain) ChoiceArrivals() []sim.ChoiceArrival {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.choices
	b.choices = nil
	return out
}

// Plan backgrounds a day-plan ask for serve (M2a): the engine gets
// ErrPlanPending and keeps the villager's current action, the clock keeps
// running, and the landed plan (or the failure, OK=false) queues for the
// engine's next Tick. A non-Planner inner brain errors: the engine then
// asks a decision instead (GOAL "Day plan reply").
func (b *asyncBrain) Plan(v sim.VillagerView) (sim.Plan, error) {
	pl, ok := b.inner.(sim.Planner)
	if !ok {
		return sim.Plan{}, errors.New("no planner")
	}
	// M2a (checks/M5.sh): never ask a villager again while an ask for it is
	// still in flight — the 06:00 re-plan skips it, so a slow model sees at
	// most one request per villager at a time instead of piling up a fresh
	// day plan every game day behind the gate.
	if b.tracker.waiting(v.Name) {
		return sim.Plan{}, sim.ErrPlanPending
	}
	b.mu.Lock()
	b.planInflight++
	b.mu.Unlock()
	b.tracker.begin(v.Name) // mark the villager thinking while its plan is in flight
	go func() {
		got, err := pl.Plan(v)
		// Clear the in-flight mark before the arrival is visible, so the
		// engine's next ask (a decision after an invalid plan) is not seen
		// as a duplicate in flight.
		b.tracker.end(v.Name)
		b.mu.Lock()
		b.planInflight--
		if err == nil && got.Goal != "" {
			b.plans = append(b.plans, sim.PlanArrival{Name: v.Name, Plan: got, OK: true})
		} else {
			b.plans = append(b.plans, sim.PlanArrival{Name: v.Name, OK: false})
		}
		b.mu.Unlock()
	}()
	return sim.Plan{}, sim.ErrPlanPending
}

// PlanArrivals hands the engine the day plans that landed since the last
// call (M2a).
func (b *asyncBrain) PlanArrivals() []sim.PlanArrival {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.plans
	b.plans = nil
	return out
}

func newAsyncBrain(inner sim.Brain, tracker *askTracker) *asyncBrain {
	// M4a: an HTTP model client reports its live counts (requests waiting
	// for a slot, requests open at the model, reply times) to the panel.
	if s, ok := inner.(interface{ SetReporter(llm.Reporter) }); ok {
		s.SetReporter(tracker)
		tracker.useReporter()
	}
	return &asyncBrain{inner: inner, tracker: tracker, expected: map[string]string{}}
}

// Decide starts the ask in the background and reports pending (empty
// Decision): the engine records nothing and the villager keeps its current
// action until the reply lands.
func (b *asyncBrain) Decide(v sim.VillagerView) (sim.Decision, error) {
	b.mu.Lock()
	b.inflight++
	b.mu.Unlock()
	b.tracker.begin(v.Name)
	go func() {
		d, err := b.inner.Decide(v)
		if err != nil || d.Action == "" {
			// The HTTP client never errors (it falls back internally); a
			// misbehaving brain must still not strand the villager waiting.
			d = sim.Decision{Action: "idle", Reason: "no decision", Source: "fallback"}
		}
		b.tracker.end(v.Name) // clear before the arrival is visible
		b.mu.Lock()
		b.inflight--
		b.arrived = append(b.arrived, sim.Arrival{Name: v.Name, Decision: d})
		b.mu.Unlock()
	}()
	return sim.Decision{}, nil
}

// Arrivals hands the engine the replies that landed since the last call.
func (b *asyncBrain) Arrivals() []sim.Arrival {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.arrived
	b.arrived = nil
	return out
}

// ModelBacked forwards the inner brain's model-backed mark (M4b): serve's
// engine must see through the async wrapper, or the routine rules would fill
// a model server's day.
func (b *asyncBrain) ModelBacked() bool {
	mb, ok := b.inner.(interface{ ModelBacked() bool })
	return ok && mb.ModelBacked()
}

// Waiting reports whether an ask for this villager is in flight (the panel's
// `thinking…`, GOAL.md L10).
func (b *asyncBrain) Waiting(name string) bool {
	return b.tracker.waiting(name)
}

// settled reports no ask is in flight and no reply is queued — tests use it
// to know when a slow/fake server's replies have all landed.
func (b *asyncBrain) settled() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.inflight == 0 && len(b.arrived) == 0 && b.planInflight == 0 && len(b.plans) == 0 && b.choosing == 0 && len(b.choices) == 0
}

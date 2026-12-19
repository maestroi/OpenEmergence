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
	"sync"

	"openemergence/internal/sim"
)

type asyncBrain struct {
	inner    sim.Brain
	tracker  *askTracker
	mu       sync.Mutex
	arrived  []sim.Arrival
	inflight int
}

func newAsyncBrain(inner sim.Brain, tracker *askTracker) *asyncBrain {
	return &asyncBrain{inner: inner, tracker: tracker}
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
		defer b.tracker.end(v.Name)
		d, err := b.inner.Decide(v)
		if err != nil || d.Action == "" {
			// The HTTP client never errors (it falls back internally); a
			// misbehaving brain must still not strand the villager waiting.
			d = sim.Decision{Action: "idle", Reason: "no decision", Source: "fallback"}
		}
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
	return b.inflight == 0 && len(b.arrived) == 0
}

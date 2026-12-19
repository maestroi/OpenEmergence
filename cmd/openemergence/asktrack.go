package main

// M5b (GOAL.md L10): "While a villager waits for the model, its panel says
// `thinking…`". The ask tracker records which villagers have a model request
// in flight; /api/state exposes it per villager and the page renders it. It
// carries its own mutex because the pacing goroutine writes from inside the
// (blocking) model call while HTTP handlers read — the world itself is not
// touched, so nothing races with it. Villagers are keyed by name (the ten
// spawn names are unique, sim's fixed list).
//
// Note the boundary this increment keeps: serve paces synchronously, so a
// slow reply holds the world mutex for its duration and /api/state cannot be
// reached until it lands — the tracker makes the waiting state real and
// observable at the surface, and GOAL's "the clock keeps running" half lands
// with M5a's background asks (checks/M5.sh, red until M5 closes).

import (
	"sync"

	"openemergence/internal/sim"
)

type askTracker struct {
	mu sync.Mutex
	in map[string]bool
}

func newAskTracker() *askTracker {
	return &askTracker{in: map[string]bool{}}
}

func (t *askTracker) begin(name string) {
	t.mu.Lock()
	t.in[name] = true
	t.mu.Unlock()
}

func (t *askTracker) end(name string) {
	t.mu.Lock()
	delete(t.in, name)
	t.mu.Unlock()
}

func (t *askTracker) waiting(name string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.in[name]
}

// trackedBrain wraps a Brain so every Decide marks its villager waiting
// while the request is in flight. serve wraps the HTTP client with it; the
// stub never waits, and headless run has no panel (GOAL.md L12: the run
// waits for each reply).
func trackedBrain(b sim.Brain, t *askTracker) sim.Brain {
	return trackingBrain{b, t}
}

type trackingBrain struct {
	sim.Brain
	t *askTracker
}

func (b trackingBrain) Decide(v sim.VillagerView) (sim.Decision, error) {
	b.t.begin(v.Name)
	defer b.t.end(v.Name)
	return b.Brain.Decide(v)
}

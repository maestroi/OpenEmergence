package main

// M5b (GOAL.md L10): "While a villager waits for the model, its panel says
// `thinking…`". The ask tracker records which villagers have a model request
// in flight; /api/state exposes it per villager and the page renders it. It
// carries its own mutex because the pacing goroutine writes from inside the
// (blocking) model call while HTTP handlers read — the world itself is not
// touched, so nothing races with it. Villagers are keyed by name (the ten
// spawn names are unique, sim's fixed list).
//
// M2a (GOAL "How a person uses it" + "The model panel is honest"): the
// tracker also carries the model panel's live numbers — whether a model URL
// is wired (`mode` model/stub), how many requests are open and waiting, and
// the average reply time — measured around every tracked ask.
//
// Note the boundary M5 landed: serve's asks run in the background (cmd's
// asyncBrain — GOAL.md "Model requests": the clock keeps running and
// /api/state is reachable mid-request); the tracker marks the in-flight asks
// this surface reports.

import (
	"sync"
	"time"

	"openemergence/internal/sim"
)

type askTracker struct {
	mu      sync.Mutex
	in      map[string]time.Time
	model   bool // true when serve has a model URL (the panel shows shares, not stub)
	replies int
	totalMS float64
}

func newAskTracker() *askTracker {
	return &askTracker{in: map[string]time.Time{}}
}

// setModel marks the tracker as wired to a model URL (serve sets it when the
// brain is the HTTP client): /api/state's model panel then reports mode
// "model" and the day's shares instead of `stub`.
func (t *askTracker) setModel() {
	t.mu.Lock()
	t.model = true
	t.mu.Unlock()
}

func (t *askTracker) isModel() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.model
}

func (t *askTracker) begin(name string) {
	t.mu.Lock()
	t.in[name] = time.Now()
	t.mu.Unlock()
}

func (t *askTracker) end(name string) {
	t.mu.Lock()
	if started, ok := t.in[name]; ok {
		t.totalMS += float64(time.Since(started).Microseconds()) / 1000.0
		t.replies++
	}
	delete(t.in, name)
	t.mu.Unlock()
}

func (t *askTracker) waiting(name string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	_, ok := t.in[name]
	return ok
}

// snapshot reports the model panel's live numbers: requests open (in
// flight), waiting (villagers asking) and the average reply time in ms.
func (t *askTracker) snapshot() (open, waiting int, avgReplyMS float64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := len(t.in)
	open, waiting = n, n
	if t.replies > 0 {
		avgReplyMS = t.totalMS / float64(t.replies)
	}
	return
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

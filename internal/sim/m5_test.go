package sim

// M5 (GOAL.md "Model requests"): requests run in the background — a reply is
// applied at the tick it arrives and the save records that tick, so replay
// stays exact; villagers with an ask in flight keep their current action and
// record nothing until the reply lands. These tests pin the engine half of
// that contract through the public API with a fake AsyncBrain (no network).

import (
	"sync"
	"testing"
)

// fakeAsyncBrain is an AsyncBrain whose replies the test queues by hand.
type fakeAsyncBrain struct {
	mu      sync.Mutex
	waiting map[string]bool
	arrived []Arrival
}

func (b *fakeAsyncBrain) Decide(v VillagerView) (Decision, error) {
	b.mu.Lock()
	b.waiting[v.Name] = true
	b.mu.Unlock()
	return Decision{}, nil // pending: the reply is in flight
}

func (b *fakeAsyncBrain) Arrivals() []Arrival {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.arrived
	b.arrived = nil
	return out
}

func (b *fakeAsyncBrain) Waiting(name string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.waiting[name]
}

func (b *fakeAsyncBrain) queue(name string, d Decision) {
	b.mu.Lock()
	b.waiting[name] = false
	b.arrived = append(b.arrived, Arrival{Name: name, Decision: d})
	b.mu.Unlock()
}

// TestAsyncArrivalAppliedAtArrivalTick: while the ask is in flight nothing is
// recorded and the villager keeps its action; the queued reply is applied at
// the next tick's boundary, the feed and the save both carry that tick, and
// the source counts it (GOAL: "A reply is applied at the tick it arrives, and
// the save records that tick").
func TestAsyncArrivalAppliedAtArrivalTick(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	fake := &fakeAsyncBrain{waiting: map[string]bool{}}
	w.SetBrain(fake)

	// Tick 1 is the spawn event: all ten villagers are asked; every ask is
	// pending, so nothing is recorded and every action stays as spawned.
	if evs := w.Tick(); len(evs) != 0 {
		t.Fatalf("a pending ask must record no feed event, got %d", len(evs))
	}
	for _, v := range w.Villagers() {
		if v.Action != "idle" {
			t.Fatalf("villager %s must keep its current action while waiting, got %q", v.Name, v.Action)
		}
		if !fake.Waiting(v.Name) {
			t.Fatalf("villager %s must be waiting after its ask", v.Name)
		}
	}

	// Mira's reply arrives; the next tick applies it at that tick. (The night
	// routine puts her back to sleep after the idle reply — GOAL 3's routine
	// sleep is an engine action, not the ask's recording.)
	fake.queue("Mira", Decision{Action: "idle", Reason: "model said so", Source: "model"})
	evs := w.Tick()
	var arrivals []Event
	for _, e := range evs {
		if e.Source != "routine" {
			arrivals = append(arrivals, e)
		}
	}
	if len(arrivals) != 1 || arrivals[0].Villager != "Mira" || arrivals[0].Tick != 2 || arrivals[0].Source != "model" {
		t.Fatalf("arrival must be applied at the arriving tick: %+v", evs)
	}
	doc := w.Snapshot()
	if len(doc.Decisions) != 1 || doc.Decisions[0].Tick != 2 || doc.Decisions[0].Source != "model" {
		t.Fatalf("save must record the decision at its arrival tick: %+v", doc.Decisions)
	}
	if sc := w.SourceCounts(); sc["model"] != 1 || sc["stub"] != 0 || sc["fallback"] != 0 {
		t.Fatalf("source counts: %v", sc)
	}
}

// TestAsyncPendingAskIsNotReAsked: a second event for a villager whose reply
// is already in flight records nothing — "other villagers that need a decision
// wait their turn and keep their current action meanwhile".
func TestAsyncPendingAskIsNotReAsked(t *testing.T) {
	w := NewWorld(1)
	fake := &fakeAsyncBrain{waiting: map[string]bool{}}
	w.SetBrain(fake)
	w.Tick() // spawn asks, all pending
	// Rain() is a god action, not an ask; the re-ask path is the need loop —
	// step a few ticks while every ask stays in flight: no decision may be
	// recorded (GOAL: a waiting villager keeps its action; the night routine's
	// sleeps are engine actions, not decisions).
	for i := 0; i < 5; i++ {
		for _, e := range w.Tick() {
			if e.Source != "routine" {
				t.Fatalf("tick %d recorded a non-routine event while every ask is pending: %+v", i+2, e)
			}
		}
	}
	if sc := w.SourceCounts(); sc["model"] != 0 || sc["stub"] != 0 || sc["fallback"] != 0 {
		t.Fatalf("no decision may be recorded while pending: %v", sc)
	}
}

package sim

// M6 replay parity under serve's ask timing (GOAL outcome 9 + goal-2 M6
// yardstick): serve's asks are backgrounded — a reply lands a tick after the
// ask that started it and is recorded at its arrival tick — so a replay's
// ask with nothing recorded for it must keep the villager's current action
// (the pending ask's semantics), never apply an idle that resets
// Action/Sleeping/path one tick before the recorded decision lands.

import "testing"

// lagBrain is an AsyncBrain whose every reply lands exactly one tick after
// the ask that started it — the fast-fake timing checks/M6.sh serves under
// (its fake answers every ask "idle").
type lagBrain struct {
	queued  []Arrival
	waiting map[string]bool
}

func newLagBrain() *lagBrain { return &lagBrain{waiting: map[string]bool{}} }

func (b *lagBrain) Decide(v VillagerView) (Decision, error) {
	b.queued = append(b.queued, Arrival{Name: v.Name,
		Decision: Decision{Action: "idle", Reason: "model said so", Source: "model"}})
	b.waiting[v.Name] = true
	return Decision{}, nil // pending: the reply lands next tick
}

func (b *lagBrain) Arrivals() []Arrival {
	out := b.queued
	b.queued = nil
	for _, a := range out {
		delete(b.waiting, a.Name)
	}
	return out
}

func (b *lagBrain) Waiting(name string) bool { return b.waiting[name] }

// TestM6ReplayOfLaggedAskRun: a save from a world whose asks land a tick
// after the ask replays to the same state hash — the ask ticks with nothing
// recorded keep the current action on both sides.
func TestM6ReplayOfLaggedAskRun(t *testing.T) {
	w := NewWorld(1)
	w.SetRule("shifts", 0) // T3a (recorded: the replay rebuilds the world from its defaults): the default world lives by thriving (shifts on); this test pins the ask-driven world
	b := newLagBrain()
	w.SetBrain(b)
	for i := 0; i < 85; i++ {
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
		t.Fatalf("a serve-timed save must replay exactly, got differ at tick %d", res.DifferTick)
	}
}

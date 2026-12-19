package sim

import (
	"reflect"
	"testing"
)

func TestNewWorldDeterministic(t *testing.T) {
	a, b := NewWorld(42), NewWorld(42)
	if !reflect.DeepEqual(a.Tiles(), b.Tiles()) {
		t.Fatal("same seed produced different tiles")
	}
	if !reflect.DeepEqual(a.Villagers(), b.Villagers()) {
		t.Fatal("same seed produced different villagers")
	}
	c := NewWorld(43)
	if reflect.DeepEqual(a.Tiles(), c.Tiles()) {
		t.Fatal("different seeds produced identical tiles")
	}
	if len(a.Tiles()) != MapSize*MapSize {
		t.Fatalf("want %d tiles, got %d", MapSize*MapSize, len(a.Tiles()))
	}
	if len(a.Villagers()) != 10 {
		t.Fatalf("want 10 villagers, got %d", len(a.Villagers()))
	}
	for _, v := range a.Villagers() {
		if v.Name == "" || v.Hunger != 20 || v.Energy != 80 || v.Health != 100 {
			t.Fatalf("villager %+v does not start at GOAL.md's 20/80/100 with a name", v)
		}
	}
}

func TestTickAdvances(t *testing.T) {
	w := NewWorld(1)
	if w.CurrentTick() != 0 {
		t.Fatalf("world must start at tick 0, got %d", w.CurrentTick())
	}
	w.Tick()
	w.Tick()
	if w.CurrentTick() != 2 {
		t.Fatalf("after two Tick() calls want tick 2, got %d", w.CurrentTick())
	}
}

type recordBrain struct {
	asked int
	last  VillagerView
}

func (r *recordBrain) Decide(v VillagerView) (Decision, error) {
	r.asked++
	r.last = v
	return Decision{Action: "idle", Reason: "test reason"}, nil
}

func TestHungerPassing70AsksBrainOnce(t *testing.T) {
	w := NewWorld(1)
	b := &recordBrain{}
	w.SetBrain(b)
	for i := 0; i < 50; i++ {
		w.Tick() // every villager's hunger goes 20 -> 70 after 50 ticks
	}
	// GOAL.md L27 makes 06:00 (tick 36) an event too: one ask per villager
	// there, plus one per villager when hunger passes 70 (tick 50). The world
	// spawns at 00:00 — night — so its start (tick 1) is an event as well:
	// 10 spawn + 10 at 06:00 + 10 at hunger 70.
	if b.asked != 30 {
		t.Fatalf("brain must be asked once per villager at world start, 06:00 and when hunger passes 70, asked %d times", b.asked)
	}
	feed := w.Feed()
	decisions := 0
	atHunger := 0
	for _, e := range feed {
		if e.Source == "routine" {
			continue // GOAL 3's routine sleeps are engine actions, not decisions
		}
		decisions++
		if e.Reason != "test reason" || e.Villager == "" {
			t.Fatalf("feed events must carry the decision, got %+v", e)
		}
		if e.Tick == 50 {
			atHunger++
		}
	}
	if decisions != 30 {
		t.Fatalf("feed must carry the 30 decision events (plus the routine sleeps), got %d", decisions)
	}
	if atHunger != 10 {
		t.Fatalf("hunger passing 70 must ask once per villager, got %d events at tick 50", atHunger)
	}
}

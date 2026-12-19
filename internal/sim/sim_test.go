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
	if b.asked != 10 { // once per villager, on the tick hunger passes 70
		t.Fatalf("brain must be asked once per villager when hunger passes 70, asked %d times", b.asked)
	}
	feed := w.Feed()
	if len(feed) != 10 || feed[0].Reason != "test reason" || feed[0].Villager == "" {
		t.Fatalf("feed must carry the 10 decision events, got %+v", feed)
	}
}

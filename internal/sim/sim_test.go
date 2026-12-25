package sim

import (
	"errors"
	"reflect"
	"testing"
)

// errAskWithheld is recordBrain's withheld answer: a villager already asked at
// this game tick gets no further decision, so the engine's ask chain stops at
// one decision per villager per trigger (GOAL: a decision is one action).
var errAskWithheld = errors.New("ask withheld")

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
	if len(a.Villagers()) != 20 {
		t.Fatalf("want 20 villagers (GOAL-4 stock), got %d", len(a.Villagers()))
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
	asked    int
	last     VillagerView
	lastTime map[string]string // villager -> game clock of its last decision
}

// Decide answers a villager once per game tick: a second ask at the same clock
// (the engine's instant-action chain) is withheld, so each trigger records one
// decision (GOAL: a decision is one action). Across ticks the clock moves and
// the villager is asked again.
func (r *recordBrain) Decide(v VillagerView) (Decision, error) {
	if r.lastTime == nil {
		r.lastTime = map[string]string{}
	}
	if r.lastTime[v.Name] == v.Time {
		return Decision{}, errAskWithheld
	}
	r.lastTime[v.Name] = v.Time
	r.asked++
	r.last = v
	return Decision{Action: "idle", Reason: "test reason"}, nil
}

func TestSpawnAndSixOclockAskBrainOnce(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	b := &recordBrain{}
	w.SetBrain(b)
	for i := 0; i < 50; i++ {
		w.Tick()
	}
	// GOAL M1b-2 "When the model is asked": for a non-Planner brain the ask
	// events are the world start (tick 1) and 06:00 (tick 36) — one decision
	// per villager each. Hunger passing 70 is no longer an ask event (the
	// routine eats above 70 with food; a need asks only above 90), so tick 50
	// adds nothing: one spawn + one 06:00 ask per villager.
	if want := 2 * len(w.Villagers()); b.asked != want {
		t.Fatalf("brain must be asked once per villager at world start and 06:00 only (GOAL M1b-2), asked %d times, want %d", b.asked, want)
	}
}

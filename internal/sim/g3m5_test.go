package sim

// M5 (GOAL outcome 6): a careless model can't starve the village. Routine
// eating does not depend on the model, but it needs food carried, and food
// only comes from gathering — so a model gather without a usable target must
// not be refused into starvation: the game fulfils the intent and walks the
// villager to the nearest bush holding berries. The stub keeps goal-2's
// refusal semantics (its empty-bush probe feeds outcome 4's comparison).

import (
	"errors"
	"strings"
	"testing"
)

func TestCarelessModelGatherEmptyTargetWalksToBush(t *testing.T) {
	w := NewWorld(1) // villagers spawn off the bushes: none starts beside one
	i := -1
	for j := range w.villagers {
		if w.adjacentBush(j) < 0 {
			if x, _ := w.nearestGatherTileFor(j); x >= 0 {
				i = j
				break
			}
		}
	}
	if i < 0 {
		t.Fatal("seed 1: no villager away from a bush with a reachable one")
	}
	ok := w.execute(i, Decision{Action: "gather", Target: "", Source: "model", Reason: "careless model"})
	if !ok {
		t.Fatalf("the model's gather was refused (action %q): an empty-target model gather must walk to the nearest bush", w.villagers[i].Action)
	}
	v := &w.villagers[i]
	if len(v.path) == 0 {
		t.Fatalf("gather applied without a walk: action %q", v.Action)
	}
	end := v.path[len(v.path)-1]
	if !w.gatherable(end[0], end[1]) {
		t.Fatalf("the walk ends at %v, not beside a bush holding berries", end)
	}
}

// silentBrain withholds every answer (a replay's withheld decision): no ask
// can disturb the walk under test.
type silentBrain struct{}

func (silentBrain) Decide(VillagerView) (Decision, error) {
	return Decision{}, errors.New("withheld")
}

func TestCarelessGatherCompletesOnArrival(t *testing.T) {
	// The model's careless gather is one decision: the walk to the bush and
	// the picking belong to it — on arrival beside a bush holding berries
	// the gather completes without waiting for another ask (a walk must not
	// end in a wasted cycle while the village starves).
	w := NewWorld(1)
	w.SetBrain(silentBrain{})
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven gather mechanics
	w.Tick()                   // the spawn ask owns the first tick
	i, best := -1, 1<<30
	for j := range w.villagers {
		if w.adjacentBush(j) >= 0 {
			continue // starting beside a bush would skip the walk
		}
		if x, y := w.nearestGatherTileFor(j); x >= 0 {
			if p := w.pathTo(w.villagers[j].X, w.villagers[j].Y, x, y); len(p) < best {
				i, best = j, len(p)
			}
		}
	}
	if i < 0 {
		t.Fatal("seed 1: no villager with a reachable bush")
	}
	if !w.execute(i, Decision{Action: "gather", Target: "", Source: "model", Reason: "careless model"}) {
		t.Fatal("the model's gather was refused")
	}
	for n := 0; n < 200 && len(w.villagers[i].path) > 0; n++ {
		w.Tick()
	}
	if len(w.villagers[i].path) > 0 {
		t.Fatal("the walk to the bush never ended in 200 ticks")
	}
	sawArrival := false
	for _, e := range w.Feed() {
		if e.Action == "gather" && strings.Contains(e.Reason, "on arrival") {
			sawArrival = true
		}
	}
	if !sawArrival {
		t.Fatalf("the gather did not complete on arrival beside the bush (carry %d, action %q)", w.villagers[i].Carry, w.villagers[i].Action)
	}
}

func TestStubGatherEmptyTargetStillRefused(t *testing.T) {
	// GOAL outcome 4's comparison counts gathers that fail on an empty bush
	// ("bush empty" in the feed): the stub's probe keeps its refusal — the
	// walk only fulfils a model's careless gather.
	w := NewWorld(1)
	i := -1
	for j := range w.villagers {
		if w.adjacentBush(j) < 0 {
			if x, _ := w.nearestGatherTileFor(j); x >= 0 {
				i = j
				break
			}
		}
	}
	if i < 0 {
		t.Fatal("seed 1: no villager away from a bush with a reachable one")
	}
	if w.execute(i, Decision{Action: "gather", Target: "", Source: "stub", Reason: "probing"}) {
		t.Fatalf("the stub's empty-target gather must stay refused, got action %q", w.villagers[i].Action)
	}
}

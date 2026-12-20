package sim

// M5 (GOAL outcome 6): a careless model can't starve the village. Routine
// eating does not depend on the model, but it needs food carried, and food
// only comes from gathering — so a model gather without a usable target must
// not be refused into starvation: the game fulfils the intent and walks the
// villager to the nearest bush holding berries. The stub keeps goal-2's
// refusal semantics (its empty-bush probe feeds outcome 4's comparison).

import "testing"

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

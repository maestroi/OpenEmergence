package sim

// goal-5 M6b rung 2 (GOAL outcome 4's boundary): the safety net sends a
// STARVING villager whose model answer chose nothing to food it can reach,
// and corrects no other choice — "No rule corrects its choice, except the
// safety net: a switch, on by default, that sends a starving villager to
// food it can reach." These two tests pin the boundary itself: the rescue
// leg and the well-fed leg it must not cross.

import "testing"

// netIdleModel is a model brain that always answers idle (the g5m6 fixture's
// steer) — the choice the net may correct only when its villager starves.
type netIdleModel struct{}

func (netIdleModel) Decide(v VillagerView) (Decision, error) {
	return Decision{Action: "idle", Source: "model", Reason: "model said so"}, nil
}

func (netIdleModel) ModelBacked() bool { return true }

func TestG5M6b2NetSendsAStarvingVillagerToReachableFood(t *testing.T) {
	w := NewWorld(1)
	w.SetBrain(netIdleModel{})
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world the net corrects
	pol := DefaultNetPolicy()
	w.SafetyNet = &pol
	w.villagers[1].Hunger = 95 // starving: above the health line (ID 1 is no farmer — the berry errand)
	w.Tick()
	v := &w.villagers[1]
	if v.Dead {
		t.Fatal("the starving villager died on the tick the net rescued it")
	}
	if v.Action != "move_to" {
		t.Fatalf("a starving model-idle villager was not routed to food: action %q", v.Action)
	}
	if len(v.path) == 0 {
		t.Fatal("the net routed the starving villager but left no walk")
	}
	if !v.gatherIntent {
		t.Error("the net's walk does not end in a gather — the villager would arrive with nothing")
	}
	last := v.path[len(v.path)-1]
	if !w.gatherable(last[0], last[1]) {
		t.Errorf("the walk ends at %d,%d which holds no reachable food", last[0], last[1])
	}
}

func TestG5M6b2NetLeavesAWellFedChoiceAlone(t *testing.T) {
	w := NewWorld(1)
	w.SetBrain(netIdleModel{})
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world the net corrects
	pol := DefaultNetPolicy()
	w.SafetyNet = &pol
	w.villagers[0].Hunger = 20 // well fed: below every net line
	w.Tick()
	v := &w.villagers[0]
	if v.Action != "idle" || len(v.path) != 0 {
		t.Fatalf("the net corrected a well-fed choice: action %q, %d walk steps", v.Action, len(v.path))
	}
}

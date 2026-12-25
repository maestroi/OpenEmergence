package sim

// M4b-1 (GOAL "When the model is asked" / outcome 5): when a
// model-backed villager finishes its day plan, the engine clears the plan
// and asks the model for the next action — no panic on v.plan.Source, and
// the routine rules do not fill the day in its place; the feed marks that
// act "(model)". Expected behavior is GOAL.md's: a finished plan triggers
// a decision (one action, as in goal 2), and decisions from the model are
// marked "(model)". Scripted model-backed brain, never a real model.

import (
	"fmt"
	"testing"
)

// finishedModelBrain is a model-backed Planner: every day plan is three
// instant eats (so a full plan finishes on its spawn tick), and decisions
// come from the model — first a long walk, then idle. ModelBacked marks it
// as a model's brain (M4b).
type finishedModelBrain struct {
	targets map[string]string
	decided map[string]int
}

func (b *finishedModelBrain) ModelBacked() bool { return true }

func (b *finishedModelBrain) Plan(v VillagerView) (Plan, error) {
	return Plan{Goal: "eat up", Source: "model", Steps: []PlanStep{
		{Action: "eat", Why: "first"},
		{Action: "eat", Why: "second"},
		{Action: "eat", Why: "third"},
	}}, nil
}

func (b *finishedModelBrain) Decide(v VillagerView) (Decision, error) {
	if b.decided == nil {
		b.decided = map[string]int{}
	}
	b.decided[v.Name]++
	if b.decided[v.Name] == 1 {
		return Decision{Action: "move_to", Target: b.targets[v.Name], Reason: "model walk", Source: "model"}, nil
	}
	return Decision{Action: "idle", Reason: "model wait", Source: "model"}, nil
}

// TestFinishedPlanAsksModel: a model-backed villager finishes its day
// plan at the spawn tick; the engine must clear the plan and ask the
// model for the next action (no panic on v.plan.Source). The model's
// next act is a walk; when it arrives (daytime or night), the game must
// ask the model again instead of letting the routine sleep fill the
// night, and the feed marks that act "(model)" (Source "model").
func TestFinishedPlanAsksModel(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	for i := 1; i < len(w.villagers); i++ {
		w.villagers[i].Dead = true // only Mira: no meetings to ask
	}
	mira := &w.villagers[0]
	target := ""
	pathLen := MapSize * MapSize
	for y := 0; y < MapSize; y++ {
		for x := 0; x < MapSize; x++ {
			if p := w.pathTo(mira.X, mira.Y, x, y); len(p) >= 8 && len(p) < pathLen {
				target = fmt.Sprintf("%d,%d", x, y)
				pathLen = len(p)
			}
		}
	}
	if target == "" {
		t.Fatal("no reachable target 8 tiles away for the model walk")
	}
	b := &finishedModelBrain{targets: map[string]string{mira.Name: target}, decided: map[string]int{}}
	w.SetBrain(b)

	w.Tick() // spawn: plan ask -> three eats -> finished -> a model decision
	if p, cur := w.Plan(0); cur != -1 || p.Goal != "" {
		t.Fatalf("a finished plan must be cleared, got %+v at step %d", p, cur)
	}
	if b.decided[mira.Name] != 1 {
		t.Fatalf("finishing the plan must ask the model for the next action: %d decisions", b.decided[mira.Name])
	}

	arrival := w.CurrentTick() + pathLen // the walk ends on this tick
	for w.CurrentTick() < arrival {
		w.Tick()
	}
	sawModel := false
	for _, e := range w.Feed() {
		if e.Tick != arrival || e.Villager != mira.Name {
			continue
		}
		switch e.Source {
		case "model":
			sawModel = true
		case "routine":
			t.Errorf("routine rules filled the day after the model plan finished: %+v", e)
		}
	}
	if !sawModel {
		t.Errorf("after the model plan finished, the engine must ask the model for the next action (feed marks it model): %+v", w.Feed())
	}
	if b.decided[mira.Name] < 2 {
		t.Errorf("the model must be asked again after the plan finished: %d decisions", b.decided[mira.Name])
	}
}

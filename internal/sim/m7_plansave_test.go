package sim

import "testing"

// TestSaveCarriesActivePlan — M7 (GOAL L42: the autosave holds "villagers
// with needs, carry, plans, memories and relationships"): a villager's active
// day plan and the step index being run ride the save, so a resumed villager
// keeps running the plan it had when the server stopped.
func TestSaveCarriesActivePlan(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(&planScriptBrain{plans: []Plan{{Goal: "test goal", Steps: fieldSteps()}}})
	for w.CurrentTick() < 100 {
		w.Tick()
	}
	held := 0
	for _, v := range w.villagers {
		if v.plan != nil {
			held++
		}
	}
	if held == 0 {
		t.Fatal("no villager holds a day plan by tick 100 (scripted planner should)")
	}
	doc := w.Snapshot()
	byName := map[string]int{}
	for i, sv := range doc.Villagers {
		byName[sv.Name] = i
	}
	for _, v := range w.villagers {
		if v.plan == nil {
			continue
		}
		sv := doc.Villagers[byName[v.Name]]
		if sv.PlanGoal != v.plan.Goal {
			t.Errorf("saved %s planGoal %q, want %q", v.Name, sv.PlanGoal, v.plan.Goal)
		}
		if len(sv.PlanSteps) != len(v.plan.Steps) {
			t.Errorf("saved %s carries %d steps, want %d", v.Name, len(sv.PlanSteps), len(v.plan.Steps))
		}
		if sv.PlanIdx != v.planIdx {
			t.Errorf("saved %s planIdx %d, want %d", v.Name, sv.PlanIdx, v.planIdx)
		}
	}
	w2, err := LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range w.villagers {
		v2 := w2.villagers[i]
		if v.plan == nil {
			if v2.plan != nil {
				t.Errorf("loaded %s holds a plan the saved world did not", v.Name)
			}
			continue
		}
		if v2.plan == nil {
			t.Fatalf("loaded world lost %s's active plan (resume cannot continue the plan)", v.Name)
		}
		if v2.plan.Goal != v.plan.Goal || len(v2.plan.Steps) != len(v.plan.Steps) || v2.planIdx != v.planIdx {
			t.Errorf("loaded %s plan = %q/%d steps/idx %d, want %q/%d steps/idx %d",
				v.Name, v2.plan.Goal, len(v2.plan.Steps), v2.planIdx,
				v.plan.Goal, len(v.plan.Steps), v.planIdx)
		}
	}
}

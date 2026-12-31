package sim

import (
	"strings"
	"testing"
)

// TalkPerson carries the plan's own numbers, so a conversation says
// the same as the panel line.
func TestTalkPersonCarriesPlan(t *testing.T) {
	w := shiftWorld(t, 3, 36, always("forager"))
	w.villagers[0].person.Work[5] = 0 // builder level 0
	w.villagers[0].ownPlan = OwnPlan{Kind: "trade", Job: "builder", Target: 2, Started: w.tick, Why: "likes building", Source: "stub"}
	v := w.talkPerson(0, 1)
	if !v.PlanSet || v.Plan != "trade" || v.PlanJob != "builder" || v.PlanLevel != 0 || v.PlanTarget != 2 || v.PlanDay != 1 || v.PlanWhy != "likes building" {
		t.Errorf("trade plan in TalkPerson: %+v", v)
	}
	line := w.OwnPlanLine(0)
	if !strings.Contains(line, "level 0 of 2") || !strings.Contains(line, "likes building") {
		t.Errorf("panel line %q does not match the talk facts", line)
	}
	w.villagers[0].ownPlan = OwnPlan{Kind: "closer", Other: 2, Started: w.tick, Why: "she is kind", Source: "stub"}
	w.relations[0][1] = 12
	v = w.talkPerson(0, 1)
	if !v.PlanSet || v.Plan != "closer" || v.PlanOther != w.villagers[1].Name || v.PlanScore != 12 {
		t.Errorf("closer plan in TalkPerson: %+v", v)
	}
	w.villagers[0].ownPlan = OwnPlan{Kind: "teacher", Target: 0, Started: w.tick, Why: "loves children", Source: "stub"}
	w.villagers[0].CanWrite = false
	v = w.talkPerson(0, 1)
	if !v.PlanSet || v.Plan != "teacher" || v.PlanLevel != 0 || v.PlanTarget != 1 {
		t.Errorf("teacher plan in TalkPerson: %+v", v)
	}
	w.villagers[0].CanWrite = true
	v = w.talkPerson(0, 1)
	if v.PlanLevel != 1 {
		t.Errorf("writer teacher plan level %d, want 1", v.PlanLevel)
	}
	w.villagers[0].ownPlan = OwnPlan{}
	if w.talkPerson(0, 1).PlanSet {
		t.Error("no plan: TalkPerson still carries one")
	}
}

// The teacher line says which of the two steps it is on.
func TestTeacherPlanLineSteps(t *testing.T) {
	w := shiftWorld(t, 3, 36, always("forager"))
	w.villagers[0].ownPlan = OwnPlan{Kind: "teacher", Target: 0, Started: w.tick, Why: "loves children", Source: "stub"}
	if line := w.OwnPlanLine(0); !strings.Contains(line, "step 1 of 2") {
		t.Errorf("learning line %q lacks step 1 of 2", line)
	}
	w.villagers[0].CanWrite = true
	w.villagers[0].ownPlan.Target = 1
	if line := w.OwnPlanLine(0); !strings.Contains(line, "step 2 of 2") || !strings.Contains(line, "teaching at the school") {
		t.Errorf("teaching line %q lacks step 2 of 2", line)
	}
}

// An ended plan is kept in the life story, reached and given up
// alike, with the same other person and end the feed said.
func TestLifeKeepsEndedPlan(t *testing.T) {
	w := shiftWorld(t, 3, 36, always("forager"))
	w.Tick()                                             // the book begins
	w.villagers[0].person.Work[5] = w.Rule("level_work") // builder level 1
	w.villagers[0].ownPlan = OwnPlan{Kind: "trade", Job: "builder", Target: 1, Started: w.tick, Why: "x", Source: "stub"}
	w.Tick()
	plans := func() []LifeEvent {
		var out []LifeEvent
		for _, e := range w.Lives().People[0].Events {
			if e.Kind == LifePlan {
				out = append(out, e)
			}
		}
		return out
	}
	got := plans()
	if len(got) != 1 || got[0].N != 1 || got[0].What != "trade:builder:1" {
		t.Fatalf("reached trade plan in the book: %+v", got)
	}
	if !strings.Contains(feedText(w), "now, as wanted") {
		t.Errorf("feed lacks the reached line: %v", w.Feed())
	}

	w = shiftWorld(t, 3, 36, always("forager"))
	w.Tick()
	w.villagers[1].Dead = true
	w.villagers[0].ownPlan = OwnPlan{Kind: "closer", Other: 2, Started: w.tick, Why: "x", Source: "stub"}
	w.Tick()
	got = func() []LifeEvent {
		var out []LifeEvent
		for _, e := range w.Lives().People[0].Events {
			if e.Kind == LifePlan {
				out = append(out, e)
			}
		}
		return out
	}()
	if len(got) != 1 || got[0].N != 0 || got[0].What != "closer" || got[0].Who != w.Lives().People[1].ID {
		t.Fatalf("given-up closer plan in the book: %+v (want other %d)", got, w.Lives().People[1].ID)
	}
	if !strings.Contains(feedText(w), "gave up getting closer to") {
		t.Errorf("feed lacks the given-up line: %v", w.Feed())
	}
}

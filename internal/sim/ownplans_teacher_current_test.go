package sim

import (
	"strings"
	"testing"
)

// A writer who is already the teacher this morning (wasTeacher is
// set by the morning choice and stands until the next one) is not
// offered a plan to become the teacher: it already is one, and the
// plan would end on the next check. A writer who is not teaching
// today is offered it as before.
func TestTeacherCandidateNotForCurrentTeacher(t *testing.T) {
	w := plansWorld(t, 3, 36, always("forager"))
	w.villagers[0].CanWrite = true
	w.buildings = append(w.buildings, Building{Kind: "school", X: 40, Y: 10, Done: true})
	if _, ok := w.teacherCandidate(0); !ok {
		t.Fatalf("writer not teaching today: no teacher candidate")
	}
	w.villagers[0].wasTeacher = true
	w.villagers[0].atSchoolTicks = schoolMinTicks
	if _, ok := w.teacherCandidate(0); ok {
		t.Errorf("current teacher: teacher candidate still offered")
	}
	if hasCandidate(w.ownPlanCandidates(0), "teacher") {
		t.Errorf("current teacher: teacher in ownPlanCandidates %v", w.ownPlanCandidates(0))
	}
	// An answer landing while teaching is dropped, not begun.
	w.villagers[0].ownPlanNeed = true
	w.applyPlanChoice(0, Choice{Do: "teach", Why: "loves teaching", Source: "stub"})
	if w.villagers[0].ownPlan.Kind != "" {
		t.Errorf("current teacher began a teacher plan: %+v", w.villagers[0].ownPlan)
	}
	if !w.villagers[0].ownPlanNeed {
		t.Errorf("dropped answer must keep the ask due")
	}
	// Next morning, no longer the teacher: offered again.
	w.villagers[0].wasTeacher = false
	if _, ok := w.teacherCandidate(0); !ok {
		t.Errorf("teacher of yesterday: no teacher candidate after the morning choice")
	}
}

// A plan begun with a "why" that only repeats the wish is kept with
// a reason instead, and the panel line states the wish only once.
func TestOwnPlanWhyIsAReason(t *testing.T) {
	// Trade: a restating why becomes a reason from what it likes.
	w := plansWorld(t, 3, 36, always("forager"))
	w.villagers[0].person.Work[0] = w.Rule("level_work") * 4 // farmer level 2, so other jobs are below best
	var trade string
	var tradeTarget int
	for _, c := range w.ownPlanCandidates(0) {
		if c.Kind == "trade" {
			trade, tradeTarget = "trade:"+c.Job, c.Target
			break
		}
	}
	if trade == "" {
		t.Fatalf("no trade candidate offered: %v", w.ownPlanCandidates(0))
	}
	restated := "wants to become a " + ownLevelWords[tradeTarget] + " " + trade[6:]
	w.villagers[0].ownPlanNeed = true
	w.applyPlanChoice(0, Choice{Do: trade, Why: restated, Source: "stub"})
	if w.villagers[0].ownPlan.Kind != "trade" {
		t.Fatalf("trade plan not set: %+v (wanted %s)", w.villagers[0].ownPlan, trade)
	}
	if w.villagers[0].ownPlan.Why == restated {
		t.Errorf("plan kept a wish restatement as its why")
	}
	line := w.OwnPlanLine(0)
	if n := strings.Count(strings.ToLower(line), strings.ToLower(restated)); n != 1 {
		t.Errorf("panel line %q states the wish %d times, want once", line, n)
	}
	if !strings.Contains(line, w.villagers[0].ownPlan.Why) {
		t.Errorf("panel line %q lacks the reason %q", line, w.villagers[0].ownPlan.Why)
	}

	// Near: after a close death, the reason says who was lost.
	w = plansWorld(t, 3, 36, always("forager"))
	nearHomes(t, w)
	w.villagers[0].shift.Parents = [2]int{2, 0}
	w.villagers[0].from = [2]string{"Per", ""}
	w.deaths = append(w.deaths, Death{Name: "Per", Tick: w.tick, Cause: "starved"})
	w.villagers[0].ownPlanNeed = true
	w.applyPlanChoice(0, Choice{Do: "near:" + w.villagers[1].Name, Why: "wants to live near " + w.villagers[1].Name, Source: "stub"})
	if w.villagers[0].ownPlan.Kind != "near" {
		t.Fatalf("near plan not set: %+v", w.villagers[0].ownPlan)
	}
	if w.villagers[0].ownPlan.Why != "just lost Per" {
		t.Errorf("near plan why %q, want %q", w.villagers[0].ownPlan.Why, "just lost Per")
	}
	line = w.OwnPlanLine(0)
	if n := strings.Count(strings.ToLower(line), "wants to live near"); n != 1 {
		t.Errorf("near panel line %q states the wish %d times, want once", line, n)
	}
	if !strings.Contains(line, "just lost Per") {
		t.Errorf("near panel line %q lacks the reason", line)
	}

	// A plan set directly with a restating why still shows the wish
	// only once: the panel line drops the restatement.
	w = plansWorld(t, 3, 36, always("forager"))
	w.villagers[0].ownPlan = OwnPlan{Kind: "teacher", Target: 0, Started: w.tick, Why: "wants to learn to write, then become the teacher", Source: "stub"}
	line = w.OwnPlanLine(0)
	if strings.Count(strings.ToLower(line), "wants to learn to write, then become the teacher") != 0 &&
		strings.Count(line, "learning to write first") != 1 {
		t.Errorf("teacher panel line %q repeats the wish", line)
	}
	if strings.Contains(line, "wants to learn to write, then become the teacher") {
		t.Errorf("teacher panel line %q appends the restating why", line)
	}
}

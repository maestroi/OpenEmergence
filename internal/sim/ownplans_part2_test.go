package sim

import (
	"encoding/json"
	"strings"
	"testing"
)

func hasCandidate(cands []OwnPlanCandidate, kind string) bool {
	for _, c := range cands {
		if c.Kind == kind {
			return true
		}
	}
	return false
}

func TestTeacherCandidates(t *testing.T) {
	// A grown-up who cannot write, while somebody can, is offered the
	// teacher plan with learning to write as the first step.
	w := shiftWorld(t, 3, 36, always("forager"))
	if err := w.SetRule("years", 1); err != nil { // careOn, and so schoolOn
		t.Fatal(err)
	}
	w.villagers[0].CanWrite, w.villagers[1].CanWrite = false, true
	if !hasCandidate(w.ownPlanCandidates(0), "teacher") {
		t.Errorf("non-writer with a writer in the village: no teacher candidate in %v", w.ownPlanCandidates(0))
	}
	if c, ok := w.teacherCandidate(0); !ok || c.Level != 0 {
		t.Errorf("teacherCandidate(0) = %+v, %v; want Level 0", c, ok)
	}
	// Nobody can write yet: still offered, learning to write is
	// the first step of the plan.
	w.villagers[1].CanWrite = false
	if c, ok := w.teacherCandidate(0); !ok || c.Level != 0 {
		t.Errorf("no writer yet: teacherCandidate = %+v, %v; want Level 0", c, ok)
	}
	// A writer with a school standing is offered it at the teaching stage.
	w.villagers[0].CanWrite = true
	w.buildings = append(w.buildings, Building{Kind: "school", X: 40, Y: 10, Done: true})
	if c, ok := w.teacherCandidate(0); !ok || c.Level != 1 {
		t.Errorf("writer with a school: teacherCandidate = %+v, %v; want Level 1", c, ok)
	}
	// A writer with no school in reach is not.
	w2 := shiftWorld(t, 3, 36, always("forager"))
	if err := w2.SetRule("years", 1); err != nil {
		t.Fatal(err)
	}
	w2.villagers[0].CanWrite = true
	if hasCandidate(w2.ownPlanCandidates(0), "teacher") {
		t.Errorf("writer with no school: teacher candidate offered in %v", w2.ownPlanCandidates(0))
	}
}

func TestTeacherApplyAndEnds(t *testing.T) {
	// A writer begins the teacher plan.
	w := shiftWorld(t, 3, 36, always("forager"))
	if err := w.SetRule("years", 1); err != nil {
		t.Fatal(err)
	}
	w.villagers[0].CanWrite = true
	w.buildings = append(w.buildings, Building{Kind: "school", X: 40, Y: 10, Done: true})
	w.villagers[0].ownPlanNeed = true
	w.applyPlanChoice(0, Choice{Do: "teach", Why: "loves teaching", Source: "stub"})
	if v := &w.villagers[0]; v.ownPlan.Kind != "teacher" || v.ownPlan.Target != 1 {
		t.Fatalf("writer plan not set: %+v", v.ownPlan)
	}
	if !strings.Contains(feedText(w), "wants to become the teacher.") {
		t.Errorf("feed lacks the teacher begin line: %v", w.Feed())
	}
	if w.OwnPlanBegunByKind()["teacher"] != 1 {
		t.Errorf("begun by kind: %v, want teacher 1", w.OwnPlanBegunByKind())
	}
	// A non-writer begins it at the learning stage.
	w.villagers[0].CanWrite = false
	w.villagers[1].CanWrite = true
	w.villagers[0].ownPlanNeed = true
	w.villagers[0].ownPlan = OwnPlan{}
	w.applyPlanChoice(0, Choice{Do: "teach", Why: "first learn to write", Source: "stub"})
	if v := &w.villagers[0]; v.ownPlan.Kind != "teacher" || v.ownPlan.Target != 0 {
		t.Fatalf("non-writer plan not set: %+v", v.ownPlan)
	}
	if !strings.Contains(feedText(w), "first to learn to write") {
		t.Errorf("feed lacks the learning first line: %v", w.Feed())
	}

	// Reached: a counted morning at the school's door as the teacher.
	w = shiftWorld(t, 3, 36, always("forager"))
	w.villagers[0].CanWrite = true
	w.villagers[0].wasTeacher = true
	w.villagers[0].atSchoolTicks = schoolMinTicks
	w.villagers[0].ownPlan = OwnPlan{Kind: "teacher", Target: 1, Started: w.tick, Why: "x", Source: "stub"}
	w.Tick()
	if _, reached, _ := w.OwnPlanStats(); reached != 1 {
		t.Errorf("teacher reached %d, want 1", reached)
	}
	if !strings.Contains(feedText(w), "is the teacher now") {
		t.Errorf("feed lacks the teacher reached line: %v", w.Feed())
	}

	// Impossible: the school burned down.
	w = shiftWorld(t, 3, 36, always("forager"))
	w.buildings = append(w.buildings, Building{Kind: "school", X: 40, Y: 10, Task: "ruin", Burn: 1})
	w.villagers[0].ownPlan = OwnPlan{Kind: "teacher", Target: 1, Started: w.tick, Why: "x", Source: "stub"}
	w.Tick()
	if _, _, givenUp := w.OwnPlanStats(); givenUp != 1 {
		t.Errorf("burned school given up %d, want 1", givenUp)
	}
	if !strings.Contains(feedText(w), "gave up becoming the teacher") {
		t.Errorf("feed lacks the burned school line: %v", w.Feed())
	}

	// Given up after own_plans_days while still learning to write.
	w = shiftWorld(t, 3, 36, always("forager"))
	if err := w.SetRule("own_plans_days", 1); err != nil {
		t.Fatal(err)
	}
	w.villagers[0].ownPlan = OwnPlan{Kind: "teacher", Target: 0, Started: w.tick - DayTicks, Why: "x", Source: "stub"}
	w.Tick()
	if _, _, givenUp := w.OwnPlanStats(); givenUp != 1 {
		t.Errorf("teacher timeout given up %d, want 1", givenUp)
	}
}

func TestTeacherPlanLine(t *testing.T) {
	w := shiftWorld(t, 3, 36, always("forager"))
	w.villagers[0].ownPlan = OwnPlan{Kind: "teacher", Target: 0, Started: w.tick, Why: "loves children", Source: "stub"}
	line := w.OwnPlanLine(0)
	for _, want := range []string{"teacher", "learning to write first", "day 1", "loves children"} {
		if !strings.Contains(line, want) {
			t.Errorf("learning line %q lacks %q", line, want)
		}
	}
	w.villagers[0].CanWrite = true
	w.villagers[0].ownPlan.Target = 1
	line = w.OwnPlanLine(0)
	if !strings.Contains(line, "teaching at the school") {
		t.Errorf("teaching line %q lacks %q", line, "teaching at the school")
	}
}

// nearHomes gives villager 0 a home at (5,5) and villager 1 a home at
// (30,5), 25 squares away, plus a free house at (10,5), 5 squares from
// villager 1's home.
func nearHomes(t *testing.T, w *World) (otherHome, holderHome, freeHome int) {
	t.Helper()
	otherHome = len(w.buildings)
	w.buildings = append(w.buildings, Building{Kind: "house", X: 5, Y: 5, Done: true})
	holderHome = len(w.buildings)
	w.buildings = append(w.buildings, Building{Kind: "house", X: 30, Y: 5, Done: true})
	freeHome = len(w.buildings)
	w.buildings = append(w.buildings, Building{Kind: "house", X: 10, Y: 5, Done: true})
	w.villagers[1].Home = otherHome
	w.villagers[0].Home = holderHome
	return otherHome, holderHome, freeHome
}

func TestNearCandidates(t *testing.T) {
	w := shiftWorld(t, 4, 36, always("forager"))
	nearHomes(t, w)
	// Villager 1 is a parent of villager 0.
	w.villagers[0].shift.Parents = [2]int{2, 0}
	cands := w.ownPlanCandidates(0)
	found := false
	for _, c := range cands {
		if c.Kind == "near" {
			found = true
			if c.Other != w.villagers[1].Name || c.Rel != "parent" || c.Score != 25 {
				t.Errorf("near candidate %+v, want %s parent at 25", c, w.villagers[1].Name)
			}
		}
	}
	if !found {
		t.Errorf("no near candidate in %v", cands)
	}
	// Already within own_plans_near squares: no plan.
	w.villagers[0].Home = w.villagers[1].Home
	if hasCandidate(w.ownPlanCandidates(0), "near") {
		t.Errorf("already in the same home: near candidate offered")
	}
	// A close friend far away is a candidate too.
	w.villagers[0].shift.Parents = [2]int{}
	w.relations[0][1], w.relations[1][0] = FriendAt, FriendAt
	nearHomes(t, w)
	if c, ok := w.nearCandidate(0); !ok || c.Rel != "close friend" {
		t.Errorf("close friend nearCandidate = %+v, %v", c, ok)
	}
}

func TestNearApplyEndsAndLine(t *testing.T) {
	w := shiftWorld(t, 3, 36, always("forager"))
	nearHomes(t, w)
	w.villagers[0].shift.Parents = [2]int{2, 0}
	w.villagers[0].ownPlanNeed = true
	w.applyPlanChoice(0, Choice{Do: "near:" + w.villagers[1].Name, Why: "misses its parent", Source: "stub"})
	if v := &w.villagers[0]; v.ownPlan.Kind != "near" || v.ownPlan.Other != 2 || v.ownPlan.Rel != "parent" {
		t.Fatalf("near plan not set: %+v", v.ownPlan)
	}
	if !strings.Contains(feedText(w), "wants to live near") {
		t.Errorf("feed lacks the near begin line: %v", w.Feed())
	}
	line := w.OwnPlanLine(0)
	for _, want := range []string{w.villagers[1].Name, "parent", "25 squares", "looking for a place", "day 1", "misses its parent"} {
		if !strings.Contains(line, want) {
			t.Errorf("near line %q lacks %q", line, want)
		}
	}
	// Still 25 squares away: not reached.
	w.Tick()
	if _, reached, _ := w.OwnPlanStats(); reached != 0 || w.villagers[0].ownPlan.Kind == "" {
		t.Errorf("far apart: reached %d plan %+v, want still held", reached, w.villagers[0].ownPlan)
	}
	// Within six squares: reached.
	w.villagers[0].Home = w.villagers[1].Home
	w.Tick()
	if _, reached, _ := w.OwnPlanStats(); reached != 1 {
		t.Errorf("near reached %d, want 1", reached)
	}
	if !strings.Contains(feedText(w), "lives near") {
		t.Errorf("feed lacks the near reached line: %v", w.Feed())
	}
	// Impossible: the other person died.
	w = shiftWorld(t, 3, 36, always("forager"))
	w.villagers[1].Dead = true
	w.villagers[0].ownPlan = OwnPlan{Kind: "near", Other: 2, Rel: "parent", Started: w.tick, Why: "x", Source: "stub"}
	w.Tick()
	if _, _, givenUp := w.OwnPlanStats(); givenUp != 1 {
		t.Errorf("dead other given up %d, want 1", givenUp)
	}
	if !strings.Contains(feedText(w), "gave up living near") {
		t.Errorf("feed lacks the near given-up line: %v", w.Feed())
	}
}

func TestPlanMoveSingle(t *testing.T) {
	w := shiftWorld(t, 3, 0, always("forager"))
	w.village.Food = 0 // no births in the midnight turn
	_, _, freeHome := nearHomes(t, w)
	w.villagers[0].shift.Parents = [2]int{2, 0}
	w.villagers[0].ownPlan = OwnPlan{Kind: "near", Other: 2, Rel: "parent", Started: w.tick, Why: "x", Source: "stub"}
	w.households()
	if w.villagers[0].Home != freeHome {
		t.Fatalf("holder home %d after households, want free house %d", w.villagers[0].Home, freeHome)
	}
	if d := w.homeDist(0, 1); d < 0 || d > w.Rule("own_plans_near") {
		t.Errorf("distance after move %d, want within %d", d, w.Rule("own_plans_near"))
	}
	w.Tick()
	if _, reached, _ := w.OwnPlanStats(); reached != 1 {
		t.Errorf("reached after the move %d, want 1", reached)
	}
}

func TestPlanMoveCoupleWithChild(t *testing.T) {
	w := shiftWorld(t, 4, 0, always("forager"))
	w.village.Food = 0
	_, holderHome, freeHome := nearHomes(t, w)
	// Villager 0 and 1 are a couple; villager 3 is their small child.
	w.villagers[0].shift.Partner, w.villagers[1].shift.Partner = 2, 1
	w.villagers[1].Home, w.villagers[3].Home = holderHome, holderHome
	w.villagers[3].IsChild = true
	w.villagers[3].shift.Parents = [2]int{1, 2}
	// Villager 2 is a close friend of villager 0, far away.
	w.relations[0][2], w.relations[2][0] = FriendAt, FriendAt
	w.villagers[0].ownPlan = OwnPlan{Kind: "near", Other: 3, Rel: "close friend", Started: w.tick, Why: "x", Source: "stub"}
	w.households()
	for _, g := range []int{0, 1, 3} {
		if w.villagers[g].Home != freeHome {
			t.Errorf("group member %d home %d after households, want free house %d", g, w.villagers[g].Home, freeHome)
		}
	}
	if d := w.homeDist(0, 2); d < 0 || d > w.Rule("own_plans_near") {
		t.Errorf("distance after move %d, want within %d", d, w.Rule("own_plans_near"))
	}
}

func TestPlanMoveNoFreePlace(t *testing.T) {
	w := shiftWorld(t, 3, 0, always("forager"))
	w.village.Food = 0
	otherHome := len(w.buildings)
	w.buildings = append(w.buildings, Building{Kind: "house", X: 5, Y: 5, Done: true})
	holderHome := len(w.buildings)
	w.buildings = append(w.buildings, Building{Kind: "house", X: 30, Y: 5, Done: true})
	// The only free house is 35 squares from the other person's home:
	// no free place within reach, so nobody moves.
	w.buildings = append(w.buildings, Building{Kind: "house", X: 40, Y: 5, Done: true})
	w.villagers[1].Home, w.villagers[0].Home = otherHome, holderHome
	w.villagers[0].ownPlan = OwnPlan{Kind: "near", Other: 2, Rel: "parent", Started: w.tick, Why: "x", Source: "stub"}
	w.households()
	if w.villagers[0].Home != holderHome {
		t.Errorf("holder moved to %d with no free place within reach, want %d", w.villagers[0].Home, holderHome)
	}
}

func TestSaveOnMoveDay(t *testing.T) {
	w := shiftWorld(t, 3, 0, always("forager"))
	w.village.Food = 0
	nearHomes(t, w)
	w.villagers[0].ownPlan = OwnPlan{Kind: "near", Other: 2, Rel: "parent", Started: w.tick, Why: "x", Source: "stub"}
	w.tick = DayTicks - 1
	w.Tick() // midnight: the move happens
	if w.villagers[0].Home == w.villagers[1].Home {
		t.Fatalf("no move happened on the move day")
	}
	b, err := json.Marshal(w.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	var doc SaveDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	restored, err := LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	restored.SetBrain(always("forager"))
	w.SetBrain(always("forager"))
	for i := 0; i < 10; i++ {
		w.Tick()
		restored.Tick()
	}
	if got, want := restored.StateHash(), w.StateHash(); got != want {
		t.Errorf("loaded state %016x on the move day, want %016x", got, want)
	}
}

package sim

import (
	"slices"
	"strings"
	"testing"
)

// plansWorld is shiftWorld with own_plans back on: shiftWorld pins it
// 0 for the pre-plans shift tests, but these tests are about plans, so
// checkOwnPlans, planMoves, talkPerson and OwnPlanLine must see it on.
func plansWorld(t *testing.T, n, tod int, b Brain) *World {
	t.Helper()
	w := shiftWorld(t, n, tod, b)
	if err := w.SetRule("own_plans", 1); err != nil {
		t.Fatal(err)
	}
	return w
}

func TestOwnPlanCandidatesCapAndKinds(t *testing.T) {
	w := NewWorld(1)
	if err := w.SetRule("own_plans", 1); err != nil {
		t.Fatal(err)
	}
	if err := w.SetRule("spread_day", 0); err != nil {
		t.Fatal(err)
	}
	// Villager 0 is a fair farmer and a beginner at nothing else:
	// builder (level 0, below the best) is a trade candidate.
	w.villagers[0].person.Work[0] = w.Rule("level_work") * 4 // farmer level 2
	w.relations[0][1] = 10
	w.relations[1][0] = 5 // knows villager 1 a little
	cands := w.ownPlanCandidates(0)
	if len(cands) > 4 {
		t.Fatalf("at most four candidates, got %d: %+v", len(cands), cands)
	}
	opts := w.planOptions(0)
	if len(opts) != len(cands)+1 || opts[len(opts)-1] != "no plan" {
		t.Fatalf("options %v must be the candidates plus no plan", opts)
	}
	if !slices.ContainsFunc(opts, func(o string) bool { return strings.HasPrefix(o, "trade:") }) {
		t.Errorf("no trade candidate in %v", opts)
	}
	if !slices.Contains(opts, "closer:"+w.villagers[1].Name) {
		t.Errorf("closer:%s missing from %v", w.villagers[1].Name, opts)
	}
	// A friend is not a closer candidate, and a job at the best level is
	// not a trade candidate.
	w.relations[0][1] = FriendAt
	w.villagers[0].person.Work[5] = w.Rule("level_work") * 4 // builder level 2 too
	opts = w.planOptions(0)
	if slices.Contains(opts, "closer:"+w.villagers[1].Name) || slices.Contains(opts, "trade:builder") {
		t.Errorf("friend and best-level job must drop out, got %v", opts)
	}
}

func TestOwnPlanApplyAndNoPlan(t *testing.T) {
	w := plansWorld(t, 3, 36, always("forager"))
	w.villagers[0].person.Work[0] = w.Rule("level_work") * 4 // farmer level 2
	w.relations[0][1] = 10
	w.relations[1][0] = 5
	v := &w.villagers[0]
	v.ownPlanNeed = true
	var trade string
	for _, o := range w.planOptions(0) {
		if strings.HasPrefix(o, "trade:") {
			trade = o
			break
		}
	}
	if trade == "" {
		t.Fatalf("no trade candidate offered: %v", w.planOptions(0))
	}
	w.applyPlanChoice(0, Choice{Do: trade, Why: "likes building", Source: "stub"})
	if v.ownPlan.Kind != "trade" || v.ownPlan.Job != trade[6:] || v.ownPlan.Target != 1 {
		t.Fatalf("plan not set: %+v (wanted %s)", v.ownPlan, trade)
	}
	if begun, _, _ := w.OwnPlanStats(); begun != 1 {
		t.Errorf("begun %d, want 1", begun)
	}
	if !strings.Contains(feedText(w), "wants to become a beginning "+trade[6:]) {
		t.Errorf("feed lacks the begin line: %v", w.Feed())
	}
	// An answer not on offer is dropped and the ask stays due.
	v.ownPlanNeed = true
	w.applyPlanChoice(0, Choice{Do: "trade:farmer", Why: "no", Source: "stub"})
	if !v.ownPlanNeed {
		t.Error("off-offer answer must keep the ask due")
	}
	// "no plan" sets the next ask back by the gap.
	w.applyPlanChoice(0, Choice{Do: "no plan", Why: "not now", Source: "stub"})
	if v.ownPlanNeed || v.ownPlanNext != w.tick+w.Rule("own_plans_gap")*DayTicks {
		t.Errorf("no plan: need %v next %d, want next %d", v.ownPlanNeed, v.ownPlanNext, w.tick+w.Rule("own_plans_gap")*DayTicks)
	}
}

func feedText(w *World) string {
	var b strings.Builder
	for _, e := range w.Feed() {
		b.WriteString(e.Reason + "\n")
	}
	return b.String()
}

func TestOwnPlanEndsReachedAndGivenUp(t *testing.T) {
	// Trade reached: level 1 in builder meets the target.
	w := plansWorld(t, 3, 36, always("forager"))
	w.villagers[0].person.Work[5] = w.Rule("level_work") // builder level 1
	w.villagers[0].ownPlan = OwnPlan{Kind: "trade", Job: "builder", Target: 1, Started: w.tick, Why: "x", Source: "stub"}
	w.Tick()
	if _, reached, _ := w.OwnPlanStats(); reached != 1 {
		t.Errorf("reached %d, want 1", reached)
	}
	if w.villagers[0].ownPlan.Kind != "" {
		t.Errorf("plan not cleared: %+v", w.villagers[0].ownPlan)
	}
	if !strings.Contains(feedText(w), "now, as wanted") {
		t.Errorf("feed lacks the reached line: %v", w.Feed())
	}

	// Get closer reached: the score reached FriendAt.
	w = plansWorld(t, 3, 36, always("forager"))
	w.relations[0][1] = FriendAt
	w.villagers[0].ownPlan = OwnPlan{Kind: "closer", Other: 2, Started: w.tick, Why: "x", Source: "stub"}
	w.Tick()
	if _, reached, _ := w.OwnPlanStats(); reached != 1 {
		t.Errorf("closer reached %d, want 1", reached)
	}
	if !strings.Contains(feedText(w), "are friends now") {
		t.Errorf("feed lacks the closer reached line: %v", w.Feed())
	}

	// Given up after own_plans_days without reaching it.
	w = plansWorld(t, 3, 36, always("forager"))
	if err := w.SetRule("own_plans_days", 1); err != nil {
		t.Fatal(err)
	}
	w.villagers[0].ownPlan = OwnPlan{Kind: "trade", Job: "builder", Target: 1, Started: w.tick - DayTicks, Why: "x", Source: "stub"}
	w.Tick()
	if _, _, givenUp := w.OwnPlanStats(); givenUp != 1 {
		t.Errorf("given up %d, want 1", givenUp)
	}
	if !strings.Contains(feedText(w), "gave up getting better at builder") {
		t.Errorf("feed lacks the given-up line: %v", w.Feed())
	}

	// Impossible: the other person died.
	w = plansWorld(t, 3, 36, always("forager"))
	w.villagers[1].Dead = true
	w.villagers[0].ownPlan = OwnPlan{Kind: "closer", Other: 2, Started: w.tick, Why: "x", Source: "stub"}
	w.Tick()
	if _, _, givenUp := w.OwnPlanStats(); givenUp != 1 {
		t.Errorf("impossible given up %d, want 1", givenUp)
	}
	if !strings.Contains(feedText(w), "gave up getting closer to") {
		t.Errorf("feed lacks the impossible line: %v", w.Feed())
	}
}

func TestOwnPlanLine(t *testing.T) {
	w := plansWorld(t, 3, 36, always("forager"))
	w.villagers[0].person.Work[0] = w.Rule("level_work") * 4
	w.villagers[0].ownPlan = OwnPlan{Kind: "trade", Job: "builder", Target: 1, Started: w.tick, Why: "likes building", Source: "stub"}
	line := w.OwnPlanLine(0)
	for _, want := range []string{"builder", "level 0 of 1", "day 1", "likes building"} {
		if !strings.Contains(line, want) {
			t.Errorf("plan line %q lacks %q", line, want)
		}
	}
	w.relations[0][1] = 12
	w.villagers[0].ownPlan = OwnPlan{Kind: "closer", Other: 2, Started: w.tick, Why: "she is kind", Source: "stub"}
	line = w.OwnPlanLine(0)
	for _, want := range []string{w.villagers[1].Name, "12 of 30", "she is kind"} {
		if !strings.Contains(line, want) {
			t.Errorf("closer line %q lacks %q", line, want)
		}
	}
	if w.OwnPlanLine(1) != "" {
		t.Errorf("villager 1 has no plan, got %q", w.OwnPlanLine(1))
	}
}

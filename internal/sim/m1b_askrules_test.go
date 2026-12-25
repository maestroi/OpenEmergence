package sim

// M1b-2 (GOAL "When the model is asked"): the ask rules gate every ask —
// a day plan at 06:00/when a villager wakes, a decision on a failed step, a
// finished plan, meeting a friend/rival/unmet villager, and hunger above 90
// or health below 30 with no food carried; never twice within 6 ticks for the
// same villager except a failed step. The numbers are GOAL's own (the 6-tick
// spacing, the 90/30 need numbers, 06:00 = tick 36 vs 22:00 = tick 132),
// pinned through scripted brains — never the llm stub — so the rules stand
// without a model anywhere.

import "testing"

// meetAt walks villager 1 into adjacency with villager 0 at the given tick
// (the walker loop moves it, so the meeting loop sees a brand-new adjacency).
// Between ticks the pair is placed two tiles apart with a one-tile path in.
func meetAt(w *World, tick int) {
	for w.tick < tick-1 {
		w.Tick()
	}
	a, bj := &w.villagers[0], &w.villagers[1]
	bj.path = nil
	bj.X, bj.Y = a.X+2, a.Y
	bj.path = [][2]int{{a.X + 1, a.Y}}
	w.Tick()
}

// TestAskRulesSpacing pins GOAL's 6-tick spacing: a need (health below 30,
// no food carried) right after the 06:00 ask waits, and lands at exactly six
// ticks. M3-pre re-recorded: the hunger trigger moved to the survival errand
// (GOAL L29 — the routine layer feeds the starving before any decision is
// asked, and the errand's walk retires the need ask), so the spacing rule is
// pinned through the health trigger the errand does not touch.
func TestAskRulesSpacing(t *testing.T) {
	w := NewWorldScaled(1, 10, 1) // goal-2 ask goldens ride the 10-villager world (stock is 20 per GOAL-4)
	b := &recordBrain{}
	w.SetBrain(b)
	spreadVillagers(w)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world the GOAL ask rules were written for
	tickTo(w, 36)              // 06:00: spawn (10) + the morning ask (10), village awake
	if b.asked != 20 {
		t.Fatalf("want 20 asks through 06:00, got %d", b.asked)
	}
	for i := range w.villagers {
		w.villagers[i].Health = 20 // GOAL: health below 30 with no food carried is a decision event (20 leaves room under the line for the health regen)
		w.villagers[i].Carry = 0   // nothing carried: the health need's ask stands
	}
	tickTo(w, 38) // need within 6 ticks of the 06:00 ask -> it waits
	if b.asked != 20 {
		t.Errorf("an ask within 6 ticks must wait (GOAL: never twice within 6 ticks), asked %d at tick 38", b.asked)
	}
	tickTo(w, 42) // six ticks since 06:00 -> the need ask lands for all ten
	if b.asked != 30 {
		t.Errorf("the need ask must land at six ticks (GOAL), asked %d at tick 42, want 30", b.asked)
	}
}

// TestAskRulesNeed pins the need rule: hunger above 90, or health below 30
// with no food carried — and health below 30 while carrying food is not.
func TestAskRulesNeed(t *testing.T) {
	w := NewWorldScaled(1, 10, 1) // goal-2 ask goldens ride the 10-villager world (stock is 20 per GOAL-4)
	b := &recordBrain{}
	w.SetBrain(b)
	spreadVillagers(w)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world the GOAL ask rules were written for
	tickTo(w, 36)              // 06:00: asked=20, awake for the day
	if b.asked != 20 {
		t.Fatalf("want 20 asks through 06:00, got %d", b.asked)
	}
	w.villagers[0].Health = 20 // recovers +1/tick: still below 30 at tick 42
	w.villagers[0].Carry = 0   // no food carried
	w.villagers[1].Health = 20
	w.villagers[1].Carry = 3 // food carried: not the need
	tickTo(w, 42)            // six ticks since 06:00 -> the need ask lands
	if b.asked != 21 {
		t.Errorf("health below 30 with no food must ask a decision and health below 30 with food must not: asked %d at tick 42, want 21", b.asked)
	}
}

// TestAskRulesFailedStep pins the one exception to the spacing: a failed step
// asks a decision at once (here: harvest refused off the field).
func TestAskRulesFailedStep(t *testing.T) {
	w := NewWorldScaled(1, 10, 1) // goal-2 ask goldens ride the 10-villager world (stock is 20 per GOAL-4)
	b := &planScriptBrain{plans: []Plan{{Goal: "refuse", Steps: []PlanStep{
		{Action: "harvest", Why: "grab a crop"},
		{Action: "move_to", Target: "30,30", Why: "to the field"},
		{Action: "move_to", Target: "31,30", Why: "on"},
	}}}}
	w.SetBrain(b)
	spreadVillagers(w)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world the GOAL ask rules were written for
	tickTo(w, 1)               // spawn: plan ask + refused harvest + a decision
	if w.AskCounts()["decision"] == 0 {
		t.Error("a failed step must ask a decision (GOAL: the one exception to the 6-tick spacing)")
	}
	var sawSkip bool
	for _, e := range w.Feed() {
		if e.Action == "skipped harvest" {
			sawSkip = true
		}
	}
	if !sawSkip {
		t.Error("a refused step must be skipped and noted in the feed")
	}
}

// TestAskRulesFinishedPlan pins GOAL: when the plan is finished, a decision
// (one action) — not a fresh plan — and the plan is cleared.
func TestAskRulesFinishedPlan(t *testing.T) {
	w := NewWorldScaled(1, 10, 1) // goal-2 ask goldens ride the 10-villager world (stock is 20 per GOAL-4)
	b := &planScriptBrain{plans: []Plan{{Goal: "meal", Steps: []PlanStep{
		{Action: "eat", Why: "first"}, {Action: "eat", Why: "second"}, {Action: "eat", Why: "third"},
	}}}}
	w.SetBrain(b)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	for i := range w.villagers {
		w.villagers[i].Carry = 3
	}
	tickTo(w, 1) // spawn: plan ask + eat x3 (instant chain) + finished -> a decision
	if w.AskCounts()["decision"] == 0 {
		t.Error("a finished plan must ask a decision (GOAL)")
	}
	if _, cur := w.Plan(0); cur != -1 {
		t.Errorf("a finished plan must be cleared, current step %d", cur)
	}
}

// TestAskRulesClock pins the clock: 06:00 (tick 36) asks a day plan for every
// villager; 22:00 (tick 132) does not — the routine sleeps the night.
func TestAskRulesClock(t *testing.T) {
	w := NewWorldScaled(1, 10, 1) // goal-2 ask goldens ride the 10-villager world (stock is 20 per GOAL-4)
	b := &planScriptBrain{plans: []Plan{{Goal: "day", Steps: fieldSteps()}}}
	w.SetBrain(b)
	spreadVillagers(w)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world the GOAL ask rules were written for
	tickTo(w, 35)
	before := b.called
	tickTo(w, 36) // 06:00: a day plan for all ten
	if b.called != before+10 {
		t.Errorf("06:00 must ask a day plan for all 10, got %d (want %d)", b.called, before+10)
	}
	tickTo(w, 132)
	after := b.called
	tickTo(w, 133) // 22:00: routine sleep, no ask
	if b.called != after {
		t.Errorf("22:00 must not ask (the routine sleeps the night), got %d extra plan asks", b.called-after)
	}
}

// TestAskRulesMeeting pins the meeting rule: a brand-new adjacency asks a
// decision for both; a villager met today does not ask again the same day; a
// friend met today still asks.
func TestAskRulesMeeting(t *testing.T) {
	w := NewWorldScaled(1, 10, 1) // goal-2 ask goldens ride the 10-villager world (stock is 20 per GOAL-4)
	b := &recordBrain{}
	w.SetBrain(b)
	spreadVillagers(w)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world the GOAL ask rules were written for
	tickTo(w, 1)               // spawn asks
	meetAt(w, 7)               // spacing clear (7-1=6); unmet -> both ask
	if b.asked != 12 {
		t.Errorf("meeting an unmet villager must ask a decision for both, asked %d at tick 7, want 12", b.asked)
	}
	meetAt(w, 9) // met today -> no ask
	if b.asked != 12 {
		t.Errorf("meeting a villager met today must not ask, asked %d", b.asked)
	}
	w.relations[0][1] = 50 // friends (GOAL: >= 30)
	w.relations[1][0] = 50
	meetAt(w, 15) // spacing clear (15-7=8); a friend asks
	if b.asked != 14 {
		t.Errorf("meeting a friend must ask a decision for both, asked %d at tick 15, want 14", b.asked)
	}
}

// TestAskRules runs every ask-rule pin under the literal name PLAN's
// Contracts gate looks for (TestAskRules); each subtest builds its own
// world and scripted brain, so no state crosses between them.
func TestAskRules(t *testing.T) {
	t.Run("Spacing", TestAskRulesSpacing)
	t.Run("Need", TestAskRulesNeed)
	t.Run("FailedStep", TestAskRulesFailedStep)
	t.Run("FinishedPlan", TestAskRulesFinishedPlan)
	t.Run("Clock", TestAskRulesClock)
	t.Run("Meeting", TestAskRulesMeeting)
	t.Run("Wake", TestAskRulesWake)
	t.Run("OwnBush", TestAskRulesOwnBush)
}

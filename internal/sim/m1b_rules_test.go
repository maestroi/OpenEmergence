package sim

// M1b-1 (GOAL "Routine"): routine actions happen without the model — eat when
// hunger is above 70 and food is carried; sleep from 22:00 until 06:00 or when
// energy is below 15; afterwards the villager goes back to its current plan
// step. Expected values are GOAL.md's own numbers (EatRelief 30, the 70/15
// thresholds, the 22:00–06:00 night), pinned through a scripted brain — never
// the llm stub — so the routine contract stands without a model anywhere.
// The ask rules (spacing, plan/decision kinds) are M1b-2's TestAskRules.

import "testing"

// spreadVillagers puts every villager on far-apart grass tiles (at least 4
// tiles apart, none adjacent) so no two can ever meet: the meeting ask stays
// out of these tests. Villagers never move under a scripted idle.
func spreadVillagers(w *World) {
	var spots [][2]int
	for y := 1; y < MapSize-1 && len(spots) < len(w.villagers); y++ {
		for x := 1; x < MapSize-1 && len(spots) < len(w.villagers); x++ {
			i := y*MapSize + x
			if w.tiles[i] != Grass || w.isBush(i) || w.isField(i) {
				continue
			}
			ok := true
			for _, p := range spots {
				if abs(p[0]-x)+abs(p[1]-y) < 4 {
					ok = false
					break
				}
			}
			if ok {
				spots = append(spots, [2]int{x, y})
			}
		}
	}
	if len(spots) < len(w.villagers) {
		panic("not enough spread-out grass tiles")
	}
	for i := range w.villagers {
		w.villagers[i].X, w.villagers[i].Y = spots[i][0], spots[i][1]
	}
}

// tickTo advances the world until its tick counter reaches n.
func tickTo(w *World, n int) {
	for w.tick < n {
		w.Tick()
	}
}

// TestRoutineRules pins GOAL "Routine": eating and sleeping happen without an
// ask, are marked "(routine)" in the feed, are not decisions (the save records
// none), and leave the villager's plan at its current step.
func TestRoutineRules(t *testing.T) {
	w := NewWorldScaled(1, 10, 1) // goal-2 goldens ride the 10-villager world (stock is 20 per GOAL-4)
	b := &recordBrain{}
	w.SetBrain(b)
	spreadVillagers(w)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world the GOAL ask rules were written for

	// The spawn is 00:00 — night. The spawn ask owns tick 1 (GOAL L27: the
	// model is asked at the events, anything else is routine) and answers
	// idle, so the routine sleeps take over the next unasked tick: every
	// villager routine-sleeps from 22:00 until 06:00 (GOAL "Routine"),
	// without the model.
	tickTo(w, 5)
	slept := 0
	for _, e := range w.Feed() {
		if e.Action == "sleep" && e.Source == "routine" {
			slept++
		}
	}
	if slept != 10 {
		t.Errorf("the feed must mark every routine sleep (routine), got %d of 10", slept)
	}
	if w.Classes()["routine"] != 10 {
		t.Errorf("routine sleeps must count in the routine class, got %d", w.Classes()["routine"])
	}
	for i := range w.villagers {
		if !w.villagers[i].Sleeping {
			t.Fatalf("villager %d must be asleep at the night spawn", i)
		}
	}

	// 06:00 (tick 36) wakes the village.
	tickTo(w, 36)
	for i := range w.villagers {
		if w.villagers[i].Sleeping {
			t.Fatal("06:00 must wake the sleepers")
		}
	}

	// Routine eat: hunger above 70 and food carried — no recorded decision,
	// hunger down EatRelief, one carry spent, feed "(routine)".
	// (The tick's need update runs first: hunger 75 is 76 when the routine
	// eats, so 76−30 = 46.)
	v := &w.villagers[0]
	v.Hunger, v.Carry = 75, 2
	before := len(w.Decisions())
	w.Tick() // tick 37, day
	if v.Hunger != 76-EatRelief || v.Carry != 1 {
		t.Errorf("routine eat must lower hunger by %d and spend one carry: hunger %d carry %d", EatRelief, v.Hunger, v.Carry)
	}
	if len(w.Decisions()) != before {
		t.Error("routine eat must not be recorded as a decision")
	}
	last := w.Feed()[len(w.Feed())-1]
	if last.Action != "eat" || last.Source != "routine" {
		t.Errorf("the feed must mark the routine eat (routine), got %+v", last)
	}

	// Hunger not above 70 (69 becomes 70) or no food carried: no routine eat.
	w.villagers[1].Hunger, w.villagers[1].Carry = 69, 2
	w.villagers[2].Hunger, w.villagers[2].Carry = 71, 0
	h1, h2 := w.villagers[1].Hunger, w.villagers[2].Hunger
	w.Tick() // tick 38
	if w.villagers[1].Hunger != h1+1 || w.villagers[2].Hunger != h2+1 {
		t.Error("hunger 70 without 'above' or no food must not trigger the routine eat")
	}

	// Energy below 15 by day: routine sleep (GOAL: or when energy is below 15)
	// — the feed marks it. (The energy-crossing ask answers idle after it;
	// M1b-2's ask rules own the awake/sleep state around a nap.)
	w.villagers[3].Energy = 14
	w.Tick() // tick 39
	napped := false
	for _, e := range w.Feed() {
		if e.Tick == 39 && e.Villager == w.villagers[3].Name && e.Action == "sleep" && e.Source == "routine" {
			napped = true
		}
	}
	if !napped {
		t.Error("energy below 15 must routine-sleep in the day (the feed must mark it)")
	}

	// A routine action leaves the plan alone: the villager goes back to its
	// current plan step (GOAL "Routine").
	w.villagers[4].plan = &Plan{Goal: "hold", Steps: []PlanStep{{Action: "eat"}, {Action: "eat"}, {Action: "eat"}}}
	w.villagers[4].planIdx = 1
	w.villagers[4].Hunger, w.villagers[4].Carry = 75, 1
	w.Tick() // tick 40: the routine eat, plan untouched
	p, cur := w.Plan(4)
	if p.Goal != "hold" || cur != 1 {
		t.Errorf("routine eat must leave the plan at its step, got goal %v cur %d", p, cur)
	}
}

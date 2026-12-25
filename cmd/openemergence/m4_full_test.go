package main

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestM4FullMilestone: GOAL outcome 4 / ACCEPTANCE M4 — `run --seed 1
// --ticks 10000` (stub) ends with all 10 villagers alive, at least one pair
// of friends (score ≥30) and at least one `give` action; and the save
// document covers memories (non-empty list), relations (a score ≥30) and
// decisions carrying a source (PLAN save contract — the keys checks/M4.sh
// asserts).
func TestM4FullMilestone(t *testing.T) {
	w := sim.NewWorldScaled(1, 10, 1) // the all-survive golden rides the 10-villager world (stock is 20 per GOAL-4; M1 re-proves sustainability on the stock world)
	pinOldWorld(t, w)                 // T3a: this golden measures the old ask-driven world (the rules-less world lives by thriving)
	w.SetBrain(llm.NewStub(1))
	for i := 0; i < 10000; i++ {
		w.Tick()
	}
	ws := w.Villagers()
	alive := 0
	var dead []string
	for _, v := range ws {
		if v.Dead {
			dead = append(dead, v.Name)
		} else {
			alive++
		}
	}
	if alive != 10 {
		t.Errorf("all 10 villagers must survive 10000 ticks (stub, seed 1); dead: %v", dead)
	}
	friend := false
	for i := range ws {
		for j := range ws {
			if i != j && !ws[i].Dead && !ws[j].Dead && w.Relation(i, j) >= 30 {
				friend = true
			}
		}
	}
	if !friend {
		t.Error("at least one pair of friends (score ≥30) must form in 10000 ticks")
	}
	gives := 0
	for _, d := range w.Decisions() {
		if d.Action == "give" {
			gives++
		}
	}
	if gives < 1 {
		t.Error("at least one give action must occur in 10000 ticks")
	}
	// PLAN save contract: memories, relations and decisions[].source.
	doc := w.Snapshot()
	if len(doc.Memories) == 0 {
		t.Error("save must cover memories (non-empty)")
	}
	best := 0
	for _, r := range doc.Relations {
		if r.Score > best {
			best = r.Score
		}
	}
	if best < 30 {
		t.Errorf("save relations must show a friend pair (best %d)", best)
	}
	for _, d := range doc.Decisions {
		if d.Source == "" {
			t.Fatal("every saved decision must carry a source")
		}
	}
}

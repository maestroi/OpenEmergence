package sim

import "testing"

// M4c (GOAL.md "Relationships"): the new action `give` — hand 1 carried food
// or berry to an adjacent villager. Receiving food is +15 for the receiver's
// score of the giver (one-sided) and is remembered ("someone giving it food").

// giveAdjacentWorld returns a world whose v0 and v1 stand orthogonally
// adjacent (the spawn area is wide grass near the centre, so +1 in x stays
// on the map).
func giveAdjacentWorld(t *testing.T) *World {
	t.Helper()
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	v0, v1 := &w.villagers[0], &w.villagers[1]
	v1.X, v1.Y = v0.X+1, v0.Y
	return w
}

// TestGiveHandsOneItemToAdjacent: give transfers exactly 1 carried item to
// the adjacent villager, scores the receiver +15 of the giver (one-sided)
// and records the receiver's "received food" memory (GOAL.md "Relationships"
// + "Memory").
func TestGiveHandsOneItemToAdjacent(t *testing.T) {
	w := giveAdjacentWorld(t)
	w.SetBrain(&memScript{ds: []Decision{{Action: "give", Reason: "sharing"}, {Action: "idle", Reason: "wait"}}})
	w.Tick()
	v0, v1 := w.villagers[0], w.villagers[1]
	if v0.Carry != 2 {
		t.Errorf("giver must hand 1 item: carry %d, want 2 (started at 3)", v0.Carry)
	}
	if v1.Carry != 4 {
		t.Errorf("receiver must gain 1 item: carry %d, want 4 (started at 3)", v1.Carry)
	}
	if v0.Action != "give" {
		t.Errorf("giver's action: want give, got %q", v0.Action)
	}
	if s := w.Relation(1, 0); s != GiveRelation {
		t.Errorf("receiver's score of the giver: want +%d, got %d", GiveRelation, s)
	}
	if s := w.Relation(0, 1); s != 0 {
		t.Errorf("give is one-sided: the giver's score of the receiver must stay 0, got %d", s)
	}
	m, ok := hasMemory(w.Memories(1), MemReceived)
	if !ok {
		t.Fatalf("the receiver must remember the food received: %+v", w.Memories(1))
	}
	if m.Other != v0.Name {
		t.Errorf("received memory must name the giver: %+v", m)
	}
}

// TestGiveRefusedWithoutCarry: with nothing carried the engine refuses give
// (GOAL.md L26's refusal rule — nothing moves, nothing is scored).
func TestGiveRefusedWithoutCarry(t *testing.T) {
	w := giveAdjacentWorld(t)
	w.villagers[0].Carry = 0
	w.SetBrain(&memScript{ds: []Decision{{Action: "give", Reason: "sharing"}, {Action: "idle", Reason: "wait"}}})
	w.Tick()
	if w.villagers[0].Carry != 0 || w.villagers[1].Carry != 3 {
		t.Errorf("refused give must move nothing: %d/%d, want 0/3", w.villagers[0].Carry, w.villagers[1].Carry)
	}
	if w.villagers[0].Action != "idle" {
		t.Errorf("refused give leaves the villager idle: got %q", w.villagers[0].Action)
	}
	if s := w.Relation(1, 0); s != 0 {
		t.Errorf("a refused give must not score: got %d", s)
	}
}

// TestGiveRefusedWithoutAdjacentVillager: give needs an adjacent villager.
func TestGiveRefusedWithoutAdjacentVillager(t *testing.T) {
	w := NewWorld(1)
	moveOthersFar(w, 0)                       // v0's spawn has no neighbour among the 20 stock spawns
	w.villagers[1].X, w.villagers[1].Y = 2, 2 // far from v0's spawn
	w.SetBrain(&memScript{ds: []Decision{{Action: "give", Reason: "sharing"}, {Action: "idle", Reason: "wait"}}})
	w.Tick()
	if w.villagers[0].Carry != 3 || w.villagers[1].Carry != 3 {
		t.Errorf("refused give must move nothing: %d/%d, want 3/3", w.villagers[0].Carry, w.villagers[1].Carry)
	}
	if s := w.Relation(1, 0); s != 0 {
		t.Errorf("a refused give must not score: got %d", s)
	}
}

// TestGiveRefusedWhenReceiverFull: a receiver at the carry cap takes nothing
// (CarryCap is the cap GOAL.md L25's inventory sets).
func TestGiveRefusedWhenReceiverFull(t *testing.T) {
	w := giveAdjacentWorld(t)
	w.villagers[1].Carry = CarryCap
	w.SetBrain(&memScript{ds: []Decision{{Action: "give", Reason: "sharing"}, {Action: "idle", Reason: "wait"}}})
	w.Tick()
	if w.villagers[0].Carry != 3 || w.villagers[1].Carry != CarryCap {
		t.Errorf("a full receiver takes nothing: %d/%d, want 3/%d", w.villagers[0].Carry, w.villagers[1].Carry, CarryCap)
	}
	if s := w.Relation(1, 0); s != 0 {
		t.Errorf("a refused give must not score: got %d", s)
	}
}

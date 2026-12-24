package sim

import "testing"

// M4b (GOAL.md "Relationships"): every pair of villagers has a one-sided
// score from −100 to 100 that starts at 0; talking is +5 for both; receiving
// food with give is +15 for the receiver's score of the giver; another
// villager taking the last berries of a bush one walked to is −10 for this
// villager's score of that one; ≥30 is a friend, ≤−30 a rival; the model
// gets the scores of the villagers next to it.

// relPark moves every villager except 0 and 1 far apart so only the test
// pair can be adjacent.
func relPark(w *World) {
	for k := 2; k < len(w.villagers); k++ {
		w.villagers[k].X = 6 + 2*(k-2)
		w.villagers[k].Y = 60
	}
}

// relNeighbour returns a passable tile orthogonally adjacent to villager 0.
func relNeighbour(t *testing.T, w *World) (int, int) {
	t.Helper()
	v0 := &w.villagers[0]
	for _, d := range dirs {
		x, y := v0.X+d[0], v0.Y+d[1]
		if x >= 0 && y >= 0 && x < MapSize && y < MapSize && w.passable(x, y) {
			return x, y
		}
	}
	t.Fatal("v0 start has no passable neighbour")
	return -1, -1
}

// TestRelationEveryPairStartsZero: every pair starts at 0 and stays within
// −100..100 (GOAL.md: "a score from −100 to 100 that starts at 0").
func TestRelationEveryPairStartsZero(t *testing.T) {
	w := NewWorld(1)
	for i := range w.villagers {
		for j := range w.villagers {
			if i == j {
				continue
			}
			if s := w.Relation(i, j); s != 0 {
				t.Fatalf("pair %d/%d must start at 0, got %d", i, j, s)
			}
		}
	}
}

// TestRelationTalkPlus5BothSides: talking is +5 for both (GOAL.md:
// "Talking: +5 for both").
func TestRelationTalkPlus5BothSides(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	relPark(w)
	tx, ty := relNeighbour(t, w)
	w.villagers[1].X, w.villagers[1].Y = tx, ty
	// Only villager 0 gets a decision (the script answers the rest idle).
	w.SetBrain(&memScript{ds: []Decision{{Action: "talk", Say: "hello", Reason: "company"}}})
	w.Tick()
	if s := w.Relation(0, 1); s != 5 {
		t.Errorf("speaker's score of the listener: want +5, got %d", s)
	}
	if s := w.Relation(1, 0); s != 5 {
		t.Errorf("listener's score of the speaker: want +5, got %d", s)
	}
}

// TestRelationGiveOneSidedPlus15: receiving food raises only the receiver's
// score of the giver (GOAL.md: "+15 for the receiver's score of the giver";
// one side's score can differ from the reverse).
func TestRelationGiveOneSidedPlus15(t *testing.T) {
	w := NewWorld(1)
	w.noteFoodReceived(0, "Tomas") // Tomas is villager 1
	if s := w.Relation(0, 1); s != 15 {
		t.Errorf("receiver's score of the giver: want +15, got %d", s)
	}
	if s := w.Relation(1, 0); s != 0 {
		t.Errorf("the giver's score must not move: want 0, got %d", s)
	}
}

// TestRelationStolenBerriesMinus10: taking the last berries of a bush a
// villager was walking to is −10 for the walker's score of the taker only
// (GOAL.md: "−10 for this villager's score of that one").
func TestRelationStolenBerriesMinus10(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	relPark(w)
	bi, x, y := loneBushTile(w)
	if bi < 0 {
		t.Fatal("no lone bush tile on the map")
	}
	w.bushes[bi].Berries = 1
	// Mira (v0) stands on the lone tile and gathers; Remy (v7) walks a
	// two-step path whose last step lands next to the bush, so his path is
	// still out when Mira takes the last berry.
	w.villagers[0].X, w.villagers[0].Y = x, y
	stepA := [2]int{w.villagers[7].X, w.villagers[7].Y + 1}
	if stepA[1] >= MapSize {
		stepA[1]--
	}
	w.villagers[7].path = [][2]int{stepA, {x, y}}
	w.SetBrain(&memMiraGatherBrain{})
	w.Tick()
	if s := w.Relation(7, 0); s != -10 {
		t.Errorf("walker's score of the taker: want −10, got %d", s)
	}
	if s := w.Relation(0, 7); s != 0 {
		t.Errorf("the taker's score must not move: want 0, got %d", s)
	}
}

// TestRelationFriendRivalThresholds: ≥30 is a friend, ≤−30 a rival; 29 and
// −29 are neither (GOAL.md: "A score of 30 or more is a friend, −30 or less
// a rival").
func TestRelationFriendRivalThresholds(t *testing.T) {
	w := NewWorld(1)
	w.relations[0][1] = 30  // Tomas: friend
	w.relations[0][2] = 29  // Ana: neither
	w.relations[0][3] = -30 // Kiran: rival
	w.relations[0][4] = -31 // Bea: rival
	w.relations[1][0] = 7   // Tomas's side of the pair
	fr := w.Friends(0)
	ri := w.Rivals(0)
	if len(fr) != 1 || fr[0].Name != "Tomas" || fr[0].Score != 30 || fr[0].Reverse != 7 {
		t.Errorf("friends of Mira: want [{Tomas 30 reverse 7}], got %+v", fr)
	}
	if len(ri) != 2 || ri[0].Name != "Kiran" || ri[0].Score != -30 ||
		ri[1].Name != "Bea" || ri[1].Score != -31 {
		t.Errorf("rivals of Mira: want [Kiran -30, Bea -31], got %+v", ri)
	}
}

// TestRelationClampedTo100: scores never leave −100..100 (GOAL.md's range).
func TestRelationClampedTo100(t *testing.T) {
	w := NewWorld(1)
	w.relations[0][1] = 97
	w.noteTalk(0, 1) // +5 for both: 97 clamps at 100, −0 stays 5
	if s := w.Relation(0, 1); s != 100 {
		t.Errorf("score must clamp at 100: got %d", s)
	}
	w.relations[0][2] = -98
	w.adjustRelation(0, 2, StolenRelation) // −10 clamps at −100
	if s := w.Relation(0, 2); s != -100 {
		t.Errorf("score must clamp at -100: got %d", s)
	}
}

// TestRelationModelViewAdjacentScores: the model gets the scores of the
// villagers next to it (GOAL.md: "the model gets the scores of the villagers
// next to it"), both sides of each pair.
func TestRelationModelViewAdjacentScores(t *testing.T) {
	w := NewWorld(1)
	relPark(w)
	tx, ty := relNeighbour(t, w)
	w.villagers[1].X, w.villagers[1].Y = tx, ty
	w.relations[0][1] = 12
	w.relations[1][0] = -7
	got := w.view(0).AdjacentRelations
	if len(got) != 1 {
		t.Fatalf("want the one adjacent villager's relation, got %+v", got)
	}
	if got[0].Name != "Tomas" || got[0].Score != 12 || got[0].Reverse != -7 {
		t.Errorf("adjacent relation: want {Tomas 12 -7}, got %+v", got[0])
	}
}

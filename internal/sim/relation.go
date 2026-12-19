package sim

// M4b (GOAL.md "Relationships"): every pair of villagers has a one-sided
// score from −100 to 100 that starts at 0 — one side's score of the other
// can differ from the reverse. Talking is +5 for both; receiving food with
// give is +15 for the receiver's score of the giver; another villager
// gathering the last berries of a bush this villager was walking to is −10
// for this villager's score of that one. A score of 30 or more is a friend,
// −30 or less a rival; the panel lists both and the model gets the scores
// of the villagers next to it.

// The relationship numbers (GOAL.md "Relationships").
const (
	RelationMin    = -100 // the score range's floor
	RelationMax    = 100  // the score range's ceiling
	FriendAt       = 30   // a score of 30 or more is a friend
	RivalAt        = -30  // a score of −30 or less is a rival
	TalkRelation   = 5    // talking: +5 for both
	GiveRelation   = 15   // receiving food: +15 for the receiver's score of the giver
	StolenRelation = -10  // stolen last berries: −10 for the walker's score of the taker
)

// Relation is one side of a pair's score: Score is the holder's score of
// the villager named Name, Reverse is that villager's score of the holder
// (GOAL.md: the two sides can differ — give moves only one).
type Relation struct {
	Name    string
	Score   int
	Reverse int
}

// Relation returns villager i's score of villager j (one-sided, −100..100,
// starting at 0).
func (w *World) Relation(i, j int) int {
	if i < 0 || j < 0 || i >= len(w.relations) || j >= len(w.relations[i]) {
		return 0
	}
	return w.relations[i][j]
}

// Friends lists the living villagers villager i scores at FriendAt or
// above, with the score and the other side's score of i (GOAL.md: "A score
// of 30 or more is a friend").
func (w *World) Friends(i int) []Relation {
	return w.relationsAt(i, func(s int) bool { return s >= FriendAt })
}

// Rivals lists the living villagers villager i scores at RivalAt or below,
// with the score and the other side's score of i (GOAL.md: "−30 or less a
// rival").
func (w *World) Rivals(i int) []Relation {
	return w.relationsAt(i, func(s int) bool { return s <= RivalAt })
}

func (w *World) relationsAt(i int, keep func(int) bool) []Relation {
	var out []Relation
	for j := range w.villagers {
		if j == i || w.villagers[j].Dead {
			continue
		}
		if s := w.Relation(i, j); keep(s) {
			out = append(out, Relation{
				Name: w.villagers[j].Name, Score: s, Reverse: w.Relation(j, i),
			})
		}
	}
	return out
}

// noteTalk applies the talking score: +5 for both sides (GOAL.md: "Talking:
// +5 for both").
func (w *World) noteTalk(i, j int) {
	w.adjustRelation(i, j, TalkRelation)
	w.adjustRelation(j, i, TalkRelation)
}

// adjustRelation moves i's score of j by delta, clamped to −100..100.
func (w *World) adjustRelation(i, j, delta int) {
	s := w.Relation(i, j) + delta
	if s < RelationMin {
		s = RelationMin
	}
	if s > RelationMax {
		s = RelationMax
	}
	w.relations[i][j] = s
}

// initRelations gives every pair its starting score of 0 (GOAL.md: "a score
// from −100 to 100 that starts at 0").
func (w *World) initRelations() {
	w.relations = make([][]int, len(w.villagers))
	for i := range w.relations {
		w.relations[i] = make([]int, len(w.villagers))
	}
}

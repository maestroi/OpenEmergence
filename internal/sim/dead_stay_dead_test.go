package sim

import "testing"

// A child born in the night has the place of somebody long dead before the
// book knows it. When a relative of that dead one dies in the same night, the
// book gave the dead one a "lost" line, and they counted as living again.
func TestDeadGetNoMoreLines(t *testing.T) {
	w := NewWorld(1)
	w.Tick() // the book begins
	l := &w.lives
	old, child := l.Places[0], l.Places[1]
	l.Find(child).Parents = []int{old}
	l.Find(old).Events = append(l.Find(old).Events, LifeEvent{Kind: LifeDied, What: "old age"})
	n := len(l.Find(old).Events)
	add := func(id int, e LifeEvent) { p := l.Find(id); p.Events = append(p.Events, e) }
	w.lifeEnds(1, 0, len(w.deaths), add) // place 0 has its newborn: not dead, not in the book
	if got := l.Find(old).Events; len(got) != n {
		t.Errorf("the dead got another line: %v", got[n:])
	}
	// A book that already has such a line reads right too.
	add(old, LifeEvent{Kind: LifeLost, Who: child, What: "child"})
	if _, dead := l.Find(old).Death(); !dead {
		t.Error("a line after the death made the dead living again")
	}
}

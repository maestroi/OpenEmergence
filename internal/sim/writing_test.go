package sim

import (
	"strings"
	"testing"
)

// TestWritingWalksToArchive — a villager who can write and knows a subject
// well, but stands away from the archive, must walk to its door and write
// the book. The walk must survive the ticks it takes: starting a walk and
// then trying the work in the same tick clears the walk (execute drops the
// path for any action but move_to), so a writer who is not already at the
// door never arrives and no book is ever written.
func TestWritingWalksToArchive(t *testing.T) {
	w := hamlet(t, 20, 2)
	w.Rules().Set("writing", 1)
	w.Rules().Set("town", 1)
	w.Rules().Set("years", 0)
	w.Rules().Set("fire_chance", 0)
	bi := len(w.buildings)
	w.buildings = append(w.buildings, Building{Kind: "archive", X: 20, Y: 20, Done: true, Work: 30})
	v := &w.villagers[0]
	// Away from the door (20,22), as in a played village.
	v.X, v.Y = 30, 32
	v.Hunger, v.Energy = 0, 100
	v.CanWrite = true
	v.person.Work[0] = 600 // farmer, level 2: knows it well
	v.shift.Do = "farmer"
	for n := 0; n < 300; n++ {
		w.Tick()
		if len(w.buildings[bi].Books) > 0 {
			break
		}
	}
	if len(w.buildings[bi].Books) != 1 || w.buildings[bi].Books[0].Subject != "farmer" {
		t.Fatalf("the writer away from the door wrote %v, want one farmer book", w.buildings[bi].Books)
	}
	if !said(w, " wrote a book about farming.") && !said(w, "wrote a book about farming") {
		found := false
		for _, e := range w.feed {
			if strings.Contains(e.Reason, "wrote a book about farming") {
				found = true
			}
		}
		if !found {
			t.Error("the feed does not say the book was written")
		}
	}
}

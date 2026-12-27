package sim

import (
	"testing"
)

// TestWritingSubjectLabels — every book subject reads as the work itself,
// the way GOAL states it ("wrote a book about fishing"), never as the
// person's job title ("about farmer").
func TestWritingSubjectLabels(t *testing.T) {
	want := map[string]string{
		"farmer":     "farming",
		"forager":    "foraging",
		"fisher":     "fishing",
		"woodcutter": "woodcutting",
		"quarrier":   "quarrying",
		"builder":    "building",
		"hauler":     "hauling",
		"toolmaker":  "toolmaking",
		"well":       "building a well",
	}
	for subject, label := range want {
		if got := subjectLabel(subject); got != label {
			t.Errorf("subjectLabel(%q) = %q, want %q", subject, got, label)
		}
	}
}

// TestWritingLearnedNamesTheAuthor — a LifeLearned event must name the
// book's actual author: Who is a life-book ID (not a place in the
// villagers list, which shifts as graves are cleared) and By keeps the
// author's name even when the author is no longer in the list. Before
// the fix the reader's story named whoever happened to hold the
// author's list place, or "somebody the village has forgotten".
func TestWritingLearnedNamesTheAuthor(t *testing.T) {
	w := hamlet(t, 20, 2)
	w.Rules().Set("writing", 1)
	w.Rules().Set("years", 0)
	w.beginLives() // Places[i] is a life-book ID, not the villager index

	author, reader := 0, 1
	authorName := w.villagers[author].Name
	// The author's life-book ID is not its villager index, and the
	// reader's is not its index either.
	w.lives.Places[author] = 99
	w.lives.People = append(w.lives.People, Life{ID: 99, Name: authorName, Start: Founder})
	w.lives.Places[reader] = 7
	w.lives.People = append(w.lives.People, Life{ID: 7, Name: w.villagers[reader].Name, Start: Founder})

	w.buildings = append(w.buildings, Building{Kind: "archive", X: 20, Y: 20, Done: true, Work: 30,
		Books: []Book{{Subject: "farmer", Author: authorName, Day: 50}}})
	v := &w.villagers[reader]
	v.X, v.Y = 20, 22 // the archive's door
	v.Hunger, v.Energy = 0, 100
	v.person.Work[0] = 0 // nobody living knows farming well
	for n := 0; n < 80 && !w.subjectKnown("farmer"); n++ {
		w.execute(reader, Decision{Action: "read", Target: "farmer", Source: "stub"})
	}
	if !w.subjectKnown("farmer") {
		t.Fatalf("the reader never learned farming from the book")
	}
	p := w.lives.Find(7)
	if p == nil {
		t.Fatal("the reader has no life in the book")
	}
	var learned *LifeEvent
	for i := range p.Events {
		if p.Events[i].Kind == LifeLearned {
			learned = &p.Events[i]
		}
	}
	if learned == nil {
		t.Fatalf("the reader's story has no learned event: %+v", p.Events)
	}
	if learned.Who != 99 {
		t.Errorf("learned Who = %d, want the author's life-book ID 99", learned.Who)
	}
	if learned.By != authorName {
		t.Errorf("learned By = %q, want the author's name %q", learned.By, authorName)
	}
	if learned.What != "farmer" {
		t.Errorf("learned What = %q, want %q", learned.What, "farmer")
	}
	// The event must survive the book's text form, with the name intact.
	b, err := learned.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	var back LifeEvent
	if err := back.UnmarshalText(b); err != nil {
		t.Fatalf("unmarshal %q: %v", b, err)
	}
	if back != *learned {
		t.Errorf("round trip: %+v, want %+v", back, *learned)
	}
}

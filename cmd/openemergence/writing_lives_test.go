package main

import (
	"testing"

	"openemergence/internal/sim"
)

// TestLifeBookWords — a life story names the book's actual author (kept
// by name, not by a villager index) and says what a book is about as
// the work itself, the same wording as the feed and the archive page.
func TestLifeBookWords(t *testing.T) {
	p := &sim.Life{ID: 7, Name: "Psaka"}
	got := (teller{}).says(p, sim.LifeEvent{Kind: sim.LifeLearned, What: "quarrier", By: "Eero"})
	if got != "learned the work of a quarrier from Eero's book" {
		t.Errorf("learned from a named author: %q", got)
	}
	got = (teller{}).says(p, sim.LifeEvent{Kind: sim.LifeLearned, What: "well", By: "Tom"})
	if got != "learned how to build a well from Tom's book" {
		t.Errorf("learned the well from a named author: %q", got)
	}
	for subject, about := range map[string]string{
		"farmer": "farming", "forager": "foraging", "fisher": "fishing",
		"woodcutter": "woodcutting", "quarrier": "quarrying", "builder": "building",
		"hauler": "hauling", "toolmaker": "toolmaking", "well": "building a well",
	} {
		line := (teller{}).says(p, sim.LifeEvent{Kind: sim.LifeWrote, What: subject})
		if line != "wrote a book about "+about && line != "put into a book: "+about {
			t.Errorf("wrote a %s book: %q, want %q", subject, line, about)
		}
	}
}

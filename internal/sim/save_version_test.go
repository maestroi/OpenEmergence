package sim_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"openemergence"
	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// A save works in the version that wrote it and in no other one: loading and
// replaying any other ends in one sentence, and never in a village.
func TestSaveOnlyInItsOwnVersion(t *testing.T) {
	w := sim.NewWorld(3)
	w.SetBrain(llm.NewStub(3))
	ticks(w, 50)
	this := strings.TrimSpace(openemergence.Version)
	if v := w.Snapshot().Version; v != this {
		t.Fatalf("a save says version %q, this is %s", v, this)
	}
	for name, spoil := range map[string]func(*sim.SaveDoc){
		"from an older version of the game": func(d *sim.SaveDoc) { d.Version = "" }, // up to 0.16.0 a save did not say
		"from version 0.1.0 of the game":    func(d *sim.SaveDoc) { d.Version = "0.1.0" },
		"from version 99.0.0 of the game":   func(d *sim.SaveDoc) { d.Version = "99.0.0" },
		"from another build of version " + this: func(d *sim.SaveDoc) {
			d.Rules = slices.Clone(d.Rules)[1:]
		},
		"another build of version " + this: func(d *sim.SaveDoc) {
			d.Rules = append(slices.Clone(d.Rules), sim.SaveRule{Name: "tomorrow", Value: 1})
		},
	} {
		doc := roundTrip(t, w.Snapshot())
		spoil(&doc)
		got, err := sim.LoadSave(doc)
		if got != nil || !errors.Is(err, sim.ErrOtherVersion) {
			t.Fatalf("%s: loaded %v, error %v", name, got != nil, err)
		}
		if text := err.Error(); !strings.Contains(text, name) || strings.ContainsAny(text, "\n") {
			t.Errorf("%s: the sentence is %q", name, text)
		}
		if r := sim.ReplaySave(doc); r.OK || !errors.Is(r.Err, sim.ErrOtherVersion) {
			t.Errorf("%s: the replay says ok %v, %v", name, r.OK, r.Err)
		}
	}
}

// Within this version nothing is lost: a village that has everything today's game
// knows (a town, a fire, a school, bridges or stone streets) is saved at any
// moment, goes on tick by tick like the one that was never saved, and replays.
func TestSaveLoadReplayOfATown(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	ticks(w, 140*sim.DayTicks+77) // in the middle of a working day
	if stage, _, _ := w.Stage(); stage != "town" {
		t.Fatalf("seed 1 is a %s on day 140, no town to save", stage)
	}
	doc := roundTrip(t, w.Snapshot())
	loaded := load(t, doc)
	loaded.SetBrain(llm.NewStub(1))
	if loaded.AdminTouched() {
		t.Error("a village nobody touched counts as changed by an admin once loaded")
	}
	for range 5 * sim.DayTicks {
		if w.StateHash() != loaded.StateHash() {
			t.Fatalf("tick %d: the loaded village differs from the one that was never saved", w.CurrentTick())
		}
		w.Tick()
		loaded.Tick()
	}
	if r := sim.ReplaySave(roundTrip(t, loaded.Snapshot())); !r.OK {
		t.Errorf("replay differs at tick %d (%v)", r.DifferTick, r.Err)
	}
}

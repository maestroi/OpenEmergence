package sim

import (
	"slices"
	"testing"
)

// TestWritingOldSaveLoadsOffAndSwitchesOn is GOAL outcome 6's save half:
// a save from before the writing rule carries no entry for it, loads
// with writing 0 and goes on with the hash it had; switching the rule
// on in the loaded world makes the archive wanted from then on.
func TestWritingOldSaveLoadsOffAndSwitchesOn(t *testing.T) {
	w := NewWorld(3)
	if err := w.SetRule("writing", 0); err != nil { // the old world the save comes from
		t.Fatal(err)
	}
	w.SetBrain(always("builder"))
	for range 3 * DayTicks {
		w.Tick()
	}
	doc := w.Snapshot()
	doc.Rules = slices.DeleteFunc(doc.Rules, func(r SaveRule) bool { return r.Name == "writing" })
	loaded, err := LoadSave(doc)
	if err != nil {
		t.Fatalf("LoadSave: %v", err)
	}
	loaded.SetBrain(always("builder"))
	if got := loaded.Rule("writing"); got != 0 {
		t.Fatalf("an old save loaded with writing %d, want 0", got)
	}
	if loaded.StateHash() != w.StateHash() {
		t.Fatal("the loaded world does not carry the hash it was saved with")
	}
	// A town with somebody who can write wants an archive only once the
	// rule is on.
	loaded.stage = 2
	loaded.villagers[0].CanWrite = true
	if loaded.wantsArchive() {
		t.Fatal("an old world wants an archive with writing still off")
	}
	if err := loaded.SetRule("writing", 1); err != nil {
		t.Fatal(err)
	}
	if !loaded.wantsArchive() {
		t.Fatal("switching writing on did not make the archive wanted")
	}
}

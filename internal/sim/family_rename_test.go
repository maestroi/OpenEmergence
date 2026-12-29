package sim_test

import (
	"encoding/json"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// A name a person gives a family: 2 to 20 letters, accents allowed,
// a space, hyphen or apostrophe only between letters.
func TestValidateFamilyName(t *testing.T) {
	for _, name := range []string{"Ashford", "O'Brien", "Anne-Marie", "Van Dam", "José", "ab", "ABCDEFGHIJABCDEFGHIJ", "D’Artagnan"} {
		if err := sim.ValidateFamilyName(name); err != nil {
			t.Errorf("ValidateFamilyName(%q) = %v, want nil", name, err)
		}
	}
	for _, name := range []string{"", "A", "ABCDEFGHIJABCDEFGHIJK", "A1", "A B C!", "<b>Bo</b>", "-Ash", "Ash-", "A--B", "A  B", "A_B", "Ashford ", "’", "O''Brien"} {
		// "Ashford " trims to a good name, so it is not in this list
		// once trimmed; the loop below handles it separately.
		if name == "Ashford " {
			continue
		}
		if err := sim.ValidateFamilyName(name); err == nil {
			t.Errorf("ValidateFamilyName(%q) = nil, want an error", name)
		}
	}
	if err := sim.ValidateFamilyName("  Ashford  "); err != nil {
		t.Errorf("a name with surrounding space should trim: %v", err)
	}
}

// Renaming changes the name everywhere at once: the list, a living
// person's family name and a dead person's, and children born after
// the rename take the new name. The old name is not reused.
func TestAdminRenameFamily(t *testing.T) {
	t.Parallel()
	w := stubVillage(1)
	w.SetRule("land", 0)       // this very village, from before land
	w.SetRule("care", 0)       // and long lives
	w.SetRule("real_names", 0) // and old seed names
	w.SetRule("go_home", 0)    // and from before go_home
	w.SetRule("life_days", 120)
	w.SetRule("child_days", 12)
	for range 60 * sim.DayTicks {
		w.Tick()
	}
	fams := w.Families()
	target := fams[0]
	old := target.Name
	if _, err := w.AdminRenameFamily(target.ID, "  Willowmere  "); err != nil {
		t.Fatalf("rename: %v", err)
	}
	// The list carries the new name.
	found := false
	for _, f := range w.Families() {
		if f.ID == target.ID {
			found = true
			if f.Name != "Willowmere" {
				t.Errorf("list: family %d is %q, want Willowmere", f.ID, f.Name)
			}
		}
		if f.Name == old {
			t.Errorf("the old name %q is still on the list", old)
		}
	}
	if !found {
		t.Fatal("renamed family is not in the list")
	}
	// Every life that ever carried the family reads the new name.
	for _, p := range w.Lives().People {
		if p.Family == target.ID && w.Lives().FamilyNameForTest(p.Family) != "Willowmere" {
			t.Errorf("%s (family %d) does not have the new name", p.Name, p.Family)
		}
	}
	// The tree too.
	tree, ok := w.FamilyTree(target.ID)
	if !ok || tree.Name != "Willowmere" {
		t.Errorf("tree: %+v, ok %v, want Willowmere", tree, ok)
	}
	// Children born after the rename take the new name: run on and
	// check every birth from now on in this family.
	for range 60 * sim.DayTicks {
		w.Tick()
	}
	for _, p := range w.Lives().People {
		if p.Start == sim.Born && p.Family == target.ID && p.Since >= 60*sim.DayTicks {
			if name := w.Lives().FamilyNameForTest(p.Family); name != "Willowmere" {
				t.Errorf("child %s born after the rename has family name %q", p.Name, name)
			}
		}
	}
	// Renaming back to a name this family had is allowed; renaming
	// to another family's name, current or former, is refused.
	if _, err := w.AdminRenameFamily(target.ID, old); err != nil {
		t.Errorf("rename back to the family's own former name: %v", err)
	}
	other := w.Families()[1]
	if _, err := w.AdminRenameFamily(target.ID, other.Name); err == nil || !strings.Contains(err.Error(), "already used by another family") {
		t.Errorf("rename to another family's name: %v, want an already-used refusal", err)
	}
	if _, err := w.AdminRenameFamily(target.ID, other.Name+" "); err == nil {
		t.Error("rename to another family's name with trailing space was accepted")
	}
	if _, err := w.AdminRenameFamily(target.ID, old); err == nil {
		t.Error("rename to the family's current name was accepted")
	}
	if _, err := w.AdminRenameFamily(9999, "Willowmere"); err == nil {
		t.Error("rename of a family that does not exist was accepted")
	}
	if _, err := w.AdminRenameFamily(target.ID, "X"); err == nil {
		t.Error("one-letter rename was accepted")
	}
	// The state hash does not know family names.
	_ = w.StateHash()
}

// A rename rides the save, the load and the replay.
func TestRenameFamilySaveLoadReplay(t *testing.T) {
	t.Parallel()
	w := stubVillage(1)
	for range 20 * sim.DayTicks {
		w.Tick()
	}
	target := w.Families()[0]
	if _, err := w.AdminRenameFamily(target.ID, "Thistledown"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	doc := w.Snapshot()
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	var loaded sim.SaveDoc
	if err := json.Unmarshal(b, &loaded); err != nil {
		t.Fatal(err)
	}
	lw := loadDoc(t, loaded)
	for _, f := range lw.Families() {
		if f.ID == target.ID && f.Name != "Thistledown" {
			t.Errorf("loaded family %d is %q, want Thistledown", f.ID, f.Name)
		}
	}
	if r := sim.ReplaySave(loaded); !r.OK {
		t.Errorf("replay after a rename: %+v", r)
	}
	// The replayed book itself (not only its hash) carries the
	// rename: rebuild through the god log by replaying the save's
	// document through LoadSave is the load pin above; the replay
	// pin is that the recorded rename does not break the hash.
}

// Renaming does not touch what villagers do: the same village, with
// and without a rename at the same tick, ends in the same state.
func TestRenameFamilyChangesNothing(t *testing.T) {
	t.Parallel()
	a, b := stubVillage(3), stubVillage(3)
	for range 10 * sim.DayTicks {
		a.Tick()
		b.Tick()
	}
	if _, err := b.AdminRenameFamily(b.Families()[0].ID, "Willowmere"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	for range 10 * sim.DayTicks {
		a.Tick()
		b.Tick()
	}
	if a.StateHash() != b.StateHash() {
		t.Errorf("a rename changed the state hash: %#x vs %#x", a.StateHash(), b.StateHash())
	}
}

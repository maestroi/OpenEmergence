package sim

import "testing"

// TestOwnPlansOldSaveLoadsOff: a world given the pre-change defaults —
// what a save from before the rule loads with — has own_plans 0, as a
// new world has it 1. The pre-change list gives it 0 outright, like
// every other later rule, not merely through shifts 0 masking it.
func TestOwnPlansOldSaveLoadsOff(t *testing.T) {
	if got := NewWorld(1).Rule("own_plans"); got != 1 {
		t.Errorf("a new world has own_plans %d, want 1", got)
	}
	w := NewWorld(1)
	if err := applyPreChangeDefaults(w); err != nil {
		t.Fatal(err)
	}
	if got := w.Rule("own_plans"); got != 0 {
		t.Errorf("a pre-change world has own_plans %d, want 0", got)
	}
}

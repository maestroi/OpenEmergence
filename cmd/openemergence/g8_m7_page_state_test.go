package main

// g8_m7_page_state_test.go — goal-8 M7 (GOAL "How a person uses it": Henhouse,
// the feed lines; PLAN M7): /api/state carries the saplings, which field
// squares hold roots and the hens and eggs of a henhouse, and the feed tells
// of the first sapling, the first winter roots and the first henhouse. This
// test plays a new world (nature 1 by default) with the stub and reads the
// same stateJSON the serve handler sends.

import (
	"fmt"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

func TestG8M7PageState(t *testing.T) {
	w := sim.NewWorld(512)                         // a new world runs with nature 1 (goal-8 M5)
	if err := w.SetRule("people", 0); err != nil { // the village from before the rule people
		t.Fatal(err)
	}
	if err := w.SetRule("tidy", 0); err != nil { // and from before the rule tidy
		t.Fatal(err)
	}
	w.SetRule("care", 0)       // from before long lives
	w.SetRule("real_names", 0) // and old seed names
	w.SetRule("go_home", 0)    // and from before go_home
	w.SetRule("life_days", 120)
	w.SetRule("child_days", 12)
	brain, err := newBrain("stub", "", 512)
	if err != nil {
		t.Fatal(err)
	}
	w.SetBrain(brain)
	w.SetSafetyNet(true) // run's default (--safety-net on)
	want := map[string]bool{"first sapling": false, "first winter roots": false, "first henhouse": false}
	// Play to the first day that shows all three at once: saplings in the
	// ground, roots in the field and a henhouse with living hens.
	found := -1
	for day := 0; day < 90 && found < 0; day++ {
		for w.TickCount() < (day+1)*sim.DayTicks {
			for _, e := range w.Tick() {
				for k := range want {
					if strings.Contains(e.Reason, k) {
						want[k] = true
					}
				}
			}
		}
		st := stateOf(w, nil)
		if st.Season != nil && st.Season.Name == "winter" && len(st.Saplings) > 0 && hasRootField(&st) && henHouseWithHens(&st) {
			found = day
		}
	}
	if found < 0 {
		t.Fatal("no day up to 90 shows saplings, roots and a henhouse with hens together")
	}
	for k, ok := range want {
		if !ok {
			t.Fatalf("the feed never told of the %s (by day %d)", k, found)
		}
	}
	st := stateOf(w, nil)
	if len(st.Saplings) == 0 {
		t.Fatal("the state carries no saplings")
	}
	roots := 0
	for _, f := range st.Field {
		if f.Roots {
			roots++
		}
	}
	if roots == 0 {
		t.Fatal("the state shows no field square holding roots")
	}
	hh := false
	for _, b := range st.Buildings {
		if b.Kind == "henhouse" && b.Hens > 0 {
			hh = true
			wantGive := fmt.Sprintf("%d hens, %d eggs ready. Hens eat from the store.", b.Hens, b.Eggs)
			if b.Gives != wantGive {
				t.Errorf("the henhouse says %q, want %q", b.Gives, wantGive)
			}
		}
	}
	if !hh {
		t.Fatal("the state carries no henhouse with hens")
	}
	t.Logf("day %d: %d saplings, %d root squares", found, len(st.Saplings), roots)
}

// hasRootField reports whether a field square holds roots.
func hasRootField(st *stateJSON) bool {
	for _, f := range st.Field {
		if f.Roots {
			return true
		}
	}
	return false
}

// henHouseWithHens reports whether a henhouse carries living hens.
func henHouseWithHens(st *stateJSON) bool {
	for _, b := range st.Buildings {
		if b.Kind == "henhouse" && b.Hens > 0 {
			return true
		}
	}
	return false
}

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestG6M2aFocusLine pins goal-6 M2a (GOAL "How a person uses it"): the
// engine says what comes first — sim computes, per villager, the stub's
// current priority and its reason in GOAL's words (`hungry (82): walking to
// the storehouse, 23 food there`), /api/state carries it per villager
// (focus:{full,short}, the short a prefix of the full) and `run` prints it
// for the feed's villagers.
func TestG6M2aFocusLine(t *testing.T) {
	// 1. sim computes the hungry focus line in GOAL's words.
	w := sim.NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(llm.NewStub(1))
	hungry := false
	for tick := 0; tick < 720 && !hungry; tick++ {
		w.Tick()
		for j, v := range w.Villagers() {
			if v.Dead || v.Hunger < 70 {
				continue
			}
			f := w.Focus(j)
			want := fmt.Sprintf("hungry (%d)", v.Hunger)
			if f.Short != want {
				t.Fatalf("villager %s focus short = %q, want %q", v.Name, f.Short, want)
			}
			if !strings.HasPrefix(f.Full, want+": ") || len(f.Full) <= len(want)+2 {
				t.Fatalf("villager %s focus full = %q, want %q prefix + reason", v.Name, f.Full, want)
			}
			hungry = true
			break
		}
	}
	if !hungry {
		t.Fatal("no villager reached hunger 70 within 720 ticks")
	}

	// 2. /api/state carries it per villager (full + short).
	st := stateOf(w, nil)
	if len(st.Villagers) == 0 {
		t.Fatal("state carries no villagers")
	}
	for _, v := range st.Villagers {
		if v.Focus.Full == "" || v.Focus.Short == "" {
			t.Fatalf("villager %s lacks the focus line", v.Name)
		}
		if !strings.HasPrefix(v.Focus.Full, v.Focus.Short) {
			t.Fatalf("villager %s focus %q is not the short form of %q", v.Name, v.Focus.Short, v.Focus.Full)
		}
	}
	doc, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(doc), `"focus":{"full":`) {
		t.Fatalf("/api/state JSON lacks focus:{full,short}: %s", tailLines(string(doc), 5))
	}

	// 3. run prints the focus line for the feed's villagers, in GOAL's words.
	var buf bytes.Buffer
	// M3-pre re-recorded: the rebalanced village feeds everyone by t720; seed-1
	// t1440 is the measured state that still carries a hungry villager (1 focus line).
	// T3a: the rules-less world lives by thriving now; this golden measures the
	// old ask-driven world's t1440 state.
	if rc := runTo(&buf, []string{"--seed", "1", "--ticks", "1440", "--rules", oldWorldRules(t)}); rc != 0 {
		t.Fatalf("run rc = %d", rc)
	}
	out := buf.String()
	re := regexp.MustCompile(`(?m)^focus: [A-Za-z]+: (hungry \([0-9]+\)|building the house)`)
	if !re.MatchString(out) {
		t.Fatalf("run prints no focus line in GOAL's words; output:\n%s", tailLines(out, 20))
	}
	// every villager named in the feed gets a focus line
	feedRe := regexp.MustCompile(`(?m)^([A-Za-z]+): [a-z_]+ `)
	focusRe := regexp.MustCompile(`(?m)^focus: ([A-Za-z]+): `)
	feedNames := map[string]bool{}
	for _, m := range feedRe.FindAllStringSubmatch(out, -1) {
		// goal-7 M1a: the report's own `stage: wooden camp` line matches the
		// feed shape but names no villager — reserved report keywords only.
		if m[1] == "stage" {
			continue
		}
		feedNames[m[1]] = true
	}
	focusNames := map[string]bool{}
	for _, m := range focusRe.FindAllStringSubmatch(out, -1) {
		focusNames[m[1]] = true
	}
	for name := range feedNames {
		if !focusNames[name] {
			t.Fatalf("feed villager %s has no focus line", name)
		}
	}
}

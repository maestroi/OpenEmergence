package sim_test

// nature_saves_test.go — goal-8 M5 (GOAL outcome 8, PLAN M5): new worlds have
// the nature rule, old worlds don't. A new world runs with `nature` 1; a save
// made without the rule (a document from before the rule, with or without
// rules/thriving.json on top) loads with `nature` 0 and goes on with the hash
// it had. A village saved while somebody plants a tree, roots grow in winter
// and eggs lie ready goes on exactly like one that was never saved, from 5
// different ticks, and replays. Switched on in an old world of 100 days it
// works (a felled stump is due in tree_days, not stump_regrow_days, and grows
// back near trees); switched off again after 20 days the world goes on, saves
// and loads.

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// stripNature removes the nature entry from a document — a save from before
// the rule carries none.
func stripNature(t *testing.T, doc sim.SaveDoc) sim.SaveDoc {
	t.Helper()
	doc.Rules = slices.DeleteFunc(doc.Rules, func(r sim.SaveRule) bool { return r.Name == "nature" })
	return doc
}

// applyThriving puts rules/thriving.json over a world, the --rules flag does.
func applyThriving(t *testing.T, w *sim.World) {
	t.Helper()
	data, err := os.ReadFile("../../rules/thriving.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Rules []struct {
			Name  string `json:"name"`
			Value int    `json:"value"`
		} `json:"rules"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	for _, r := range doc.Rules {
		if err := w.SetRule(r.Name, r.Value); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNatureSaves(t *testing.T) {
	// --- a new world has the rule (PLAN M5: the default becomes 1) ---
	if got := sim.NewWorld(1).Rule("nature"); got != 1 {
		t.Fatalf("a new world runs with nature %d, want 1", got)
	}

	// --- a save made without the rule loads with 0 and goes on with the hash
	// it had, also with rules/thriving.json on top ---
	{
		w := sim.NewWorld(3)
		if err := w.SetRule("nature", 0); err != nil { // the old world the save comes from
			t.Fatal(err)
		}
		w.SetBrain(llm.NewStub(3))
		for k := 0; k < 3*sim.DayTicks; k++ {
			w.Tick()
		}
		doc := stripNature(t, w.Snapshot())
		w2, err := sim.LoadSave(doc)
		if err != nil {
			t.Fatalf("LoadSave: %v", err)
		}
		if got := w2.Rule("nature"); got != 0 {
			t.Fatalf("an old save loaded with nature %d, want 0", got)
		}
		w2.SetBrain(llm.NewStub(3))
		if w2.StateHash() != w.StateHash() {
			t.Fatal("the loaded world does not carry the hash it was saved with")
		}
		applyThriving(t, w2)
		if got := w2.Rule("nature"); got != 0 {
			t.Fatalf("thriving on top loaded with nature %d, want 0", got)
		}
		if w2.StateHash() != w.StateHash() {
			t.Fatal("thriving changed the old world's hash")
		}
		for k := 0; k < 5*sim.DayTicks; k++ {
			w.Tick()
			w2.Tick()
			if w2.StateHash() != w.StateHash() {
				t.Fatalf("the old save went another way 5 days on (tick %d)", k)
			}
		}
	}

	// --- a village saved while somebody plants a tree, roots grow in winter
	// and eggs lie ready goes on exactly like one that was never saved, from 5
	// different ticks, and replays ---
	{
		w := sim.NewWorld(9)
		if err := w.SetRule("nature", 1); err != nil {
			t.Fatal(err)
		}
		w.RulesFromBefore("go_home") // seed 9 has all three at once only without it
		w.SetBrain(llm.NewStub(9))
		const budget = 150 * sim.DayTicks
		var hs []uint64 // the never-saved world's hash after every tick
		var ticks [5]int
		var docs [5]sim.SaveDoc
		var found [5]bool
		for tick := 1; tick <= budget; tick++ {
			w.Tick()
			hs = append(hs, w.StateHash())
			if w.ProbeWinter() && w.ProbeRoots() > 0 && w.ProbeEggs() > 0 &&
				(w.ProbeSaplings() > 0 || w.ProbePlanting()) {
				for k := 0; k < 5; k++ {
					if !found[k] && (k == 0 || (found[k-1] && tick >= ticks[k-1]+30)) {
						found[k], ticks[k], docs[k] = true, tick, w.Snapshot()
						break
					}
				}
			}
			if found[4] {
				for k := 0; k < 600; k++ { // a tail past the last save point
					w.Tick()
					hs = append(hs, w.StateHash())
				}
				break
			}
		}
		for k := range found {
			if !found[k] {
				t.Fatalf("the world never held planting, winter roots and eggs at once within %d ticks (save point %d)", budget/sim.DayTicks, k)
			}
		}
		for k := 0; k < 5; k++ {
			half, err := sim.LoadSave(docs[k])
			if err != nil {
				t.Fatalf("save point %d (tick %d): LoadSave: %v", k, ticks[k], err)
			}
			half.SetBrain(llm.NewStub(9))
			for tick := ticks[k] + 1; tick <= len(hs); tick++ {
				half.Tick()
				if half.StateHash() != hs[tick-1] {
					t.Fatalf("save point %d (tick %d): the loaded world differs at tick %d", k, ticks[k], tick)
				}
			}
			if r := sim.ReplaySave(docs[k]); !r.OK {
				t.Fatalf("save point %d (tick %d) does not replay: tick %d %v", k, ticks[k], r.DifferTick, r.Err)
			}
		}
	}

	// --- switched on in an old world of 100 days it works, and switched off
	// again after 20 days the world goes on, saves and loads ---
	{
		w := sim.NewWorld(7)
		w.SetBrain(llm.NewStub(7))
		doc := stripNature(t, w.Snapshot())
		w2, err := sim.LoadSave(doc)
		if err != nil {
			t.Fatalf("LoadSave: %v", err)
		}
		if got := w2.Rule("nature"); got != 0 {
			t.Fatalf("an old save loaded with nature %d, want 0", got)
		}
		for k := 0; k < 100*sim.DayTicks; k++ {
			w2.Tick()
		}
		// on: a felled stump is due in tree_days and grows back near trees
		if err := w2.SetRule("nature", 1); err != nil {
			t.Fatal(err)
		}
		felled := -1
		for i, tl := range w2.Tiles() {
			if tl == sim.Tree && w2.ProbeStands(i) && felled < 0 {
				felled = i
			}
		}
		if felled < 0 || !w2.ProbeChopTree(felled) {
			t.Fatal("no tree to fell in the old world of 100 days")
		}
		if due, ok := w2.ProbeStumpDue(felled); !ok || due != w2.TickCount()+w2.Rule("tree_days")*sim.DayTicks {
			t.Fatalf("the felled stump is due at %d (ok %v), want %d — tree_days, not stump_regrow_days", due, ok, w2.TickCount()+w2.Rule("tree_days")*sim.DayTicks)
		}
		for k := 0; k < (w2.Rule("tree_days")+2)*sim.DayTicks; k++ {
			w2.Tick()
		}
		if !w2.ProbeStands(felled) {
			t.Fatal("the stump did not grow back into a tree near the forest")
		}
		// off again after 20 days: the world goes on, saves and loads
		for k := 0; k < 20*sim.DayTicks; k++ {
			w2.Tick()
		}
		if err := w2.SetRule("nature", 0); err != nil {
			t.Fatal(err)
		}
		for k := 0; k < 3*sim.DayTicks; k++ {
			w2.Tick()
		}
		doc2 := w2.Snapshot()
		w3, err := sim.LoadSave(doc2)
		if err != nil {
			t.Fatalf("LoadSave after switching off: %v", err)
		}
		if got := w3.Rule("nature"); got != 0 {
			t.Fatalf("the switched-off world loaded with nature %d, want 0", got)
		}
		for k := 0; k < 3*sim.DayTicks; k++ {
			w2.Tick()
			w3.Tick()
			if w3.StateHash() != w2.StateHash() {
				t.Fatalf("the switched-off world went another way (day %d)", k/sim.DayTicks)
			}
		}
	}
}

package main

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestAutosaveResume — M7a rung 1 (GOAL.md L7, the reference):
// `serve --autosave DIR` writes the whole world at 06:00 every game day
// (10 game minutes per tick, so 06:00 falls on tick 36 of the 144-tick
// day) and keeps the newest 7; `serve --resume DIR` continues from the
// newest one — same day, villagers, needs, memories and relationships
// (StateHash covers all of them), never replaying history.
func TestAutosaveResume(t *testing.T) {
	dir := t.TempDir()
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	mu := &sync.Mutex{}
	a := newAutosaver(mu, newWorldBox(w), dir)

	// Step to tick 40, driving afterTick under the world mutex the way
	// serve's pace loop does: exactly one autosave, at tick 36 (06:00).
	stepTo := func(target int) {
		for w.CurrentTick() < target {
			mu.Lock()
			w.Tick()
			mu.Unlock()
			a.afterTick(w.CurrentTick())
		}
	}
	stepTo(40)
	names, err := listAutosaves(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || autosaveTick(names[0]) != 36 {
		t.Fatalf("after tick 40 autosaves = %v, want exactly one at tick 36 (06:00)", names)
	}

	// Run to day 2's 06:00: saves at 36, 180 and 324.
	stepTo(324)
	names, _ = listAutosaves(dir)
	if len(names) != 3 || autosaveTick(names[0]) != 324 || autosaveTick(names[1]) != 180 || autosaveTick(names[2]) != 36 {
		t.Fatalf("autosaves after tick 324 = %v, want ticks 324/180/36 (newest first)", names)
	}

	// Resume from the newest: the loaded world holds the whole world at
	// tick 324 — same state hash (needs, memories, relations included) —
	// and continues from that tick instead of replaying history.
	path, err := newestAutosave(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := autosaveTick(filepath.Base(path)); got != 324 {
		t.Fatalf("newestAutosave picked %s (tick %d), want tick 324", path, got)
	}
	w2, err := loadSaveFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if w2.CurrentTick() != 324 {
		t.Errorf("resumed world at tick %d, want 324 (resume never replays history)", w2.CurrentTick())
	}
	if w2.StateHash() != w.StateHash() {
		t.Errorf("resumed state hash %016x != saved world's %016x", w2.StateHash(), w.StateHash())
	}
	w2.SetBrain(llm.NewStub(w2.Seed()))
	for i := 0; i < 5; i++ {
		w2.Tick()
	}
	if w2.CurrentTick() != 329 {
		t.Errorf("resumed world ticked to %d, want 329 (continues where it stopped)", w2.CurrentTick())
	}

	// Newest 7 kept: ten autosaves in the dir, prune leaves the 7 with
	// the largest ticks.
	for i := 0; i < 10; i++ {
		if err := os.WriteFile(filepath.Join(dir, autosaveName(1, 1000+i)), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pruneAutosaves(dir, autosaveKeep)
	names, _ = listAutosaves(dir)
	if len(names) != autosaveKeep {
		t.Fatalf("after prune autosaves = %d, want %d", len(names), autosaveKeep)
	}
	for i, name := range names {
		if want := 1009 - i; autosaveTick(name) != want {
			t.Errorf("kept autosave %d is %s (tick %d), want tick %d", i, name, autosaveTick(name), want)
		}
	}

	// The default directory is autosave/ next to where the server was
	// started (GOAL.md L7) — the cwd at serve start.
	cwd, _ := os.Getwd()
	if d := defaultAutosaveDir(); d != filepath.Join(cwd, "autosave") {
		t.Errorf("defaultAutosaveDir() = %s, want %s (autosave/ next to the start dir)", d, filepath.Join(cwd, "autosave"))
	}
}

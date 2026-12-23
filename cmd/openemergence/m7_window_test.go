package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestAutosaveWindow — M7 (GOAL.md L42, outcome 8): the autosave holds the
// full world state plus the decisions since the previous autosave, so a
// document stays small however long the village ran; replay works from any
// autosave onward (the world state is complete, a replay never replays
// history); and the window pin can fail (a tampered autosave differs).
func TestAutosaveWindow(t *testing.T) {
	dir := t.TempDir()
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	mu := &sync.Mutex{}
	a := newAutosaver(mu, newWorldBox(w), dir)
	stepTo := func(target int) {
		for w.CurrentTick() < target {
			mu.Lock()
			w.Tick()
			mu.Unlock()
			a.afterTick(w.CurrentTick())
		}
	}
	stepTo(324) // autosaves at 36, 180 and 324
	read := func(tick int) sim.SaveDoc {
		b, err := os.ReadFile(filepath.Join(dir, autosaveName(1, tick)))
		if err != nil {
			t.Fatal(err)
		}
		var doc sim.SaveDoc
		if err := json.Unmarshal(b, &doc); err != nil {
			t.Fatal(err)
		}
		return doc
	}
	d1, d2, d3 := read(36), read(180), read(324)

	// The first autosave carries the whole history (baseTick 0); the later
	// ones carry only the decisions since the previous autosave.
	if d1.BaseTick != 0 {
		t.Errorf("first autosave baseTick = %d, want 0 (full history)", d1.BaseTick)
	}
	if d2.BaseTick != 36 {
		t.Errorf("autosave 180 baseTick = %d, want 36 (the previous autosave)", d2.BaseTick)
	}
	if d3.BaseTick != 180 {
		t.Errorf("autosave 324 baseTick = %d, want 180 (the previous autosave)", d3.BaseTick)
	}
	if len(d3.Decisions) == 0 {
		t.Fatal("autosave 324 recorded no decisions (stub asks by day 3)")
	}
	for _, d := range d3.Decisions {
		if d.Tick <= 180 {
			t.Fatalf("autosave 324 holds a decision at tick %d <= 180 (the window is since the last autosave)", d.Tick)
		}
	}

	// Replay works from any autosave onward: the first replays from the
	// seed; the windowed ones verify against their recorded world — a
	// replay never replays history and never calls a model.
	if r := sim.ReplaySave(d1); !r.OK {
		t.Errorf("replay of autosave 36: ok=%v differ=%d err=%v", r.OK, r.DifferTick, r.Err)
	}
	if r := sim.ReplaySave(d2); !r.OK {
		t.Errorf("replay of windowed autosave 180: ok=%v differ=%d err=%v", r.OK, r.DifferTick, r.Err)
	}
	if r := sim.ReplaySave(d3); !r.OK {
		t.Errorf("replay of windowed autosave 324: ok=%v differ=%d err=%v", r.OK, r.DifferTick, r.Err)
	}

	// The window pin can fail: tampering the recorded hash makes the replay
	// differ (the check is not vacuous).
	bad := d3
	bad.Hashes[len(bad.Hashes)-1] ^= 1
	if r := sim.ReplaySave(bad); r.OK {
		t.Error("tampered autosave replayed ok (the window check is vacuous)")
	}

	// The world's own log is trimmed at each autosave: the next save holds
	// only decisions since then, so documents stay under 1 MB however long
	// the village ran.
	doc := w.Snapshot()
	if doc.BaseTick != 324 {
		t.Errorf("trimmed world snapshot baseTick = %d, want 324", doc.BaseTick)
	}
	for _, d := range doc.Decisions {
		if d.Tick <= 324 {
			t.Errorf("trimmed world holds a decision at tick %d (log not trimmed at the autosave)", d.Tick)
		}
	}
}

package main

// M6 tamper clause on a windowed (autosave-trimmed) save: checks/M6.sh's
// serve save carries baseTick > 0 once an autosave trimmed the log, and a
// decision shifted inside the window (`decisions[0].tick += 1`) must still
// report `tick N differs` — the windowed replay may not check only the last
// tick. (2026-12-21 regression: M7's windowed replay verified just the final
// digest, so a mid-window shift replayed clean.)

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestWindowedSaveShiftedDecisionCaught(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	for w.CurrentTick() < 180 {
		w.Tick()
	}
	w.TrimLogs(180) // the autosave shape: window since tick 180
	for w.CurrentTick() < 324 {
		w.Tick()
	}
	doc := w.Snapshot()
	if doc.BaseTick != 180 {
		t.Fatalf("snapshot baseTick = %d, want 180", doc.BaseTick)
	}
	if len(doc.Decisions) == 0 {
		t.Fatal("windowed save recorded no decisions (stub asks after 06:00)")
	}
	if len(doc.Hashes) == 0 {
		t.Fatal("windowed save carries no hashes")
	}
	if r := sim.ReplaySave(doc); !r.OK {
		t.Fatalf("clean windowed replay: ok=%v differ=%d err=%v", r.OK, r.DifferTick, r.Err)
	}

	// The tamper: one decision's tick shifts by 1 inside the window.
	doc.Decisions[0].Tick++
	r := sim.ReplaySave(doc)
	if r.OK {
		t.Error("windowed save with a shifted decision tick replayed ok (tamper clause broken)")
	}
	if r.DifferTick == 0 {
		t.Errorf("tampered windowed replay reported no differ tick: %+v", r)
	}
}

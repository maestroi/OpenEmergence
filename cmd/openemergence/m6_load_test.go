package main

// M6 `serve --load FILE` continues the saved world (GOAL outcome 6, M6 item):
// a serve save loaded back into a world with a brain wired (as serve does
// after --load) must keep ticking — the first applied decision must not crash
// the process. Live evidence: `serve --load` on a serve save panicked with
// "assignment to entry in nil map" in sim.countSource (M5's sourceCounts map,
// initialised by NewWorld but never by LoadSave).

import (
	"path/filepath"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// alwaysDecideBrain answers every ask with a real decision, so the first tick
// the engine asks after load applies a decision — the serve --load path.
type alwaysDecideBrain struct{}

func (alwaysDecideBrain) Decide(v sim.VillagerView) (sim.Decision, error) {
	return sim.Decision{Action: "idle", Reason: "always", Source: "stub"}, nil
}

// TestM6LoadContinuesWithBrainWired: load a save, wire a brain (as serve
// does), tick — decisions apply and count without a panic, and the world
// keeps advancing.
func TestM6LoadContinuesWithBrainWired(t *testing.T) {
	w := sim.NewWorld(5)
	pinOldWorld(t, w) // T3a: the ask golden measures the ask-driven world; the pin rides the save and the loaded world goes on under it
	w.SetBrain(llm.NewStub(5))
	for i := 0; i < 50; i++ {
		w.Tick()
	}
	p := filepath.Join(t.TempDir(), "save.json")
	if err := writeSaveFile(p, w); err != nil {
		t.Fatal(err)
	}
	w2, err := loadSaveFile(p)
	if err != nil {
		t.Fatalf("loadSaveFile: %v", err)
	}
	if w2.CurrentTick() != 50 {
		t.Fatalf("loaded tick %d, want 50", w2.CurrentTick())
	}
	w2.SetBrain(alwaysDecideBrain{}) // serve wires a brain after --load
	asked := 0
	for i := 0; i < 300; i++ {
		w2.Tick()
		if w2.SourceCounts()["stub"] > 0 {
			asked = i + 1
			break
		}
	}
	if asked == 0 {
		t.Fatal("the engine must ask and apply a decision on the loaded world within 300 ticks")
	}
	if w2.CurrentTick() < 51 {
		t.Fatalf("loaded world must continue: tick %d", w2.CurrentTick())
	}
}

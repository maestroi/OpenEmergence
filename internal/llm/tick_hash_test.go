package llm

import (
	"testing"

	"openemergence/internal/sim"
)

// TestTickHashesUnchanged pins ten days of three worlds on the merged engine
// (main's jobs system + goal-6's default rebalance): a later speed-up must
// never change the trajectory. The old v0.5.2 pins described the pre-merge
// ask-driven economy and were retired with it (PLAN T3 item 5, 2026-12-24);
// re-recorded again at T3a — the default world lives by rules/thriving.json
// (shifts on), and the jobs villages grow: seeds 1-3 end 24/27/26 alive
// (births, no deaths), our build, 1440 ticks.
func TestTickHashesUnchanged(t *testing.T) {
	for seed, want := range map[int64]uint64{1: 0x3b276a42eafc4623, 2: 0xef03e16509532a3f, 3: 0x05b1f8e5d5290c7f} {
		w := sim.NewWorld(seed)
		w.SetBrain(NewStub(seed))
		for i := 0; i < 1440; i++ {
			w.Tick()
		}
		if got := w.StateHash(); got != want {
			t.Errorf("seed %d after 1440 ticks: state %016x, want %016x", seed, got, want)
		}
	}
}

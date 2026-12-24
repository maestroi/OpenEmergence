package llm

import (
	"testing"

	"openemergence/internal/sim"
)

// TestTickHashesUnchanged pins ten days of three worlds on the merged engine
// (main's jobs system + goal-6's default rebalance): a later speed-up must
// never change the trajectory. The old v0.5.2 pins described the pre-merge
// ask-driven economy and were retired with it (PLAN T3 item 5, 2026-12-24);
// the re-recorded seeds end 20/20 alive, no deaths (our build, 1440 ticks).
func TestTickHashesUnchanged(t *testing.T) {
	for seed, want := range map[int64]uint64{1: 0xd5416804fb71cdc8, 2: 0x71ec1256168e490b, 3: 0x11864a993315b4a4} {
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

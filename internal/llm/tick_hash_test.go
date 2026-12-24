package llm

import (
	"testing"

	"openemergence/internal/sim"
)

// TestTickHashesUnchanged pins ten days of three worlds as v0.5.2 played them:
// path finding and the building-site scan may get faster, never different.
func TestTickHashesUnchanged(t *testing.T) {
	for seed, want := range map[int64]uint64{1: 0x5cf4dfdf1c9169fc, 2: 0x4be598a6d4c3c62d, 3: 0xadd0129b6646af47} {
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

package main

// G6M1 leg 3 (GOAL outcome 1: side by side >=3x as fast): the pool runs
// worlds concurrently, and at Go's default GC target the collective heap
// churns GC — the parallel leg measures 2.2x the serial wall (tools/
// sweep-gogc.sh: GOGC=100 → 2.24x, 800 → 3.5x, quiet window). sweep raises
// the process GC target for its pool. This test pins the raise: a one-tick
// sweep run in-process must leave the GC target raised, not Go's default
// 100 — red on the old code. The yardstick's leg 3 measures the wall ratio
// itself; GC timing never touches the seeded RNG, so rows stay the single
// runs' rows either way.

import (
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"testing"
)

func TestG6M1SweepRaisesTheGCPercentForThePool(t *testing.T) {
	dir := t.TempDir()
	vary := filepath.Join(dir, "one.json")
	if err := os.WriteFile(vary, []byte(`[{"name":"one","rules":{}}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := sweep(io.Discard, io.Discard, []string{"--vary", vary, "--seeds", "1-1", "--ticks", "1", "--llm", "stub"}); code != 0 {
		t.Fatalf("sweep exited %d", code)
	}
	cur := debug.SetGCPercent(100) // read the current target, then restore it
	debug.SetGCPercent(cur)
	t.Logf("process GC target after sweep: %d", cur)
	if cur == 100 {
		t.Fatal("sweep left the process GC target at Go's default 100 — the pool's parallel leg measures 2.2x, under GOAL outcome 1's 3x floor (tools/sweep-gogc.sh)")
	}
}

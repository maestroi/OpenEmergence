package main

// M4c (GOAL.md "Memory" / outcome 4): `run --no-memory` turns memory off —
// the flag exists, the run completes and still reports survivors (the PLAN
// M4c item check's second half).

import (
	"strings"
	"testing"
)

func TestM4cNoMemoryRun(t *testing.T) {
	out, code := captureRun(t, "--seed", "1", "--ticks", "200", "--no-memory")
	if code != 0 {
		t.Fatalf("run --no-memory exited %d, want 0:\n%s", code, out)
	}
	if !strings.Contains(out, "survivors: ") {
		t.Errorf("run --no-memory must report survivors:\n%s", out)
	}
	if !strings.HasPrefix(out, "seed 1\n") {
		t.Errorf("run must print the seed first:\n%s", out)
	}
}

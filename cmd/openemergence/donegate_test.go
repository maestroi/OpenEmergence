package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// TestDonegateYardstickRunsTheWholeDoneGate pins the [checks] item's new
// yardstick (PLAN.md, 2026-12-19 re-file): checks/donegate.sh re-runs the
// entire delivery-plumbing done-gate in one backtick-free entry — M1; the
// M1–M8 syntax-then-run ladder then M1; M8; the M1–M7 syntax ladder then M1
// and M2 (the old `[checks] rewrite` entry's `! sh checks/M2.sh` demand is
// retired in CHECKS.md — superseded by the M2 yardstick while it passes, and
// GOAL.md "Success looks like" 2 requires the phone layout to work); and
// ci.yml parsed as YAML carrying push/pull_request/setup-go/verify.sh with
// no `checks/M` reference — and passes on this tree. Red before the script
// exists: `sh checks/donegate.sh` cannot open the file (rc 2).
func TestDonegateYardstickRunsTheWholeDoneGate(t *testing.T) {
	cmd := exec.Command("sh", "checks/donegate.sh")
	cmd.Dir = filepath.Join("..", "..")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("sh checks/donegate.sh: %v\n%s", err, string(out))
	}
}

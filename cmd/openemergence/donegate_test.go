package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// headlessChrome reports whether the dev-box headless Chrome the M1/M2
// yardsticks need is runnable here: checks/M1.sh invokes
// /home/openloop/.local/bin/chrome-headless-shell, which execs
// ~/.local/opt/chrome-headless-shell-linux64/chrome-headless-shell. GitHub
// CI runners have neither, and the yardsticks are dev-box gates — ci.yml
// carries the GOAL-named tests (verify.sh = goal-1 CI, Terrain, SlowServer;
// GOAL "Done means") and the wiki "Checks yardstick" guard pattern keeps
// machinery-dependent checks green where the machinery is absent — so the
// done-gate test skips where the browser is absent instead of failing
// `go test ./...` there (regression [ci], GitHub run 50532133461).
func headlessChrome() bool {
	const wrapper = "/home/openloop/.local/bin/chrome-headless-shell"
	if _, err := os.Stat(wrapper); err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, wrapper, "--version").Run() == nil
}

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
	if !headlessChrome() {
		t.Skip("done-gate yardstick needs the dev-box headless Chrome (checks/M1.sh); absent on CI runners")
	}
	cmd := exec.Command("sh", "checks/donegate.sh")
	cmd.Dir = filepath.Join("..", "..")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("sh checks/donegate.sh: %v\n%s", err, string(out))
	}
}

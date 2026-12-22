package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// headlessChrome reports whether the dev-box headless Chrome is runnable
// here: the wrapper /home/openloop/.local/bin/chrome-headless-shell, which
// execs ~/.local/opt/chrome-headless-shell-linux64/chrome-headless-shell.
// The reduced donegate.sh (2026-12-22 de-dup, f3aa01c) runs no yardstick
// itself and needs no Chrome; the done-gate test still skips where the
// browser is absent because TestDonegateTestSkipsWithoutHeadlessChrome
// pins that skip (regression [ci], GitHub run 50532133461), and the DONE
// gate's own yardstick runs (checks/M1.sh) do need it on this box.
func headlessChrome() bool {
	const wrapper = "/home/openloop/.local/bin/chrome-headless-shell"
	if _, err := os.Stat(wrapper); err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, wrapper, "--version").Run() == nil
}

// TestDonegateYardstickRunsTheWholeDoneGate pins the reduced done-gate
// (PLAN fix item 2026-12-22; de-dup landed f3aa01c): the DONE gate re-runs
// every yardstick on its own, so checks/donegate.sh runs none itself and
// keeps only the surfaces no yardstick covers — the M1–M8 syntax ladder
// (`test -f checks/M$m.sh && sh -n checks/M$m.sh`, m=1..8) and the ci.yml
// assertions (YAML parse, push/pull_request/setup-go/verify.sh tokens, no
// `checks/M` reference). The test runs the script and requires rc 0 on this
// tree. The old five-step shape (M1; ladder+M1; M8; ladder+M1+M2) is ruled
// out. Red before the script existed: `sh checks/donegate.sh` cannot open
// the file (rc 2).
func TestDonegateYardstickRunsTheWholeDoneGate(t *testing.T) {
	if !headlessChrome() {
		t.Skip("no dev-box headless Chrome; the reduced done-gate needs none, the skip is pinned by TestDonegateTestSkipsWithoutHeadlessChrome")
	}
	cmd := exec.Command("sh", "checks/donegate.sh")
	cmd.Dir = filepath.Join("..", "..")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("sh checks/donegate.sh: %v\n%s", err, string(out))
	}
}

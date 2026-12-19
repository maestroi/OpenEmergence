package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestHeadlessChromeGateTrueOnThisBox pins the positive side of the CI-fix
// gate: on the dev box the headless Chrome machinery checks/M1.sh needs is
// runnable, so TestDonegateYardstickRunsTheWholeDoneGate runs (never skips)
// here.
func TestHeadlessChromeGateTrueOnThisBox(t *testing.T) {
	if !headlessChrome() {
		t.Fatal("headless Chrome not runnable on the dev box — the done-gate test would skip here")
	}
}

// TestDonegateTestSkipsWithoutHeadlessChrome pins the CI fix itself
// (regression [ci], GitHub run 50532133461): where the browser machinery is
// absent — a HOME without ~/.local/opt/chrome-headless-shell-linux64, which
// is what GitHub CI runners look like — the done-gate test must SKIP and
// `go test` must exit 0 instead of failing verify.sh with
// `FAIL: checks/M1.sh failed`. Red before the gate existed: the nested run
// executed checks/M1.sh to its chrome die and the output carried no SKIP.
func TestDonegateTestSkipsWithoutHeadlessChrome(t *testing.T) {
	fakeHome := filepath.Join(t.TempDir(), "home")
	if err := os.MkdirAll(fakeHome, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "./cmd/openemergence",
		"-run", "^TestDonegateYardstickRunsTheWholeDoneGate$", "-count=1", "-v")
	cmd.Dir = filepath.Join("..", "..")
	cmd.Env = append(os.Environ(), "HOME="+fakeHome)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("nested go test failed: %v\n%s", err, out)
	}
	if !bytes.Contains(out, []byte("--- SKIP")) {
		t.Fatalf("expected the done-gate test to SKIP without headless Chrome, got:\n%s", out)
	}
}

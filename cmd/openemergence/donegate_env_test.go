package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestHeadlessChromeGateTrueOnThisBox pins the positive side of the CI-fix
// gate, but only where the full machinery exists (the dev box): the wrapper
// checks/M1.sh invokes plus its exec target under $HOME (the wrapper's
// internals, duplicated here deliberately). Wherever either is absent —
// GitHub runners, a stripped HOME — there is nothing to pin and the test
// skips, so it never fails the suite where the done-gate test must skip.
// Where the machinery is present the gate must say runnable, pinning the
// opposite regression (a gate that always returns false would silently kill
// the done-gate yardstick everywhere).
func TestHeadlessChromeGateTrueOnThisBox(t *testing.T) {
	const wrapper = "/home/openloop/.local/bin/chrome-headless-shell"
	target := os.ExpandEnv("$HOME/.local/opt/chrome-headless-shell-linux64/chrome-headless-shell")
	if _, err := os.Stat(wrapper); err != nil {
		t.Skip("no chrome wrapper here — positive side pinned on the dev box only")
	}
	if _, err := os.Stat(target); err != nil {
		t.Skip("no chrome exec target under HOME — positive side pinned on the dev box only")
	}
	if !headlessChrome() {
		t.Fatal("machinery present but headlessChrome() false — the done-gate would never run")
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

package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// TestM7VersionFlagPrintsZeroTwoZero pins the M7 reference value from
// GOAL/PLAN ("VERSION says 0.2.0") against the built binary's `--version`
// output — a literal expectation, not the VERSION file itself (that tautology
// is version_test.go's job). Red before the bump: the binary prints 0.1.0.
func TestM7VersionFlagPrintsZeroTwoZero(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(t.TempDir(), "openemergence")
	build := exec.Command("go", "build", "-o", bin, "./cmd/openemergence")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	got, err := exec.Command(bin, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("--version failed: %v (output %q)", err, got)
	}
	if string(got) != "0.2.0\n" {
		t.Errorf("--version output %q, want %q (GOAL/PLAN M7: VERSION says 0.2.0)", got, "0.2.0\n")
	}
}

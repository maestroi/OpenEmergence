package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// TestM7VersionFlagPrintsCurrentManifest pins the manifest of record against
// the built binary's `--version` output — a literal expectation, not the
// VERSION file itself (that tautology is version_test.go's job). Re-recorded
// 0.4.0 → 0.5.0 when GOAL-5 M8 bumped the manifest (the re-recorded pin went
// red on the old manifest first: output "0.4.0", want "0.5.0\n"); before that,
// 0.3.0 → 0.4.0 at GOAL-4 M8.
func TestM7VersionFlagPrintsCurrentManifest(t *testing.T) {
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
	if string(got) != "0.6.0\n" {
		t.Errorf("--version output %q, want %q (goal-6 M10: VERSION says 0.6.0)", got, "0.6.0\n")
	}
}

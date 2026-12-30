package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestM7VersionFlagPrintsCurrentManifest pins the manifest of record against
// the built binary's `--version` output: it reads VERSION, so a release
// changes only that file.
func TestM7VersionFlagPrintsCurrentManifest(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile(filepath.Join(root, "VERSION"))
	if err != nil {
		t.Fatalf("read VERSION: %v", err)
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
	if want := string(manifest); string(got) != want {
		t.Errorf("--version output %q, want %q (VERSION)", got, want)
	}
}

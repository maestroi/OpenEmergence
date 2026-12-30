package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
)

// TestVersionFlagPrintsManifest asserts `openemergence --version` prints the
// root VERSION file's content (the manifest of record, PLAN Rulings) exactly:
// byte-for-byte, no prefix, no suffix, no extra lines. Red before the wiring:
// the VERSION file is missing and the old main() exits 2 on "--version".
func TestVersionFlagPrintsManifest(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(root, "VERSION"))
	if err != nil {
		t.Fatalf("VERSION manifest missing: %v", err)
	}
	if !regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+\n?$`).Match(want) {
		t.Fatalf("VERSION manifest %q is not three numbers with dots", want)
	}

	bin := filepath.Join(t.TempDir(), "openemergence")
	build := exec.Command("go", "build", "-o", bin, "./cmd/openemergence")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	got, err := exec.Command(bin, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("--version failed: %v (output %q) — flag not wired", err, got)
	}
	if string(got) != string(want) {
		t.Errorf("--version output %q, want VERSION file content %q", got, want)
	}
}

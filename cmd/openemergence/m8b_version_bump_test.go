package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestM8bManifestIs0100 pins the M8b bump: the VERSION manifest says 0.14.0,
// the built binary's `--version` prints it, and the recorded pins
// (m7_version_test.go literal and the five check scripts) carry 0.14.0 too,
// so a stale pin cannot pass while the manifest moves on.
func TestM8bManifestIs0100(t *testing.T) {
	root := filepath.Join("..", "..")
	manifest, err := os.ReadFile(filepath.Join(root, "VERSION"))
	if err != nil {
		t.Fatalf("read VERSION: %v", err)
	}
	if got := strings.TrimSpace(string(manifest)); got != "0.14.0" {
		t.Errorf("VERSION manifest says %q, want 0.14.0", got)
	}

	pins := []string{
		"cmd/openemergence/m7_version_test.go",
		"checks/M7.sh",
		"checks/G3M8.sh",
		"checks/G4M8.sh",
		"checks/G5M8.sh",
	}
	for _, p := range pins {
		b, err := os.ReadFile(filepath.Join(root, p))
		if err != nil {
			t.Fatalf("read pin %s: %v", p, err)
		}
		if !strings.Contains(string(b), "0.14.0") {
			t.Errorf("pin %s was not re-recorded to 0.14.0", p)
		}
	}

	bin := filepath.Join(t.TempDir(), "openemergence")
	build := exec.Command("go", "build", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	got, err := exec.Command(bin, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("--version failed: %v (output %q)", err, got)
	}
	if want := strings.TrimSpace(string(manifest)) + "\n"; string(got) != want {
		t.Errorf("--version output %q, want %q (manifest says %q)", got, want, manifest)
	}
}

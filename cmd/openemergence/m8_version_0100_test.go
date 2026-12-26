package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestM8ManifestIs0100 pins the goal-8 M8 bump: the VERSION manifest says
// 0.10.0, every pin the bump re-records in the same increment carries
// 0.10.0 (so a stale pin cannot pass while the manifest moves on), and the
// built binary's `--version` prints it.
func TestM8ManifestIs0100(t *testing.T) {
	root := filepath.Join("..", "..")
	manifest, err := os.ReadFile(filepath.Join(root, "VERSION"))
	if err != nil {
		t.Fatalf("read VERSION: %v", err)
	}
	if got := strings.TrimSpace(string(manifest)); got != "0.10.0" {
		t.Errorf("VERSION manifest says %q, want 0.10.0", got)
	}

	pins := []string{
		"cmd/openemergence/m7_version_test.go",
		"cmd/openemergence/m8b_version_bump_test.go",
		"checks/M7.sh",
		"checks/G3M8.sh",
		"checks/G4M8.sh",
		"checks/G5M8.sh",
		"checks/G6M10.sh",
		"checks/G7release.sh",
		"deploy/stack.yml",
		"TRY-IT.md",
		"README.md",
	}
	for _, p := range pins {
		b, err := os.ReadFile(filepath.Join(root, p))
		if err != nil {
			t.Fatalf("read pin %s: %v", p, err)
		}
		if !strings.Contains(string(b), "0.10.0") {
			t.Errorf("pin %s was not re-recorded to 0.10.0", p)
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
	if want := "0.10.0\n"; string(got) != want {
		t.Errorf("--version output %q, want %q", got, want)
	}
}

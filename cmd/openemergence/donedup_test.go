package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestDonegateDoesNotReRunYardsticks pins the 2026-12-22 de-dup fix item
// (PLAN.md, first open line): the DONE gate re-runs every yardstick on its
// own, so checks/donegate.sh must keep only what no yardstick covers — the
// M1–M8 syntax ladder (test -f + sh -n) and every ci.yml assertion (YAML
// parse, push/pull_request/setup-go/verify.sh tokens, no `checks/M`
// reference) — and must invoke no yardstick itself. The item's check is
// `sh checks/donegate.sh && ! grep -qE "checks/M[0-9]" checks/donegate.sh`.
// Red on the pre-fix tree: the old donegate.sh contains `checks/M1.sh`,
// `checks/M2.sh` and `checks/M8.sh` invocations. Needs no headless Chrome:
// the de-duplicated gate is syntax + YAML only.
func TestDonegateDoesNotReRunYardsticks(t *testing.T) {
	root := filepath.Join("..", "..")
	src, err := os.ReadFile(filepath.Join(root, "checks", "donegate.sh"))
	if err != nil {
		t.Fatalf("read checks/donegate.sh: %v", err)
	}
	body := string(src)
	ref := regexp.MustCompile(`checks/M[0-9]`)
	if m := ref.FindString(body); m != "" {
		t.Fatalf("donegate.sh still references a yardstick (%q) — the DONE gate re-runs it on its own", m)
	}
	for _, want := range []string{"sh -n", "ladder 8", "yaml.safe_load", "push", "pull_request", "setup-go", "verify.sh"} {
		if !strings.Contains(body, want) {
			t.Fatalf("donegate.sh lost a kept assertion: %q", want)
		}
	}
	cmd := exec.Command("sh", "checks/donegate.sh")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("sh checks/donegate.sh: %v\n%s", err, out)
	}
}

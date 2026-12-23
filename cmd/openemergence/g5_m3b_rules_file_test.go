package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// writeRulesFile drops a --rules document in a temp dir and returns its path.
func writeRulesFile(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "rules.json")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestG5M3bRulesFileRefusals: an unknown name is refused naming it, a value
// out of range is refused naming the rule and its bound (M3b, GOAL "How a
// person uses it").
func TestG5M3bRulesFileRefusals(t *testing.T) {
	w := sim.NewWorld(1)
	err := applyRulesFile(writeRulesFile(t, `{"rules":[{"name":"__nope__","value":1}]}`), w)
	if err == nil || !strings.Contains(err.Error(), "__nope__") {
		t.Fatalf("unknown name not refused naming it: %v", err)
	}
	err = applyRulesFile(writeRulesFile(t, `{"rules":[{"name":"carry_cap","value":51}]}`), w)
	if err == nil || !strings.Contains(err.Error(), "carry_cap") || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("out-of-range not refused naming rule and bound: %v", err)
	}
}

// TestG5M3bRunTakesRulesFile: a valid file runs; entries without a value
// (the `rules` command's own document) keep their defaults; a bad value
// refuses the run non-zero.
func TestG5M3bRunTakesRulesFile(t *testing.T) {
	good := writeRulesFile(t, `{"rules":[{"name":"carry_cap"},{"name":"eat_relief","value":40}]}`)
	if rc := run([]string{"--seed", "1", "--ticks", "3", "--rules", good}); rc != 0 {
		t.Fatalf("run with a valid rules file exited %d", rc)
	}
	bad := writeRulesFile(t, `{"rules":[{"name":"carry_cap","value":999}]}`)
	if rc := run([]string{"--seed", "1", "--ticks", "3", "--rules", bad}); rc == 0 {
		t.Fatal("run with an out-of-range rules file exited 0")
	}
}

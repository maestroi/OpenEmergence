package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"openemergence/internal/llm"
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

// TestRulesFileReplays: a run with changed rules replays to its own hash. The
// rules a file sets are recorded like a panel edit, but the world is not
// marked as touched by an admin.
//
// Back to main's settings (TICKETS T4: "changing the settings until it
// passes does not count" — the merge's 70 re-record is reverted now the T4
// fix lands): the file is main's {carry_cap 10, eat_relief 50}. This tree's
// defaults re-defaulted eat_relief to 50 (M3-pre/T3a), so both entries are
// defaults here and the file records no change — the count leg says so
// (a wrongly recorded change fails it), and the replay leg runs the world
// under the rules the file sets (the T4 gate proves the eat_relief-50
// family replays exact).
func TestRulesFileReplays(t *testing.T) {
	w := sim.NewWorld(1)
	if err := applyRulesFile(writeRulesFile(t, `{"rules":[{"name":"carry_cap","value":10},{"name":"eat_relief","value":50}]}`), w); err != nil {
		t.Fatal(err)
	}
	if w.AdminTouched() {
		t.Error("a rules file marked the world admin-touched")
	}
	if n := len(w.GodActions()); n != 0 {
		t.Errorf("recorded %d rule changes, want 0: carry_cap 10 and eat_relief 50 are this tree's defaults, so main's file records nothing", n)
	}
	w.SetBrain(llm.NewStub(1))
	for i := 0; i < 300; i++ {
		w.Tick()
	}
	if res := sim.ReplaySave(w.Snapshot()); !res.OK {
		t.Fatalf("replay differs at tick %d (err %v)", res.DifferTick, res.Err)
	}
}

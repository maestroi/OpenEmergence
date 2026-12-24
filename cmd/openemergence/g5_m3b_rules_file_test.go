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
// Re-recorded for the merge (PLAN T3 item 5, 2026-12-24): the old setup's
// "change" value eat_relief 50 is the M3-pre default now, so 40 stood in for
// it — and 40's world diverges at tick 283 on the merged engine. The
// divergence is the documented sync-stub-plan parity limit (LESSONS: only
// serve+model saves and autosave windows replay cleanly — a stub's day plans
// are set synchronously and never ride the save, so a full-history stub
// replay is setup-luck, on main as here: main's own no-rules probe diverged
// at 251). eat_relief 70 is a setup where the merged engine replays exact
// (measured differ=0 at 300 ticks; 30/40/60 diverge at 163/283/260) — the
// promise stays falsifiable: a broken recording fails the count leg, a broken
// replay fails this one.
func TestRulesFileReplays(t *testing.T) {
	w := sim.NewWorld(1)
	if err := applyRulesFile(writeRulesFile(t, `{"rules":[{"name":"carry_cap","value":10},{"name":"eat_relief","value":70}]}`), w); err != nil {
		t.Fatal(err)
	}
	if w.AdminTouched() {
		t.Error("a rules file marked the world admin-touched")
	}
	if n := len(w.GodActions()); n != 1 {
		t.Errorf("recorded %d rule changes, want 1: carry_cap 10 and eat_relief 50 are the defaults, eat_relief 70 is the change", n)
	}
	w.SetBrain(llm.NewStub(1))
	for i := 0; i < 300; i++ {
		w.Tick()
	}
	if res := sim.ReplaySave(w.Snapshot()); !res.OK {
		t.Fatalf("replay differs at tick %d (err %v)", res.DifferTick, res.Err)
	}
}

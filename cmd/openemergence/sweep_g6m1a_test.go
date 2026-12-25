package main

// goal-6 M1a (walking skeleton): `sweep --vary FILE --seeds 1-2 --ticks 144
// --llm stub` reads a vary file (a JSON array of settings, each
// {"name": …, "rules": {…overrides}} applied through the goal-5 rules
// registry before the first tick), runs every setting's seeds through sim +
// the stub brain and prints one row per setting with the milestone's columns
// (seeds meeting target, starved, starved-with-food-in-store, houses,
// births, final population, failed seeds).
//
// The row-shape contract is the one checks/G6M1.sh pins (CHECKS.md goal-6
// section): stderr carries the startup line `sweep: settings=N seeds=M
// runs=R jobs=J` plus one `<name> seed <S>: alive=A starved=X starved_food=Y
// houses=H births=B births_by_day=<csv> run=ok` per run; stdout is the table
// only. The equivalence leg compares a sweep row against a single world run
// with the same seed and rules — the reference G6M1 itself asserts.

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func writeVary(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "vary.json")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSweepPrintsOneRowPerSettingWithTheMilestoneColumns(t *testing.T) {
	vary := writeVary(t, `[{"name":"a"},{"name":"b"}]`)
	var out, errb bytes.Buffer
	rc := sweepTo(&out, &errb, []string{"--vary", vary, "--seeds", "1-2", "--ticks", "144", "--llm", "stub"})
	if rc != 0 {
		t.Fatalf("sweep rc = %d, want 0 (stderr: %s)", rc, errb.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) < 3 {
		t.Fatalf("stdout holds %d lines, want a header + one row per setting (>=3):\n%s", len(lines), out.String())
	}
	if !strings.Contains(lines[0], "births") {
		t.Errorf("the table header lacks the births column: %q", lines[0])
	}
	for _, col := range []string{"met_target", "starved", "starved_food_in_store", "houses", "births", "final_pop", "failed_seeds"} {
		if !strings.Contains(lines[0], col) {
			t.Errorf("the table header lacks column %q: %q", col, lines[0])
		}
	}
	if len(lines) != 3 {
		t.Errorf("stdout holds %d rows, want header + 2 settings", len(lines))
	}
	errs := errb.String()
	if !strings.Contains(errs, "sweep: settings=2 seeds=2 runs=4 jobs=") {
		t.Errorf("stderr lacks the startup line: %q", errs)
	}
	for _, s := range []string{"a seed 1:", "a seed 2:", "b seed 1:", "b seed 2:"} {
		if !strings.Contains(errs, s) {
			t.Errorf("stderr lacks the per-seed line %q", s)
		}
	}
	for _, line := range strings.Split(errs, "\n") {
		if strings.Contains(line, " seed ") && !strings.HasSuffix(line, "run=ok") {
			t.Errorf("per-seed line does not end run=ok: %q", line)
		}
	}
}

func TestSweepRowMatchesASingleRunWithThatSeedAndRules(t *testing.T) {
	// Reference: the same world, rules applied through the registry, the
	// stub brain and the safety net on — exactly one `run` with seed 1 and
	// these rules. The sweep row must equal it (GOAL outcome 1: "every row
	// is the same as a single run with that seed and those rules").
	vary := writeVary(t, `[{"name":"x","rules":{"eat_relief":5}}]`)
	var out, errb bytes.Buffer
	// 1440 ticks: eat_relief 5 (vs the default 30) starves the village to
	// 0 alive by day 10 where the default run ends 18 — a difference the
	// row's columns show, so ignoring the override cannot pass this leg.
	rc := sweepTo(&out, &errb, []string{"--vary", vary, "--seeds", "1-1", "--ticks", "1440", "--llm", "stub", "--jobs", "1"})
	if rc != 0 {
		t.Fatalf("sweep rc = %d, want 0 (stderr: %s)", rc, errb.String())
	}
	line := ""
	for _, l := range strings.Split(errb.String(), "\n") {
		if strings.HasPrefix(l, "x seed 1: ") {
			line = l
		}
	}
	if line == "" {
		t.Fatalf("no per-seed line in stderr: %s", errb.String())
	}
	get := func(key, rest string) string {
		i := strings.Index(line, key)
		if i < 0 {
			t.Fatalf("line lacks %s: %q", key, line)
		}
		return strings.SplitN(strings.TrimPrefix(line[i:], key), rest, 2)[0]
	}
	alive := get("alive=", " ")
	starved := get("starved=", " ")
	starvedFood := get("starved_food=", " ")
	houses := get("houses=", " ")
	births := get("births=", " ")

	w := sim.NewWorld(1)
	if err := w.Rules().Set("eat_relief", 5); err != nil {
		t.Fatal(err)
	}
	w.SetBrain(llm.NewStub(1))
	w.SetSafetyNet(true)
	stepRun(w, 1440, -1, nil)
	refStarved := 0
	for _, d := range w.Deaths() {
		if d.Cause == "starved" {
			refStarved++
		}
	}
	refHouses := 0
	for _, b := range w.Buildings() {
		if b.Kind == "house" && b.Done {
			refHouses++
		}
	}
	if alive != strconv.Itoa(w.Survivors()) {
		t.Errorf("sweep alive=%s, the single run ends %d", alive, w.Survivors())
	}
	if starved != strconv.Itoa(refStarved) {
		t.Errorf("sweep starved=%s, the single run starves %d", starved, refStarved)
	}
	if starvedFood != strconv.Itoa(w.StarvedWhileFoodInStore()) {
		t.Errorf("sweep starved_food=%s, the single run says %d", starvedFood, w.StarvedWhileFoodInStore())
	}
	if houses != strconv.Itoa(refHouses) {
		t.Errorf("sweep houses=%s, the single run ends %d", houses, refHouses)
	}
	if births != strconv.Itoa(w.Births()) {
		t.Errorf("sweep births=%s, the single run says %d", births, w.Births())
	}
}

func TestSweepRefusesAVaryFileWithAnUnknownRule(t *testing.T) {
	vary := writeVary(t, `[{"name":"a","rules":{"not_a_rule":3}}]`)
	var out, errb bytes.Buffer
	rc := sweepTo(&out, &errb, []string{"--vary", vary, "--seeds", "1-1", "--ticks", "14", "--llm", "stub"})
	if rc != 2 {
		t.Fatalf("sweep rc = %d, want 2 (refusal names the rule); stderr: %s", rc, errb.String())
	}
	if !strings.Contains(errb.String(), "not_a_rule") {
		t.Errorf("the refusal does not name the rule: %q", errb.String())
	}
}

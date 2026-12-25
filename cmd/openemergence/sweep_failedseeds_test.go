package main

// goal-6 fix: GOAL outcome 1's table promises "the seeds that failed", so a
// setting that starves most seeds must list the seeds that missed the target
// in failed_seeds — in the stdout table and the --out CSV — not only on run
// errors. The expected set is taken from an independent reference (one world
// per seed under the same rules, the equivalence G6M1 leg 2 pins), never from
// the sweep's own claim.

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestSweepFailedSeedsNamesEverySeedThatMissedTheTarget(t *testing.T) {
	vary := writeVary(t, `[{"name":"x","rules":{"hunger_per_tick":4},"target":{"alive":20}}]`)
	csvPath := filepath.Join(t.TempDir(), "fx.csv")
	var out, errb bytes.Buffer
	rc := sweepTo(&out, &errb, []string{"--vary", vary, "--seeds", "1-4", "--ticks", "432", "--llm", "stub", "--out", csvPath})
	if rc != 0 {
		t.Fatalf("sweep rc = %d, want 0 (stderr: %s)", rc, errb.String())
	}

	// Reference: one fresh world per seed, the setting's rule through the
	// registry, the stub brain and the safety net on — the same path
	// `run` takes. A seed misses the target {alive 20} when it ends below 20.
	var expected []string
	met := 0
	for seed := int64(1); seed <= 4; seed++ {
		w := sim.NewWorld(seed)
		if err := w.Rules().Set("hunger_per_tick", 4); err != nil {
			t.Fatal(err)
		}
		w.SetBrain(llm.NewStub(seed))
		w.SetSafetyNet(true)
		stepRun(w, 432, -1, nil)
		if w.Survivors() >= 20 {
			met++
			continue
		}
		expected = append(expected, strconv.FormatInt(seed, 10))
	}
	if len(expected) == 0 {
		t.Fatal("hunger_per_tick 4 @432 misses no seed — the scenario is vacuous; re-pin it")
	}
	want := strings.Join(expected, ";")

	// The --out CSV's row: failed_seeds names exactly the missing seeds.
	f, err := os.Open(csvPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	recs, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 {
		t.Fatalf("CSV holds %d records, want header + 1 row", len(recs))
	}
	if got := recs[1][7]; got != want {
		t.Errorf("CSV failed_seeds = %q, the reference seeds that missed {alive 20} are [%s]", got, want)
	}
	if got, w2 := recs[1][1], strconv.Itoa(met); got != w2 {
		t.Errorf("CSV met_target = %s, the reference meets %d of 4", got, met)
	}

	// The stdout table says the same in its failed_seeds column.
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("stdout holds %d lines, want header + 1 row:\n%s", len(lines), out.String())
	}
	fields := strings.Split(lines[1], " ")
	if len(fields) != 8 {
		t.Fatalf("table row has %d fields, want 8: %q", len(fields), lines[1])
	}
	if fields[7] != want {
		t.Errorf("table failed_seeds = %q, want [%s]", fields[7], want)
	}
}

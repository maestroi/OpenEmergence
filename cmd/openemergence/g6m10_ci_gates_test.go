package main

// GOAL "Done means": CI runs outcomes 1, 2 and 8 and a short form of 3 and 4.
// Outcome 8 rides the repo suites (verify.sh, which ci.yml runs); these three
// gates carry outcomes 1 (every sweep row is the same as a single run with
// that seed and those rules), 2 (no villager starves while the village has
// food it could have walked to in time — the starved-with-food-in-store
// column) and the short form of 3/4 (on at least 8 of seeds 1-10 nobody
// starves, and at least 8 grow: >=3 houses, >=1 birth, >=25 alive on day 30).
// ci.yml pins these literal names (checks/G6M10.sh greps for them).
// "Seeds 1-10" is `sweep --seeds 1-10 --ticks 4320` with the default rules.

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

// seedLine pulls the stderr line "<name> seed <S>: …" for seed S.
func seedLine(t *testing.T, errs, name string, seed int) string {
	t.Helper()
	prefix := name + " seed " + strconv.Itoa(seed) + ": "
	for _, l := range strings.Split(errs, "\n") {
		if strings.HasPrefix(l, prefix) {
			return l
		}
	}
	t.Fatalf("no per-seed line %q in stderr:\n%s", prefix, errs)
	return ""
}

func field(t *testing.T, line, key string) int {
	t.Helper()
	i := strings.Index(line, key)
	if i < 0 {
		t.Fatalf("line lacks %s: %q", key, line)
	}
	rest := strings.TrimPrefix(line[i:], key)
	fields := strings.SplitN(rest, " ", 2)
	n, err := strconv.Atoi(fields[0])
	if err != nil {
		t.Fatalf("field %s not a number in %q: %v", key, line, err)
	}
	return n
}

func TestG6SweepMatchesSingleRun(t *testing.T) {
	// Outcome 1: every row is the same as a single `run` with that seed and
	// those rules. Default rules (the chosen defaults), seeds 1-2 at 1440
	// ticks — the villages end with births and houses, so ignoring an
	// override or mis-summing a column cannot pass.
	vary := filepath.Join(t.TempDir(), "vary.json")
	if err := os.WriteFile(vary, []byte(`[{"name":"default"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	rc := sweepTo(&out, &errb, []string{"--vary", vary, "--seeds", "1-2", "--ticks", "1440", "--llm", "stub", "--jobs", "1"})
	if rc != 0 {
		t.Fatalf("sweep rc = %d, want 0 (stderr: %s)", rc, errb.String())
	}
	for _, seed := range []int{1, 2} {
		line := seedLine(t, errb.String(), "default", seed)
		w := sim.NewWorld(int64(seed))
		w.SetBrain(llm.NewStub(int64(seed)))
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
		if got, want := field(t, line, "alive="), w.Survivors(); got != want {
			t.Errorf("seed %d: sweep alive=%d, the single run ends %d", seed, got, want)
		}
		if got, want := field(t, line, "starved="), refStarved; got != want {
			t.Errorf("seed %d: sweep starved=%d, the single run starves %d", seed, got, want)
		}
		if got, want := field(t, line, "starved_food="), w.StarvedWhileFoodInStore(); got != want {
			t.Errorf("seed %d: sweep starved_food=%d, the single run says %d", seed, got, want)
		}
		if got, want := field(t, line, "houses="), refHouses; got != want {
			t.Errorf("seed %d: sweep houses=%d, the single run ends %d", seed, got, want)
		}
		if got, want := field(t, line, "births="), w.Births(); got != want {
			t.Errorf("seed %d: sweep births=%d, the single run says %d", seed, got, want)
		}
	}
}

// sweepDefault10 runs the GOAL's "seeds 1-10" shape: default rules, 4320
// ticks, stub, and returns the per-seed lines.
func sweepDefault10(t *testing.T) (string, []string) {
	t.Helper()
	vary := filepath.Join(t.TempDir(), "vary.json")
	if err := os.WriteFile(vary, []byte(`[{"name":"default"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	csvPath := filepath.Join(t.TempDir(), "out.csv")
	var out, errb bytes.Buffer
	rc := sweepTo(&out, &errb, []string{"--vary", vary, "--seeds", "1-10", "--ticks", "4320", "--llm", "stub", "--out", csvPath})
	if rc != 0 {
		t.Fatalf("sweep rc = %d, want 0 (stderr: %s)", rc, errb.String())
	}
	lines := make([]string, 0, 10)
	for seed := 1; seed <= 10; seed++ {
		lines = append(lines, seedLine(t, errb.String(), "default", seed))
	}
	csv, err := os.ReadFile(csvPath)
	if err != nil {
		t.Fatal(err)
	}
	return string(csv), lines
}

func TestG6NoStarvedWithFoodInStore(t *testing.T) {
	// Outcome 2: on seeds 1-10 no villager starves while the village has
	// food it could have walked to in time.
	csv, lines := sweepDefault10(t)
	rows := strings.Split(strings.TrimSpace(csv), "\n")
	if len(rows) != 2 {
		t.Fatalf("--out holds %d lines, want header + 1 row", len(rows))
	}
	cols := strings.Split(rows[1], ",")
	if len(cols) < 4 || cols[3] != "0" {
		t.Errorf("starved-with-food-in-store column is %q, want 0 (GOAL outcome 2)", rows[1])
	}
	for _, line := range lines {
		if n := field(t, line, "starved_food="); n != 0 {
			t.Errorf("a seed starved with food in store: %q", line)
		}
	}
}

func TestG6VillageShortForm(t *testing.T) {
	// Short form of outcomes 3 and 4: on at least 8 of seeds 1-10 nobody
	// starves, and at least 8 have >=3 houses, >=1 birth and >=25 villagers
	// alive on day 30 (from 20).
	_, lines := sweepDefault10(t)
	nofeed, grown := 0, 0
	for _, line := range lines {
		if field(t, line, "starved=") == 0 {
			nofeed++
		}
		if field(t, line, "houses=") >= 3 && field(t, line, "births=") >= 1 && field(t, line, "alive=") >= 25 {
			grown++
		}
	}
	if nofeed < 8 {
		t.Errorf("only %d of seeds 1-10 end with nobody starved, want >= 8 (GOAL outcome 3)", nofeed)
	}
	if grown < 8 {
		t.Errorf("only %d of seeds 1-10 grow (>=3 houses, >=1 birth, >=25 alive), want >= 8 (GOAL outcome 4)", grown)
	}
}

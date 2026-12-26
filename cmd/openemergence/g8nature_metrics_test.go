package main

// g8nature_metrics_test.go — goal-8 M6 (PLAN M6): the metrics have, per day,
// the standing trees, the saplings planted, the roots harvested, the
// henhouses, the hens and the eggs gathered, and `run` prints one line a day
// with the stage, quarry pits, workshops, henhouses, hens, standing trees and
// tools — the `tools: N` line stays for the older checks (GOAL "How a person
// uses it": "`run` prints one line a day with the stage and the number of
// quarry pits, workshops, henhouses, hens, standing trees and tools").

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

// natureDayRow plays seed 1 for the given ticks (with a rules file when one
// is given) and returns the last metrics day row as raw JSON keys, the
// terrain counts and the run's stdout.
func natureDayRow(t *testing.T, ticks int, rulesPath string) (map[string]json.RawMessage, map[string]int, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "m.json")
	args := []string{"--seed", "1", "--ticks", strconv.Itoa(ticks), "--llm", "stub", "--metrics", path}
	if rulesPath != "" {
		args = append(args, "--rules", rulesPath)
	}
	out, code := captureRun(t, args...)
	if code != 0 {
		t.Fatalf("run exited %d, want 0", code)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading metrics file: %v", err)
	}
	var doc struct {
		Terrain map[string]int               `json:"terrain"`
		Days    []map[string]json.RawMessage `json:"days"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("metrics file is not the contract JSON: %v", err)
	}
	if len(doc.Days) == 0 {
		t.Fatal("the metrics carry no day rows")
	}
	return doc.Days[len(doc.Days)-1], doc.Terrain, out
}

// intAt reads one integer key of a metrics row; the second result is false
// when the key is absent — the row must carry it, zero included.
func intAt(t *testing.T, row map[string]json.RawMessage, key string) (int, bool) {
	t.Helper()
	raw, ok := row[key]
	if !ok {
		return 0, false
	}
	var n int
	if err := json.Unmarshal(raw, &n); err != nil {
		t.Fatalf("metrics key %q is not an integer: %v", key, err)
	}
	return n, true
}

var natureDayLine = regexp.MustCompile(`(?m)^day \d+: stage [a-z ]+, pits \d+, workshops \d+, henhouses \d+, hens \d+, trees \d+, tools \d+$`)

func TestG8NatureMetricsCarryNatureCounts(t *testing.T) {
	row, terrain, out := natureDayRow(t, 4320, "") // 30 days, nature 1 (the new-world default)
	for _, key := range []string{"trees", "saplings", "roots", "henhouses", "hens", "eggs"} {
		if _, ok := intAt(t, row, key); !ok {
			t.Errorf("the day row lacks %q (goal-8 M6: the metrics have it per day)", key)
		}
	}
	trees, _ := intAt(t, row, "trees")
	if trees <= 0 || trees > terrain["tree"] {
		t.Errorf("day row: %d standing trees, want 0 < trees <= the map's %d tree squares", trees, terrain["tree"])
	}
	if !natureDayLine.MatchString(out) {
		t.Errorf("the run printed no day line with stage, pits, workshops, henhouses, hens, trees and tools:\n%s", out)
	}
	if !regexp.MustCompile(`(?m)^tools: \d+$`).MatchString(out) {
		t.Errorf("the run dropped the `tools: N` line (goal-8 M6: it stays for the older checks):\n%s", out)
	}
}

func TestG8NatureMetricsNatureOff(t *testing.T) {
	rules := filepath.Join(t.TempDir(), "nature0.json")
	if err := os.WriteFile(rules, []byte(`{"rules": [{"name": "nature", "value": 0}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	row, terrain, out := natureDayRow(t, 4320, rules)
	trees, ok := intAt(t, row, "trees")
	if !ok || trees <= 0 || trees > terrain["tree"] {
		t.Errorf("nature 0: day row trees %d (present %v), want 0 < trees <= the map's %d", trees, ok, terrain["tree"])
	}
	// with the rule off nothing is planted, harvested as roots, housed or
	// gathered — the counters stay zero, the row still carries them.
	for _, key := range []string{"saplings", "roots", "henhouses", "hens", "eggs"} {
		if n, ok := intAt(t, row, key); !ok || n != 0 {
			t.Errorf("nature 0: %q is %d (present %v), want a 0", key, n, ok)
		}
	}
	if !natureDayLine.MatchString(out) {
		t.Errorf("nature 0: the run printed no day line with the nature counts:\n%s", out)
	}
}

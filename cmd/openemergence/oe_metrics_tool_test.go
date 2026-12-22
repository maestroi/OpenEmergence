package main

// TestOeMetricsTool pins the `tools/oe-metrics METRICS.json` ledger decode
// (PLAN's tool item): per-day stock food/wood/stone/fish, births, deaths with
// causes, the jobs map and houses; run totals; and the supply-vs-demand row at
// hunger +1/tick / EatRelief 30 (144 ticks a day). Expected numbers are computed
// by hand from the fixture below, not from the tool's own output.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fixture: day 0 pop 20, stock food 20, eat 62 → demand ceil(20*144/30)=96,
// supply 62 (baseline day). day 1 pop 19, stock food 24, eat 60 → demand
// ceil(19*144/30)=92, supply (24-20)+60=64. Totals supply 126 vs demand 188.
const oeMetricsFixture = `{
  "terrain": {"grass": 1},
  "days": [
    {"day": 0, "population": 20, "food": 97,
     "actions": {"eat": 62, "gather": 4},
     "buildings": {"house": 0, "storehouse": 1, "open_sites": 0},
     "births": 0,
     "stock": {"food": 20, "wood": 10, "stone": 0, "fish": 0},
     "deaths": [],
     "jobs": {"woodcutter": 0, "quarrier": 0, "fisher": 3, "farmer": 0, "builder": 0, "hauler": 0, "none": 17}},
    {"day": 1, "population": 19, "food": 90,
     "actions": {"eat": 60, "gather": 5},
     "buildings": {"house": 0, "storehouse": 1, "open_sites": 0},
     "births": 1,
     "stock": {"food": 24, "wood": 10, "stone": 0, "fish": 0},
     "deaths": [{"name": "Tomas", "cause": "starved"}],
     "jobs": {"woodcutter": 0, "quarrier": 0, "fisher": 2, "farmer": 4, "builder": 0, "hauler": 0, "none": 13}}
  ],
  "sources": {}, "classes": {},
  "asks": {"decision": 0, "plan": 0, "total": 0, "per_day": 0}
}`

func runOeMetrics(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("../../tools/oe-metrics", args...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestOeMetricsTool(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "m.json")
	if err := os.WriteFile(path, []byte(oeMetricsFixture), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runOeMetrics(t, path)
	if err != nil {
		t.Fatalf("tools/oe-metrics failed: %v\n%s", err, out)
	}
	want := []string{
		"food", "births", // the item check's greps
		"day 0:", "day 1:",
		"pop 20", "pop 19",
		"20/10/0/0", "24/10/0/0", // stock food/wood/stone/fish
		"deaths Tomas:starved",            // deaths with cause
		"fisher:3", "farmer:4", "none:17", // jobs map
		"houses 0",
		"births 1",
		"totals:",                  // run totals row
		"supply 62 vs demand 96",   // day 0 ledger
		"supply 64 vs demand 92",   // day 1 ledger
		"supply 126 vs demand 188", // run-total ledger
	}
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("output missing %q:\n%s", w, out)
		}
	}
	// Non-zero exits: missing file, malformed file, no argument.
	if out, err := runOeMetrics(t, filepath.Join(dir, "nope.json")); err == nil {
		t.Errorf("missing file must exit non-zero:\n%s", out)
	}
	bad := filepath.Join(dir, "bad.json")
	os.WriteFile(bad, []byte("{not json"), 0o644)
	if out, err := runOeMetrics(t, bad); err == nil {
		t.Errorf("malformed file must exit non-zero:\n%s", out)
	}
	if out, err := runOeMetrics(t); err == nil {
		t.Errorf("no argument must exit non-zero:\n%s", out)
	}
}

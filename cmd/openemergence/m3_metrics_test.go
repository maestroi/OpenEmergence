package main

// m3_metrics_test.go — M3 (GOAL.md outcome 3): `run --seed N --ticks 0
// --metrics m.json` reports the terrain counts. Reference: GOAL's 64x64 map
// (4096 tiles) and the seed's own world (sim.NewWorld(1).Tiles()) — never
// this build's metrics output.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"openemergence/internal/sim"
)

func TestM3MetricsReportsTerrainCounts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.json")
	if _, code := captureRun(t, "--seed", "1", "--ticks", "0", "--metrics", path); code != 0 {
		t.Fatalf("run --seed 1 --ticks 0 --metrics: exit %d", code)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read metrics: %v", err)
	}
	var doc struct {
		Terrain map[string]int `json:"terrain"`
		Days    []any          `json:"days"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("metrics JSON: %v", err)
	}
	if len(doc.Terrain) == 0 {
		t.Fatalf("metrics JSON has no terrain counts: %s", b)
	}
	// The counts must be the seed 1 world's real tile kinds.
	want := map[string]int{"grass": 0, "tree": 0, "water": 0}
	for _, tl := range sim.NewWorld(1).Tiles() {
		switch tl {
		case sim.Tree:
			want["tree"]++
		case sim.Water:
			want["water"]++
		default:
			want["grass"]++
		}
	}
	for k, v := range want {
		if doc.Terrain[k] != v {
			t.Fatalf("terrain %s: metrics %d, seed-1 world %d", k, doc.Terrain[k], v)
		}
	}
	if total := doc.Terrain["grass"] + doc.Terrain["tree"] + doc.Terrain["water"]; total != 64*64 {
		t.Fatalf("terrain counts sum to %d, want 4096 (GOAL's 64x64 map)", total)
	}
}

package main

// g7_metrics_file_test.go — goal-7 M6 (PLAN M6): the metrics file carries
// the stage name and the stone brought into the store each day ("The metrics
// get what is missing for this: the stage and the stone brought in each
// day").

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"openemergence/internal/sim"
)

func TestMetricsFileCarriesStageAndStoneIn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.json")
	stats := []sim.DayStat{
		{Day: 0, Population: 20, Stage: "wooden camp", StoneIn: 5},
		{Day: 1, Population: 21, Stage: "stone village", StoneIn: 0},
	}
	if err := writeMetrics(path, 64, stats, 2, nil, nil, nil, 0, 0, false); err != nil {
		t.Fatal(err)
	}
	doc, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		Days []struct {
			Day     int    `json:"day"`
			Stage   string `json:"stage"`
			StoneIn int    `json:"stone_in"`
		} `json:"days"`
	}
	if err := json.Unmarshal(doc, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Days) != 2 {
		t.Fatalf("the file carries %d day rows, want 2", len(out.Days))
	}
	if out.Days[0].Stage != "wooden camp" || out.Days[0].StoneIn != 5 {
		t.Errorf("day 0: stage %q stone_in %d, want %q and 5", out.Days[0].Stage, out.Days[0].StoneIn, "wooden camp")
	}
	if out.Days[1].Stage != "stone village" || out.Days[1].StoneIn != 0 {
		t.Errorf("day 1: stage %q stone_in %d, want %q and 0", out.Days[1].Stage, out.Days[1].StoneIn, "stone village")
	}
}

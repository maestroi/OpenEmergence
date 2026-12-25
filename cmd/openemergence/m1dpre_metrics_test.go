package main

// M1d-pre Economy (GOAL outcome 1, PLAN metrics contract): `run --metrics`
// day rows carry the village columns — `stock:{food,wood,stone,fish}` (the
// storehouse stock — the birth threshold's source and the M1d-pre check's
// `.days[-1].stock.food`), `deaths:[{name,cause}]` and
// `jobs:{woodcutter,quarrier,fisher,farmer,builder,hauler,none}` — so the
// report covers the storehouse, not only the map's berries. The values are
// checked against the world's own surfaces (VillageStock, Deaths, jobs),
// never a recorded output.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestMetricsVillageColumns(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	for i := 0; i < sim.DayTicks; i++ { // one game day: day 0 freezes, day 1 begins
		w.Tick()
	}
	stock := w.VillageStock()
	path := filepath.Join(t.TempDir(), "m.json")
	ac := w.AskCounts()
	if err := writeMetrics(path, w.Size(), w.DayStats(), gameDays(w.TickCount()), w.TerrainCounts(), w.SourceCounts(), w.Classes(), ac["decision"], ac["plan"], w.AdminTouched()); err != nil {
		t.Fatalf("writeMetrics: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading metrics: %v", err)
	}
	var doc struct {
		Days []struct {
			Day        int            `json:"day"`
			Population int            `json:"population"`
			Stock      map[string]int `json:"stock"`
			Deaths     []struct {
				Name  string `json:"name"`
				Cause string `json:"cause"`
			} `json:"deaths"`
			Jobs map[string]int `json:"jobs"`
		} `json:"days"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("metrics JSON: %v", err)
	}
	if len(doc.Days) != 2 {
		// Re-recorded for the G6M1 fix: at tick 144 day 0 is frozen and day 1
		// has begun (its midnight turn ran), so the report carries the day
		// under way too — the last row is the world's final state. The
		// village-column checks below stay on the frozen day-0 row.
		t.Fatalf("one game day must freeze one row and carry the day begun, got %d", len(doc.Days))
	}
	d := doc.Days[0]
	for _, k := range []string{"food", "wood", "stone", "fish"} {
		if _, ok := d.Stock[k]; !ok {
			t.Errorf("day row stock lacks %q (GOAL outcome 1: the storehouse stock)", k)
		}
	}
	if d.Stock["food"] != stock.Food || d.Stock["wood"] != stock.Wood ||
		d.Stock["stone"] != stock.Stone || d.Stock["fish"] != stock.Fish {
		t.Errorf("metrics stock %v, want the storehouse %v", d.Stock, stock)
	}
	for _, k := range []string{"woodcutter", "quarrier", "fisher", "farmer", "builder", "hauler", "none"} {
		if _, ok := d.Jobs[k]; !ok {
			t.Errorf("day row jobs lacks %q (GOAL outcome 1: villagers per job)", k)
		}
	}
	total := 0
	for _, n := range d.Jobs {
		total += n
	}
	if total != d.Population {
		t.Errorf("jobs total %d != population %d", total, d.Population)
	}
	if d.Deaths == nil {
		t.Error("day row must carry a deaths array (GOAL outcome 1: deaths with their cause)")
	}
}

package main

// Metrics JSON I/O for `run --metrics FILE` (GOAL.md L16, PLAN contract:
// {terrain:{tile-kind counts}, days:[{day, population, food, actions{eight
// keys}}]}). cmd owns the file I/O; sim computes the rows (World.DayStats)
// and the terrain counts (World.TerrainCounts).

import (
	"encoding/json"
	"os"

	"openemergence/internal/sim"
)

type dayJSON struct {
	Day        int            `json:"day"`
	Population int            `json:"population"`
	Food       int            `json:"food"`
	Actions    map[string]int `json:"actions"`
}

// writeMetrics serialises the terrain counts, the per-game-day rows and the
// decision source counts (M5, GOAL outcome 5: "the metrics count model, stub
// and fallback decisions") to path as JSON.
func writeMetrics(path string, stats []sim.DayStat, terrain map[string]int, sources map[string]int) error {
	doc := struct {
		Terrain map[string]int `json:"terrain"`
		Days    []dayJSON      `json:"days"`
		Sources map[string]int `json:"sources"`
	}{Terrain: terrain, Days: make([]dayJSON, 0, len(stats)), Sources: sources}
	for _, s := range stats {
		doc.Days = append(doc.Days, dayJSON{
			Day: s.Day, Population: s.Population, Food: s.Food, Actions: s.Actions,
		})
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

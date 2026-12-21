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
	// Buildings counts the finished buildings per kind and the open sites at
	// the day's end (goal-4 M1c, PLAN metrics contract).
	Buildings map[string]int `json:"buildings"`
	// Births counts the children born in the game day (goal-4 M1d, GOAL
	// "Families and births": the day rows carry them).
	Births int `json:"births"`
}

// writeMetrics serialises the terrain counts, the per-game-day rows, the
// decision source counts (M5, GOAL outcome 5: "the metrics count model, stub
// and fallback decisions") and — M1a (PLAN metrics contract) — the four
// action classes (GOAL outcome 2) and the asks (GOAL outcome 1: decision and
// plan asks, their total and per_day = total / game days). cmd owns the file
// I/O; sim computes the rows and the counts.
func writeMetrics(path string, stats []sim.DayStat, terrain map[string]int, sources map[string]int, classes map[string]int, askDecision, askPlan int) error {
	total := askDecision + askPlan
	perDay := 0.0
	if len(stats) > 0 {
		perDay = float64(total) / float64(len(stats))
	}
	doc := struct {
		Terrain map[string]int `json:"terrain"`
		Days    []dayJSON      `json:"days"`
		Sources map[string]int `json:"sources"`
		Classes map[string]int `json:"classes"`
		Asks    struct {
			Decision int     `json:"decision"`
			Plan     int     `json:"plan"`
			Total    int     `json:"total"`
			PerDay   float64 `json:"per_day"`
		} `json:"asks"`
	}{
		Terrain: terrain, Days: make([]dayJSON, 0, len(stats)), Sources: sources,
		Classes: classes,
	}
	doc.Asks.Decision = askDecision
	doc.Asks.Plan = askPlan
	doc.Asks.Total = total
	doc.Asks.PerDay = perDay
	for _, s := range stats {
		doc.Days = append(doc.Days, dayJSON{
			Day: s.Day, Population: s.Population, Food: s.Food, Actions: s.Actions,
			Buildings: s.Buildings, Births: s.Births,
		})
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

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
	// Stock is the storehouse stock at the day's end (goal-4 M1d-pre, GOAL
	// outcome 1: the day rows carry the storehouse stock, not only the map's
	// berries in Food).
	Stock struct {
		Food  int `json:"food"`
		Wood  int `json:"wood"`
		Stone int `json:"stone"`
		Fish  int `json:"fish"`
	} `json:"stock"`
	// Tools is the number of tools in store at the day's end (goal-7 M3,
	// PLAN M3: the metrics have them per day).
	Tools int `json:"tools"`
	// Stage is the village's stage name and StoneIn the stone brought into
	// the store that day (goal-7 M6, GOAL outcome 1).
	Stage   string `json:"stage"`
	StoneIn int    `json:"stone_in"`
	// Deaths lists the day's deaths with their cause (GOAL outcome 1).
	Deaths []struct {
		Name  string `json:"name"`
		Cause string `json:"cause"`
		Age   int    `json:"age,omitempty"` // in days, with the rule years
	} `json:"deaths"`
	// Jobs counts the living villagers per job at the day's end (GOAL
	// outcome 1: every job name, so a row never omits one).
	Jobs map[string]int `json:"jobs"`
	// goal-8 M6 (PLAN M6): the metrics have, per day, the standing trees,
	// the saplings planted, the roots harvested, the henhouses, the hens and
	// the eggs gathered.
	Trees     int `json:"trees"`
	Saplings  int `json:"saplings"`
	Roots     int `json:"roots"`
	Henhouses int `json:"henhouses"`
	Hens      int `json:"hens"`
	Eggs      int `json:"eggs"`
	// Walked is every square walked that day; Layout is the rule `layout`.
	Walked int `json:"walked"`
	Layout int `json:"layout"`
	// goal-9 M9 (PLAN M9): the fires that ended in the day — `day` the one
	// each began on, 0-based like the row's own — and the wells standing and
	// the people who know how to build one (0 until M11 and M12). All three
	// are omitempty, so a row without a fire keeps its old shape.
	Fires   []fireJSON `json:"fires,omitempty"`
	Wells   int        `json:"wells,omitempty"`
	Knowers int        `json:"knowers,omitempty"`
	// goal-9 M16 (PLAN M16): the ruins standing at the day's end and the age
	// in days of the oldest one, omitempty like the wells and knowers.
	Ruins      int `json:"ruins,omitempty"`
	OldestRuin int `json:"oldest_ruin,omitempty"`
	// With the rule years: the season of that day, the days of food in store,
	// and how many are children, too old for children, and couples.
	*yearsRow
}

// fireJSON is one fire in a metrics row (goal-9 M9): the building it struck
// and where, its cause, how long it burned, what it lost, who died and how
// many people carried water on it.
type fireJSON struct {
	Day      int      `json:"day"`
	Building string   `json:"building"`
	X        int      `json:"x"`
	Y        int      `json:"y"`
	Cause    string   `json:"cause"`
	Ticks    int      `json:"ticks"`
	Lost     []string `json:"lost,omitempty"`
	Goods    int      `json:"goods,omitempty"`
	Died     []string `json:"died,omitempty"`
	Fought   int      `json:"fought,omitempty"`
}

type yearsRow struct {
	Season   string  `json:"season"`
	Year     int     `json:"year"`
	FoodDays float64 `json:"food_days"`
	Children int     `json:"children"`
	Old      int     `json:"old"`
	Couples  int     `json:"couples"`
}

// gameDays counts the game days a run has elapsed: every completed day, plus
// the day under way (a partial day counts as one, a world stopped exactly at
// a boundary counts the day just begun). It equals the metrics row count the
// G6M1 fix predates, so `asks.per_day` keeps its old meaning — total over the
// days the run covered, never diluted by a day whose ticks have not run.
func gameDays(tick int) int { return (tick + sim.DayTicks - 1) / sim.DayTicks }

// writeMetrics serialises the terrain counts, the per-game-day rows, the
// decision source counts (M5, GOAL outcome 5: "the metrics count model, stub
// and fallback decisions") and — M1a (PLAN metrics contract) — the four
// action classes (GOAL outcome 2) and the asks (GOAL outcome 1: decision and
// plan asks, their total and per_day = total / game days elapsed). cmd owns
// the file I/O; sim computes the rows and the counts.
func writeMetrics(path string, mapSize int, stats []sim.DayStat, days int, terrain map[string]int, sources map[string]int, classes map[string]int, askDecision, askPlan int, adminTouched bool) error {
	total := askDecision + askPlan
	perDay := 0.0
	if days > 0 {
		perDay = float64(total) / float64(days)
	}
	doc := struct {
		MapSize int            `json:"map_size"` // squares on a side
		Terrain map[string]int `json:"terrain"`
		Days    []dayJSON      `json:"days"`
		Sources map[string]int `json:"sources"`
		Classes map[string]int `json:"classes"`
		// AdminTouched marks a world an admin touched (goal-5 M2c, GOAL
		// "Facts about the target": a world touched by an admin is marked
		// in its metrics, and compare never uses such a world).
		AdminTouched bool `json:"admin_touched"`
		Asks         struct {
			Decision int     `json:"decision"`
			Plan     int     `json:"plan"`
			Total    int     `json:"total"`
			PerDay   float64 `json:"per_day"`
		} `json:"asks"`
		// Walked is the average over all days of the squares a person walks.
		Walked float64 `json:"walked_per_person_day"`
	}{
		MapSize: mapSize, Terrain: terrain, Days: make([]dayJSON, 0, len(stats)), Sources: sources,
		Classes: classes, AdminTouched: adminTouched,
	}
	doc.Asks.Decision = askDecision
	doc.Asks.Plan = askPlan
	doc.Asks.Total = total
	doc.Asks.PerDay = perDay
	walked, people := 0, 0
	for i, s := range stats {
		if i < days { // not a day that has only begun
			walked, people = walked+s.Walked, people+s.Population
		}
		dj := dayJSON{
			Day: s.Day, Population: s.Population, Food: s.Food, Actions: s.Actions,
			Buildings: s.Buildings, Births: s.Births, Walked: s.Walked, Layout: s.Layout,
		}
		dj.Stock.Food = s.Stock.Food
		dj.Stock.Wood = s.Stock.Wood
		dj.Stock.Stone = s.Stock.Stone
		dj.Stock.Fish = s.Stock.Fish
		dj.Tools = s.Tools
		dj.Stage = s.Stage
		dj.StoneIn = s.StoneIn
		dj.Jobs = s.Jobs
		dj.Trees, dj.Saplings, dj.Roots = s.Trees, s.Saplings, s.Roots
		dj.Henhouses, dj.Hens, dj.Eggs = s.Henhouses, s.Hens, s.Eggs
		for _, f := range s.Fires { // goal-9 M9: `day` the one it began on
			dj.Fires = append(dj.Fires, fireJSON{
				Day: (f.Start - 1) / sim.DayTicks, Building: f.Building, X: f.X, Y: f.Y,
				Cause: f.Cause, Ticks: f.End - f.Start, Lost: f.Lost, Goods: f.Goods,
				Died: f.Died, Fought: f.Fought,
			})
		}
		dj.Wells, dj.Knowers = s.Wells, s.Knowers
		dj.Ruins, dj.OldestRuin = s.Ruins, s.OldestRuin // goal-9 M16
		dj.Deaths = []struct {
			Name  string `json:"name"`
			Cause string `json:"cause"`
			Age   int    `json:"age,omitempty"`
		}{}
		for _, d := range s.Deaths {
			dj.Deaths = append(dj.Deaths, struct {
				Name  string `json:"name"`
				Cause string `json:"cause"`
				Age   int    `json:"age,omitempty"`
			}{Name: d.Name, Cause: d.Cause, Age: d.Age})
		}
		if s.Season.Name != "" {
			dj.yearsRow = &yearsRow{s.Season.Name, s.Season.Year, float64(s.FoodDays) / 10, s.Children, s.Old, s.Couples}
		}
		doc.Days = append(doc.Days, dj)
	}
	if people > 0 {
		doc.Walked = float64(walked) / float64(people)
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

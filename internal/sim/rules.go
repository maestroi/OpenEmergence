package sim

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Rule is one game number of the registry (goal-5 M2a, GOAL "Rules"): its
// name, unit, default and allowed range, the current value and whether the
// value was changed from the default. The defaults mirror the engine's
// compile-time constants (sim.go, village.go) so a fresh world behaves
// exactly as before.
type Rule struct {
	Name    string `json:"name"`
	Unit    string `json:"unit"`
	Default int    `json:"default"`
	Min     int    `json:"min"`
	Max     int    `json:"max"`
	Value   int    `json:"value"`
	Changed bool   `json:"changed"`
}

// Ruleset holds the registry. A mutex guards the edits: the panel edits
// while the pacing loop ticks the world (the world mutex also covers
// serve's use). The rules never grow or reorder, so byName indexes the
// slice once, and vals is an immutable snapshot of the values that Get
// reads without the lock — an edit swaps a fresh snapshot in.
type Ruleset struct {
	mu     sync.Mutex
	rules  []Rule
	byName map[string]int
	vals   atomic.Pointer[[]int]
}

// republish swaps in a fresh values snapshot after an edit under mu.
func (rs *Ruleset) republish() {
	vals := make([]int, len(rs.rules))
	for i := range rs.rules {
		vals[i] = rs.rules[i].Value
	}
	rs.vals.Store(&vals)
}

// defaultRuleTable is the registry's stock list — every game number the
// engine reads through World.Rule, in feed order.
var defaultRuleTable = []Rule{
	{Name: "carry_cap", Unit: "items", Default: CarryCap, Min: 1, Max: 50},
	{Name: "storehouse_cap", Unit: "items per storehouse", Default: StorehouseCap, Min: 10, Max: 1000},
	{Name: "chop_work", Unit: "ticks", Default: ChopWork, Min: 1, Max: 20},
	{Name: "chop_wood", Unit: "wood", Default: ChopWood, Min: 1, Max: 10},
	{Name: "stump_regrow_days", Unit: "game days", Default: StumpRegrowDays, Min: 1, Max: 10},
	{Name: "quarry_work", Unit: "ticks", Default: QuarryWork, Min: 1, Max: 30},
	{Name: "fish_work", Unit: "ticks", Default: FishWork, Min: 1, Max: 30},
	{Name: "fish_work_hut", Unit: "ticks", Default: FishWorkHut, Min: 1, Max: 20},
	{Name: "eat_relief", Unit: "hunger", Default: EatRelief, Min: 5, Max: 100},
	{Name: "hunger_per_tick", Unit: "hunger per tick", Default: HungerPerTick, Min: 0, Max: 5},
	{Name: "berry_regrow_ticks", Unit: "ticks per berry per bush", Default: BushRegrowEvery, Min: 6, Max: 144},
	{Name: "harvest_food", Unit: "food per ripe tile", Default: HarvestFood, Min: 1, Max: 10},
	{Name: "starting_stock", Unit: "food in store at start", Default: StartingStock, Min: 0, Max: 1000},
	{Name: "energy_routine_at", Unit: "energy", Default: EnergyRoutineAt, Min: 1, Max: 60},
	{Name: "bed_energy_per_tick", Unit: "energy per tick", Default: BedEnergyPerTick, Min: 1, Max: 10},
	{Name: "outside_energy_per_tick", Unit: "energy per tick", Default: OutsideEnergyPerTick, Min: 1, Max: 10},
	{Name: "house_beds", Unit: "beds", Default: HouseBeds, Min: 1, Max: 8},
	{Name: "catch_fish", Unit: "fish per catch", Default: 2, Min: 0, Max: 10},
	// Shifts (shift.go): 1 lets villagers choose a job for the day and carry
	// it out by themselves. The rules after it only count while it is 1.
	// T3a: a new world without a rules file lives by the jobs system's
	// defaults — the values in rules/thriving.json (shifts 1 on).
	{Name: "shifts", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "evening_at", Unit: "tick of the day", Default: 102, Min: 60, Max: 131},
	{Name: "material_share", Unit: "% of the store for wood and stone", Default: 40, Min: 10, Max: 90},
	{Name: "child_days", Unit: "game days", Default: 80, Min: 1, Max: 200},
	{Name: "birth_gap_days", Unit: "game days per couple", Default: 10, Min: 1, Max: 60},
	{Name: "birth_reserve", Unit: "food, tenths of a day", Default: 20, Min: 0, Max: 100},
	// Layout (layout.go): 1 makes buildings block walking, wears paths and
	// puts a new building where it saves the most walking. The rules after it
	// only count while it is 1.
	{Name: "layout", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "path_speed", Unit: "% of the speed on grass", Default: 120, Min: 100, Max: 300},
	{Name: "path_steps", Unit: "steps that wear a path", Default: 30, Min: 1, Max: 200},
	{Name: "path_fade", Unit: "steps a path loses a day", Default: 5, Min: 0, Max: 100},
	// Evolve (evolve.go): 1 lets a village grow from a wooden camp to a stone
	// village, upgrade its buildings and take them down. It needs `shifts` and
	// `layout`. `rebuild` lets it move buildings to a better spot as well; that
	// saves walking on big maps, but on a map of 64 not often enough to be on.
	{Name: "evolve", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "rebuild", Unit: "0 off, 1 on", Default: 0, Min: 0, Max: 1},
	// Years (years.go): 1 gives the year its seasons and people an age. It
	// needs `shifts`. The rules after it only count while it is 1.
	{Name: "years", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "life_days", Unit: "game days, 0 nobody ages", Default: 320, Min: 0, Max: 1000},
	{Name: "winter_days", Unit: "game days, 0 no winter", Default: 10, Min: 0, Max: 20},
	{Name: "winter_fish", Unit: "times the work for a fish in winter", Default: 15, Min: 1, Max: 50},
	{Name: "choosy_days", Unit: "game days alone before asking less of a partner", Default: 5, Min: 1, Max: 60},
	{Name: "crowd_places", Unit: "places left below which births slow down", Default: 30, Min: 0, Max: 60},
	// Town (town.go): 1 lets the village dig a quarry pit when the loose rocks
	// it can reach run low, become a town and make tools. The rules after it
	// only count while it is 1. M5: 1 in a new world; a save from before the
	// rule loads with 0 (laterRules, preChangeRuleDefaults).
	{Name: "town", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "pit_work", Unit: "ticks", Default: 10, Min: 1, Max: 100},
	{Name: "pit_at", Unit: "stone in loose rocks", Default: 20, Min: 0, Max: 1000},
	{Name: "tool_wood", Unit: "wood per tool", Default: 2, Min: 1, Max: 20},
	{Name: "tool_stone", Unit: "stone per tool", Default: 1, Min: 0, Max: 20},
	{Name: "tool_work", Unit: "ticks", Default: 12, Min: 1, Max: 100},
	{Name: "tool_uses", Unit: "uses per tool", Default: 60, Min: 1, Max: 1000},
	{Name: "tool_speed", Unit: "% faster", Default: 50, Min: 0, Max: 100},
	// Nature (nature.go): 1 lets the forest live — a felled tree's stump grows
	// back slowly (tree_days) and only near standing trees. The rules after it
	// only count while it is 1. M5: 1 in a new world; a save from before the
	// rule loads with 0 (laterRules, preChangeRuleDefaults).
	{Name: "nature", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "tree_days", Unit: "game days", Default: 4, Min: 1, Max: 60},
	// goal-8 M2: woodcutters plant where they felled — a sapling is a tree in
	// sapling_days, plant_work ticks plant it, and below plant_below% of the
	// tree squares standing they do.
	{Name: "sapling_days", Unit: "game days", Default: 4, Min: 1, Max: 60},
	{Name: "plant_work", Unit: "ticks", Default: 3, Min: 1, Max: 20},
	{Name: "plant_below", Unit: "% standing", Default: 70, Min: 0, Max: 100},
	// goal-8 M3: a square planted with rootsNow() holds roots, and a ripe
	// root tile gives root_food instead of harvest_food.
	{Name: "root_food", Unit: "food per ripe root tile", Default: 2, Min: 1, Max: 10},
	// goal-8 M4: the henhouse — hens eat hen_feed food per 10 hens a day, lay
	// hen_eggs eggs a day, gain a hen every hen_days up to hen_max, and a
	// slaughtered one gives hen_meat food. The rules only count while nature is 1.
	{Name: "hen_feed", Unit: "food per 10 hens a day", Default: 5, Min: 1, Max: 50},
	{Name: "hen_eggs", Unit: "eggs per hen a day", Default: 1, Min: 0, Max: 10},
	{Name: "hen_days", Unit: "game days per new hen", Default: 3, Min: 1, Max: 60},
	{Name: "hen_max", Unit: "hens in one henhouse", Default: 8, Min: 0, Max: 40},
	{Name: "hen_meat", Unit: "food per slaughtered hen", Default: 2, Min: 0, Max: 20},
	// People (people.go): 1 gives everybody stats, experience and a favourite
	// job. It needs `shifts`. The rules after it only count while it is 1.
	{Name: "people", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "stat_speed", Unit: "% faster per point of the stat a job needs", Default: 2, Min: 0, Max: 10},
	{Name: "level_speed", Unit: "% faster per level in a job", Default: 8, Min: 0, Max: 20},
	{Name: "level_work", Unit: "ticks of work for level 1, 4 times that for level 2, 9 for level 3", Default: 150, Min: 10, Max: 2000},
	{Name: "teach_work", Unit: "ticks of work a child learns a day per level of its teacher", Default: 8, Min: 0, Max: 100},
	{Name: "quiet_places", Unit: "places kept empty per point of charisma below 6", Default: 7, Min: 0, Max: 20},
	// Disasters (fire.go): `disasters` counts all disasters together — 0 off,
	// 1 calm, 2 normal, 3 harsh — and `fire` switches this one kind. The rules
	// after it only count while disastersOn(). A new world runs at 2 (M14,
	// GOAL "The rules"); a save from before the rule loads with 0 (laterRules,
	// preChangeRuleDefaults), and rules/thriving.json names no disasters.
	{Name: "disasters", Unit: "0 off, 1 calm, 2 normal, 3 harsh", Default: 2, Min: 0, Max: 3},
	{Name: "fire", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "fire_burn", Unit: "ticks until a building burns down", Default: 72, Min: 10, Max: 1000},
	{Name: "fire_buckets", Unit: "buckets of water a fire needs", Default: 12, Min: 1, Max: 200},
	{Name: "fire_near", Unit: "squares a helper answers from a burning building", Default: 20, Min: 1, Max: 64},
	{Name: "fire_chance", Unit: "shares of the level's chance per 1000 days", Default: 40, Min: 0, Max: 1000},
	{Name: "fire_safe_days", Unit: "days a village is safe from its own fires", Default: 20, Min: 0, Max: 400},
	{Name: "fire_spread", Unit: "% a near building catches from a burning one", Default: 40, Min: 0, Max: 100},
	{Name: "ruin_days", Unit: "days a ruin stands before it is offered to be cleared", Default: 3, Min: 0, Max: 40},
	{Name: "fire_deaths", Unit: "% of the level's deaths a fire is deadly with", Default: 12, Min: 0, Max: 100},
	{Name: "idea_chance", Unit: "shares of 1000 per point of intelligence a carrier thinks of the well", Default: 10, Min: 0, Max: 1000},
	{Name: "well_people", Unit: "people per well the village wants", Default: 20, Min: 1, Max: 200},
	{Name: "well_growth", Unit: "% extra growth a field square near a well gets outside winter", Default: 25, Min: 0, Max: 100},
	// Tidy (tidy.go): 1 keeps graves in a yard, new fields in one block, and
	// planted squares slower to walk. 1 in a new world; a save from before
	// the rule loads with 0 (laterRules, preChangeRuleDefaults).
	{Name: "tidy", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "crop_cost", Unit: "walk cost of a planted square", Default: 250, Min: 150, Max: 400},
	// Writing (writing.go): 1 in a new world; a save from before the rule
	// loads with 0 (laterRules, preChangeRuleDefaults). The archive's cost
	// and the writing/reading work count while it is on.
	{Name: "writing", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "archive_wood", Unit: "wood for an archive", Default: 20, Min: 1, Max: 100},
	{Name: "archive_stone", Unit: "stone for an archive", Default: 6, Min: 0, Max: 100},
	{Name: "archive_work", Unit: "ticks to build an archive", Default: 30, Min: 1, Max: 200},
	{Name: "writing_work", Unit: "ticks to write or read a book", Default: 72, Min: 1, Max: 200},
	{Name: "writing_wood", Unit: "wood for a book", Default: 1, Min: 0, Max: 10},
	// Land (land.go): 1 makes crops grow faster on good soil, a pit give more on
	// stony ground, and the farms one piece of farmland. It needs `layout` and
	// `tidy`. 1 in a new world; a save from before the rule loads with 0.
	{Name: "land", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "soil_growth", Unit: "% extra growth of a field square on good soil outside winter", Default: 50, Min: 0, Max: 200},
	{Name: "stony_gain", Unit: "% more stone from a quarry pit on stony ground", Default: 50, Min: 0, Max: 200},
	// Sizes (sizes.go): 1 gives every new building the size of what it is, and
	// jobs the places that what stands has work for. It needs `land`. 1 in a new
	// world; a save from before the rule loads with 0.
	{Name: "sizes", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	// Care (care.go): 1 makes children and the old cost something. It needs
	// `years` and `people`. 1 in a new world; a save from before the rule loads
	// with 0, and with the shorter lives of that time (layout.go shortLives).
	{Name: "care", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "care_time", Unit: "% of somebody's work that a small child takes", Default: 40, Min: 0, Max: 100},
	{Name: "care_food", Unit: "food in store a birth takes, tenths of a day, with a small child for every worker", Default: 100, Min: 0, Max: 500},
	{Name: "old_work", Unit: "% of the work that an old person still does", Default: 50, Min: 10, Max: 100},
	// Real names (village.go): 1 gives children common first names, unique
	// among the living while names last. 1 in a new world; a save from
	// before the rule loads with 0 (laterRules, preChangeRuleDefaults).
	{Name: "real_names", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	// Go home (shift.go): 1 sends a villager with a standing house to its
	// front door at night or on low energy instead of sleeping where it
	// stands. 1 in a new world; a save from before the rule loads with 0
	// (laterRules, preChangeRuleDefaults).
	{Name: "go_home", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	// School (school.go): 1 in a new world; a save from before the rule
	// loads with 0 (laterRules, preChangeRuleDefaults). It counts only
	// while `writing` and `care` do. The rules after it only count while
	// it is on.
	{Name: "school", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "school_home_days", Unit: "days at home to learn to write", Default: 30, Min: 1, Max: 200},
	{Name: "school_idea_days", Unit: "days after the first workshop before somebody thinks of writing", Default: 40, Min: 0, Max: 400},
	{Name: "school_wood", Unit: "wood for a school", Default: 24, Min: 1, Max: 100},
	{Name: "school_stone", Unit: "stone for a school", Default: 10, Min: 0, Max: 100},
	{Name: "school_work", Unit: "ticks to build a school", Default: 40, Min: 1, Max: 200},
	{Name: "school_mornings", Unit: "mornings at school to learn to write", Default: 10, Min: 1, Max: 100},
	{Name: "school_morning_days", Unit: "days at home one morning at school counts for", Default: 3, Min: 1, Max: 10},
	{Name: "school_children", Unit: "children a village needs before it wants a school", Default: 4, Min: 1, Max: 20},
	// Stone paths (stonepaths.go): 1 in a new world; a save from before the
	// rule loads with 0 (laterRules, preChangeRuleDefaults). It counts only
	// from the stone village stage on, while `layout` and `evolve` do.
	{Name: "stone_paths", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "stone_work", Unit: "ticks to pave one square", Default: 8, Min: 1, Max: 200},
	{Name: "stone_speed", Unit: "% of the speed on grass", Default: 50, Min: 10, Max: 100},
	{Name: "stone_reserve", Unit: "stone kept in store", Default: 60, Min: 0, Max: 1000},
	{Name: "stone_workers", Unit: "people paving at a time", Default: 4, Min: 1, Max: 10},
	// Bridges (bridges.go): 1 in a new world; a save from before the rule
	// loads with 0 (laterRules, preChangeRuleDefaults). It counts only
	// from the stone village stage on, while `layout` and `evolve` do,
	// and goes before stone paths.
	{Name: "bridges", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "bridge_max", Unit: "squares long, at most", Default: 4, Min: 1, Max: 8},
	{Name: "bridge_wood", Unit: "wood per square", Default: 1, Min: 1, Max: 10},
	{Name: "bridge_stone", Unit: "stone per square", Default: 1, Min: 0, Max: 10},
	{Name: "bridge_work", Unit: "ticks to build one square", Default: 12, Min: 1, Max: 100},
	{Name: "bridge_min_saved", Unit: "steps saved, at least", Default: 100, Min: 1, Max: 1000},
	{Name: "bridge_wood_reserve", Unit: "wood kept in store", Default: 20, Min: 0, Max: 1000},
	{Name: "bridge_workers", Unit: "people building at a time", Default: 3, Min: 1, Max: 10},
	{Name: "bridge_gap", Unit: "squares between two bridges", Default: 6, Min: 0, Max: 32},
	{Name: "bridge_max_total", Unit: "bridges in all", Default: 3, Min: 0, Max: 20},
	// Spread day (spread.go): 1 in a new world; a save from before the rule
	// loads with 0 (laterRules, preChangeRuleDefaults). Counts only while
	// `shifts` does. Each person wakes, eats, works and goes to bed a few
	// ticks before or after the old hour, by spread_max ticks at most.
	{Name: "spread_day", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "spread_max", Unit: "ticks each way, at most", Default: 9, Min: 0, Max: 36},
	// Day talk (daytalk.go): 1 in a new world; a save from before the rule
	// loads with 0 (laterRules, preChangeRuleDefaults). The rules after it
	// only count while it is on.
	{Name: "day_talk", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "day_talk_per_day", Unit: "conversations a person begins a day, at most", Default: 2, Min: 0, Max: 10},
	{Name: "day_talk_near", Unit: "squares, at most", Default: 3, Min: 1, Max: 6},
	{Name: "day_talk_gap", Unit: "ticks between two day talks of one person", Default: 6, Min: 1, Max: 144},
	{Name: "day_talk_ticks", Unit: "ticks a day talk lasts", Default: 3, Min: 1, Max: 6},
	// Reactions (react.go): births, deaths and burned buildings, under
	// `day_talk` — they only count while it is on. At most react_max close
	// people hear of one, and it stays on their minds react_days days; a
	// visitor stands with the others react_ticks ticks.
	{Name: "react_max", Unit: "people who hear of a birth, death or fire, at most", Default: 6, Min: 1, Max: 12},
	{Name: "react_days", Unit: "days a birth, death or fire stays on a person's mind", Default: 3, Min: 1, Max: 10},
	{Name: "react_ticks", Unit: "ticks a visitor stands with the others", Default: 6, Min: 1, Max: 24},
	// Own plans (ownplans.go): 1 in a new world; a save from before the
	// rule loads with 0 (laterRules, preChangeRuleDefaults). A grown-up
	// without a plan is asked about one, at most once in own_plans_gap
	// days; a plan is given up after own_plans_days without reaching it.
	// Two homes at most own_plans_near squares apart count as "near" for
	// the "live near" kind.
	{Name: "own_plans", Unit: "0 off, 1 on", Default: 1, Min: 0, Max: 1},
	{Name: "own_plans_days", Unit: "game days before a plan is given up", Default: 20, Min: 1, Max: 60},
	{Name: "own_plans_gap", Unit: "game days between two plan asks", Default: 10, Min: 3, Max: 30},
	{Name: "own_plans_near", Unit: "squares, at most, for two homes to count as near", Default: 6, Min: 1, Max: 12},
}

// NewRuleset returns the registry at its defaults, nothing marked changed.
func NewRuleset() *Ruleset {
	rs := &Ruleset{rules: make([]Rule, len(defaultRuleTable)), byName: make(map[string]int, len(defaultRuleTable))}
	for i, r := range defaultRuleTable {
		rs.rules[i] = r
		rs.rules[i].Value = r.Default
		rs.byName[r.Name] = i
	}
	rs.republish()
	return rs
}

// List returns a copy of every rule, for the admin panel's registry view.
func (rs *Ruleset) List() []Rule {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	out := make([]Rule, len(rs.rules))
	copy(out, rs.rules)
	return out
}

// Get reports one rule's current value, lock-free: the snapshot is
// immutable and the index is built once.
func (rs *Ruleset) Get(name string) (int, bool) {
	i, ok := rs.byName[name]
	if !ok {
		return 0, false
	}
	return (*rs.vals.Load())[i], true
}

// Set changes one rule while the village runs; the new value counts from
// the next tick (GOAL "Facts about the target"). An unknown name or a value
// outside the rule's range is refused with a message naming the rule and its
// bound (PLAN's admin API contract).
func (rs *Ruleset) Set(name string, value int) error {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	for i := range rs.rules {
		if rs.rules[i].Name != name {
			continue
		}
		if value < rs.rules[i].Min || value > rs.rules[i].Max {
			return fmt.Errorf("rule %s: value %d outside %d..%d", name, value, rs.rules[i].Min, rs.rules[i].Max)
		}
		rs.rules[i].Value = value
		rs.rules[i].Changed = value != rs.rules[i].Default
		rs.republish()
		return nil
	}
	return fmt.Errorf("unknown rule %s", name)
}

// setPlain sets one rule's value the way the world's own rules do, without
// the admin mark — T3b: the load plumbing gives a pre-change world its saved
// rules (its defaults then, not an admin change now).
func (rs *Ruleset) setPlain(name string, value int) error {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	for i := range rs.rules {
		if rs.rules[i].Name != name {
			continue
		}
		if value < rs.rules[i].Min || value > rs.rules[i].Max {
			return fmt.Errorf("rule %s: value %d outside %d..%d", name, value, rs.rules[i].Min, rs.rules[i].Max)
		}
		rs.rules[i].Value = value
		rs.rules[i].Changed = value != rs.rules[i].Default
		rs.republish()
		return nil
	}
	return fmt.Errorf("unknown rule %s", name)
}

// Reset puts every rule back to its default and clears the changed marks —
// the admin panel's one reset button.
func (rs *Ruleset) Reset() {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	for i := range rs.rules {
		rs.rules[i].Value = rs.rules[i].Default
		rs.rules[i].Changed = false
	}
	rs.republish()
}

// Rules returns the world's registry, building the default one on first use
// (a world loaded from a save without rules keeps the stock defaults).
func (w *World) Rules() *Ruleset {
	if w.rules == nil {
		w.rules = NewRuleset()
	}
	return w.rules
}

// Rule reads one game number's current value — the engine reads its numbers
// through here so a panel edit counts from the next tick. An unknown name
// falls back to 0; callers only pass registry names.
func (w *World) Rule(name string) int {
	if v, ok := w.Rules().Get(name); ok {
		return v
	}
	return 0
}

// The on/off rules the engine asks for the most, by their place in the table:
// looking them up by name was a quarter of a village's computing time.
var (
	ruleShifts       = ruleIndex("shifts")
	ruleLayout       = ruleIndex("layout")
	ruleEvolve       = ruleIndex("evolve")
	ruleYears        = ruleIndex("years")
	rulePeople       = ruleIndex("people")
	ruleCare         = ruleIndex("care")
	ruleLife         = ruleIndex("life_days")
	ruleChildDays    = ruleIndex("child_days")
	ruleEatRelief    = ruleIndex("eat_relief")
	ruleHungerTick   = ruleIndex("hunger_per_tick")
	ruleEnergyAt     = ruleIndex("energy_routine_at")
	rulePathSpeed    = ruleIndex("path_speed")
	rulePathSteps    = ruleIndex("path_steps")
	ruleStoneSpeed   = ruleIndex("stone_speed")
	ruleCropCost     = ruleIndex("crop_cost")
	ruleTidy         = ruleIndex("tidy")
	ruleWriting      = ruleIndex("writing")
	ruleGoHome       = ruleIndex("go_home")
	ruleSchool       = ruleIndex("school")
	ruleStonePaths   = ruleIndex("stone_paths")
	ruleBridges      = ruleIndex("bridges")
	ruleSpreadDay    = ruleIndex("spread_day")
	ruleSpreadMax    = ruleIndex("spread_max")
	ruleDayTalk      = ruleIndex("day_talk")
	ruleDayTalkMax   = ruleIndex("day_talk_per_day")
	ruleDayTalkNear  = ruleIndex("day_talk_near")
	ruleDayTalkGap   = ruleIndex("day_talk_gap")
	ruleDayTalkLen   = ruleIndex("day_talk_ticks")
	ruleReactMax     = ruleIndex("react_max")
	ruleReactDays    = ruleIndex("react_days")
	ruleReactTicks   = ruleIndex("react_ticks")
	ruleOwnPlans     = ruleIndex("own_plans")
	ruleOwnPlansDay  = ruleIndex("own_plans_days")
	ruleOwnPlansGap  = ruleIndex("own_plans_gap")
	ruleOwnPlansNear = ruleIndex("own_plans_near")
)

func ruleIndex(name string) int {
	for i, r := range defaultRuleTable {
		if r.Name == name {
			return i
		}
	}
	panic("no rule " + name)
}

// ruleAt is Rule by one of the places above.
func (w *World) ruleAt(i int) int { return (*w.Rules().vals.Load())[i] }

// LogAdmin appends one admin feed line — every panel action appears in the
// feed (`admin: …`, GOAL "How a person uses it") so a watcher can tell it
// from the village's own work.
func (w *World) LogAdmin(action, reason string) {
	w.pushFeed(Event{Tick: w.tick, Villager: "admin", Action: action, Reason: reason})
}

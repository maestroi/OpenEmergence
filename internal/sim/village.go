package sim

import (
	"fmt"
	"hash/fnv"
	"slices"
	"strconv"
	"strings"
)

// Goal-4 village state (GOAL.md "How a person uses it" / "Storehouse" /
// "Buildings"): the stock world starts with one finished storehouse beside
// the farm field holding 20 food + 10 wood and no houses; villagers start
// with no job and sleep outside. The village rides the save document and the
// state hash (GOAL "Conventions"), so replay stays exact.

// The stock world's storehouse stock (GOAL.md "How a person uses it"; M3-pre:
// the food column is the registry's starting_stock, GOAL L37 "starting stock").
const (
	StorehouseWood = 10 // the stock storehouse starts holding 10 wood
)

// Village is the village's shared storehouse stock (GOAL "Storehouse"): the
// items the village holds together. The village's capacity is the sum of its
// storehouses (M1b pins the deposit rules); the stock is what remains. The
// save document carries it as-is (a pre-storehouse document reads zero).
type Village struct {
	Food  int `json:"food"`
	Wood  int `json:"wood"`
	Stone int `json:"stone"`
	Fish  int `json:"fish"`
	// Tools is the number of tools in store (goal-7 M3, GOAL "Tools"): they
	// take no room. Saved with omitempty, so a town-0 world's save stays as it
	// was (M5: hashTown covers them).
	Tools int `json:"tools,omitempty"`
}

// Building is one village building (GOAL "Buildings"): its kind (house,
// storehouse, fishing_hut, farm_plot), the anchor tile of its footprint
// (2×2; a farm plot 4×2), and whether it is finished. An unfinished building
// is an open construction site: WoodNeed/StoneNeed are the materials still
// to deliver and Work the build ticks banked (M1c).
type Building struct {
	Sized               bool // sizes.go: built under the rule sizes, with the footprint of sizedSpecs
	Corner              int  // sizes.go: 1 + the corner of its block a farmhouse stands in, 0 before it has a field
	Kind                string
	X, Y                int
	Done                bool
	WoodNeed, StoneNeed int    // materials a site still needs (0 on a finished building)
	Work                int    // work ticks banked on a site (GOAL: build adds 1 a tick)
	Dug                 int    // town.go: quarry ticks banked at a finished pit; every pit_work gives 1 stone
	Hens, Eggs          int    // henhouse.go: the hens that live there and the eggs lying ready (goal-8 M4)
	Books               []Book // writing.go: the books kept in an archive, one per subject
	WriterBuilt         bool   // writing.go: somebody who can write has built on this archive site
	Burn                int    // fire.go: ticks alight — 0 not burning, up to 6 smoke, then flames; fire_burn ruins it
	Wet                 int    // fire.go: buckets of water the fire still needs (fire_buckets at the start)
	Ruined              int    // fire.go: the tick it burned down, 0 for never

	Why string // layout.go: why it stands there, in one short line

	// evolve.go
	Level int    // the stage it was built up to: 1 is a stone house, 0 the first version
	Task  string // what is being done to it besides building it new: "upgrade", "demolish", "move"
	Moved int    // the tick a move brought it here, 0 for never
}

// Goal-4 M1c building numbers (GOAL "Buildings" table and rules).
const (
	HouseBeds            = 4  // a house sleeps 4
	BedEnergyPerTick     = 4  // a bed restores 4 energy a tick…
	OutsideEnergyPerTick = 3  // …instead of 3 sleeping outside
	SiteCap              = 2  // at most 2 sites are open at once
	BuildStorehouseRange = 12 // a building's nearest tile is ≤12 tiles from a storehouse
	PlotFieldTiles       = 8  // a farm plot adds 8 field tiles next to it
)

// buildingSpec is one building kind's cost and footprint.
type buildingSpec struct{ wood, stone, work, fw, fh int }

var buildingSpecs = map[string]buildingSpec{
	"house":       {10, 4, 12, 2, 2},
	"storehouse":  {15, 6, 20, 2, 2},
	"fishing_hut": {8, 0, 10, 2, 2},
	"farm_plot":   {4, 0, 6, 4, 2},
	"quarry_pit":  {12, 0, 16, 2, 2},  // goal-7: costs only wood (GOAL "Quarry pit")
	"workshop":    {20, 10, 30, 2, 2}, // goal-7: the town's workshop (GOAL "Workshop")
	"henhouse":    {14, 2, 18, 2, 2},  // goal-8: the hens live here (GOAL "Henhouse")
	"well":        {4, 10, 24, 2, 2},  // goal-9 M11: the village's water (GOAL "The well")
	"archive":     {20, 6, 30, 2, 2},  // writing: the archive (GOAL "The archive"); the rules archive_* override the cost of new sites
	"school":      {24, 10, 40, 4, 3}, // school: the school (GOAL "The school"); the rules school_* override the cost of new sites
}

// specFor is the cost of a new site of kind: the archive's and the school's
// from their rules, every other kind's from buildingSpecs.
func (w *World) specFor(kind string) buildingSpec {
	if kind == "archive" {
		return buildingSpec{w.Rule("archive_wood"), w.Rule("archive_stone"), w.Rule("archive_work"), 2, 2}
	}
	if kind == "school" {
		return buildingSpec{w.Rule("school_wood"), w.Rule("school_stone"), w.Rule("school_work"), 4, 3}
	}
	if s, ok := sizedSpecs[kind]; ok && w.sizesOn() {
		return s
	}
	return buildingSpecs[kind]
}

// stage is a step in the life of a village (evolve.go): what it takes to get
// there and what the village can build from then on. A later stage is a new entry
// here, with the cost of its buildings in buildingSpecs.
type stage struct {
	name         string
	people, food int // living people, and food in store in tenths of a day
	wood, stone  int // in store
	builds       []wish
	upgrades     map[string]upgrade // by kind: what an older building becomes
}

// wish is a building a stage allows. The village wants as many as it says;
// 0 leaves that to lacks(). It may clear buildings of the kinds in over away.
type wish struct {
	kind string
	want int
	over []string
}

// upgrade is what a building becomes, on the same squares, and what it takes.
type upgrade struct {
	name              string
	wood, stone, work int
	beds, sleep       int // more than the first version has: beds, energy a tick
	couples           int // that live there, each with its children
	hold              int // % more goods than the first version holds
}

// Every stage after the first also asks for a home for everybody.
var stages = []stage{
	{
		name:   "wooden camp",
		builds: []wish{{kind: "farm_plot"}, {kind: "storehouse"}, {kind: "house"}, {kind: "fishing_hut"}, {kind: "quarry_pit"}},
	},
	{
		name: "stone village", people: 50, food: 30, wood: 60, stone: 40,
		builds: []wish{{kind: "henhouse", want: 2}}, // goal-8 M4: the hens belong to the village
		upgrades: map[string]upgrade{
			"house":      {name: "stone house", wood: 6, stone: 5, work: 24, beds: 5, sleep: 2, couples: 2},
			"storehouse": {name: "big storehouse", wood: 12, stone: 6, work: 30, hold: 50},
		},
	},
	{
		name: "town", people: 45, food: 40, wood: 100, stone: 60,
		builds: []wish{{kind: "workshop", want: 1}},
	},
}

// BuildingSpec reports a kind's costs (wood, stone, work ticks); ok is false
// for an unknown kind.
func BuildingSpec(kind string) (wood, stone, work int, ok bool) {
	s, ok := buildingSpecs[kind]
	return s.wood, s.stone, s.work, ok
}

// BuildingSpan reports a kind's footprint in tiles; ok is false for an
// unknown kind.
func BuildingSpan(kind string) (w, h int, ok bool) {
	s, ok := buildingSpecs[kind]
	return s.fw, s.fh, ok
}

// parsePropose parses a propose decision's target "kind,x,y" (GOAL: a
// proposal carries the building type, the tile and a reason).
func parsePropose(s string) (string, int, int, bool) {
	kind, rest, found := strings.Cut(s, ",")
	if !found {
		return "", 0, 0, false
	}
	xs, ys, found := strings.Cut(rest, ",")
	if !found {
		return "", 0, 0, false
	}
	x, err1 := strconv.Atoi(xs)
	y, err2 := strconv.Atoi(ys)
	if err1 != nil || err2 != nil {
		return "", 0, 0, false
	}
	if _, ok := buildingSpecs[kind]; !ok {
		return "", 0, 0, false
	}
	return kind, x, y, true
}

// JobNames is GOAL "Jobs"' job names in the metrics order ("none" included —
// naming none is the villager's choice). The metrics day rows carry one count
// per name, so a row never omits a job.
var JobNames = []string{"woodcutter", "quarrier", "fisher", "farmer", "forager", "builder", "hauler", "toolmaker", "teacher", "none"}

// validJob reports whether name is one of GOAL "Jobs"' job names ("none"
// included — naming none is the villager's choice).
func validJob(name string) bool {
	switch name {
	case "woodcutter", "quarrier", "fisher", "farmer", "builder", "hauler", "none":
		return true
	}
	return false
}

// VillageStock reports the storehouse stock (GOAL "Storehouse").
func (w *World) VillageStock() Village { return w.village }

// VillageCapacity is how much all finished storehouses hold together.
func (w *World) VillageCapacity() int { return w.villageCapacity() }

// Buildings lists the village's buildings in creation order.
func (w *World) Buildings() []Building { return append([]Building(nil), w.buildings...) }

// placeStorehouse carves the stock world's one storehouse beside the field
// (GOAL.md "How a person uses it"): a 2×2 grass block touching the field,
// its footprint clear of water, trees, bushes and the field itself. The
// block closest to the field in row-major order wins; if the field's margin
// holds none, the first clear block on the whole map does (row-major). The
// building is a finished storehouse holding StartingStock food and
// StorehouseWood wood.
func (w *World) placeStorehouse() {
	x0, y0 := FieldX0+w.margin(), FieldY0+w.margin()
	x1, y1 := x0+w.fieldSize-1, y0+w.fieldSize-1
	// footprint reports whether the 2×2 block at (x,y) is buildable grass:
	// every tile grass, off the field and off the bushes.
	footprint := func(x, y int) bool {
		for dy := 0; dy < 2; dy++ {
			for dx := 0; dx < 2; dx++ {
				tx, ty := x+dx, y+dy
				if tx < 0 || ty < 0 || tx >= w.size || ty >= w.size {
					return false
				}
				i := ty*w.size + tx
				if w.tiles[i] != Grass || w.isField(i) || w.isBush(i) {
					return false
				}
			}
		}
		return true
	}
	// clear reports whether the block also stays clear of water, trees and
	// bushes around it (GOAL "Buildings": buildings touch none of them — the
	// field is the one thing a building may touch).
	clear := func(x, y int) bool {
		for dy := -1; dy <= 2; dy++ {
			for dx := -1; dx <= 2; dx++ {
				tx, ty := x+dx, y+dy
				if tx < 0 || ty < 0 || tx >= w.size || ty >= w.size {
					return false
				}
				i := ty*w.size + tx
				if w.tiles[i] != Grass || w.isBush(i) {
					return false
				}
			}
		}
		return true
	}
	// beside reports whether a footprint tile is orthogonally adjacent to a
	// field tile.
	beside := func(x, y int) bool {
		for dy := 0; dy < 2; dy++ {
			for dx := 0; dx < 2; dx++ {
				tx, ty := x+dx, y+dy
				for _, n := range [4][2]int{{tx - 1, ty}, {tx + 1, ty}, {tx, ty - 1}, {tx, ty + 1}} {
					if n[0] >= x0 && n[0] <= x1 && n[1] >= y0 && n[1] <= y1 {
						return true
					}
				}
			}
		}
		return false
	}
	// Pass 1: a clear block beside the field, row-major around its margin.
	for y := y0 - 2; y <= y1+1; y++ {
		for x := x0 - 2; x <= x1+1; x++ {
			if footprint(x, y) && clear(x, y) && beside(x, y) {
				w.addStorehouse(x, y)
				return
			}
		}
	}
	// Pass 2: the field's margin, clear block (no adjacency requirement).
	for y := y0 - 2; y <= y1+1; y++ {
		for x := x0 - 2; x <= x1+1; x++ {
			if footprint(x, y) && clear(x, y) {
				w.addStorehouse(x, y)
				return
			}
		}
	}
	// Pass 3: the whole map, row-major (a defensive fallback).
	for y := 0; y < w.size-1; y++ {
		for x := 0; x < w.size-1; x++ {
			if footprint(x, y) {
				w.addStorehouse(x, y)
				return
			}
		}
	}
	// No clear block anywhere: record the storehouse at the field's corner
	// anyway — buildings carry no tile, so the world stays valid.
	w.addStorehouse(x1, y1)
}

// addStorehouse records one finished storehouse and seeds the village stock
// with the GOAL numbers (the starting_stock rule's food + 10 wood).
func (w *World) addStorehouse(x, y int) {
	w.buildings = append(w.buildings, Building{Kind: "storehouse", X: x, Y: y, Done: true})
	w.village.Food += w.Rule("starting_stock")
	w.village.Wood += StorehouseWood
}

// openSites lists the indices of the village's unfinished buildings — the
// open construction sites (GOAL "Buildings": at most SiteCap at once).
func (w *World) openSites() []int {
	var out []int
	var tasks []int
	for i, b := range w.buildings {
		if b.Task == "ruin" { // goal-9 M1: a ruin is no site; M7 offers it to be cleared
			continue
		} else if b.Task != "" {
			tasks = append(tasks, i)
		} else if !b.Done {
			out = append(out, i)
		}
	}
	if len(tasks) > 0 && !w.short() { // work on what stands already waits for a new building, and for food
		out = append(out, tasks...)
	}
	if r := w.offeredRuin(); r >= 0 { // goal-9 M7: the oldest ruin, last and one at a time
		out = append(out, r)
	}
	return out
}

// offeredRuin is the index of the oldest ruin the village may clear now, -1
// when none: from ruin_days days after Ruined, while evolveOn() and not
// short() (goal-9 M7). With evolve 0 the ruins just stay.
func (w *World) offeredRuin() int {
	if !w.evolveOn() || w.short() {
		return -1
	}
	best, bestAt := -1, 0
	for i, b := range w.buildings {
		if b.Task != "ruin" || w.tick < b.Ruined+w.Rule("ruin_days")*DayTicks {
			continue
		}
		if best < 0 || b.Ruined < bestAt || b.Ruined == bestAt && i < best {
			best, bestAt = i, b.Ruined
		}
	}
	return best
}

// siteAdjacentTo reports the index of the open site the villager on tile i
// stands orthogonally next to, -1 when there is none (deliver and build work
// from there).
func (w *World) siteAdjacentTo(i int) int {
	x, y := i%w.size, i/w.size
	offered := w.offeredRuin() // goal-9 M7: only the offered ruin is a site
	for bi, b := range w.buildings {
		if b.Done && b.Task == "" {
			continue
		}
		if b.Task == "ruin" && bi != offered { // goal-9 M1: nobody builds beside a ruin
			continue
		}
		fw, fh := b.Span()
		for _, d := range dirs {
			nx, ny := x+d[0], y+d[1]
			if nx >= b.X && nx < b.X+fw && ny >= b.Y && ny < b.Y+fh {
				return bi
			}
		}
	}
	return -1
}

// clearFootprint reports whether the kind's footprint at (x,y) stands on
// clear grass: every footprint tile grass, off the field, bush, rock and
// stump, and the one-tile ring around it free of water, trees, bushes, rocks,
// stumps and other buildings (GOAL "Buildings": not touching them; the field
// is the one thing a building may touch).
func (w *World) clearFootprint(kind string, x, y int) bool {
	fw, fh, ok := w.newSpan(kind)
	if !ok {
		return false
	}
	for dy := -1; dy <= fh; dy++ {
		for dx := -1; dx <= fw; dx++ {
			tx, ty := x+dx, y+dy
			if tx < 0 || ty < 0 || tx >= w.size || ty >= w.size {
				return false
			}
			i := ty*w.size + tx
			if w.tiles[i] != Grass || w.isBush(i) {
				return false
			}
			if _, rock := w.rockAt[i]; rock {
				return false
			}
			if w.isStump(i) {
				return false
			}
			if dx >= 0 && dx < fw && dy >= 0 && dy < fh {
				if w.isField(i) || w.landOn() && w.plotFieldAt(tx, ty) { // isField knows only the field of the first day
					return false
				}
			}
			if w.tidyOn() && w.inGraveyard(tx, ty) {
				return false
			}
		}
	}
	farms := kind == "farm_plot" && w.landOn()
	for i := range w.buildings { // no copies: asked for every square of the map
		b := &w.buildings[i]
		bw, bh := b.Span()
		if b.X <= x+fw && b.X+bw >= x && b.Y <= y+fh && b.Y+bh >= y {
			if farms && b.Kind == kind && !(b.X < x+fw && b.X+bw > x && b.Y < y+fh && b.Y+bh > y) {
				continue // land.go: farms stand side by side
			}
			return false
		}
	}
	return true
}

// buildDist is the smallest Manhattan distance between the kind's footprint
// at (x,y) and any finished storehouse's footprint (GOAL "Buildings": the
// nearest tile at most BuildStorehouseRange tiles from a storehouse).
func (w *World) buildDist(kind string, x, y int) int {
	fw, fh, ok := w.newSpan(kind)
	if !ok {
		return 1 << 30
	}
	best := 1 << 30
	for i := range w.buildings {
		if b := &w.buildings[i]; b.Kind == "storehouse" && b.Done {
			best = min(best, max(0, b.X-x-fw+1, x-b.X)+max(0, b.Y-y-fh+1, y-b.Y))
		}
	}
	return best
}

// proposeReason reports why a proposal for kind at (x,y) must be refused —
// "" when it may open a site (GOAL "Buildings": the placement rules, each
// with its reason).
func (w *World) proposeReason(kind string, x, y int) string {
	_, _, _, ok := BuildingSpec(kind)
	if !ok {
		return "unknown building kind"
	}
	if kind == "well" && !w.allowed(kind) { // goal-9 M11: the well's own refusal
		return "nobody knows how to build a well"
	}
	if kind == "archive" && !w.allowed(kind) { // writing: the archive's own refusal
		if !w.writingOn() || w.stage < 2 {
			return "a " + stages[w.stage].name + " cannot build that yet"
		}
		return "nobody living can write"
	}
	if kind == "school" && !w.allowed(kind) { // school: the school's own refusal
		switch {
		case !w.schoolOn():
			return "the school is off"
		case !w.anyCanWrite():
			return "nobody living can write"
		case func() bool { _, ok := w.archive(); return !ok }():
			return "no archive stands"
		case slices.ContainsFunc(w.buildings, func(b Building) bool { return b.Kind == "school" && b.Task != "ruin" }):
			return "a school already stands"
		default:
			return "too few children for a school"
		}
	}
	if !w.allowed(kind) {
		return "a " + stages[w.stage].name + " cannot build that yet"
	}
	open := 0
	for _, b := range w.buildings {
		if !b.Done && b.Task == "" {
			open++
		}
	}
	if open >= SiteCap {
		return "two sites are already open"
	}
	if !w.clearFootprint(kind, x, y) {
		return "not on clear grass, touching water, trees, rock or a building"
	}
	if w.buildDist(kind, x, y) > BuildStorehouseRange {
		return "far from the storehouse"
	}
	if w.layoutOn() && w.cutsOff(kind, x, y) {
		return "it would block a door or cut somebody off"
	}
	spec := w.specFor(kind)
	if w.village.Wood < spec.wood || w.village.Stone < spec.stone {
		return "the village lacks the materials"
	}
	return ""
}

// firstBuildTile returns the tile where kind may open a site closest to the
// storehouse (row-major on ties), -1,-1 when none does — the village builds
// at its centre, where the hauls are short (the stub's proposal target).
func (w *World) firstBuildTile(kind string) (int, int) {
	fw, fh, ok := w.newSpan(kind)
	if !ok {
		return -1, -1
	}
	// what proposeReason asks of the village is the same for every tile; a
	// ruin is outside the SiteCap count (goal-9 M7: it stops no new site)
	open := 0
	for _, b := range w.buildings {
		if !b.Done && b.Task == "" {
			open++
		}
	}
	if sp := w.specFor(kind); open >= SiteCap || w.village.Wood < sp.wood || w.village.Stone < sp.stone {
		return -1, -1
	}
	if w.layoutOn() {
		return w.bestSpot(kind)
	}
	if w.tidyOn() && kind == "farm_plot" {
		return w.neatPlotSpot()
	}
	bestX, bestY, bestDist := -1, -1, BuildStorehouseRange+1
	for y := 0; y <= w.size-fh; y++ {
		for x := 0; x <= w.size-fw; x++ {
			if d := w.buildDist(kind, x, y); d < bestDist && w.clearFootprint(kind, x, y) {
				bestX, bestY, bestDist = x, y, d
			}
		}
	}
	return bestX, bestY
}

// waterDistMap returns the BFS distance to the nearest water tile for every
// tile (the shore-side placement helper; computed lazily — water never
// changes, and the map is never saved).
func (w *World) waterDistMap() []int {
	if w.wdist != nil {
		return w.wdist
	}
	dist := make([]int, w.size*w.size)
	for i := range dist {
		dist[i] = -1
	}
	q := make([]int, 0, w.size*w.size)
	for j, t := range w.tiles {
		if t == Water {
			dist[j] = 0
			q = append(q, j)
		}
	}
	for len(q) > 0 {
		j := q[0]
		q = q[1:]
		x, y := j%w.size, j/w.size
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := x+d[0], y+d[1]
			if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
				continue
			}
			k := ny*w.size + nx
			if dist[k] < 0 {
				dist[k] = dist[j] + 1
				q = append(q, k)
			}
		}
	}
	w.wdist = dist
	return dist
}

// firstBuildTileShore returns the legal tile for kind whose footprint sits
// closest to water (the M1 chain's shore-side placement: a storehouse within
// BuildStorehouseRange of the water the hut scales, GOAL L36/L37/L40).
func (w *World) firstBuildTileShore(kind string) (int, int) {
	fw, fh, ok := w.newSpan(kind)
	if !ok {
		return -1, -1
	}
	if w.layoutOn() {
		return w.firstBuildTile(kind)
	}
	dist := w.waterDistMap()
	bestX, bestY, bestD := -1, -1, 1<<30
	for y := 0; y <= w.size-fh; y++ {
		for x := 0; x <= w.size-fw; x++ {
			if w.proposeReason(kind, x, y) != "" {
				continue
			}
			d := 1 << 30
			for dy := 0; dy < fh; dy++ {
				for dx := 0; dx < fw; dx++ {
					if v := dist[(y+dy)*w.size+(x+dx)]; v >= 0 && v < d {
						d = v
					}
				}
			}
			if d < bestD {
				bestX, bestY, bestD = x, y, d
			}
		}
	}
	return bestX, bestY
}

// assignBeds gives the finished building's beds to the villagers who sleep
// outside, first by ID (GOAL "Buildings": families first arrives with M5's
// families — no family exists yet, so the order is the spawn order).
func (w *World) assignBeds(bi int) {
	n := 0
	for i := range w.villagers {
		if n >= w.Rule("house_beds") {
			return
		}
		v := &w.villagers[i]
		if !v.Dead && v.Home < 0 {
			v.Home = bi
			n++
		}
	}
}

// Goal-4 M1d birth numbers (GOAL "Families and births").
const (
	BirthScoreMin        = 50 // each adult scores the other 50 or more
	BirthFoodPerVillager = 2  // the storehouse holds at least 2 food per villager
	BirthCooldownDays    = 3  // at most once every 3 game days per house
	ChildGrowDays        = 4  // a child becomes an adult after 4 game days
	PopulationCap        = 60 // the population can't pass 60
)

// Births reports the children born so far (GOAL "Families and births"; the
// village panel and the metrics count them).
func (w *World) Births() int { return w.births }

// houseBedUsage counts the beds a house's adults occupy: a couple (each
// scoring the other at BirthScoreMin or more) shares one bed, every other
// adult takes one, and children sleep outside (M5 gives house beds to
// sleep-outside villagers, families first). A finished house hands all
// HouseBeds beds out (M1c), so this sharing is the only reading under which
// GOAL's "sharing a house with a free bed" can ever hold.
func (w *World) houseBedUsage(bi int) int {
	var occ []int
	for i := range w.villagers {
		v := &w.villagers[i]
		if !v.Dead && !v.IsChild && v.Home == bi {
			occ = append(occ, i)
		}
	}
	used, paired := 0, make(map[int]bool)
	for _, i := range occ {
		if paired[i] {
			continue
		}
		used++
		for _, j := range occ {
			if j <= i || paired[j] {
				continue
			}
			if w.Relation(i, j) >= BirthScoreMin && w.Relation(j, i) >= BirthScoreMin {
				paired[i], paired[j] = true, true // the couple shares the bed i already took
				break
			}
		}
	}
	return used
}

// dayTurnVillage runs the village's day-turn rules: children grow into
// adults, and houses whose couple qualifies birth a child (GOAL "Families and
// births" — the rules, each pinned by TestBirths). It reports the birth feed
// events (Tick prints them).
func (w *World) dayTurnVillage() []Event {
	var events []Event
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.IsChild && !v.Dead && w.tick-v.bornTick >= ChildGrowDays*DayTicks {
			v.IsChild = false // an adult after 4 game days (its job is named in M2)
		}
	}
	if w.Survivors() >= PopulationCap {
		return events // the population can't pass 60
	}
	// M1 economy rework, GOAL "Fish": a fish eases hunger like a berry — the
	// storehouse's food is food+fish, so a deposited fish counts toward the
	// birth rule.
	if w.village.Food+w.village.Fish < BirthFoodPerVillager*w.Survivors() {
		return events // the storehouse holds at least 2 food per villager
	}
	for bi, b := range w.buildings {
		if b.Kind != "house" || !b.Done {
			continue
		}
		if last, ok := w.birthCooldown[bi]; ok && w.tick-last < BirthCooldownDays*DayTicks {
			continue // at most once every 3 game days per house
		}
		if w.houseBedUsage(bi) >= w.Rule("house_beds") {
			continue // no free bed
		}
		pa, pb := -1, -1
		var adults []int
		for i := range w.villagers {
			v := &w.villagers[i]
			if !v.Dead && !v.IsChild && v.Home == bi {
				adults = append(adults, i)
			}
		}
		for x := 0; x < len(adults) && pb < 0; x++ {
			for y := x + 1; y < len(adults); y++ {
				if w.Relation(adults[x], adults[y]) >= BirthScoreMin && w.Relation(adults[y], adults[x]) >= BirthScoreMin {
					pa, pb = adults[x], adults[y]
					break
				}
			}
		}
		if pb >= 0 {
			events = append(events, w.birth(bi, pa, pb))
		}
	}
	return events
}

// birth records a child of the pair (i, j) in house bi: a seed name and
// personality, sleeping outside, never working (GOAL "Families and births").
// It returns the birth's feed event.
func (w *World) birth(bi, i, j int) Event {
	name := w.childName()
	personality := personalityFor(w.seed, name)
	parents := &w.villagers[i]
	kids := &w.villagers[j]
	child := w.settle(Villager{
		Name: name, Personality: personality,
		X: parents.X, Y: parents.Y,
		Hunger: 20, Energy: 80, Health: 100, Carry: 0,
		Action: "idle", Job: "none", Home: -1, // a child sleeps outside (M5 beds)
		IsChild: true, bornTick: w.tick, from: [2]string{parents.Name, kids.Name},
	})
	w.births++
	w.birthDay++
	w.birthCooldown[bi] = w.tick
	ev := Event{
		Tick: w.tick, Villager: name, Action: "birth", Source: "",
		Reason: fmt.Sprintf("%s and %s have a child: %s", parents.Name, kids.Name, name),
	}
	w.pushFeed(ev)
	w.noteBirth(bi, i, j, child) // react.go: the close people hear of it
	return ev
}

// childName picks a child's first name: with real_names on, a common name
// unique among everybody still in the list, living and dead alike — a name
// shared with a grave would make name-keyed lookups (decisions, plans,
// Focus) pick the wrong person. A name frees up only when clearGraves
// takes the grave away, so the pool still lasts for hundreds of births.
// Otherwise the old seed name.
func (w *World) childName() string {
	if w.Rule("real_names") == 1 {
		taken := map[string]bool{}
		for _, v := range w.villagers {
			if v.Name != "" {
				taken[v.Name] = true
			}
		}
		if name, ok := pickRealName(w.seed, w.births, taken); ok {
			return name
		}
	}
	return birthName(w.seed, w.births, w.taken())
}

// realNames are common first names in the founders' style.
var realNames = []string{
	"Mira", "Tomas", "Ana", "Kiran", "Bea", "Oskar", "Nila", "Remy", "Juno", "Pia",
	"Luna", "Isla", "Dina", "Rosa", "Ada", "Hugo", "Kaya", "Eero", "Otto", "Nils",
	"Elin", "Sven", "Freya", "Lars", "Ingrid", "Bjorn", "Astrid", "Emil", "Sofia", "Noah",
	"Elias", "Maja", "Albin", "Selma", "Viktor", "Hanna", "Olle", "Liv", "Axel", "Elsa",
	"Filip", "Emma", "Gustav", "Alice", "Hjalmar", "Sigrid", "Rune", "Tove", "Mats", "Karin",
	"Per", "Anna", "Johan", "Maria", "Anders", "Eva", "Lars-Erik", "Birgitta", "Sten", "Gun",
	"Torsten", "Inger", "Bo", "Ulla", "Jan", "Margit", "Kjell", "Barbro", "Sune", "Rut",
	"Gunnar", "Maj", "Rolf", "Kristina", "Lennart", "Susanne", "Christer", "Anita", "Mikael", "Yvonne",
	"Peter", "Monica", "Lena", "Stefan", "Katarina", "Jesper", "Helena", "Martin", "Anna-Lena", "Daniel",
	"Carina", "Andreas", "Marcus", "Johanna", "Tobias", "Emelie", "Simon", "Josefin", "Elinor", "Oscar",
	"Alma", "Leo", "Saga", "Vincent", "Erik", "Molly", "Agnes", "Oliver", "Arvid", "Majken",
	"Felix", "Clara", "Ebba", "Noel", "Alva", "Isak", "Freja", "Thea", "Lucas", "Wilma",
	"Ebbe", "Viggo",
}

// pickRealName deterministically picks a real name not in living; ok=false
// when every name is taken by a living person.
func pickRealName(seed int64, n int, living map[string]bool) (string, bool) {
	h := fnv.New64a()
	_, _ = fmt.Fprintf(h, "%d:%d", seed, n)
	sum := h.Sum64()
	for attempt := 0; attempt < len(realNames)*4; attempt++ {
		s := sum ^ uint64(attempt)*0x9E3779B97F4A7C15
		if name := realNames[s%uint64(len(realNames))]; !living[name] {
			return name, true
		}
	}
	return "", false
}

// birthName derives a child's name from the seed and the birth count — a pure
// function, so a replay draws the same name without an RNG stream to keep
// (GOAL: "a child has a name and personality from the seed").
func birthName(seed int64, n int, taken map[string]bool) string {
	h := fnv.New64a()
	_, _ = fmt.Fprintf(h, "%d:%d", seed, n)
	sum := h.Sum64()
	for attempt := 0; attempt < 4096; attempt++ {
		s := sum ^ uint64(attempt)*0x9E3779B97F4A7C15
		name := string([]byte{byte('A' + s%26)}) + childSyllables[(s>>8)%uint64(len(childSyllables))] + childSyllables[(s>>20)%uint64(len(childSyllables))]
		if !taken[name] {
			return name
		}
	}
	return fmt.Sprintf("C%d", n+21) // defensive: never reached with a real taken set
}

var childSyllables = []string{"a", "e", "i", "o", "u", "ka", "ke", "li", "lo", "lu", "mi", "mo", "mu", "na", "ni", "no", "nu", "pi", "po", "pu", "ri", "ro", "ru", "sa", "se", "si", "so", "su", "ta", "te", "ti", "to", "tu", "za", "ze", "zi", "zo", "zu", "nia", "rio", "sei", "tuo"}

// addPlotTiles adds the farm plot's 8 field tiles next to its footprint
// (GOAL "Buildings" table: a farm plot gives 8 more field tiles), row-major
// around the plot, grass tiles only.
func (w *World) addPlotTiles(bi int) {
	if w.tidyOn() && w.addNeatPlot(bi) {
		return
	}
	b := w.buildings[bi]
	added := 0
	for y := b.Y - 1; y <= b.Y+2 && added < PlotFieldTiles; y++ {
		for x := b.X - 1; x <= b.X+4 && added < PlotFieldTiles; x++ {
			// ring: orthogonally adjacent to the 4×2 footprint
			inRow := y >= b.Y && y <= b.Y+1
			inCol := x >= b.X && x <= b.X+3
			if !((x == b.X-1 || x == b.X+4) && inRow) && !((y == b.Y-1 || y == b.Y+2) && inCol) {
				continue
			}
			if x < 0 || y < 0 || x >= w.size || y >= w.size {
				continue
			}
			i := y*w.size + x
			if w.tiles[i] != Grass || w.isField(i) || w.isBush(i) {
				continue
			}
			w.field = append(w.field, FieldTile{X: x, Y: y})
			w.fieldGen++
			added++
		}
	}
}

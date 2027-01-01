// Package sim holds the world: map, villagers, needs, actions and the tick
// loop. Pure and deterministic; no network or file I/O.
package sim

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand"
	"slices"
)

const (
	DefaultMapSize = 64
	DayTicks       = 144 // 10 game minutes per tick (GOAL.md L23)
)

// MapSizes are the maps a world can have, by the squares of a side.
var MapSizes = []int{DefaultMapSize, 96, 128}

// CheckMapSize refuses any other size.
func CheckMapSize(n int) error {
	if !slices.Contains(MapSizes, n) {
		return fmt.Errorf("map size %d: must be 64, 96 or 128", n)
	}
	return nil
}

// Tile kinds.
const (
	Grass = iota
	Tree
	Water
)

// GOAL.md numbers (L24-L25).
const (
	BushCount       = 20
	BushCapacity    = 5
	BushRegrowEvery = 24 // one berry per bush per 24 ticks (M3-pre rebalance, GOAL L37)
	CarryCap        = 10 // a villager can carry 10 items
	EatRelief       = 50 // eating lowers hunger by 50 (M3-pre rebalance: 2.9 meals a day, GOAL L37's ≥2)
	HungerPerTick   = 1  // hunger climbs 1 a tick (M3-pre: the registry's hunger_per_tick)
	StartingStock   = 20 // the stock storehouse starts holding 20 food (the GOAL-4 stock world, pinned by the M1a walking-skeleton golden; GOAL L37 may re-default it, but the recorded check keeps 20 — M3-pre guard 2026-12-24)
	HungerEventAt   = 70 // hunger passes 70 -> event
	EnergyEventAt   = 20 // energy drops below 20 -> event
	// M1b-1 (GOAL "Routine"): eating and sleeping happen without the model —
	// eat above hunger 70 with food carried; sleep at night or below energy
	// 15; a nap ends at the next scheduled event (06:00 or the ask that
	// answers it).
	HungerRoutineAt = 70
	EnergyRoutineAt = 15
	EnergyWakeAt    = 30 // a daytime nap ends when energy recovers (GOAL: when a villager wakes)
	HealthHungerAt  = 90 // health falls above hunger 90
	HealthEnergyAt  = 10 // health falls below energy 10
	MaxAsksPerTick  = 3  // bounds action-end/failure ask chains
	// M1b-2 (GOAL "When the model is asked"): the ask rules gate every ask.
	AskSpacingTicks = 6  // never twice within 6 ticks for one villager, except a failed step
	NeedHungerAt    = 90 // hunger above 90 -> a decision
	NeedHealthAt    = 30 // health below 30 with no food carried -> a decision
	PlanStepsMin    = 3  // a day plan carries 3-6 steps (GOAL "Day plan reply")
	PlanStepsMax    = 6
	CropRipeTicks   = 288 // a planted field tile ripens in 288 ticks dry (144
	// while it rains: crops grow twice as fast, L9/L25)
	HarvestFood = 3 // a ripe tile gives 3 food when harvested (M3-pre rebalance, GOAL L37 "crop yield")
	// Goal-4 M1b (GOAL.md "Resources"): the gather work cycles. One work tick
	// is one decided action (chop/quarry/fish); the resource pays when its
	// cycle completes.
	ChopWork         = 4   // 4 ticks of chopping give 2 wood
	ChopWood         = 2   // wood per completed chop cycle
	StumpRegrowDays  = 2   // a stump grows back into a tree after 2 game days
	QuarryWork       = 6   // 6 ticks of quarrying give 1 stone
	RockStonePerTile = 10  // a rock tile holds 10 stone, then becomes grass
	FishWork         = 6   // 6 ticks of fishing give 1 fish
	FishWorkHut      = 4   // 4 ticks within 5 tiles of a fishing hut
	FishingHutRange  = 5   // "within 5 tiles": Chebyshev distance to the hut footprint
	StorehouseCap    = 300 // one storehouse holds 300 items — the village capacity (rules/thriving.json, T3a)
	RockOutcropMin   = 2   // the terrain carries 2–4 rock outcrops…
	RockOutcropMax   = 4
	RockBlobMin      = 6 // …of 6–20 rock tiles (GOAL "Stone")
	RockBlobMax      = 20
)

// The farm field: FieldSize x FieldSize = 16 tiles (GOAL.md L25) at a fixed
// spot near the map's centre, carved out of the terrain. The corner is that of
// the default map; on a bigger one it lies World.margin further.
const (
	FieldSize = 4
	FieldX0   = 30
	FieldY0   = 30
)

// VillagerView is what a Brain sees of one villager.
type VillagerView struct {
	Name   string
	Hunger int
	Energy int
	Health int
	Carry  int
	Night  bool
	X, Y   int
	// AdjacentBush reports a berry bush orthogonally adjacent that holds
	// berries.
	AdjacentBush bool
	// NearestBushX/Y is the nearest reachable tile from which a bush holding
	// berries can be gathered; -1,-1 when none is reachable.
	NearestBushX, NearestBushY int
	// OnField reports the villager stands on a farm field tile; FieldPlanted/
	// FieldRipe describe the tile underfoot (GOAL.md L25: bare until planted,
	// ripe crops give 2 food on harvest).
	OnField      bool
	FieldPlanted bool
	FieldRipe    bool
	// NearestFieldX/Y is the nearest reachable farm field tile a villager can
	// act on — ripe first (harvest), else bare (plant); -1,-1 when the whole
	// field is growing or nothing is reachable.
	NearestFieldX, NearestFieldY int
	// FieldShift is how much further than FieldX0, FieldY0 the field's corner
	// is: 0 on a map of the default size.
	FieldShift int
	// AdjacentVillager is the ID of an orthogonally adjacent villager, -1
	// when there is none.
	AdjacentVillager int
	// IsChild marks a child (goal-4 M1d, GOAL "Families and births"): it eats
	// and sleeps, never works.
	IsChild bool
	// Goal-4 M1b (GOAL.md "Resources"/"Storehouse"): the village work the
	// stub and the model can see — what the villager carries beside food
	// (wood, stone, fish), the resources next to it (a chopable tree, a rock
	// tile, the shore, a finished storehouse) and the nearest tile each can
	// be acted from (-1,-1 when none is reachable).
	CarryWood          int
	CarryStone         int
	CarryFish          int
	AdjacentTree       bool
	AdjacentRock       bool
	NearWater          bool
	AdjacentStorehouse bool
	NearestWaterX      int
	NearestWaterY      int
	NearestTreeX       int
	NearestTreeY       int
	NearestStorehouseX int
	NearestStorehouseY int
	// The field at a glance, so a model never has to guess what is ripe.
	RipeTiles, GrowingTiles int
	// Goal-4 M1c (GOAL "Buildings"): the village's construction work — the
	// open sites (count, the nearest one's walkable tile and what it still
	// needs), who sleeps outside, the building the village most needs and
	// the first tile it may open one on ("" / -1 when nothing may), and the
	// storehouse stock the proposals gate on.
	OpenSites     int
	SiteAdjacent  bool
	SiteReady     bool
	SiteNeedWood  int
	SiteNeedStone int
	SiteX, SiteY  int
	// SiteKind is the nearest open site's building kind ("" when no site) —
	// M1e: the take case hauls for the house's small second material trip
	// (its 4 stone) even though the need does not fill the hold, while the
	// plot's 4-wood trip (a food ride) is left to the chop errands.
	SiteKind        string
	SleepingOutside int
	// Villagers is the living population (Goal-4 M1c): the labor pool the stub
	// weighs its construction errands against — a village only stocks building
	// materials while it has hands to spare for the foragers (GOAL: the village
	// eats before it builds).
	Villagers      int
	BuildKind      string
	BuildX, BuildY int
	// VillageStockDays is how many game days the storehouse's food lasts at
	// the current population (goal-5 M6a, GOAL "AI decides for itself": the
	// model is told the stock and how many days it lasts) — hunger rises 1 a
	// tick and one meal relieves EatRelief, so the village eats
	// Villagers*DayTicks/EatRelief food a day.
	VillageStockDays int
	VillageFood      int
	VillageWood      int
	VillageStone     int
	// VillageFish is the storehouse's fish column (M1 economy rework, GOAL
	// "Fish": a fish eases hunger like a berry — the storehouse's food is
	// food+fish, and the need bands weigh the food the village holds).
	VillageFish  int
	NearestRockX int
	NearestRockY int
	// Goal-4 M1c (GOAL "Buildings"): the game day (tick / DayTicks). The stub
	// paces its material stocking with it — the first game days are the food
	// panic, and the village eats before it builds (GOAL: self-preservation).
	Day int
	// M7 (GOAL.md L28): what the model's user message needs beyond the
	// action view — the personality line, the game clock, nearby terrain and
	// the villager's recent decisions.
	Personality   string
	Time          string           // game clock HH:MM at the ask
	TileUnder     string           // "grass"/"tree"/"water"/"field"
	AdjacentTiles []string         // the four orthogonal neighbours' kinds
	AdjacentName  string           // an adjacent villager's name, "" when none
	Recent        []RecentDecision // this villager's last decisions, oldest first
	// M4a (GOAL.md "Memory"): the 8 newest memories plus every memory
	// about the villagers next to it, newest first — what the model gets.
	Memories []Memory
	// M4b (GOAL.md "Relationships"): the scores of the villagers next to
	// it, both sides of each pair — what the model gets of relationships.
	AdjacentRelations []Relation
	// M4c (GOAL.md "Relationships"): the hunger of an orthogonally adjacent
	// friend — a villager i scores at FriendAt or above; -1 when i has no
	// adjacent friend. The stub gives when this is above 70 and it carries
	// 3 or more.
	AdjacentFriendHunger int
	// M4c (GOAL.md "Memory"): the stub's memory rule. AdjacentEmptyBush
	// reports an adjacent bush holding no berries that i does not remember
	// as empty within the last EmptyBushSkipTicks ticks; EmptyBushes lists
	// the tiles of those remembered-empty bushes. With memory off the
	// memories stay empty, so every adjacent empty bush stays visible.
	AdjacentEmptyBush bool
	EmptyBushes       [][2]int
	// Goal-4 M1d-pre (GOAL "Jobs"): the villager's current job ("none" until
	// one is named) — what the stub routes its work by and the model's user
	// message carries (M2).
	Job string
	// Goal-4 M2 (GOAL "Jobs"/"What the model is told"): how many living
	// villagers hold each job — the village state the model's user message
	// carries (stock, sites and their needs, population, sleeping outside,
	// job counts).
	Jobs map[string]int
}

// Decision is what a Brain answers. Source names where the decision came
// from (stub/model/fallback — PLAN save contract: decisions[].source). Job
// names the job the decision works by (GOAL "Jobs": woodcutter, quarrier,
// fisher, farmer, builder, hauler, none) — the engine routes it onto the
// villager ("" leaves the job unchanged).
type Decision struct{ Action, Target, Say, Reason, Source, Job string }

// Brain decides at events only; sim never calls it every tick.
type Brain interface {
	Decide(v VillagerView) (Decision, error)
}

// recordedAnswers is a Brain that holds decisions recorded for the current
// tick (a replay's). The recorded run's plan flow ran a step when a villager
// arrived, so a replay consumes that step at the arrival — an arrival is not
// otherwise an ask event (GOAL "When the model is asked"), and a brain that
// does not implement this (a live stub, a serve reply in flight) is never
// asked on arrival.
type recordedAnswers interface {
	// hasRecordedFor reports whether the brain holds an unanswered recorded
	// decision for that villager at the current tick.
	hasRecordedFor(name string) bool
}

// AsyncBrain (M5, GOAL.md "Model requests") is a Brain that answers in the
// background: Decide starts the ask and returns immediately with an empty
// Decision while the reply is in flight — the villager keeps its current
// action and nothing is recorded. Arrivals hands the engine the replies that
// have landed since the last call (the engine applies each at the tick it
// arrives and records that tick, so replay stays exact); Waiting says whether
// an ask for that villager is in flight.
type AsyncBrain interface {
	Brain
	Arrivals() []Arrival
	Waiting(name string) bool
}

// Arrival is one landed reply, waiting for the engine to apply it at the
// current tick (GOAL.md: "A reply is applied at the tick it arrives, and the
// save records that tick").
type Arrival struct {
	Name     string
	Decision Decision
}

// RecentDecision is one decided action kept in the villager's history for
// the panel's last-decisions list (GOAL.md L8: its last 10 decisions with
// the reason it gave).
type RecentDecision struct {
	Tick   int
	Action string
	Target string
	Say    string
	Reason string
}

type Villager struct {
	ID          int
	Name        string
	Personality string
	X, Y        int
	Hunger      int
	Energy      int
	Health      int
	Carry       int // food carried (berries, crops, fish are food items)
	// Goal-4 M1b (GOAL "Resources"): a villager carries up to 10 items of any
	// kind — Carry (food), CarryWood and CarryStone are the rest; fish count
	// as food. The three together never pass CarryCap.
	CarryWood    int
	CarryStone   int
	CarryFish    int
	Home         int    // goal-4 M1c: the building index of the villager's bed, -1 when it sleeps outside
	IsChild      bool   // goal-4 M1d (GOAL "Families and births"): a child eats and does not work (care.go: an older one helps) until child_days
	bornTick     int    // goal-4 M1d: the tick the child was born (0 for an adult)
	fishWork     int    // fish ticks banked toward the next fish (per villager)
	workKind     string // M1e (GOAL "Fish"/"Resources"/"Buildings"): the multi-tick work this villager is mid-way through ("fish", "chop", "quarry", "build") — the work advances a tick at a time while the villager stays at it, without spending an ask per work tick
	workTile     int    // the tile the work targets (tree/rock index, site index; -1 for fish)
	stoneTile    int    // stonepaths.go: the square being paved while workKind is "stone" (a map tile, not a building index)
	bridgeTile   int    // bridges.go: the water square being built while workKind is "bridge"
	Action       string
	Job          string // goal-4 jobs (GOAL "Jobs"): "none" until a job is named (M2)
	Dead         bool
	Sleeping     bool
	path         [][2]int
	recent       []RecentDecision // last decisions, oldest first, capped at 10
	memories     []Memory         // M4a: remembered events, oldest first, capped at 20
	plan         *Plan            // M1a: the villager's day plan, nil when none
	planIdx      int              // M1a: index of the step being run, -1 when no plan
	modelFirst   bool             // M4b: a model brain's plan is unusable or finished — the model, not routine, gets the next ask
	gatherIntent bool             // M5: this villager is walking to fulfill a model gather with no usable target — the gather completes on arrival
	shift        ShiftState       // shift.go: the chosen job and family, used while the rule `shifts` is 1
	Tool         int              // goal-7 M4 (GOAL "Tools"): uses left on the carried tool, 0 for none — saved, and one use per finished tree, stone or harvest and per 4 work of building

	fights bool // goal-9 M4 (firefight.go): this villager is fighting the fire while it stands
	bucket bool // goal-9 M4: carrying a bucket of water drawn at the shore
	poured int  // goal-9 M4: buckets poured on the fire — M10 reads it before the reset

	Knows []string // goal-9 M10 (well.go): what this villager knows — "well" once thought of a fire

	WellBuilt int // goal-9 M12 (well.go): the last tick this villager did a tick of build on a well site

	CanWrite       bool   // writing.go: can write books in the archive
	bookWork       int    // writing.go: ticks banked on the book being written or read
	bookSubject    string // writing.go: the subject of the book being written or read
	ArchiveBuilt   int    // writing.go: the last tick this villager did a tick of build on an archive site
	writeDays      int    // school.go: home-equivalent days learned to write (one per day at home)
	schoolMornings int    // school.go: mornings counted at school
	atSchoolTicks  int    // school.go: ticks stood at the school's door today
	wasTeacher     bool   // school.go: chose teacher this morning (the evening choice overwrites shift.Do)

	stride    int  // layout.go: the part of a step that is left over on a path
	fieldWalk bool // tidy: this walk starts or ends on a field, so planted squares keep their usual cost

	// daytalk.go: day talk while at work, at rest or at the storehouse.
	// dayTalkDay is the game day the counters belong to; dayTalkBegun how
	// many conversations this person began that day; dayTalkPartners the
	// indices of everybody it has talked to by day that day (each pair
	// only once); lastDayTalk the tick of its last day talk, for the gap;
	// dayTalkUntil the tick a day talk it is in runs to.
	dayTalkDay      int
	dayTalkBegun    int
	dayTalkPartners []int
	lastDayTalk     int
	dayTalkUntil    int

	// react.go: what this person has heard of (mind), the reaction it is
	// asked about now (reactAsk), and a trip to the event it went to
	// (reactActive, reactTrip, reactUntil, reactArrived).
	mind         Reaction
	reactAsk     Reaction
	reactNeed    bool // a reaction ask is due, beside any job choice
	reactActive  bool
	reactTrip    Reaction
	reactUntil   int
	reactArrived bool

	// ownplans.go: the plan of their own this grown-up holds (Kind ""
	// when none), a plan ask due beside any job choice, and the earliest
	// tick the next plan ask may be put to it.
	ownPlan     OwnPlan
	ownPlanNeed bool
	ownPlanNext int
	inventor    Inventor // inventions.go: its idea, its trial and what it is making

	since int       // years.go: the tick it became single, of a dead one the tick it died
	from  [2]string // years.go: the names of its parents, which stay when their graves are gone

	person Person // people.go: stats, experience and favourite job
}

// Bush is one berry bush on the map (GOAL.md L25).
type Bush struct{ X, Y, Berries int }

// Death is a villager that died (M5, GOAL outcome 6): the name, the tick
// and the cause ("starved" above hunger 90, "exhausted" below energy 10).
// Deaths stay listed — /api/state carries them in deaths[].
type Death struct {
	Name  string `json:"name"`
	Tick  int    `json:"tick"`
	Cause string `json:"cause"`
	Age   int    `json:"age,omitempty"` // years.go: in days
}

// FieldTile is one of the 16 farm field tiles (GOAL.md L25): bare until a
// villager plants it, then it grows one tick per tick — twice as fast while
// it rains — and ripens at CropRipeTicks.
type FieldTile struct {
	X, Y    int
	Planted bool
	Growth  int
	Roots   bool // goal-8 M3: the crop is roots (winter), not grain; bare is false
}

// Ripe reports whether the tile holds a ripe crop.
func (f FieldTile) Ripe() bool { return f.Planted && f.Growth >= CropRipeTicks }

// Event is one feed line: a villager's decision at a tick. Source carries
// where the decision came from (M5b: the feed marks it — GOAL.md L10).
type Event struct {
	Tick     int
	Villager string
	Action   string
	Reason   string
	Source   string
}

// ActionNames are the actions a villager can take (GOAL.md goal-2
// "Relationships" adds `give`; goal-4 M1b adds the village resources —
// chop, quarry, fish — and the storehouse's deposit/take). The metrics report
// counts every one of them each day, zero included.
var ActionNames = []string{"move_to", "gather", "plant", "harvest", "eat", "sleep", "talk", "idle", "give", "chop", "quarry", "fish", "deposit", "take", "propose", "deliver", "build", "write", "read", "school", "teach"}

// DayStat is one game day of the metrics report (GOAL.md L16): the
// population and the food stored (berries on the map's bushes) at the day's
// end, and the count of each action taken that day.
type DayStat struct {
	Day        int
	Population int
	Food       int
	Actions    map[string]int
	// Buildings counts the village's finished buildings per kind and its
	// open sites at the day's end (goal-4 M1c, PLAN metrics contract).
	Buildings map[string]int
	// Births counts the children born in the game day (goal-4 M1d, GOAL
	// "Families and births": the metrics row carries them).
	Births int
	// Stock is the storehouse stock at the day's end (goal-4 M1d-pre, GOAL
	// outcome 1 / PLAN metrics contract: `stock:{food,wood,stone,fish}` — the
	// storehouse, not the map's berries; the birth threshold's source).
	Stock Village
	// Tools is the number of tools in store at the day's end (goal-7 M3,
	// GOAL "Tools": the metrics have them per day).
	Tools int
	// Stage is the village's stage name at the day's end and StoneIn the
	// stone brought into the store that day (goal-7 M6, GOAL outcome 1:
	// "stone still comes into the store between day 100 and day 150" is
	// read from the metrics rows).
	Stage   string
	StoneIn int
	// Deaths lists the villagers that died in the game day with their cause
	// (GOAL outcome 1: "deaths with their cause").
	Deaths []Death
	// Jobs counts the living villagers holding each job at the day's end
	// (GOAL outcome 1: "how many villagers hold each job"; every job name in
	// ActionJobs, so a row never omits a job).
	Jobs map[string]int
	// Walked counts the squares everybody walked that day.
	Walked int
	// goal-8 M6 (PLAN M6): the metrics have, per day, the standing trees
	// (tile Tree, not a stump), the saplings planted, the roots harvested,
	// the finished henhouses, the hens living in them and the eggs the
	// foragers gathered that day.
	Trees, Saplings, Roots, Henhouses, Hens, Eggs int
	// goal-9 M9 (PLAN M9): the fires that ended in the game day, and the
	// wells standing and the people who know how to build one (0 until M11
	// and M12 fill them). These three ride the metrics report only — never
	// the state hash, which covers the world, not the report (the DayStat
	// rule: a field here changes no old hash).
	Fires   []FireRecord
	Wells   int
	Knowers int
	// goal-9 M16 (PLAN M16): the ruins standing at the day's end and the age
	// in days of the oldest one, so a yardstick can require that no village
	// ends with a ruin left over too long. Report-only, like the three above.
	Ruins      int
	OldestRuin int
	// years: the season, the food in store in tenths of a day, and how many
	// were children, too old for children, and couples
	Season                           Season
	FoodDays, Children, Old, Couples int
}

type World struct {
	seed           int64
	tick           int
	size           int     // squares on a side of the map, one of MapSizes
	spare          []int32 // for search: the squares of a walk that is planned, to use again
	tiles          []int
	river          []riverRow   // the river's band rows, edge to opposite edge
	riverVertical  bool         // true: rows span x; false: columns span y
	fordAt         map[int]bool // ford tiles (grass across the river)
	bushAt         map[int]int  // tile index -> bush index
	villagers      []Villager
	bushes         []Bush
	field          []FieldTile // the farm field tiles (GOAL.md L25): FieldSize² at scale 1, scaled by T1's --resource-scale
	fieldGen       int         // bumped when a field tile is added or taken down
	fieldIndex     []int32     // tile -> field index, -1 for none; rebuilt when fieldGen moves
	fieldIndexGen  int         // the fieldGen fieldIndex was built for
	fieldSize      int         // T1: field side in tiles (4 at scale 1)
	bushCap        int         // T1: berries a bush holds (5 at scale 1)
	resScale       float64     // T1: the --resource-scale F this world was built with (1 = stock)
	spawnCount     int         // T1/M2c: the villagers this world was built with — the save's VillagerCount, so a replay rebuilds the spawn population, not the current one (births and admin adds re-derive from the seed)
	rainUntil      int         // last tick on which it rains; 0 = never/dry
	rules          *Ruleset    // goal-5 M2a: the game-number registry (GOAL "Rules"); nil → defaults on first use
	adminTouched   bool        // goal-5 M2c: an admin action touched this world (GOAL "Facts about the target": marked in its metrics, compare never uses such a world)
	rng            *rand.Rand
	brain          Brain
	SafetyNet      *NetPolicy // goal-5 M6b rung 2 (GOAL outcome 4): nil = the net is off; a policy routes a starving model-idle villager to food it can reach and corrects nothing else
	feed           []Event
	deaths         []Death           // M5 (GOAL outcome 6): every villager that died, in order
	starvedInStore int               // goal-5 M5a: starvation deaths while the storehouse held food (compare's column)
	decisions      []SaveDecision    // every decision with its tick (GOAL.md L32)
	decisionBase   int               // M7: ticks <= this are not in the log (autosave windowing)
	docModelRun    int               // T4: the save document's ModelRun (1 model-backed, 2 stub, 0 pre-T4) — the replay's model-first loop consults it
	planLog        []SavePlan        // every landed day plan with its tick (goal-3 GOAL outcome 9: a save records every plan, so a replay re-runs the plan flow without the model)
	godLog         []SaveGod         // every god action with its tick (GOAL.md L32)
	hashes         []uint64          // StateHash after each tick (M6 replay diffs)
	states         []uint64          // the raw StateHash per tick (M6: a windowed replay re-pins every tick's digest, not just the last)
	dayStats       []DayStat         // completed game days, in order
	dayActions     map[string]int    // actions decided in the current day
	relations      [][]int           // M4b: relations[i][j] is i's one-sided score of j, −100..100 from 0
	sourceCounts   map[string]int    // M5: recorded decisions by source (GOAL outcome 5's metrics)
	daySources     map[string]int    // M2a: recorded decisions by source in the current day
	lastDaySrc     map[string]int    // M2a: the last completed game day's sources (the model panel's shares)
	dayRoutines    int               // M2a: routine actions in the current day
	lastDayRouts   int               // M2a: routine actions in the last completed game day
	classCounts    map[string]int    // M1a: run totals of the four action classes (GOAL outcome 2)
	askCounts      map[string]int    // M1a: asks by kind (GOAL outcome 1)
	spreadMemo     map[string]int    // spread.go: raw shifts by name, for the spread_max it was drawn with
	spreadMemoMax  int               // the spread_max spreadMemo was drawn with
	spreadAskMemo  map[string]uint64 // spread.go: spreadExtra's draw by name and slot; it is a pure draw

	lastAsk        []int       // M1b-2: tick of each villager's last model ask (the 6-tick spacing)
	metToday       [][]bool    // M1b-2: met[i][j] — i came next to j today (the meeting rule)
	memoryOff      bool        // M4c: --no-memory turns remembering off (GOAL.md outcome 4's comparison)
	village        Village     // goal-4: the storehouse stock (GOAL "Storehouse")
	buildings      []Building  // goal-4: the village's buildings (GOAL "Buildings")
	births         int         // goal-4 M1d: children born so far (GOAL "Families and births")
	birthDay       int         // goal-4 M1d: children born in the current game day (the metrics row)
	birthCooldown  map[int]int // goal-4 M1d: building index -> tick of its last birth (once every 3 game days per house)
	lives          Lives       // lives.go: what happened to everybody; not in the state hash
	watch          lifeWatch   // lives.go
	proposeRefusal string      // goal-4 M1c: why the last propose was refused (feed)
	// goal-4 M1c: the kind of building that finished on the action just
	// applied, so applyDecision can carry the decision's own feed line as
	// "<kind> finished" (GOAL: the feed shows the house rise) — one event,
	// one counted action, no parity break. Transient — never saved, hashed.
	finishKind string
	// goal-7 M7: whether the feed has told of the first tool already — like
	// finishKind, transient and display only, never saved or hashed.
	toolSeen bool
	// Goal-4 M1b (GOAL "Resources"): rock outcrops (tile -> stone held, 10
	// each, the tile is grass under the rock), stumps (tile -> tick it grows
	// back into a tree) and the work in flight (chop ticks per tree, quarry
	// ticks per rock tile).
	rockAt   map[int]int
	grounds  [2][]bool  // land.go: good soil and stony ground, from the seed; nil until asked for in a world from a save
	rockRng  *rand.Rand // the outcrops' own stream (the landscape rng never moves)
	wdist    []int      // lazy BFS distance to the nearest water per tile (shore placement; never saved)
	stumpAt  map[int]int
	saplings map[int]bool // goal-8 M2: the tiles that are a sapling (a stump due in sapling_days)
	treeWork map[int]int
	rockWork map[int]int

	// layout.go: the steps on every square that has any, the squares walked
	// today, and what picks among the allowed spots (only the proof sets it).
	wear      map[int]int
	dayWalked int
	// stonepaths.go: squares paved with stone, and work banked on squares
	// being paved (nil until the first stone work).
	stonePaths map[int]bool
	stoneBank  map[int]int
	// bridges.go: finished bridges, the one being planned, its squares
	// and work in flight, and the squares being measured.
	bridges          []Bridge
	bridge           *Bridge
	bridgeTiles      map[int]bool
	bridgeWorkBank   map[int]int
	bridgeHyp        map[int]bool
	bridgeChecked    int
	bridgeWantedTick int // -1 until bridgesWanted computes once
	bridgeWantedVal  bool
	// ways.go: what lies on every square and the room to search in. The map
	// size never changes while a world lives, so nbrs and unseen stay.
	underfoot footing
	ticking   bool // in Tick: nothing but the engine changes the map
	nbrs      [][4]int32
	trace     []int32 // as spare, for searches with a guide: its costs are all -1
	unseen    []int32
	// The ways back from where people walk to, those to fill again, and the
	// store doors they were made for.
	backs     map[wayBackKey]*wayBack
	oldBacks  []*wayBack
	backsNear []bool
	// nearStore and nearStoreKey are the squares next to a finished
	// storehouse, rebuilt only when a storehouse changes (engine.go);
	// the scratch holds the key being read off the storehouses, so a
	// call allocates nothing. blockedCache and blockedKey
	// are the same for blocked() (layout.go).
	nearStore        []bool
	nearStoreKey     []int64
	nearStoreScratch []int64
	blockedCache     []bool
	blockedKey       []buildingSig
	// dayStoneIn is the stone brought into the store today (goal-7 M6: the
	// metrics row carries it; endTick resets it with the day's counters).
	dayStoneIn int
	// In this tick somebody was too tired or too hungry for the way to work that
	// it can do later (canMake). Good for one person's tick only.
	tooTired, tooHungry bool
	// goal-8 M6: the saplings planted, the roots harvested and the eggs
	// gathered today — the metrics row carries them (endTick resets them
	// with the day's other counters).
	daySaplings, dayRoots, dayEggs int
	// goal-8 M7: the hens slaughtered in a hungry time so far — the feed tells
	// of the first one, and "first" is read from the world (the counter rides
	// the save, so it is not told again after loading).
	henSlain int
	anySpot  func(n int) int

	workshopDone     int  // school.go: the tick the first workshop finished, 0 for none yet
	teacherAnnounced bool // school.go: the feed has said who the first teacher is

	openTick int  // school.go: the tick openMemo was settled for
	openMemo bool // school.go: schoolOpen for openTick

	pupilsTick int // school.go: the tick and childhood pupilsMemo was settled for
	pupilsDays int
	pupilsMemo int

	// evolve.go: the stage, the move under way, the day of the last upgrade the
	// village began by itself and the news of this tick.
	stage    int
	move     *Move
	upgraded int
	news     []Event

	// fire.go (goal-9): the fire burning now, nil without one, and the
	// finished fires of this village's history. burned (M8b) is transient:
	// the villager indexes and death texts a collapse wrote this tick, read
	// by the death block in Tick and never saved.
	fire   *Fire
	fires  []FireRecord
	burned map[int]string

	calendar calendar     // years.go
	seasons  []SeasonStat // years.go: what happened in each season so far

	// speed.go: room to work in, no part of the world.
	goals    marks
	hasher   quickHash
	land     []int32 // lands() of landOf
	landOf   []int
	landAt   int
	landKnew map[int]bool // the bridge squares that stood then
	line     queues       // for search

	talks []Talk // talk.go: for whoever watches, no part of the world

	// react.go: births, deaths and fires not all asked about yet, and
	// the number of events so far. The counters are diagnostics for
	// outcome 3 and 4 measurement; they ride neither the save nor the
	// hash.
	reactPending       []reactNotice
	reactSeq           int
	reactEvents        int
	reactAsked         int
	reactWent          int
	reactVisitedEvents int
	reactVisited       map[int]bool
	reactAskedEvents   int
	reactAskedSet      map[int]bool
	reactExpiredEvents int
	reactTrips         int
	reactActiveTicks   int

	// ownplans.go: how many plans have begun, been reached and been
	// given up, for measurement. They ride the hash with the rule on.
	ownPlanBegun     int
	ownPlanReached   int
	ownPlanGivenUp   int
	ownPlanBegunBy   map[string]int // plans begun, by kind
	ownPlanReachedBy map[string]int // plans reached, by kind
	ownPlanNearBad   int            // "live near" reached beyond own_plans_near
	inventions       Inventions     // inventions.go
	noInvention      string         // tests only: nobody ever thinks of this one

	yard      Graveyard // tidy.go: the graveyard, empty until the first death
	fieldOcc  []bool    // tidy: which squares are a field, rebuilt when the field list changes
	fieldOccN int
	fieldDest bool // tidy: this search starts or ends on a field, so planted squares keep their usual cost
}

// names is the GOAL.md L31 fixed name list — it covers the stock world's 20
// villagers so every surface a person reads (list, map labels, feed) shows a
// real name, never a V<number> placeholder.
var names = []string{
	"Mira", "Tomas", "Ana", "Kiran", "Bea", "Oskar", "Nila", "Remy", "Juno", "Pia",
	"Luna", "Isla", "Dina", "Rosa", "Ada", "Hugo", "Kaya", "Eero", "Otto", "Nils",
}

// namesFor returns the first n spawn names (T1's --villagers N): the fixed
// list of 20, then generated V21, V22, … so load tests past the list stay
// unique (the stock 20 never reach the fallback).
func namesFor(n int) []string {
	if n <= len(names) {
		return names[:n]
	}
	out := make([]string, n)
	copy(out, names)
	for i := len(names); i < n; i++ {
		out[i] = fmt.Sprintf("V%d", i+1)
	}
	return out
}

var traits = []string{
	"curious about the field", "loves berries", "sleeps early",
	"chatters to anyone", "watches the rain", "quiet and steady",
	"first to harvest", "naps in the sun", "counts every bush", "hums while walking",
}

// personalityFor derives a villager's one-line personality from the seed
// (GOAL.md L31: names and traits come from a fixed list generated from the
// seed). It hashes instead of drawing from the world rng, so the seeded
// tile/bush/spawn sequence stays exactly as before.
func personalityFor(seed int64, name string) string {
	h := fnv.New64a()
	_, _ = fmt.Fprintf(h, "%d:%s", seed, name)
	return traits[h.Sum64()%uint64(len(traits))]
}

// NewWorld builds a seeded map of the default size with GOAL.md "Terrain"'s landscape
// (lakes, the river, forests), 20 berry bushes on grass next to a forest and
// the goal-4 stock village (GOAL.md "How a person uses it"): 20 named
// villagers starting near the middle on grass with hunger 20, energy 80,
// health 100, 3 berries, no job, and one finished storehouse beside the
// field holding 20 food + 10 wood — no houses.
func NewWorld(seed int64) *World { return NewWorldScaled(seed, 20, 1) }

// NewWorldScaled builds the stock world with the T1 load-test knobs:
// `villagers` villagers (the stock world's 20 per GOAL.md goal 4) and a
// resource scale `F` (default 1) that multiplies every resource source —
// bush count, bush regrowth and field tiles (TICKETS T1) — so a load test
// measures the model, not a shortage. With (20, 1) the world and its state
// hash are exactly the stock world's; the knobs travel through the save
// document (VillagerCount, ResourceScale) so replay and --load keep parity
// on scaled runs. Every world gets the stock village: one finished
// storehouse beside the field holding 20 food + 10 wood.
func NewWorldScaled(seed int64, villagers int, resourceScale float64) *World {
	return NewWorldSized(seed, villagers, resourceScale, DefaultMapSize)
}

// NewWorldSized is NewWorldScaled on a map of size x size squares, one of
// MapSizes. The middle of a bigger map is made like a whole map of the default
// size, so a village starts the same on all of them; around it the land goes on
// just as full (terrain.go).
func NewWorldSized(seed int64, villagers int, resourceScale float64, size int) *World {
	if villagers <= 0 {
		villagers = 20
	}
	if resourceScale <= 0 {
		resourceScale = 1
	}
	// T1's resource scale, measured: foraging contention, not total supply,
	// binds under load — 40 bushes (20·F) still starve 1–2 of 25 villagers on
	// seed 1 at F=2, while 80 (20·F²) feeds all 25. So the bush count scales
	// with F², and every other source with F; all are identity at F=1, so the
	// stock world and its state hash never move.
	bushTarget := int(BushCount * resourceScale * resourceScale)
	if bushTarget < 1 {
		bushTarget = 1
	}
	// The field keeps its fixed corner and grows to at least 16*F tiles:
	// side = ceil(sqrt(16*F)) (F=2 -> 6x6 = 36 tiles).
	fieldSide := int(math.Ceil(math.Sqrt(float64(FieldSize * FieldSize * resourceScale))))
	if fieldSide < 1 {
		fieldSide = 1
	}
	// A bush holds its stock scaled too (T1: "every resource source").
	bushCap := int(BushCapacity * resourceScale)
	if bushCap < 1 {
		bushCap = 1
	}
	rng := rand.New(rand.NewSource(seed))
	w := &World{seed: seed, rng: rng, size: size, tiles: make([]int, size*size), fordAt: map[int]bool{}, bushAt: map[int]int{}, dayActions: map[string]int{}, sourceCounts: map[string]int{}, daySources: map[string]int{}, lastDaySrc: map[string]int{}, classCounts: map[string]int{}, askCounts: map[string]int{}, stumpAt: map[int]int{}, saplings: map[int]bool{}, treeWork: map[int]int{}, rockWork: map[int]int{}, birthCooldown: map[int]int{}, fieldSize: fieldSide, bushCap: bushCap, resScale: resourceScale, spawnCount: villagers, bridgeWantedTick: -1, bridgeChecked: -3 * DayTicks}
	// The landscape first (terrain.go); the field carve below then keeps the
	// field tiles grass, and features never enter the field's margin.
	w.generateRiver()
	w.generateLakes()
	w.generateForests()
	w.generateRocks() // goal-4 M1b (GOAL "Stone"): 2-4 rock outcrops of 6-20 tiles
	// Carve the farm field (GOAL.md L25: 4x4 = 16 tiles, scaled by F) out of
	// the terrain: a fixed block near the centre, always grass so villagers
	// can reach it.
	for fy := 0; fy < fieldSide; fy++ {
		for fx := 0; fx < fieldSide; fx++ {
			x, y := FieldX0+w.margin()+fx, FieldY0+w.margin()+fy
			w.tiles[y*w.size+x] = Grass
			w.field = append(w.field, FieldTile{X: x, Y: y})
			w.fieldGen++
		}
	}
	// The berry bushes stand on grass next to a forest (GOAL.md L29), so
	// the forests grow until that many candidates exist, then bushTarget
	// are drawn (20 at scale 1).
	w.growForestsForBushes(bushTarget + 4)
	for _, middle := range []bool{true, false} { // around the middle is nothing on a default map
		cands, n := w.bushCandidates(middle), bushTarget
		if !middle {
			n = w.around(n)
		}
		w.rng.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		for _, i := range cands[:min(n, len(cands))] {
			w.bushAt[i] = len(w.bushes)
			w.bushes = append(w.bushes, Bush{X: i % w.size, Y: i / w.size, Berries: bushCap})
		}
	}
	// The stock village's storehouse stands beside the field (GOAL.md goal
	// 4: one storehouse holding 20 food + 10 wood, no houses), before the
	// villagers spawn so the record is deterministic from the terrain.
	w.placeStorehouse()
	// Villager starts: near the middle on grass (GOAL.md L29: the field and
	// the starts are near the middle), distinct, off the field and bushes.
	c := w.size / 2
	var starts []int
	for y := c - 8; y <= c+8; y++ {
		for x := c - 8; x <= c+8; x++ {
			i := y*w.size + x
			if w.tiles[i] != Grass || w.isField(i) || w.isBush(i) {
				continue
			}
			starts = append(starts, i)
		}
	}
	if len(starts) < villagers { // defensive: widen to the whole map
		for i, tl := range w.tiles {
			if tl == Grass && !w.isField(i) && !w.isBush(i) {
				starts = append(starts, i)
			}
		}
	}
	w.rng.Shuffle(len(starts), func(i, j int) { starts[i], starts[j] = starts[j], starts[i] })
	for i, name := range namesFor(villagers) {
		j := starts[i]
		w.villagers = append(w.villagers, Villager{
			ID: i, Name: name, Personality: personalityFor(seed, name), X: j % w.size, Y: j / w.size,
			Hunger: 20, Energy: 80, Health: 100, Carry: 3, Action: "idle", Job: "none", Home: -1, workTile: -1, stoneTile: -1, bridgeTile: -1,
		})
	}
	w.makeLand()      // land.go: good soil and stony ground
	w.initRelations() // M4b: every pair starts at 0
	w.initAskState()  // M1b-2: the spacing clock and the met-today pairs start fresh
	w.beginLives()
	return w
}

// initAskState sets up M1b-2's ask-rule state: the per-villager spacing clock
// (-1 = never asked) and the met-today pairs. NewWorld and LoadSave both call
// it (LESSONS: state NewWorld sets up, LoadSave must too).
func (w *World) initAskState() {
	w.lastAsk = make([]int, len(w.villagers))
	for i := range w.lastAsk {
		w.lastAsk[i] = -1
	}
	w.metToday = make([][]bool, len(w.villagers))
	for i := range w.metToday {
		w.metToday[i] = make([]bool, len(w.villagers))
	}
}

// askReady reports whether villager i may be asked: GOAL "When the model is
// asked" — never twice within AskSpacingTicks ticks, the first ask always.
func (w *World) askReady(i int) bool {
	return w.lastAsk[i] < 0 || w.tick-w.lastAsk[i] >= AskSpacingTicks
}

// meetingWorth reports whether coming next to j is an ask for i (GOAL: a
// friend, a rival, or a villager i hasn't met today). met is whether i has
// already met j today; a friend or rival asks whatever, a stranger only once.
func (w *World) meetingWorth(i, j int, met bool) bool {
	if !met {
		return true
	}
	s := w.relations[i][j]
	return s >= FriendAt || s <= RivalAt
}

// SetBrain wires the decision maker (cmd does this at startup).
func (w *World) SetBrain(b Brain) { w.brain = b }

// SetMemory turns remembering on or off (GOAL.md "Memory": "--no-memory
// turns memory off", the run --no-memory flag of outcome 4's comparison).
// With memory off nothing is remembered and the view carries no memories
// and no empty-bush skip set; relationship scores still apply — they are
// not memory.
func (w *World) SetMemory(on bool) { w.memoryOff = !on }

func (w *World) Seed() int64      { return w.seed }
func (w *World) Size() int        { return w.size }
func (w *World) CurrentTick() int { return w.tick }

func (w *World) Tiles() []int {
	out := make([]int, len(w.tiles))
	copy(out, w.tiles)
	return out
}

func (w *World) Villagers() []Villager {
	out := make([]Villager, len(w.villagers))
	copy(out, w.villagers)
	return out
}

func (w *World) Bushes() []Bush {
	out := make([]Bush, len(w.bushes))
	copy(out, w.bushes)
	return out
}

// Field returns the 16 farm field tiles (GOAL.md L25).
func (w *World) Field() []FieldTile {
	out := make([]FieldTile, len(w.field))
	copy(out, w.field)
	return out
}

// Rain is the god action (GOAL.md L9): it rains for one game day — ticks
// w.tick+1 .. w.tick+DayTicks — and crops grow twice as fast while it lasts.
// Every god action is recorded with its tick (GOAL.md L32).
func (w *World) Rain() {
	w.rainUntil = w.tick + DayTicks
	w.godLog = append(w.godLog, SaveGod{Tick: w.tick, Action: "rain"})
	for i := range w.villagers { // M4a: everyone remembers the rain starting
		if !w.villagers[i].Dead {
			w.remember(i, Memory{Tick: w.tick, Kind: MemRain, Text: "rain started", BushX: -1, BushY: -1})
		}
	}
}

// IsRaining reports whether it is raining now.
func (w *World) IsRaining() bool { return w.rainUntil > 0 && w.tick <= w.rainUntil }

// isField reports whether tile index i is one of the farm field tiles.
func (w *World) isField(i int) bool {
	x, y := i%w.size, i/w.size
	side := w.fieldSize
	if side <= 0 {
		side = FieldSize
	}
	x, y = x-w.margin(), y-w.margin()
	return x >= FieldX0 && x < FieldX0+side && y >= FieldY0 && y < FieldY0+side
}

// BushRegrowEvery reports the berry regrowth interval in ticks: the
// berry_regrow_ticks rule divided by the resource scale (T1), never below 1.
func (w *World) BushRegrowEvery() int {
	n := w.Rule("berry_regrow_ticks")
	if n < 1 {
		n = 1
	}
	f := w.resScale
	if f <= 0 {
		f = 1
	}
	n = int(float64(n) / f)
	if n < 1 {
		n = 1
	}
	return n
}

// fieldAt returns the index of the field tile at (x,y), or -1. The
// field changes only when a tile is added or taken down, so the tile
// to index map is kept and rebuilt when fieldGen moves.
func (w *World) fieldAt(x, y int) int {
	if w.fieldIndex == nil || w.fieldIndexGen != w.fieldGen {
		w.fieldIndex = make([]int32, len(w.tiles))
		for i := range w.fieldIndex {
			w.fieldIndex[i] = -1
		}
		for i, f := range w.field {
			if f.X >= 0 && f.X < w.size && f.Y >= 0 && f.Y < w.size && w.fieldIndex[f.Y*w.size+f.X] < 0 {
				w.fieldIndex[f.Y*w.size+f.X] = int32(i) // the first tile there, as the loop gave
			}
		}
		w.fieldIndexGen = w.fieldGen
	}
	if x < 0 || x >= w.size || y < 0 || y >= w.size {
		return -1
	}
	return int(w.fieldIndex[y*w.size+x])
}

func (w *World) Feed() []Event {
	out := make([]Event, len(w.feed))
	copy(out, w.feed)
	return out
}

// Deaths lists every villager that died, oldest first (M5, GOAL outcome 6:
// deaths stay listed in the panel). Unlike the feed it is never trimmed.
func (w *World) Deaths() []Death {
	out := make([]Death, len(w.deaths))
	copy(out, w.deaths)
	return out
}

// StarvedWhileFoodInStore counts the starvation deaths that struck while the
// storehouse still held food (goal-5 M5a, GOAL outcome 6 / the compare
// command's "starved while food was in store" column). A runtime metric: it
// is not part of the save or the state hash.
func (w *World) StarvedWhileFoodInStore() int { return w.starvedInStore }

// Recent returns villager i's last decisions, oldest first, capped at 10
// (GOAL.md L8: the panel shows the last 10 decisions with their reasons).
func (w *World) Recent(i int) []RecentDecision {
	out := make([]RecentDecision, len(w.villagers[i].recent))
	copy(out, w.villagers[i].recent)
	return out
}

// Survivors counts the villagers still alive (GOAL.md L24: death at 0
// health leaves a grave on the map).
func (w *World) Survivors() int {
	n := 0
	for i := range w.villagers { // not a copy of everybody: this is asked many times a tick
		if !w.villagers[i].Dead {
			n++
		}
	}
	return n
}

// Stock reports the storehouse stock: food, wood, stone and fish.
func (w *World) Stock() (food, wood, stone, fish int) {
	return w.village.Food, w.village.Wood, w.village.Stone, w.village.Fish
}

// TickCount reports how many ticks the world has run since it was born (the
// metrics' game-day count derives from it, G6M1).
func (w *World) TickCount() int { return w.tick }

// IsNight reports game time 22:00-06:00 (GOAL.md L23).
func (w *World) IsNight() bool {
	min := (w.tick % DayTicks) * 10
	return min >= 1320 || min < 360
}

// DayStats returns one row per game day: every completed day, then the
// current (possibly partial) day from the counters so far (GOAL.md L16).
// A world stopped at a day boundary carries the day just begun too — its
// midnight turn (engine.go endTick: the row freezes, then the turn) already
// ran, so the report's last row is always the world's final state (G6M1).
func (w *World) DayStats() []DayStat {
	out := make([]DayStat, 0, len(w.dayStats)+1)
	out = append(out, w.dayStats...)
	if w.tick > 0 { // the day under way, partial or just begun
		out = append(out, w.daySnapshot(w.tick/DayTicks))
	}
	return out
}

// Fires returns a copy of the village's fire records, in the order they
// ended (goal-9 M9: the report reads them; the copy keeps the world's list
// private).
func (w *World) Fires() []FireRecord { return slices.Clone(w.fires) }

// BurningFire returns a copy of the fire burning now, and whether there is
// one (goal-9 M9: the run prints the fire still burning at the end).
func (w *World) BurningFire() (Fire, bool) {
	if w.fire == nil {
		return Fire{}, false
	}
	return *w.fire, true
}

// SourceCounts reports how many recorded decisions came from each source
// (M5, GOAL outcome 5: "the metrics count model, stub and fallback
// decisions"). The three keys are always present.
func (w *World) SourceCounts() map[string]int {
	out := map[string]int{"model": 0, "stub": 0, "fallback": 0}
	for k, n := range w.sourceCounts {
		out[k] = n
	}
	return out
}

// countSource tallies one recorded decision's source (applyDecision calls
// it; an empty source — the no-brain idle — counts nowhere).
func (w *World) countSource(s string) {
	if s == "" {
		return
	}
	w.sourceCounts[s]++
	if w.daySources == nil {
		w.daySources = map[string]int{}
	}
	w.daySources[s]++
}

// ModelShares reports the last game day's decision shares for the model
// panel (GOAL "The model panel is honest"): model-sourced decisions,
// routine actions and fallback decisions as whole percentages of that
// day's recorded actions. Before the first day completes it reports the
// day under way. The three keys are always present.
func (w *World) ModelShares() map[string]int {
	src, routines := w.daySources, w.dayRoutines
	if w.tick >= DayTicks {
		src, routines = w.lastDaySrc, w.lastDayRouts
	}
	if src == nil {
		src = map[string]int{}
	}
	model := src["model"]
	fallback := src["fallback"]
	total := model + fallback + routines
	out := map[string]int{"model": 0, "routine": 0, "fallback": 0}
	if total == 0 {
		return out
	}
	out["model"] = model * 100 / total
	out["routine"] = routines * 100 / total
	out["fallback"] = fallback * 100 / total
	return out
}

// daySnapshot freezes the current world into one metrics row.
func (w *World) daySnapshot(day int) DayStat {
	food := 0
	for _, b := range w.bushes {
		food += b.Berries
	}
	actions := make(map[string]int, len(ActionNames))
	for _, a := range ActionNames {
		actions[a] = w.dayActions[a]
	}
	buildings := map[string]int{"house": 0, "storehouse": 0, "fishing_hut": 0, "farm_plot": 0, "open_sites": 0}
	for _, b := range w.buildings {
		if b.Done {
			buildings[b.Kind]++
		} else if b.Task != "ruin" { // goal-9 M1: a ruin is no open site
			buildings["open_sites"]++
		}
	}
	// goal-4 M1d-pre (GOAL outcome 1 / PLAN metrics contract): the storehouse
	// stock, the day's deaths with their cause and the living villagers per
	// job ride the row too.
	deaths := []Death{}
	lo, hi := day*DayTicks, (day+1)*DayTicks
	for _, d := range w.deaths {
		if d.Tick > lo && d.Tick <= hi {
			deaths = append(deaths, d)
		}
	}
	jobs := make(map[string]int, len(JobNames))
	for _, j := range JobNames {
		jobs[j] = 0
	}
	for i := range w.villagers {
		if w.villagers[i].Dead {
			continue
		}
		j := w.villagers[i].Job
		if j == "" {
			j = "none"
		}
		jobs[j]++
	}
	// goal-8 M6: the standing trees (tile Tree, not a stump — a stump and a
	// sapling both sit in stumpAt), the henhouses and the hens in them.
	trees, henhouses, hens := 0, 0, 0
	for i, t := range w.tiles {
		if t == Tree && !w.isStump(i) {
			trees++
		}
	}
	for _, b := range w.buildings {
		if b.Kind == "henhouse" && b.Done {
			henhouses++
			hens += b.Hens
		}
	}
	// goal-9 M9: the fires that ended in the day (the same window as the
	// deaths), and the wells and knowers — 0 until M11 and M12 fill them.
	var fires []FireRecord
	for _, r := range w.fires {
		if r.End > lo && r.End <= hi {
			fires = append(fires, r)
		}
	}
	wells := 0 // goal-9 M11: the wells that stand
	for _, b := range w.buildings {
		if b.Kind == "well" && b.Done {
			wells++
		}
	}
	knowers := 0 // goal-9 M12: the living who know how to build a well
	for i := range w.villagers {
		if w.knowsWell(i) {
			knowers++
		}
	}
	// goal-9 M16: the ruins standing (Task "ruin", not yet cleared) and the
	// age in days of the oldest one.
	ruins, oldest := 0, 0
	for _, b := range w.buildings {
		if b.Task == "ruin" && !b.Done {
			ruins++
			if age := (w.tick - b.Ruined) / DayTicks; age > oldest {
				oldest = age
			}
		}
	}
	row := DayStat{Day: day, Population: w.Survivors(), Food: food, Actions: actions, Buildings: buildings, Births: w.birthDay, Stock: w.village, Tools: w.village.Tools, Deaths: deaths, Jobs: jobs, Walked: w.dayWalked, Stage: stages[w.stage].name, StoneIn: w.dayStoneIn, Trees: trees, Saplings: w.daySaplings, Roots: w.dayRoots, Henhouses: henhouses, Hens: hens, Eggs: w.dayEggs, Fires: fires, Wells: wells, Knowers: knowers, Ruins: ruins, OldestRuin: oldest}
	w.yearsRow(&row)
	return row
}

// StateHash covers every villager's needs, position and inventory, every
// bush, every memory and every relationship score (GOAL.md L32/L52), so
// determinism and replay compare the world itself. The save's per-tick hashes
// additionally mix in the tick's decision digest (Tick; PLAN M6 item).
func (w *World) StateHash() uint64 {
	h := &w.hasher
	h.sum = fnvStart
	putInt(h, w.seed)
	putInt(h, int64(w.tick))
	for i := range w.villagers {
		v := &w.villagers[i]
		putInt(h, int64(v.ID))
		putInt(h, int64(v.X))
		putInt(h, int64(v.Y))
		putInt(h, int64(v.Hunger))
		putInt(h, int64(v.Energy))
		putInt(h, int64(v.Health))
		putInt(h, int64(v.Carry))
		putInt(h, int64(v.CarryWood))
		putInt(h, int64(v.CarryStone))
		putInt(h, int64(v.CarryFish))
		putInt(h, int64(v.fishWork))
		putInt(h, int64(v.Home))
		putByte(h, b2(v.IsChild)) // goal-4 M1d: the child rides the hash (GOAL Conventions)
		putInt(h, int64(v.bornTick))
		putByte(h, b2(v.Dead))
		putStr(h, v.Action)
	}
	for _, b := range w.bushes {
		putInt(h, int64(b.X))
		putInt(h, int64(b.Y))
		putInt(h, int64(b.Berries))
	}
	for _, f := range w.field { // GOAL.md L32: every bush and field
		putInt(h, int64(f.X))
		putInt(h, int64(f.Y))
		putByte(h, b2(f.Planted))
		putInt(h, int64(f.Growth))
	}
	// The goal-4 village rides the state hash (GOAL "Conventions"): the
	// storehouse stock, the buildings and every villager's job.
	putInt(h, int64(w.village.Food))
	putInt(h, int64(w.village.Wood))
	putInt(h, int64(w.village.Stone))
	putInt(h, int64(w.village.Fish))
	for i := range w.buildings {
		b := &w.buildings[i]
		putStr(h, b.Kind)
		putInt(h, int64(b.X))
		putInt(h, int64(b.Y))
		putByte(h, b2(b.Done))
		// M1c: the site's remaining materials and banked work ride the hash.
		putInt(h, int64(b.WoodNeed))
		putInt(h, int64(b.StoneNeed))
		putInt(h, int64(b.Work))
	}
	// M1b: the rock outcrops, the stumps and the work in flight ride the hash
	// too (GOAL "Conventions": everything new rides the state hash).
	putResourceMap(h, w.rockAt)
	putResourceMap(h, w.stumpAt)
	putResourceMap(h, w.treeWork)
	putResourceMap(h, w.rockWork)
	// goal-4 M1d: the birth count and the per-house cooldown ride the hash
	// too (GOAL "Conventions": everything new rides the state hash).
	putInt(h, int64(w.births))
	putResourceMap(h, w.birthCooldown)
	for i := range w.villagers {
		putStr(h, w.villagers[i].Job)
	}
	if w.shiftsOn() {
		for i := range w.villagers {
			h.shiftOf(i, &w.villagers[i].shift)
		}
	}
	// GOAL.md L52: the state hash covers memories and relationship scores.
	for i := range w.villagers {
		for j := range w.villagers[i].memories {
			m := &w.villagers[i].memories[j]
			putInt(h, int64(m.Tick))
			putStr(h, m.Kind)
			putStr(h, m.Text)
			putStr(h, m.Other)
			putInt(h, int64(m.BushX))
			putInt(h, int64(m.BushY))
		}
	}
	for i := range w.villagers {
		for j, score := range w.relations[i][:len(w.villagers)] {
			if i != j {
				putInt(h, int64(score))
			}
		}
	}
	w.hashLayout(h)
	w.hashSizes(h)
	w.hashEvolve(h)
	if w.shiftsOn() {
		w.hashYears(h)
	}
	if w.shiftsOn() {
		w.hashTown(h) // goal-7 M5: the tools and the Dug ride the hash only with shifts on
	}
	if w.shiftsOn() {
		w.hashNature(h) // goal-8 M2: the saplings ride the state hash only with shifts on
	}
	if w.shiftsOn() {
		w.hashPeople(h)
	}
	if w.fire != nil || len(w.fires) > 0 {
		w.hashFire(h) // goal-9 M1: the fire rides the hash only once one has started
	}
	w.hashTidy(h)
	w.hashWriting(h)
	if w.schoolOn() {
		w.hashSchool(h) // school.go: the first workshop's finish and home learning ride the hash only with shifts on
	}
	if w.stonePathsOn() {
		w.hashStonePaths(h) // stonepaths.go: paved squares and work in flight ride the hash only with shifts on
	}
	if w.bridgesOn() {
		w.hashBridges(h) // bridges.go: bridges and work in flight ride the hash only with shifts on
	}
	if w.spreadOn() {
		w.hashSpread(h) // spread.go: the rule and every person's shift ride the hash only with spread_day on
	}
	if w.dayTalkOn() {
		w.hashDayTalk(h) // daytalk.go: the counters ride the hash only with the rule on
		w.hashReact(h)   // react.go: reactions ride the hash only with day_talk on
	}
	if w.ownPlansOn() {
		w.hashOwnPlans(h) // ownplans.go: the plans ride the hash only with the rule on
	}
	if w.inventionsOn() {
		w.hashInventions(h)
	}
	if w.size != DefaultMapSize { // or every state from before maps had a size would change
		putInt(h, int64(w.size))
	}
	return h.Sum64()
}

// decisionDigest pins one tick's recorded decisions: the per-tick save hash
// mixes it in, so a tampered decision — even an all-idle one — differs (PLAN
// M6 item: the hash covers the decision log, so a tampered decision prints
// `tick N differs`).
func decisionDigest(ds []SaveDecision) uint64 {
	h := &quickHash{sum: fnvStart}
	putInt(h, int64(len(ds)))
	for _, d := range ds {
		putInt(h, int64(d.Tick))
		putStr(h, d.Villager)
		putStr(h, d.Action)
		putStr(h, d.Target)
		putStr(h, d.Say)
		putStr(h, d.Reason)
		putStr(h, d.Source)
		putStr(h, d.Job) // goal-4 M1d-pre: the named job rides the digest (GOAL "Conventions")
	}
	return h.Sum64()
}

// mixTickHash combines the world state hash with the tick's decision digest
// into the value the save's per-tick hashes carry.
func mixTickHash(state uint64, decisions uint64) uint64 {
	h := &quickHash{sum: fnvStart}
	putInt(h, int64(state))
	putInt(h, int64(decisions))
	return h.Sum64()
}

func putStr(h *quickHash, s string) {
	h.int(int64(len(s)))
	h.str(s)
}

func putInt(h *quickHash, x int64) { h.int(x) }

func putByte(h *quickHash, b byte) { h.sum = (h.sum ^ uint64(b)) * fnvPrime }

// putResourceMap mixes a tile-keyed resource map (rock, stump, work in
// flight) into the hash in tile order — deterministic for the state hash
// and the replay comparison (GOAL "Conventions").
func putResourceMap(h *quickHash, m map[int]int) { h.resources(m) }

func b2(b bool) byte {
	if b {
		return 1
	}
	return 0
}

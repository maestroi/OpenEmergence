package sim

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strings"
)

// The save document (PLAN contract): {seed, tick, rng, tiles, bushes, field,
// villagers, decisions[{tick, villager, ...}], god[{tick, action}]} — GOAL.md
// L32: a save holds the seed, every decision with its tick and every god
// action with its tick, so a replay never needs the model. sim stays pure:
// cmd/openemergence does the file I/O around Snapshot/LoadSave.

// SaveDecision is one recorded decision: the action a villager took, with
// its tick, the reason it gave and the source it came from (GOAL.md L32;
// PLAN save contract: decisions[].source). Job is the job the decision named
// (goal-4 M1d-pre, GOAL "Jobs"), "" when it named none.
type SaveDecision struct {
	Tick     int    `json:"tick"`
	Villager string `json:"villager"`
	Action   string `json:"action"`
	Target   string `json:"target"`
	Say      string `json:"say"`
	Reason   string `json:"reason"`
	Source   string `json:"source"`
	Job      string `json:"job,omitempty"`
	// Landed marks a reply that arrived between ticks (serve): a replay
	// applies it before the villagers move, as the live run did.
	Landed bool `json:"landed,omitempty"`
}

// SaveMemory is one remembered event with its owner (PLAN save contract:
// memories — GOAL.md "Memory": what it ate, whom it met, the bush it found
// empty, ...).
type SaveMemory struct {
	Villager string `json:"villager"`
	Tick     int    `json:"tick"`
	Kind     string `json:"kind"`
	Text     string `json:"text"`
	Other    string `json:"other"`
	BushX    int    `json:"bushX"`
	BushY    int    `json:"bushY"`
}

// SaveRelation is one side of a pair's relationship score (PLAN save
// contract: relations — GOAL.md "Relationships": every pair has a one-sided
// score from −100 to 100).
type SaveRelation struct {
	Villager string `json:"villager"`
	Name     string `json:"name"`
	Score    int    `json:"score"`
}

// SavePlan is one landed day-plan arrival with its tick (goal-3 GOAL outcome
// 9: "a save records every plan and decision with its tick, so a replay never
// calls a model"). OK is false when the plan ask failed or was invalid — the
// replay re-runs the engine's arrival handler, which asks a decision instead,
// holding the same ask slot the live run held (M6 replay parity under plan
// asks).
type SavePlan struct {
	Tick     int        `json:"tick"`
	Villager string     `json:"villager"`
	OK       bool       `json:"ok"`
	Goal     string     `json:"goal,omitempty"`
	Steps    []PlanStep `json:"steps,omitempty"`
	Source   string     `json:"source,omitempty"`
	// Sync marks a plan a synchronous Planner answered in-line (T4): the
	// replay re-sets it through the Planner path where the live run set it —
	// not through the arrival handler, whose extra ask fires for async plans.
	// A document without the field carries no synchronous plans and keeps
	// today's behaviour.
	Sync bool `json:"sync,omitempty"`
}

// SaveGod is one recorded god action with its tick (GOAL.md L32). goal-5
// M2c: admin actions carry their parameters (kind/amount, rule/value, villager
// id) so a replay re-applies them — GOAL "Facts about the target": replaying a
// world with its recorded admin changes gives the same state hash.
type SaveGod struct {
	Tick   int    `json:"tick"`
	Action string `json:"action"`
	Kind   string `json:"kind,omitempty"`
	Amount int    `json:"amount,omitempty"`
	Rule   string `json:"rule,omitempty"`
	Value  int    `json:"value,omitempty"`
	ID     int    `json:"id,omitempty"`
	Name   string `json:"name,omitempty"` // rename_family: the new family name
}

// SaveRule is one changed game number as saved (goal-5 M2c: rule overrides
// ride the save document and the replay).
type SaveRule struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

// SaveBush is one berry bush as saved (GOAL.md L25).
type SaveBush struct {
	X       int `json:"x"`
	Y       int `json:"y"`
	Berries int `json:"berries"`
}

// SaveField is one farm field tile as saved (GOAL.md L25).
type SaveField struct {
	X       int  `json:"x"`
	Y       int  `json:"y"`
	Planted bool `json:"planted"`
	Growth  int  `json:"growth"`
	Roots   bool `json:"roots,omitempty"` // goal-8 M3: the crop is roots
}

// SaveBridge is one bridge as saved (bridges.go): its squares in order.
type SaveBridge struct {
	Tiles []int `json:"tiles"`
	Done  bool  `json:"done,omitempty"`
	Saved int   `json:"saved,omitempty"`
}

// copyIntMap copies a tile-keyed resource map for the save document.
func copyIntMap(m map[int]int) map[int]int {
	out := map[int]int{}
	for k, v := range m {
		out[k] = v
	}
	return out
}

// copyTileSet copies a tile set for the save document (goal-8 M2).
func copyTileSet(m map[int]bool) map[int]bool {
	out := map[int]bool{}
	for k, v := range m {
		out[k] = v
	}
	return out
}

// SaveVillager is one villager's full state, so a loaded world continues
// exactly where the saved one stopped.
type SaveVillager struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Hunger int    `json:"hunger"`
	Energy int    `json:"energy"`
	Health int    `json:"health"`
	Carry  int    `json:"carry"`
	// goal-4 M1b (GOAL "Resources"): the carry of any kind — wood, stone and
	// fish (fish are food items) — and the fish ticks banked toward the next
	// fish.
	CarryWood  int `json:"carryWood,omitempty"`
	CarryStone int `json:"carryStone,omitempty"`
	CarryFish  int `json:"carryFish,omitempty"`
	FishWork   int `json:"fishWork,omitempty"`
	// M1e: the multi-tick work the villager is mid-way through ("" when none)
	// and its target tile — the save holds the whole world state, so a resumed
	// villager keeps working at its work.
	WorkKind   string `json:"workKind,omitempty"`
	WorkTile   int    `json:"workTile,omitempty"`
	StoneTile  int    `json:"stoneTile,omitempty"`  // stonepaths.go: the square being paved
	BridgeTile int    `json:"bridgeTile,omitempty"` // bridges.go: the water square being built
	// goal-7 M4 (GOAL "Tools"): the uses left on the carried tool, 0 for none
	// — omitempty, so a town-0 world's document is the one from before this goal.
	Tool int `json:"tool,omitempty"`
	// goal-9 M4 (firefight.go): the fight of the fire — fights while the
	// villager helps, bucket while it carries drawn water, poured the buckets
	// it has poured (M10 reads poured before the reset) — omitempty, so a
	// world without a fire keeps its document as it was.
	Fights         bool     `json:"fights,omitempty"`
	Bucket         bool     `json:"bucket,omitempty"`
	Poured         int      `json:"poured,omitempty"`
	Knows          []string `json:"knows,omitempty"`          // goal-9 M10 (well.go): what the villager knows — "well"
	WellBuilt      int      `json:"wellBuilt,omitempty"`      // goal-9 M12 (well.go): the last build tick on a well site
	CanWrite       bool     `json:"canWrite,omitempty"`       // writing.go: can write books in the archive
	BookWork       int      `json:"bookWork,omitempty"`       // writing.go: ticks banked on the book being written or read
	BookSubject    string   `json:"bookSubject,omitempty"`    // writing.go: the subject of the book being written or read
	ArchiveBuilt   int      `json:"archiveBuilt,omitempty"`   // writing.go: the last build tick on an archive site
	WriteDays      int      `json:"writeDays,omitempty"`      // school.go: home-equivalent days learned to write
	SchoolMornings int      `json:"schoolMornings,omitempty"` // school.go: mornings counted at school
	AtSchoolTicks  int      `json:"atSchoolTicks,omitempty"`  // school.go: ticks stood at the school's door today
	WasTeacher     bool     `json:"wasTeacher,omitempty"`     // school.go: chose teacher this morning
	Stride         int      `json:"stride,omitempty"`         // layout: the part of a step that is left over
	FieldWalk      bool     `json:"fieldWalk,omitempty"`      // tidy: this walk starts or ends on a field
	// daytalk.go: the day-talk counters and partners ride the save, so a
	// village loaded mid-day keeps its limits (omitempty: a world without
	// the rule keeps its document as it was).
	DayTalkDay      int   `json:"dayTalkDay,omitempty"`
	DayTalkBegun    int   `json:"dayTalkBegun,omitempty"`
	DayTalkPartners []int `json:"dayTalkPartners,omitempty"`
	LastDayTalk     int   `json:"lastDayTalk,omitempty"`
	DayTalkUntil    int   `json:"dayTalkUntil,omitempty"`
	// react.go: what the person has heard, the reaction it is asked
	// about, and a trip to an event it went to (omitempty: a world
	// without the rule keeps its document as it was).
	Mind         *Reaction `json:"mind,omitempty"`
	ReactAsk     *Reaction `json:"reactAsk,omitempty"`
	ReactTrip    *Reaction `json:"reactTrip,omitempty"`
	ReactUntil   int       `json:"reactUntil,omitempty"`
	ReactArrived bool      `json:"reactArrived,omitempty"`
	Action       string    `json:"action"`
	Dead         bool      `json:"dead"`
	Sleeping     bool      `json:"sleeping"`
	Path         [][2]int  `json:"path"`
	// GatherIntent is M5's walk-fulfilled model gather: the save holds the
	// whole world state, so a resumed walker keeps finishing its gather.
	GatherIntent bool `json:"gatherIntent,omitempty"`
	// The active day plan (M7, GOAL L42: villagers saved with "needs, carry,
	// plans, memories and relationships"): goal, steps and the index of the
	// step being run, so a resumed villager keeps running its plan. PlanIdx
	// is -1 when the villager holds no plan.
	PlanGoal   string         `json:"planGoal,omitempty"`
	PlanSource string         `json:"planSource,omitempty"`
	PlanSteps  []PlanStep     `json:"planSteps,omitempty"`
	PlanIdx    int            `json:"planIdx"`
	Job        string         `json:"job,omitempty"`      // goal-4: the villager's job ("none" until one is named)
	Home       *int           `json:"home,omitempty"`     // goal-4 M1c: the bed's building index (nil = sleeps outside; a pre-M1c document reads -1)
	IsChild    bool           `json:"isChild,omitempty"`  // goal-4 M1d: a child (GOAL "Families and births")
	BornTick   int            `json:"bornTick,omitempty"` // goal-4 M1d: the tick the child was born
	Recent     []SaveDecision `json:"recent"`
	// ownplans.go: the plan of their own (omitempty: a world without
	// the rule keeps its document as it was), and when the next ask
	// may come.
	OwnPlan     *OwnPlan    `json:"ownPlan,omitempty"`
	OwnPlanNeed bool        `json:"ownPlanNeed,omitempty"`
	OwnPlanNext int         `json:"ownPlanNext,omitempty"`
	Shift       *ShiftState `json:"shift,omitempty"`  // the chosen job and family (shift.go)
	Since       int         `json:"since,omitempty"`  // years: the tick it became single, or died
	From        []string    `json:"from,omitempty"`   // years: the names of its parents
	Person      *Person     `json:"person,omitempty"` // people: stats, experience and favourite job
}

// SaveBuilding is one village building in the save document (GOAL
// "Buildings"; M1c: a site's remaining materials and banked work ride the
// save so a resumed/replayed village keeps its construction state).
type SaveBuilding struct {
	Kind        string `json:"kind"`
	X           int    `json:"x"`
	Y           int    `json:"y"`
	Done        bool   `json:"done"`
	WoodNeed    int    `json:"woodNeed,omitempty"`
	StoneNeed   int    `json:"stoneNeed,omitempty"`
	Work        int    `json:"work,omitempty"`
	Dug         int    `json:"dug,omitempty"`         // town.go: quarry ticks banked at a finished pit
	Hens        int    `json:"hens,omitempty"`        // henhouse.go: the hens that live there (goal-8 M4)
	Eggs        int    `json:"eggs,omitempty"`        // henhouse.go: the eggs lying ready (goal-8 M4)
	Burn        int    `json:"burn,omitempty"`        // fire.go: ticks alight (goal-9)
	Wet         int    `json:"wet,omitempty"`         // fire.go: buckets of water the fire still needs (goal-9)
	Ruined      int    `json:"ruined,omitempty"`      // fire.go: the tick it burned down (goal-9)
	Why         string `json:"why,omitempty"`         // layout: why it stands there
	Books       []Book `json:"books,omitempty"`       // writing.go: the books kept in an archive
	WriterBuilt bool   `json:"writerBuilt,omitempty"` // writing.go: a writer has built on this archive site
	Level       int    `json:"level,omitempty"`       // evolve: the stage it was built up to
	Task        string `json:"task,omitempty"`        // evolve: what is being done to it
	Moved       int    `json:"moved,omitempty"`       // evolve: the tick it came to stand here by a move
	Sized       bool   `json:"sized,omitempty"`       // sizes: built under the rule
	Corner      int    `json:"corner,omitempty"`      // sizes: where a farmhouse stands in its block
}

// SaveReactNotice is one reaction event not all asked about yet.
type SaveReactNotice struct {
	Event Reaction `json:"event"`
	Left  []int    `json:"left,omitempty"`
}

// SaveDoc is the whole save file's shape. RNG records the seed the world's
// RNG was built from — math/rand is deterministic from its seed, so the
// seed is the state (the engine never draws from it after world creation).
// Hashes carries the StateHash after each tick (M6): a replay compares the
// world it rebuilds against them tick by tick and reports the first tick
// where the state differs (GOAL.md L12/L18).
type SaveDoc struct {
	Seed             int64          `json:"seed"`
	Tick             int            `json:"tick"`
	RNG              int64          `json:"rng"`
	RainUntil        int            `json:"rainUntil"`
	BaseTick         int            `json:"baseTick,omitempty"`         // M7: decisions/plans/hashes cover only ticks > this (0 = full history)
	VillagerCount    int            `json:"villagerCount,omitempty"`    // T1: --villagers N (0 = stock)
	ResourceScale    float64        `json:"resourceScale,omitempty"`    // T1: --resource-scale F (0 = stock 1)
	Village          Village        `json:"village"`                    // goal-4: the storehouse stock (GOAL "Storehouse")
	Buildings        []SaveBuilding `json:"buildings,omitempty"`        // goal-4: the village's buildings (GOAL "Buildings")
	Births           int            `json:"births,omitempty"`           // goal-4 M1d: children born so far (GOAL "Families and births")
	BirthCooldown    map[int]int    `json:"birthCooldown,omitempty"`    // goal-4 M1d: building index -> tick of its last birth
	Rocks            map[int]int    `json:"rocks,omitempty"`            // goal-4 M1b: tile -> stone held (10 each, GOAL "Stone")
	Stumps           map[int]int    `json:"stumps,omitempty"`           // goal-4 M1b: tile -> tick it regrows into a tree
	Saplings         map[int]bool   `json:"saplings,omitempty"`         // goal-8 M2: the tiles that are a sapling (also in Stumps, due in sapling_days)
	HenSlain         int            `json:"henSlain,omitempty"`         // goal-8 M7: the hens slaughtered in a hungry time so far (the feed tells of the first)
	TreeWork         map[int]int    `json:"treeWork,omitempty"`         // goal-4 M1b: chop ticks banked per tree
	RockWork         map[int]int    `json:"rockWork,omitempty"`         // goal-4 M1b: quarry ticks banked per rock tile
	Wear             map[int]int    `json:"wear,omitempty"`             // layout: tile -> steps, for the squares that have any
	StonePaths       map[int]bool   `json:"stonePaths,omitempty"`       // stonepaths.go: the paved squares
	StoneWork        map[int]int    `json:"stoneWork,omitempty"`        // stonepaths.go: work banked on squares being paved
	Bridges          []SaveBridge   `json:"bridges,omitempty"`          // bridges.go: finished and planned bridges
	BridgeTiles      map[int]bool   `json:"bridgeTiles,omitempty"`      // bridges.go: squares of any bridge already standing, including a plan not yet done
	BridgeWork       map[int]int    `json:"bridgeWork,omitempty"`       // bridges.go: work banked on squares being built
	Size             int            `json:"size,omitempty"`             // squares on a side of the map (0 = 64, from before maps had a size)
	Stage            int            `json:"stage,omitempty"`            // evolve: the village's stage, 0 = the first
	Move             *Move          `json:"move,omitempty"`             // evolve: the move under way
	Upgraded         int            `json:"upgraded,omitempty"`         // evolve: the day of the last upgrade the village began by itself
	WorkshopDone     int            `json:"workshopDone,omitempty"`     // school.go: the tick the first workshop finished
	TeacherAnnounced bool           `json:"teacherAnnounced,omitempty"` // school.go: the first teacher has been announced
	Fire             *Fire          `json:"fire,omitempty"`             // goal-9 M1: the fire burning now, nil without one
	Fires            []FireRecord   `json:"fires,omitempty"`            // goal-9 M1: the fires that are over, in order
	Calendar         *calendar      `json:"calendar,omitempty"`         // years: where in the year the village is
	Seasons          []SeasonStat   `json:"seasons,omitempty"`          // years: what happened in each season
	Yard             *Graveyard     `json:"yard,omitempty"`             // tidy: the graveyard
	Lives            *Lives         `json:"lives,omitempty"`            // what happened to everybody (lives.go)
	Tiles            []int          `json:"tiles"`
	Deaths           []Death        `json:"deaths,omitempty"` // everybody who died so far
	Bushes           []SaveBush     `json:"bushes"`
	Field            []SaveField    `json:"field"`
	Villagers        []SaveVillager `json:"villagers"`
	Memories         []SaveMemory   `json:"memories"`
	Relations        []SaveRelation `json:"relations"`
	Decisions        []SaveDecision `json:"decisions"`
	Plans            []SavePlan     `json:"plans,omitempty"`
	God              []SaveGod      `json:"god"`
	Rules            []SaveRule     `json:"rules,omitempty"`       // goal-5 M2c: the changed rules (GOAL "Admin changes are part of the save"); T3b: with RulesFormat 1 every rule and its value
	RulesFormat      int            `json:"rulesFormat,omitempty"` // T3b: 1 = the document carries the world's full rule set; 0 (absent) = a pre-change document, whose rules the load keeps (save.go)
	// T4: how the recorded run's brain answered — 1 = model-backed, 2 = a
	// stub (non-model) world, 0 (absent) = a pre-T4 document, which keeps
	// today's behaviour. The replay's model-first loop only consumes a
	// recorded decision for a model-backed live run: a stub world's
	// recorded decision belongs to the trigger that recorded it (Isla @224).
	ModelRun int `json:"modelRun,omitempty"`
	// react.go: events not all asked about yet, and the event count.
	ReactPending []SaveReactNotice `json:"reactPending,omitempty"`
	ReactSeq     int               `json:"reactSeq,omitempty"`
	// ownplans.go: the plan counters ride the hash with the rule on,
	// so they ride the save too.
	OwnPlanBegun     int            `json:"ownPlanBegun,omitempty"`
	OwnPlanReached   int            `json:"ownPlanReached,omitempty"`
	OwnPlanGivenUp   int            `json:"ownPlanGivenUp,omitempty"`
	OwnPlanBegunBy   map[string]int `json:"ownPlanBegunBy,omitempty"`
	OwnPlanReachedBy map[string]int `json:"ownPlanReachedBy,omitempty"`
	OwnPlanNearBad   int            `json:"ownPlanNearBad,omitempty"`
	Hashes           []uint64       `json:"hashes,omitempty"`
	States           []uint64       `json:"states,omitempty"` // the raw StateHash per tick (M6: windowed replay re-pins every tick's decision digest)
}

// mapSize is the size of the document's map.
func (d SaveDoc) mapSize() int {
	if d.Size == 0 {
		return DefaultMapSize
	}
	return d.Size
}

// preChangeRuleDefaults are the registry values a world ran with before the
// jobs-system default change (T3a made the rules-less world live by
// rules/thriving.json): shifts 0, storehouse_cap 100, catch_fish 1. A
// pre-change save (no RulesFormat 1) carries no record of them — the old
// build recorded only the rules it had changed — so the load and the replay
// put them back and the world goes on under the rules it was saved with.
var preChangeRuleDefaults = []struct {
	name string
	val  int
}{{"shifts", 0}, {"storehouse_cap", 100}, {"catch_fish", 1}, {"layout", 0}, {"evolve", 0}, {"years", 0}, {"town", 0}, {"nature", 0}, {"people", 0}, {"disasters", 0}, {"tidy", 0}, {"writing", 0}, {"land", 0}, {"sizes", 0}, {"care", 0}, {"real_names", 0}, {"go_home", 0}, {"school", 0}, {"stone_paths", 0}, {"bridges", 0}, {"spread_day", 0}, {"day_talk", 0}, {"own_plans", 0}, {"life_days", 120}, {"child_days", 12}}

// applyPreChangeDefaults gives a world the rules a pre-change save ran with.
func applyPreChangeDefaults(w *World) error {
	for _, r := range preChangeRuleDefaults {
		if err := w.Rules().setPlain(r.name, r.val); err != nil {
			return err
		}
	}
	return nil
}

// Snapshot freezes the world into the save document.
func (w *World) Snapshot() SaveDoc {
	doc := SaveDoc{
		Seed:          w.seed,
		Tick:          w.tick,
		RNG:           w.seed,
		RainUntil:     w.rainUntil,
		VillagerCount: w.spawnCount, // goal-5 M2c: the spawn population — births and admin adds ride the decisions and the god log, so a replay rebuilds the same world
		Village:       w.village,
		Births:        w.births,
		BirthCooldown: copyIntMap(w.birthCooldown), // goal-4 M1d: the per-house cooldown rides the save (M5: a copy — the world writes it in place, and the document must stay frozen)
		Size:          w.size,
		Tiles:         append([]int(nil), w.tiles...),
	}
	for _, b := range w.buildings {
		doc.Buildings = append(doc.Buildings, SaveBuilding{Kind: b.Kind, X: b.X, Y: b.Y, Done: b.Done, WoodNeed: b.WoodNeed, StoneNeed: b.StoneNeed, Work: b.Work, Dug: b.Dug, Hens: b.Hens, Eggs: b.Eggs, Burn: b.Burn, Wet: b.Wet, Ruined: b.Ruined, Why: b.Why, Books: slices.Clone(b.Books), WriterBuilt: b.WriterBuilt, Level: b.Level, Task: b.Task, Moved: b.Moved, Sized: b.Sized, Corner: b.Corner})
	}
	doc.Stage, doc.Upgraded = w.stage, w.upgraded
	doc.WorkshopDone = w.workshopDone // school.go
	doc.TeacherAnnounced = w.teacherAnnounced
	if w.fire != nil { // goal-9 M1: the fire and its records ride the save, slices copied
		f := *w.fire
		f.Lost, f.Died = slices.Clone(f.Lost), slices.Clone(f.Died)
		doc.Fire = &f
	}
	for _, r := range w.fires {
		r.Lost, r.Died = slices.Clone(r.Lost), slices.Clone(r.Died)
		doc.Fires = append(doc.Fires, r)
	}
	if w.move != nil {
		m := *w.move
		doc.Move = &m
	}
	if w.calendar != (calendar{}) {
		c := w.calendar
		doc.Calendar, doc.Seasons = &c, w.Seasons()
	}
	if w.yard.W > 0 {
		y := w.yard
		doc.Yard = &y
	}
	doc.Wear = copyIntMap(w.wear)
	doc.StonePaths = copyTileSet(w.stonePaths)
	doc.StoneWork = copyIntMap(w.stoneBank)
	for _, b := range w.bridges {
		doc.Bridges = append(doc.Bridges, SaveBridge{Tiles: slices.Clone(b.Tiles), Done: b.Done, Saved: b.Saved})
	}
	if w.bridge != nil {
		doc.Bridges = append(doc.Bridges, SaveBridge{Tiles: slices.Clone(w.bridge.Tiles), Done: w.bridge.Done, Saved: w.bridge.Saved})
	}
	doc.BridgeTiles = copyTileSet(w.bridgeTiles)
	doc.BridgeWork = copyIntMap(w.bridgeWorkBank)
	doc.Deaths = w.Deaths()
	doc.Lives = w.lives.copy()
	// goal-4 M1b: the resource overlays and the work in flight ride the save
	// (GOAL "Conventions": everything new rides the save document).
	doc.Rocks = copyIntMap(w.rockAt)
	doc.Stumps = copyIntMap(w.stumpAt)
	doc.Saplings = copyTileSet(w.saplings) // goal-8 M2: the saplings ride the save
	doc.HenSlain = w.henSlain              // goal-8 M7: the slaughter counter rides the save
	doc.TreeWork = copyIntMap(w.treeWork)
	doc.RockWork = copyIntMap(w.rockWork)
	if w.resScale > 0 {
		doc.ResourceScale = w.resScale
	}
	for _, b := range w.bushes {
		doc.Bushes = append(doc.Bushes, SaveBush{X: b.X, Y: b.Y, Berries: b.Berries})
	}
	for _, f := range w.field {
		doc.Field = append(doc.Field, SaveField{X: f.X, Y: f.Y, Planted: f.Planted, Growth: f.Growth, Roots: f.Roots})
	}
	for _, v := range w.villagers {
		sv := SaveVillager{
			ID: v.ID, Name: v.Name, X: v.X, Y: v.Y,
			Hunger: v.Hunger, Energy: v.Energy, Health: v.Health, Carry: v.Carry,
			CarryWood: v.CarryWood, CarryStone: v.CarryStone, CarryFish: v.CarryFish,
			FishWork: v.fishWork,
			WorkKind: v.workKind, WorkTile: v.workTile, StoneTile: v.stoneTile, BridgeTile: v.bridgeTile,
			Tool:   v.Tool,
			Fights: v.fights, Bucket: v.bucket, Poured: v.poured,
			Knows:           slices.Clone(v.Knows),
			WellBuilt:       v.WellBuilt,
			CanWrite:        v.CanWrite,
			BookWork:        v.bookWork,
			BookSubject:     v.bookSubject,
			ArchiveBuilt:    v.ArchiveBuilt,
			WriteDays:       v.writeDays,
			SchoolMornings:  v.schoolMornings,
			AtSchoolTicks:   v.atSchoolTicks,
			WasTeacher:      v.wasTeacher,
			Stride:          v.stride,
			FieldWalk:       v.fieldWalk,
			DayTalkDay:      v.dayTalkDay,
			DayTalkBegun:    v.dayTalkBegun,
			DayTalkPartners: append([]int(nil), v.dayTalkPartners...),
			LastDayTalk:     v.lastDayTalk,
			DayTalkUntil:    v.dayTalkUntil,
			ReactUntil:      v.reactUntil,
			ReactArrived:    v.reactArrived,
			Action:          v.Action, Dead: v.Dead, Sleeping: v.Sleeping,
			Job:          v.Job,
			IsChild:      v.IsChild,
			BornTick:     v.bornTick,
			Path:         append([][2]int(nil), v.path...),
			GatherIntent: v.gatherIntent,
			PlanIdx:      -1,
		}
		if v.mind.ID != 0 {
			mind := v.mind
			mind.Residents = append([]int(nil), v.mind.Residents...)
			sv.Mind = &mind
		}
		if v.reactAsk.ID != 0 {
			ask := v.reactAsk
			ask.Residents = append([]int(nil), v.reactAsk.Residents...)
			sv.ReactAsk = &ask
		}
		if v.reactActive {
			trip := v.reactTrip
			trip.Residents = append([]int(nil), v.reactTrip.Residents...)
			sv.ReactTrip = &trip
		}
		if v.shift != (ShiftState{}) {
			shift := v.shift
			sv.Shift = &shift
		}
		if v.person != (Person{}) { // also while the rule is off: it may come back on
			person := v.person
			sv.Person = &person
		}
		if doc.Calendar != nil {
			sv.Since = v.since
			if v.from != [2]string{} {
				sv.From = append([]string(nil), v.from[:]...) // a copy — inheritance rewrites v.from in place (M5)
			}
		}
		if v.Home >= 0 { // goal-4 M1c: the bed's building index
			home := v.Home
			sv.Home = &home
		}
		if v.plan != nil {
			sv.PlanGoal = v.plan.Goal
			sv.PlanSource = v.plan.Source
			sv.PlanSteps = v.plan.Steps
			sv.PlanIdx = v.planIdx
		}
		if v.ownPlan.Kind != "" {
			own := v.ownPlan
			sv.OwnPlan = &own
		}
		sv.OwnPlanNeed, sv.OwnPlanNext = v.ownPlanNeed, v.ownPlanNext
		for _, r := range v.recent {
			sv.Recent = append(sv.Recent, SaveDecision{
				Tick: r.Tick, Villager: v.Name, Action: r.Action,
				Target: r.Target, Say: r.Say, Reason: r.Reason,
			})
		}
		doc.Villagers = append(doc.Villagers, sv)
	}
	// M4: the save covers memories and relationship scores (PLAN save
	// contract — the keys checks/M4.sh and checks/M6.sh assert).
	for _, v := range w.villagers {
		for _, m := range v.memories {
			doc.Memories = append(doc.Memories, SaveMemory{
				Villager: v.Name, Tick: m.Tick, Kind: m.Kind, Text: m.Text,
				Other: m.Other, BushX: m.BushX, BushY: m.BushY,
			})
		}
	}
	for i, a := range w.villagers {
		for j, b := range w.villagers {
			if i == j || doc.Calendar != nil && w.Relation(i, j) == 0 {
				continue
			}
			doc.Relations = append(doc.Relations, SaveRelation{
				Villager: a.Name, Name: b.Name, Score: w.Relation(i, j),
			})
		}
	}
	// M7 (GOAL.md L42): the save document holds the decisions, plans and
	// per-tick hashes since the world's base tick — 0 for a fresh run (the
	// full history, so a replay rebuilds from the seed), the last autosave's
	// tick for a windowed autosave ("the decisions since the previous
	// autosave"), so a document stays small however long the village ran.
	doc.BaseTick = w.decisionBase
	doc.Decisions = nil
	for _, d := range w.decisions {
		if d.Tick > w.decisionBase {
			doc.Decisions = append(doc.Decisions, d)
		}
	}
	doc.Plans = nil
	for _, p := range w.planLog {
		if p.Tick > w.decisionBase {
			doc.Plans = append(doc.Plans, p)
		}
	}
	doc.God = append([]SaveGod(nil), w.godLog...)
	// goal-5 M2c / T3b: the world's rules ride the save document — with
	// RulesFormat 1 every rule and its value, so a world saved today goes on
	// under exactly the rules it was saved with whatever the registry's
	// defaults become (GOAL "Settings used in a run are part of the save").
	doc.RulesFormat = 1
	// T4: the document records how the live run's brain answered, so the
	// replay knows whether its model-first loop may consume a recorded
	// decision (a model-backed live run) or must leave it to the trigger
	// that recorded it (a stub world).
	if w.modelBacked() {
		doc.ModelRun = 1
	} else {
		doc.ModelRun = 2
	}
	for _, n := range w.reactPending {
		ev := n.Event
		ev.Residents = append([]int(nil), n.Event.Residents...)
		doc.ReactPending = append(doc.ReactPending, SaveReactNotice{Event: ev, Left: append([]int(nil), n.Left...)})
	}
	doc.ReactSeq = w.reactSeq
	doc.OwnPlanBegun, doc.OwnPlanReached, doc.OwnPlanGivenUp = w.ownPlanBegun, w.ownPlanReached, w.ownPlanGivenUp
	if len(w.ownPlanBegunBy) > 0 { // a copy: the live world keeps counting
		doc.OwnPlanBegunBy = make(map[string]int, len(w.ownPlanBegunBy))
		for k, n := range w.ownPlanBegunBy {
			doc.OwnPlanBegunBy[k] = n
		}
	}
	doc.OwnPlanNearBad = w.ownPlanNearBad
	if len(w.ownPlanReachedBy) > 0 {
		doc.OwnPlanReachedBy = make(map[string]int, len(w.ownPlanReachedBy))
		for k, n := range w.ownPlanReachedBy {
			doc.OwnPlanReachedBy[k] = n
		}
	}
	for _, r := range w.Rules().List() {
		doc.Rules = append(doc.Rules, SaveRule{Name: r.Name, Value: r.Value})
	}
	if w.decisionBase < len(w.hashes) {
		doc.Hashes = append([]uint64(nil), w.hashes[w.decisionBase:]...)
	}
	if w.decisionBase < len(w.states) {
		doc.States = append([]uint64(nil), w.states[w.decisionBase:]...)
	}
	return doc
}

// TrimLogs drops the recorded decisions, plans and per-tick hashes up to and
// including tick and sets the world's base to it (M7: the autosave just
// wrote them), so a village that runs for days keeps its save documents —
// and its memory — bounded however long the village ran.
func (w *World) TrimLogs(tick int) {
	w.decisionBase = tick
	ds := w.decisions[:0]
	for _, d := range w.decisions {
		if d.Tick > tick {
			ds = append(ds, d)
		}
	}
	w.decisions = ds
	ps := w.planLog[:0]
	for _, p := range w.planLog {
		if p.Tick > tick {
			ps = append(ps, p)
		}
	}
	w.planLog = ps
	if tick < len(w.hashes) {
		w.hashes = w.hashes[tick:]
	}
	if tick < len(w.states) {
		w.states = w.states[tick:]
	}
}

// scrubSaveDoc rewrites pre-change fallback reasons that carried a technical
// error (address/port/Go text) into the plain sentence, so an old save shows
// no address once loaded. Reasons are display text only; the hash is unaffected.
func scrubReason(r, villager string) string {
	idx := strings.Index(r, "model failed (")
	if idx < 0 {
		return r
	}
	rest := r[idx+len("model failed ("):]
	if end := strings.Index(rest, "), fallback: "); end >= 0 {
		name := villager
		if name == "" {
			name = "The villager"
		} else {
			name = "The AI did not answer, so " + name
		}
		return r[:idx] + name + " went by habit. " + rest[end+len("), fallback: "):]
	}
	if end := strings.Index(rest, ")"); end >= 0 {
		return r[:idx] + "The AI did not answer, so " + villager + " went by habit."
	}
	return r
}

func scrubSaveDoc(doc SaveDoc) SaveDoc {
	for i := range doc.Decisions {
		doc.Decisions[i].Reason = scrubReason(doc.Decisions[i].Reason, doc.Decisions[i].Villager)
	}
	for i := range doc.Villagers {
		for j := range doc.Villagers[i].Recent {
			doc.Villagers[i].Recent[j].Reason = scrubReason(doc.Villagers[i].Recent[j].Reason, doc.Villagers[i].Recent[j].Villager)
		}
	}
	return doc
}

// LoadSave rebuilds a world from a save document; a document that cannot
// describe a world is an error, never a half-loaded world.
func LoadSave(doc SaveDoc) (*World, error) {
	doc = scrubSaveDoc(beforeRules(doc))
	size := doc.mapSize()
	if err := CheckMapSize(size); err != nil {
		return nil, fmt.Errorf("save: %w", err)
	}
	if len(doc.Tiles) != size*size {
		return nil, fmt.Errorf("save: tiles must be %d entries, got %d", size*size, len(doc.Tiles))
	}
	if len(doc.Villagers) == 0 {
		return nil, fmt.Errorf("save: no villagers")
	}
	w := &World{
		seed:      doc.Seed,
		tick:      doc.Tick,
		size:      size,
		rng:       rand.New(rand.NewSource(doc.Seed)),
		tiles:     append([]int(nil), doc.Tiles...),
		bushAt:    map[int]int{},
		rainUntil: doc.RainUntil,
		resScale:  1,
		// goal-5 M2c: the spawn population rides the document, so a loaded
		// world re-saved for replay rebuilds the same world (0 = the stock 20).
		spawnCount:       doc.VillagerCount,
		bridgeWantedTick: -1,            // bridges.go: the wanted answer is recomputed on load
		bridgeChecked:    -3 * DayTicks, // bridges.go: the first plan may be measured at once
		village:          doc.Village,   // goal-4: the storehouse stock (zero for a pre-storehouse document)
		// goal-4 M1b: every map NewWorld holds, initialised (a nil map panics
		// on the first chop/quarry of a resumed world — LESSONS).
		stumpAt:          copyIntMap(doc.Stumps),
		saplings:         copyTileSet(doc.Saplings), // goal-8 M2 (a pre-M2 document reads no saplings)
		henSlain:         doc.HenSlain,              // goal-8 M7 (a pre-M7 document reads no counter)
		treeWork:         copyIntMap(doc.TreeWork),
		rockWork:         copyIntMap(doc.RockWork),
		rockAt:           copyIntMap(doc.Rocks),
		birthCooldown:    copyIntMap(doc.BirthCooldown), // goal-4 M1d (a pre-M1d document reads no cooldown)
		reactSeq:         doc.ReactSeq,                  // react.go
		ownPlanBegun:     doc.OwnPlanBegun,              // ownplans.go
		ownPlanReached:   doc.OwnPlanReached,            // ownplans.go
		ownPlanGivenUp:   doc.OwnPlanGivenUp,            // ownplans.go
		ownPlanBegunBy:   doc.OwnPlanBegunBy,            // ownplans.go
		ownPlanReachedBy: doc.OwnPlanReachedBy,          // ownplans.go
		ownPlanNearBad:   doc.OwnPlanNearBad,            // ownplans.go
		births:           doc.Births,
		deaths:           slices.Clone(doc.Deaths),
		wear:             copyIntMap(doc.Wear),
		stonePaths:       copyTileSet(doc.StonePaths),
		stoneBank:        copyIntMap(doc.StoneWork),
		bridgeWorkBank:   copyIntMap(doc.BridgeWork),
		bridgeTiles:      copyTileSet(doc.BridgeTiles), // bridges.go: standing squares, including a plan not yet done
	}
	for _, sb := range doc.Bridges { // bridges.go: done bridges stand, the plan resumes
		b := Bridge{Tiles: slices.Clone(sb.Tiles), Done: sb.Done, Saved: sb.Saved}
		if b.Done {
			w.bridges = append(w.bridges, b)
			if w.bridgeTiles == nil {
				w.bridgeTiles = map[int]bool{}
			}
			for _, t := range b.Tiles {
				w.bridgeTiles[t] = true
			}
		} else if w.bridge == nil {
			bb := b
			w.bridge = &bb
		}
	}
	for _, b := range doc.Buildings {
		w.buildings = append(w.buildings, Building{Kind: b.Kind, X: b.X, Y: b.Y, Done: b.Done, WoodNeed: b.WoodNeed, StoneNeed: b.StoneNeed, Work: b.Work, Dug: b.Dug, Hens: b.Hens, Eggs: b.Eggs, Burn: b.Burn, Wet: b.Wet, Ruined: b.Ruined, Why: b.Why, Books: slices.Clone(b.Books), WriterBuilt: b.WriterBuilt, Level: b.Level, Task: b.Task, Moved: b.Moved, Sized: b.Sized, Corner: b.Corner})
	}
	w.stage, w.upgraded = doc.Stage, doc.Upgraded
	w.workshopDone = doc.WorkshopDone // school.go (a pre-school document reads 0)
	w.teacherAnnounced = doc.TeacherAnnounced
	if doc.Fire != nil { // goal-9 M1: a pre-fire document reads no fire
		f := *doc.Fire
		f.Lost, f.Died = slices.Clone(f.Lost), slices.Clone(f.Died)
		w.fire = &f
	}
	for _, r := range doc.Fires {
		r.Lost, r.Died = slices.Clone(r.Lost), slices.Clone(r.Died)
		w.fires = append(w.fires, r)
	}
	if doc.Calendar != nil {
		w.calendar, w.seasons = *doc.Calendar, slices.Clone(doc.Seasons)
	}
	if doc.Move != nil {
		m := *doc.Move
		w.move = &m
	}
	if doc.Yard != nil {
		w.yard = *doc.Yard
	}
	if err := w.checkEvolve(); err != nil {
		return nil, err
	}
	if doc.ResourceScale > 0 {
		w.resScale = doc.ResourceScale
	}
	w.bushCap = int(BushCapacity * w.resScale)
	if w.bushCap < 1 {
		w.bushCap = 1
	}
	// As NewWorldSized does it. Not from the number of saved field tiles: farm
	// plots add to those, and the village would keep clear of a bigger field.
	w.fieldSize = max(1, int(math.Ceil(math.Sqrt(FieldSize*FieldSize*w.resScale))))
	for _, n := range doc.ReactPending { // react.go (a pre-reaction document reads none)
		ev := n.Event
		ev.Residents = append([]int(nil), n.Event.Residents...)
		w.reactPending = append(w.reactPending, reactNotice{Event: ev, Left: append([]int(nil), n.Left...)})
	}
	for _, b := range doc.Bushes {
		i := b.Y*w.size + b.X
		w.bushAt[i] = len(w.bushes)
		w.bushes = append(w.bushes, Bush{X: b.X, Y: b.Y, Berries: b.Berries})
	}
	for _, f := range doc.Field {
		w.field = append(w.field, FieldTile{X: f.X, Y: f.Y, Planted: f.Planted, Growth: f.Growth, Roots: f.Roots})
		w.fieldGen++
	}
	for _, sv := range doc.Villagers {
		job := sv.Job
		if job == "" { // a pre-goal-4 document: the villager had no job
			job = "none"
		}
		v := Villager{
			ID: sv.ID, Name: sv.Name, X: sv.X, Y: sv.Y,
			Hunger: sv.Hunger, Energy: sv.Energy, Health: sv.Health, Carry: sv.Carry,
			CarryWood: sv.CarryWood, CarryStone: sv.CarryStone, CarryFish: sv.CarryFish,
			fishWork: sv.FishWork,
			workKind: sv.WorkKind, workTile: sv.WorkTile, stoneTile: sv.StoneTile, bridgeTile: sv.BridgeTile,
			Tool:   sv.Tool,
			fights: sv.Fights, bucket: sv.Bucket, poured: sv.Poured,
			Knows:           append([]string(nil), sv.Knows...),
			WellBuilt:       sv.WellBuilt,
			CanWrite:        sv.CanWrite,
			bookWork:        sv.BookWork,
			bookSubject:     sv.BookSubject,
			ArchiveBuilt:    sv.ArchiveBuilt,
			writeDays:       sv.WriteDays,
			schoolMornings:  sv.SchoolMornings,
			atSchoolTicks:   sv.AtSchoolTicks,
			wasTeacher:      sv.WasTeacher,
			stride:          sv.Stride,
			fieldWalk:       sv.FieldWalk,
			dayTalkDay:      sv.DayTalkDay,
			dayTalkBegun:    sv.DayTalkBegun,
			dayTalkPartners: append([]int(nil), sv.DayTalkPartners...),
			lastDayTalk:     sv.LastDayTalk,
			dayTalkUntil:    sv.DayTalkUntil,
			reactUntil:      sv.ReactUntil,
			reactArrived:    sv.ReactArrived,
			Action:          sv.Action, Dead: sv.Dead, Sleeping: sv.Sleeping,
			Job:          job,
			path:         append([][2]int(nil), sv.Path...),
			gatherIntent: sv.GatherIntent,
			Home:         -1, // a pre-M1c document reads "sleeps outside"
			IsChild:      sv.IsChild,
			bornTick:     sv.BornTick,
			since:        sv.Since,
		}
		if sv.Mind != nil {
			v.mind = *sv.Mind
		}
		if sv.ReactAsk != nil {
			v.reactAsk, v.reactNeed = *sv.ReactAsk, true
		}
		if sv.ReactTrip != nil {
			v.reactActive, v.reactTrip = true, *sv.ReactTrip
		}
		copy(v.from[:], sv.From)
		if sv.Home != nil {
			v.Home = *sv.Home
		}
		if sv.Shift != nil {
			v.shift = *sv.Shift
		}
		if sv.Person != nil {
			v.person = *sv.Person
		}
		if sv.PlanGoal != "" || len(sv.PlanSteps) > 0 {
			v.plan = &Plan{Goal: sv.PlanGoal, Steps: sv.PlanSteps, Source: sv.PlanSource}
			v.planIdx = sv.PlanIdx
		} else {
			v.planIdx = -1
		}
		if sv.OwnPlan != nil {
			v.ownPlan = *sv.OwnPlan
		}
		v.ownPlanNeed, v.ownPlanNext = sv.OwnPlanNeed, sv.OwnPlanNext
		for _, r := range sv.Recent {
			v.recent = append(v.recent, RecentDecision{
				Tick: r.Tick, Action: r.Action, Target: r.Target, Say: r.Say, Reason: r.Reason,
			})
		}
		w.villagers = append(w.villagers, v)
	}
	w.initRelations()
	// M4: a save that carries relations restores them (one-sided scores,
	// GOAL.md "Relationships"); a document without them keeps the zero pairs.
	byName := map[string]int{}
	for i, v := range w.villagers {
		byName[v.Name] = i
	}
	for _, r := range doc.Relations {
		i, oki := byName[r.Villager]
		j, okj := byName[r.Name]
		if oki && okj && i != j {
			w.relations[i][j] = r.Score
		}
	}
	for _, m := range doc.Memories {
		if i, ok := byName[m.Villager]; ok {
			w.villagers[i].memories = append(w.villagers[i].memories, Memory{
				Tick: m.Tick, Kind: m.Kind, Text: m.Text, Other: m.Other,
				BushX: m.BushX, BushY: m.BushY,
			})
		}
	}
	w.decisions = append([]SaveDecision(nil), doc.Decisions...)
	w.decisionBase = doc.BaseTick // M7: a windowed save keeps its window
	w.docModelRun = doc.ModelRun  // T4
	w.planLog = append([]SavePlan(nil), doc.Plans...)
	w.godLog = append([]SaveGod(nil), doc.God...)
	// goal-5 M2c: the changed rules ride the save; an unknown name or an
	// out-of-range value is an error, never a half-loaded world. A world whose
	// document carries god actions or rule overrides is admin-touched (GOAL
	// "Facts about the target").
	// T3b: a document without RulesFormat 1 is a pre-change save — the old
	// build recorded only the rules it had changed, so a world saved with the
	// pre-change defaults (shifts 0, storehouse_cap 100, catch_fish 1) carries
	// no record of them. The load keeps those rules and the world goes on
	// under them; a document's own recorded rules still apply on top.
	if doc.RulesFormat != 1 {
		if err := applyPreChangeDefaults(w); err != nil {
			return nil, err
		}
	}
	for _, r := range doc.Rules {
		if err := w.Rules().Set(r.Name, r.Value); err != nil {
			return nil, err
		}
	}
	// A full-rule-set document records every rule, so its admin-touched mark
	// comes from the rules that differ from the defaults, not from the list's
	// length; a pre-change document keeps the old mark (changed rules it
	// recorded, or god actions).
	w.adminTouched = slices.ContainsFunc(doc.God, func(g SaveGod) bool { return !isOff(g) })
	if doc.RulesFormat == 1 {
		for _, r := range w.Rules().List() {
			if r.Changed && !asBefore(r.Name, r.Value) { // 0 in an old world; an admin's change is in the god log
				w.adminTouched = true
				break
			}
		}
	} else if len(doc.Rules) > 0 {
		w.adminTouched = true
	}
	w.hashes = append([]uint64(nil), doc.Hashes...)
	w.states = append([]uint64(nil), doc.States...)
	w.dayActions = map[string]int{}
	// M5's sourceCounts must exist on a loaded world too: serve --load wires a
	// brain and the first applied decision tallies into it (nil map = panic).
	w.sourceCounts = map[string]int{}
	w.daySources = map[string]int{}
	w.lastDaySrc = map[string]int{}
	w.dayRoutines, w.lastDayRouts = 0, 0
	// M1a's class/ask counters likewise (LESSONS: a map added to NewWorld must
	// be initialised in LoadSave).
	w.classCounts = map[string]int{}
	w.askCounts = map[string]int{}
	w.initAskState() // M1b-2: the spacing clock and met-today pairs start fresh on a load
	w.loadLives(doc.Lives)
	return w, nil
}

// Decisions returns every decision recorded so far, in order (GOAL.md L32).
func (w *World) Decisions() []SaveDecision {
	return append([]SaveDecision(nil), w.decisions...)
}

// GodActions returns every god action recorded so far, in order.
func (w *World) GodActions() []SaveGod {
	return append([]SaveGod(nil), w.godLog...)
}

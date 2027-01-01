package sim

// goal-9 M1 (GOAL "What a fire is"): a house burns down. `disasters` counts
// all disasters together and `fire` switches this one kind; disastersOn() is
// the gate. A fire is one at a time and may hold several buildings; it starts
// by the admin's button (AdminFire, the POST /api/admin/fire handler) and
// burns each alight building tick by tick — smoke up to 6, then flames — until
// fire_burn ticks have gone (twice that for a building of level > 0, the stone
// house and the big storehouse), then the building is a ruin. M5's fires come
// by themselves, M4's water puts them out, M6 spreads them; this file is what
// M1 owes: the rules, the start, the burn, the ruin, the record and the hash.

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// FireSmokeTicks is how long a building smokes before it shows flames: Burn
// runs 1..FireSmokeTicks as smoke and above it as flames (village.go's Burn
// comment; the page's `burning` reads the same line, PLAN goal-9 M2).
const FireSmokeTicks = 6

// Fire is the fire burning now, nil when there is none (PLAN goal-9 "State").
type Fire struct {
	Start   int      `json:"start"`            // the tick it began
	Level   int      `json:"level"`            // the disasters level it began at
	Homes   int      `json:"homes"`            // the finished houses standing when it began
	Lost    []string `json:"lost,omitempty"`   // the kinds burned down so far, in order
	Fought  int      `json:"fought,omitempty"` // water pourings on it (M4)
	Cause   string   `json:"cause"`            // "a hearth", "the summer heat" or "an admin"
	Kind    string   `json:"kind"`             // the first building it struck
	X       int      `json:"x"`                // where that building stands
	Y       int      `json:"y"`
	Deadly  bool     `json:"deadly,omitempty"`  // M8: it can kill
	Trapped string   `json:"trapped,omitempty"` // M8: who sleeps inside and cannot get out
	Died    []string `json:"died,omitempty"`    // M8: the names it killed
	Goods   int      `json:"goods,omitempty"`   // M6: the goods a storehouse took with it
}

// FireRecord is a fire that is over (PLAN goal-9 "State"; M9 reads them).
type FireRecord struct {
	Start    int      `json:"start"`
	End      int      `json:"end"`
	Building string   `json:"building"`
	X        int      `json:"x"`
	Y        int      `json:"y"`
	Cause    string   `json:"cause"`
	Lost     []string `json:"lost,omitempty"`
	Goods    int      `json:"goods,omitempty"`
	Died     []string `json:"died,omitempty"`
	Fought   int      `json:"fought,omitempty"`
}

// disastersOn reports whether disasters may strike this village.
func (w *World) disastersOn() bool {
	return w.Rule("disasters") > 0 && w.Rule("fire") > 0 && w.shiftsOn()
}

// burns reports whether a building of this shape can catch fire: finished,
// and not a quarry pit, a farm plot or a well (GOAL "What burns").
func burns(b Building) bool {
	return b.Done && b.Kind != "quarry_pit" && b.Kind != "farm_plot" && b.Kind != "well"
}

// usable reports whether a building can be used: finished and not alight.
func usable(b Building) bool {
	return b.Done && b.Burn == 0
}

// fireReason says why building i cannot catch fire, "" when it can.
func (w *World) fireReason(i int) string {
	switch {
	case !w.shiftsOn():
		return "the rule shifts is off"
	case w.Rule("fire") == 0:
		return "fire is off"
	case w.fire != nil:
		return "a fire burns already"
	case w.IsRaining():
		return "it rains"
	case i < 0 || i >= len(w.buildings):
		return "no such building"
	case !w.buildings[i].Done:
		return "it is not finished"
	case !burns(w.buildings[i]):
		return "a " + strings.ReplaceAll(w.buildings[i].Kind, "_", " ") + " does not burn"
	case w.move != nil && (w.move.Old == i || w.move.New == i):
		return "it is being moved"
	case w.buildings[i].Kind == "storehouse" && w.usableStores() <= 1:
		return "it is the last usable storehouse"
	case w.buildings[i].Kind == "house" && 2*(w.housesStanding()-1) < w.housesStanding():
		return "fewer than half of the houses would be left"
	}
	return ""
}

// housesStanding is the number of finished houses (the fires' "homes").
func (w *World) housesStanding() int {
	n := 0
	for _, b := range w.buildings {
		if b.Kind == "house" && b.Done {
			n++
		}
	}
	return n
}

// usableStores is the number of storehouses that can be used.
func (w *World) usableStores() int {
	n := 0
	for _, b := range w.buildings {
		if b.Kind == "storehouse" && usable(b) {
			n++
		}
	}
	return n
}

// startFire puts building i alight: the fire is on, the building smokes from
// its first tick, and an upgrade under way is dropped (dropUpgrades). It wakes
// everybody asleep whose home it is, and clears the walk of everybody whose
// path ends inside the building or on its door (goal-9 M3: nobody enters
// flames — clearTheWay moves out who stands there).
func (w *World) startFire(i int, cause string) {
	b := &w.buildings[i]
	w.fire = &Fire{
		Start: w.tick, Level: w.Rule("disasters"), Homes: w.housesStanding(),
		Kind: b.Kind, X: b.X, Y: b.Y, Cause: cause,
	}
	w.rollDeadly(i)
	w.lightUp(i)
	w.dropUpgrades()
	w.say("Fire: smoke over the %s at (%d, %d), %s set it alight.", b.name(), b.X, b.Y, cause)
}

// fireDeathsPct is the share of the level's deaths a fire can be deadly
// with (GOAL "People": a fire can kill, but rarely, and only somebody who
// fights it or sleeps inside — at level 1 nobody dies).
var fireDeathsPct = [4]int{0, 0, 25, 50}

// rollDeadly rolls whether the fire can kill (goal-9 M8a): dice(10000,
// "deadly", tick) below fire_deaths times the level's deaths percent makes
// it Deadly, and then the dice picks one of the adults asleep inside —
// asleep, Home the building, within 2 squares of its door — as Trapped. The
// trapped one does not wake, does not help and is not moved out; it wakes
// when the building is saved or the fire ends.
func (w *World) rollDeadly(i int) {
	f := w.fire
	if w.dice(10000, "deadly", w.tick) >= w.Rule("fire_deaths")*fireDeathsPct[min(f.Level, 3)] {
		return
	}
	f.Deadly = true
	b := &w.buildings[i]
	_, fh := b.Span()
	dx, dy := b.X, b.Y+fh // the first square at the door
	var cands []int
	for j := range w.villagers {
		v := &w.villagers[j]
		if v.Dead || v.IsChild || !v.Sleeping || v.Home != i {
			continue
		}
		if max(abs(v.X-dx), abs(v.Y-dy)) <= 2 {
			cands = append(cands, j)
		}
	}
	if len(cands) > 0 {
		f.Trapped = w.villagers[cands[w.dice(len(cands), "trapped", w.tick)]].Name
	}
}

// isTrapped reports whether villager i is the one the fire trapped.
func (w *World) isTrapped(i int) bool {
	return w.fire != nil && w.fire.Trapped == w.villagers[i].Name
}

// wakeTrapped wakes the villager the fire trapped when their building is
// saved (goal-9 M8a): j >= 0 wakes them only when their home is that
// building; j < 0 wakes them whenever their home still stands.
func (w *World) wakeTrapped(j int) {
	if w.fire == nil || w.fire.Trapped == "" {
		return
	}
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Name != w.fire.Trapped {
			continue
		}
		if j >= 0 && v.Home != j || j < 0 && v.Home < 0 {
			return
		}
		v.Sleeping = false
		return
	}
}

// lightUp puts building i alight and clears the way into it (goal-9 M3:
// nobody enters flames): it wakes everybody asleep whose home it is, and
// clears the walk of everybody whose path ends inside the building or on its
// door. M6's spread runs the same for a building that catches.
func (w *World) lightUp(i int) {
	b := &w.buildings[i]
	b.Burn, b.Wet = 1, w.Rule("fire_buckets")
	fw, fh := b.Span()
	for j := range w.villagers {
		v := &w.villagers[j]
		if v.Dead {
			continue
		}
		if v.Sleeping && v.Home == i && !w.isTrapped(j) {
			v.Sleeping = false
		}
		if len(v.path) == 0 {
			continue
		}
		p := v.path[len(v.path)-1]
		inside := p[0] >= b.X && p[0] < b.X+fw && p[1] >= b.Y && p[1] < b.Y+fh
		door := p[1] == b.Y+fh && p[0] >= b.X && p[0] < b.X+fw
		if inside || door {
			v.path, v.shift.Goal, v.workKind = nil, "", ""
		}
	}
}

// ruin takes building i down to what is left of it: the fire has burned it
// long enough. Its people sleep outside from this tick. A storehouse takes
// with it its share of the village stock (goal-9 M6).
func (w *World) ruin(i int) {
	b := &w.buildings[i]
	if w.wouldDeadEnd(i) { // goal-9 M7: the fire in it goes out and it stays whole
		b.Burn, b.Wet = 0, 0
		w.wakeTrapped(i) // goal-9 M8a: the building is saved, the trapped one wakes
		return
	}
	name := b.name()
	over := ""
	if b.Kind == "storehouse" {
		// Its share of the stock, reckoned before it is gone: the room it
		// had against the village's whole room, of each kind, rounded down.
		share, room := w.holds(*b), w.villageCapacity()
		take := func(n int) int {
			if room <= 0 || n <= 0 {
				return 0
			}
			return min(n*share/room, n)
		}
		food, wood, stone, fish, tools := take(w.village.Food), take(w.village.Wood),
			take(w.village.Stone), take(w.village.Fish), take(w.village.Tools)
		w.village.Food, w.village.Wood, w.village.Stone = w.village.Food-food, w.village.Wood-wood, w.village.Stone-stone
		w.village.Fish, w.village.Tools = w.village.Fish-fish, w.village.Tools-tools
		w.fire.Goods += food + wood + stone + fish + tools
		var parts []string
		for _, p := range []struct {
			n    int
			what string
		}{{food, "food"}, {wood, "wood"}, {stone, "stone"}, {fish, "fish"}, {tools, "tools"}} {
			if p.n > 0 {
				parts = append(parts, fmt.Sprintf("%d %s", p.n, p.what))
			}
		}
		switch len(parts) {
		case 0:
		case 1:
			over = " with " + parts[0]
		default:
			over = " with " + strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
		}
	}
	b.Done, b.Task, b.Ruined = false, "ruin", w.tick
	if b.Kind == "archive" && len(b.Books) > 0 { // writing: the books go with it
		if len(b.Books) == 1 {
			w.say("Fire: the archive's book burned.")
		} else {
			w.say("Fire: the archive's %d books burned.", len(b.Books))
		}
		for j := range w.villagers { // a book in the making is put down
			if v := &w.villagers[j]; v.workTile == i && (v.workKind == "write" || v.workKind == "read") {
				v.bookWork, v.bookSubject, v.workKind, v.workTile = 0, "", "", -1
			}
		}
	}
	b.Books = nil
	b.Hens, b.Eggs = 0, 0
	b.WoodNeed, b.StoneNeed, b.Work = 0, 0, 0
	b.Burn, b.Wet = 0, 0
	// react.go: the close people hear of it — before the residents lose
	// their home below, or noteFire finds nobody who lived here.
	w.noteFire(i)
	for j := range w.villagers {
		if w.villagers[j].Home == i {
			w.villagers[j].Home = -1
		}
	}
	w.fire.Lost = append(w.fire.Lost, b.Kind)
	w.say("Fire: the %s at (%d, %d) has burned down%s.", name, b.X, b.Y, over)
	w.fireDeaths(i) // goal-9 M8b: the collapse can kill
}

// fireMaxDead is the most a fire can kill at each disasters level (goal-9
// M8b), read live at the roll so lowering the level mid-fire saves everybody.
var fireMaxDead = [4]int{0, 0, 1, 2}

// fireDeaths kills at the building i that has just collapsed (goal-9 M8b):
// the one trapped dies if it was inside the flames (its footprint or the
// door row), else the dice picks one helper within a square of it; nobody
// there means nobody dies, and never more than fireMaxDead for the current
// level. Each victim goes into the transient w.burned, which this tick's
// death block reads and treats like health 0.
func (w *World) fireDeaths(i int) {
	f := w.fire
	if f == nil || !f.Deadly || len(f.Died) >= fireMaxDead[min(w.Rule("disasters"), 3)] {
		return
	}
	b := &w.buildings[i]
	fw, fh := b.Span()
	inFlames := func(j int) bool {
		v := &w.villagers[j]
		if _, burned := w.burned[j]; burned {
			return false
		}
		return (v.X >= b.X && v.X < b.X+fw && v.Y >= b.Y && v.Y < b.Y+fh) || v.Y == b.Y+fh
	}
	if f.Trapped != "" {
		for j := range w.villagers {
			if !w.villagers[j].Dead && w.villagers[j].Name == f.Trapped && inFlames(j) {
				w.burnOne(j, b)
				return
			}
		}
	}
	var cands []int
	for j := range w.villagers {
		v := &w.villagers[j]
		if v.Dead || !v.fights || w.fireDistance(j, i) > 1 {
			continue
		}
		if _, burned := w.burned[j]; burned {
			continue
		}
		cands = append(cands, j)
	}
	if len(cands) > 0 {
		w.burnOne(cands[w.dice(len(cands), "fire death", w.tick, i)], b)
	}
}

// burnOne marks villager j as killed by the fire in building b: the death
// block of this tick reads w.burned, and the name goes to the fire's Died.
func (w *World) burnOne(j int, b *Building) {
	if w.burned == nil {
		w.burned = map[int]string{}
	}
	w.burned[j] = "killed by the fire in the " + b.name()
	w.fire.Died = append(w.fire.Died, w.villagers[j].Name)
}

// wouldDeadEnd reports whether burning building i down would leave the village
// without a store or with too few homes (goal-9 M7, GOAL outcome 7): another
// usable storehouse, and at least half of the fire's homes, would have to be
// left — when not, the fire in the building goes out and it stays whole.
func (w *World) wouldDeadEnd(i int) bool {
	b := &w.buildings[i]
	if b.Kind == "storehouse" && w.usableStores() < 1 {
		return true // i is alight, so usableStores counts the others
	}
	if b.Kind == "house" && 2*(w.housesStanding()-1) < w.fire.Homes {
		return true // housesStanding still counts i, Done until now
	}
	return false
}

// fireTick burns what is alight and ends the fire when nothing burns any
// more. It runs every tick, also with shifts off; the rules put a fire out at
// once, buildings whole, when fire is 0, shifts are off, or disasters went from
// above 0 to 0 — a fire begun at level 0 burns on.
func (w *World) fireTick() {
	f := w.fire
	if f == nil {
		return
	}
	if w.Rule("fire") == 0 || !w.shiftsOn() || w.Rule("disasters") == 0 && f.Level > 0 {
		w.endFire(false)
		return
	}
	if w.IsRaining() { // rain puts the whole fire out at once, buildings whole
		w.endFireLine(fmt.Sprintf("Fire: the rain has put out the fire at (%d, %d).", f.X, f.Y), false)
		return
	}
	for i := range w.buildings {
		b := &w.buildings[i]
		if b.Burn == 0 {
			continue
		}
		b.Burn++
		limit := w.Rule("fire_burn")
		if b.Level > 0 { // the stone house and the big storehouse burn half as fast
			limit *= 2
		}
		if b.Burn >= limit {
			w.ruin(i)
		}
	}
	w.spreadFire()
	for i := range w.buildings {
		if w.buildings[i].Burn > 0 {
			return // something still burns
		}
	}
	// Out by water when water was poured and nothing burned down: a building
	// stops burning whole at Wet 0 and only a ruin adds to Lost.
	w.endFire(f.Fought > 0 && len(f.Lost) == 0)
}

// spreadFire runs on the ticks a building has been alight a multiple of 12
// (goal-9 M6): every building with at most one free square between the two
// footprints (diagonal counts) catches with fire_spread percent, by the dice
// over the tick and both positions. It must pass fireReason without its "a
// fire burns already" part, with homes counted against w.fire.Homes, and
// w.fire.Lost plus the buildings now burning must stay below the most for the
// current level — so level 1 and a fire begun by the button at level 0 never
// spread, and a level lowered mid-fire lets what burns go on without a new
// catch.
func (w *World) spreadFire() {
	f := w.fire
	maxLost := fireMaxLost[min(w.Rule("disasters"), 3)]
	burning := 0
	for i := range w.buildings {
		if w.buildings[i].Burn > 0 {
			burning++
		}
	}
	for i := range w.buildings {
		bi := &w.buildings[i]
		if bi.Burn == 0 || bi.Burn%12 != 0 {
			continue
		}
		for j := range w.buildings {
			if len(f.Lost)+burning >= maxLost {
				break // the most for the level is reached
			}
			if j == i || w.buildings[j].Burn > 0 || w.spreadReason(j) != "" {
				continue
			}
			bj := &w.buildings[j]
			if !nearFootprints(*bi, *bj) {
				continue
			}
			if w.dice(100, "spread", w.tick, bi.X, bi.Y, bj.X, bj.Y) >= w.Rule("fire_spread") {
				continue
			}
			w.lightUp(j)
			burning++
			w.say("Fire: it has reached the %s at (%d, %d).", bj.name(), bj.X, bj.Y)
		}
	}
}

// spreadReason says why building i cannot catch from a fire that burns, ""
// when it can: fireReason without its "a fire burns already" part, with the
// homes counted against the fire's own Homes.
func (w *World) spreadReason(i int) string {
	f := w.fire
	switch {
	case !w.shiftsOn():
		return "the rule shifts is off"
	case w.Rule("fire") == 0:
		return "fire is off"
	case w.IsRaining():
		return "it rains"
	case i < 0 || i >= len(w.buildings):
		return "no such building"
	case !w.buildings[i].Done:
		return "it is not finished"
	case !burns(w.buildings[i]):
		return "a " + strings.ReplaceAll(w.buildings[i].Kind, "_", " ") + " does not burn"
	case w.move != nil && (w.move.Old == i || w.move.New == i):
		return "it is being moved"
	case w.buildings[i].Kind == "storehouse" && w.usableStores() <= 1:
		return "it is the last usable storehouse"
	case w.buildings[i].Kind == "house":
		standing := f.Homes
		for _, kind := range f.Lost {
			if kind == "house" {
				standing--
			}
		}
		if 2*(standing-1) < standing {
			return "fewer than half of the houses would be left"
		}
	}
	return ""
}

// nearFootprints reports whether at most one free square lies between the
// two footprints, diagonal counts.
func nearFootprints(a, b Building) bool {
	aw, ah := a.Span()
	bw, bh := b.Span()
	gx := max(a.X-(b.X+bw), b.X-(a.X+aw), 0)
	gy := max(a.Y-(b.Y+bh), b.Y-(a.Y+ah), 0)
	return max(gx, gy) <= 1
}

// fireMaxLost is the most buildings a fire may lose by the disasters level
// (PLAN goal-9 "By level").
var fireMaxLost = [4]int{1, 1, 2, 5}

// endFire ends the fire: its record goes into the village's history, every
// trace of it leaves the buildings, the helpers are freed (M10 reads `poured`
// just before this reset) and the feed says it is out — and, when water put
// it out, how many people carried it.
func (w *World) endFire(byWater bool) { w.endFireLine("", byWater) }

// endFireLine ends the fire with rain's line instead of the out line.
func (w *World) endFireLine(rain string, byWater bool) {
	f := w.fire
	if f == nil {
		return
	}
	w.fires = append(w.fires, FireRecord{
		Start: f.Start, End: w.tick, Building: f.Kind, X: f.X, Y: f.Y,
		Cause: f.Cause, Lost: slices.Clone(f.Lost), Goods: f.Goods,
		Died: slices.Clone(f.Died), Fought: f.Fought,
	})
	w.ideas() // goal-9 M10: the idea comes out of the fire, before the reset
	carried := 0
	if byWater {
		for i := range w.villagers {
			if w.villagers[i].poured > 0 {
				carried++
			}
		}
	}
	for i := range w.villagers {
		w.villagers[i].fights, w.villagers[i].bucket, w.villagers[i].poured = false, false, 0
	}
	for i := range w.buildings {
		w.buildings[i].Burn, w.buildings[i].Wet = 0, 0
	}
	w.wakeTrapped(-1) // goal-9 M8a: the fire is over, whoever is trapped wakes
	w.fire = nil
	switch {
	case rain != "":
		w.say(rain)
	case byWater && carried > 0:
		w.say("Fire: the fire at (%d, %d) is out, %d people carried water.", f.X, f.Y, carried)
	default:
		w.say("Fire: the fire at (%d, %d) is out.", f.X, f.Y)
	}
}

// fireLevelPct is the share of a fire's chance by the disasters level (PLAN
// goal-9 "By level").
var fireLevelPct = [4]int{0, 35, 100, 300}

// fireDay is called every tick of Tick and starts at most one fire a day, at
// the hour the world's own dice picks for that day (goal-9 M5: fires come by
// themselves). Nothing strikes while disasters is off, before fire_safe_days
// days, while it rains or while a fire burns. The chance is
// fire_chance * levelPct of 100000 a day, a quarter of it in spring and
// autumn and five eighths of it without the years rule; the summer heat
// strikes any building that can catch fire, every other season a hearth
// strikes only houses in which somebody lives. The building is picked by the
// dice from the list in list order; an empty list leaves the day without a
// fire. The rules are read at the roll, so a change of disasters counts from
// the next roll.
func (w *World) fireDay() {
	day := w.tick / DayTicks
	if w.tick%DayTicks != w.dice(144, "hour", day) {
		return
	}
	if !w.disastersOn() || day < w.Rule("fire_safe_days") || w.IsRaining() || w.fire != nil {
		return
	}
	chance := w.Rule("fire_chance") * fireLevelPct[min(w.Rule("disasters"), 3)]
	cause := "a hearth"
	switch w.Season().Name {
	case "summer":
		cause = "the summer heat"
	case "spring", "autumn":
		chance /= 4
	case "":
		chance = chance * 5 / 8 // shifts 0: always five eighths
	}
	if w.dice(100000, "fire", day) >= chance {
		return
	}
	var ok []int
	for i := range w.buildings {
		if w.fireReason(i) != "" {
			continue
		}
		if cause == "a hearth" && (w.buildings[i].Kind != "house" || !w.someoneLives(i)) {
			continue
		}
		ok = append(ok, i)
	}
	if len(ok) == 0 {
		return // an empty list means no fire that day
	}
	w.startFire(ok[w.dice(len(ok), "fire", w.tick)], cause)
}

// someoneLives reports whether a living villager calls building i home.
func (w *World) someoneLives(i int) bool {
	for j := range w.villagers {
		if !w.villagers[j].Dead && w.villagers[j].Home == i {
			return true
		}
	}
	return false
}

// AdminFire starts a fire on building i — the admin's button (GOAL "How a
// person uses it": the button works also when disasters is 0). With i < 0 the
// world's own dice pick among the buildings that can catch fire. The god
// action records the picked index, so a replay strikes the same building.
func (w *World) AdminFire(i int) error {
	if i < 0 {
		var ok []int
		for j := range w.buildings {
			if w.fireReason(j) == "" {
				ok = append(ok, j)
			}
		}
		if len(ok) == 0 {
			return errors.New("there is no building that can catch fire")
		}
		i = ok[w.dice(len(ok), "fire", w.tick)]
	}
	if why := w.fireReason(i); why != "" {
		return errors.New(why)
	}
	w.startFire(i, "an admin")
	w.RecordGod("fire", SaveGod{ID: i})
	return nil
}

// dice is the world's own chance (PLAN goal-9 "Chance"): fnv-1a over the
// seed, what and the numbers k, the splitmix64 finaliser, then mod n. Never
// math/rand and never a walk over a map, so every world draws the same.
func (w *World) dice(n int, what string, k ...int) int {
	if n <= 0 {
		return 0
	}
	h := &quickHash{sum: fnvStart}
	putInt(h, w.seed)
	putStr(h, what)
	for _, x := range k {
		putInt(h, int64(x))
	}
	s := h.Sum64()
	s = (s ^ (s >> 30)) * 0xbf58476d1ce4e5b9
	s = (s ^ (s >> 27)) * 0x94d049bb133111eb
	s ^= s >> 31
	return int(s % uint64(n))
}

// hashFire adds what the fire knows to the state hash (GOAL
// "Conventions"). It runs only once a fire has ever started, so a world where
// nobody ever struck one keeps the hash from before this goal.
func (w *World) hashFire(h *quickHash) {
	if f := w.fire; f != nil {
		putInt(h, 1)
		putInt(h, int64(f.Start))
		putInt(h, int64(f.Level))
		putInt(h, int64(f.Homes))
		putStr(h, strings.Join(f.Lost, ","))
		putInt(h, int64(f.Fought))
		putStr(h, f.Cause)
		putStr(h, f.Kind)
		putInt(h, int64(f.X))
		putInt(h, int64(f.Y))
		putByte(h, b2(f.Deadly))
		putStr(h, f.Trapped)
		putStr(h, strings.Join(f.Died, ","))
		putInt(h, int64(f.Goods))
	} else {
		putInt(h, 0)
	}
	putInt(h, int64(len(w.fires)))
	for _, r := range w.fires {
		putInt(h, int64(r.Start))
		putInt(h, int64(r.End))
		putStr(h, r.Building)
		putInt(h, int64(r.X))
		putInt(h, int64(r.Y))
		putStr(h, r.Cause)
		putStr(h, strings.Join(r.Lost, ","))
		putInt(h, int64(r.Goods))
		putStr(h, strings.Join(r.Died, ","))
		putInt(h, int64(r.Fought))
	}
	for i := range w.buildings {
		putInt(h, int64(w.buildings[i].Burn))
		putInt(h, int64(w.buildings[i].Wet))
		putInt(h, int64(w.buildings[i].Ruined))
	}
	for i := range w.villagers { // goal-9 M4: the fight rides the hash with the fire
		putByte(h, b2(w.villagers[i].fights))
		putByte(h, b2(w.villagers[i].bucket))
		putInt(h, int64(w.villagers[i].poured))
		putStr(h, strings.Join(w.villagers[i].Knows, ",")) // goal-9 M10: the knowledge rides too
		putInt(h, int64(w.villagers[i].WellBuilt))         // goal-9 M12: the last build tick rides too
	}
}

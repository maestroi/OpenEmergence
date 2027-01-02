package sim

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// A village goes through the stages in village.go. It builds
// what stands already up to something better, takes buildings down, and with the
// rule `rebuild` moves them to a better spot. The village decides this itself, a
// moment before people choose their work, so nobody is asked anything more. Work
// on a building that stands is a site like any other (openSites), after the new
// buildings and never while food is short.

// Numbers chosen by measuring (evolve_proof_test.go).
const (
	planAt       = 35 // the tick of the day the village makes its plans
	shortAt      = 20 // food in store, in tenths of a day: with less nothing is upgraded, moved or taken down
	upgradeEvery = 6  // days between two upgrades that no lack of beds asks for, so that there is work for months
	stayDays     = 30 // how long a moved building stays put, and has to pay back its move
	paysBack     = 3  // a move saves this many times the steps it takes
)

// villageVoice is who speaks in the feed when the village as a whole does something.
const villageVoice = "village"

// Move is the one move under way: the buildings list has the old one and the
// new one, and For is the building that will stand on the old spot, if any.
type Move struct {
	Old int    `json:"old"`
	New int    `json:"new"`
	For string `json:"for,omitempty"`
}

// say puts a line of the village in the feed.
func (w *World) say(format string, args ...any) {
	ev := Event{Tick: w.tick, Villager: villageVoice, Action: villageVoice, Reason: fmt.Sprintf(format, args...)}
	w.pushFeed(ev)
	w.news = append(w.news, ev)
}

// short reports whether there is too little food to work on what stands already.
func (w *World) short() bool { return w.foodReserve(w.Survivors()) < shortAt }

// made is the upgrade building b came from, all zero for a first version.
func (b Building) made() upgrade { return stages[b.Level].upgrades[b.Kind] }

func (b Building) name() string {
	if !b.Done && b.Task == "ruin" { // goal-9 M1: what is left of a burned building
		return "ruin"
	}
	if b.Level > 0 {
		return b.made().name
	}
	return strings.ReplaceAll(b.Kind, "_", " ")
}

// Name is what building i is called.
func (w *World) Name(i int) string { return w.buildings[i].name() }

// holds is what storehouse b has room for.
func (w *World) holds(b Building) int {
	return w.ruleAt(ruleStoreCap) * (100 + b.made().hold) / 100
}

// Gives says what building i is good for.
func (w *World) Gives(i int) string {
	switch b := w.buildings[i]; b.Kind {
	case "house":
		if b.made().sleep > 0 {
			return fmt.Sprintf("Room for %d, better sleep.", w.room(i))
		}
		return fmt.Sprintf("Room for %d.", w.room(i))
	case "storehouse":
		return fmt.Sprintf("Holds %d goods.", w.holds(b))
	case "farm_plot":
		return fmt.Sprintf("Has %d field squares.", farmSquares)
	case "fishing_hut":
		return "Faster fishing nearby."
	case "quarry_pit":
		return fmt.Sprintf("Stone, every %d ticks.", w.pitWork(&b))
	case "workshop":
		return "Makes tools from wood and stone." // goal-7 M7: a tap says what it gives
	case "henhouse":
		return fmt.Sprintf("%d hens, %d eggs ready. Hens eat from the store.", b.Hens, b.Eggs) // goal-8 M7
	case "well":
		return fmt.Sprintf("Water to put out fires; fields within %d steps grow %d%% faster outside winter.", WellRange, w.Rule("well_growth")) // goal-9 M11
	case "archive":
		if len(b.Books) == 1 { // writing
			return "1 book kept here."
		}
		return fmt.Sprintf("%d books kept here.", len(b.Books))
	case "school": // school: the pupils learn here in the morning
		n := 0
		for i := range w.villagers {
			if w.goesToSchool(i) {
				n++
			}
		}
		switch n {
		case 0:
			return "No pupils now."
		case 1:
			return "1 pupil learns here in the morning."
		}
		return fmt.Sprintf("%d pupils learn here in the morning.", n)
	}
	return ""
}

// cost is what building b takes to build from nothing at its level.
func (b Building) cost() buildingSpec {
	c := buildingSpecs[b.Kind]
	if s, ok := sizedSpecs[b.Kind]; ok && b.Sized {
		c = s
	}
	for _, s := range stages[1 : b.Level+1] {
		u := s.upgrades[b.Kind]
		c.wood, c.stone, c.work = c.wood+u.wood, c.stone+u.stone, c.work+u.work
	}
	return c
}

// workFor is the work the open site b takes.
func (w *World) workFor(b Building) int {
	switch b.Task {
	case "upgrade":
		return stages[w.next(b)].upgrades[b.Kind].work
	case "demolish":
		return max(1, b.cost().work/2)
	case "ruin": // goal-9 M7: clearing a ruin takes no material and little work
		return 6
	}
	return b.cost().work
}

// Progress is how much of the work on building i is done, in percent.
func (w *World) Progress(i int) int {
	b := w.buildings[i]
	if b.WoodNeed+b.StoneNeed > 0 { // the work waits for the materials
		return 0
	}
	return b.Work * 100 / w.workFor(b)
}

// next is the stage building b can be built up to now, 0 when there is none.
func (w *World) next(b Building) int {
	for s := b.Level + 1; s <= w.stage; s++ {
		if _, ok := stages[s].upgrades[b.Kind]; ok {
			return s
		}
	}
	return 0
}

// unclaimed is the wood and stone in store that no open site is waiting for.
func (w *World) unclaimed() (wood, stone int) {
	wood, stone = w.village.Wood, w.village.Stone
	for _, b := range w.buildings {
		wood, stone = wood-b.WoodNeed, stone-b.StoneNeed
	}
	return wood, stone
}

// foodRoom is how much of the free room in store food may take. A camp fills up
// with food; then whoever comes with stone has to throw it away, and that was
// more than half of all the stone on the map. A later village keeps the room for
// wood and stone that the rule material_share gives them.
func (w *World) foodRoom(free int) int {
	if w.stage == 0 || !w.shiftsOn() {
		// a camp keeps a tenth: with the store full of food no stone came in, so no house and no child
		return min(free, w.villageCapacity()*9/10+w.extraRoom()-w.village.Food-w.village.Fish)
	}
	return min(free, w.villageCapacity()*(100-w.Rule("material_share"))/100+w.extraRoom()-w.village.Food-w.village.Fish)
}

func gathersFood(job string) bool {
	return job != "builder" && job != "hauler" && job != "woodcutter" && job != "quarrier"
}

// Stage is the name of the village's stage and of the next one, and what is
// still missing for that. All empty without shifts, next empty at the last.
func (w *World) Stage() (name, next string, missing []string) {
	if !w.shiftsOn() {
		return "", "", nil
	}
	name = stages[w.stage].name
	if w.stage+1 >= len(stages) {
		return name, "", nil
	}
	s, people, outside := stages[w.stage+1], w.Survivors(), 0
	for i := range w.villagers {
		if v := &w.villagers[i]; !v.Dead && v.Home < 0 {
			outside++
		}
	}
	need := func(ok bool, format string, args ...any) {
		if !ok {
			missing = append(missing, fmt.Sprintf(format, args...))
		}
	}
	food := w.foodReserve(people)
	crowd := s.people - max(0, w.quiet())/2 // people.go: a village that stays small doesn't wait for people who never come
	need(people >= crowd, "%d people (%d now)", crowd, people)
	need(outside == 0, "a home for everybody (%d without)", outside)
	need(food >= s.food, "food for %d days (%d.%d now)", s.food/10, food/10, food%10)
	need(w.village.Wood >= s.wood, "%d wood (%d now)", s.wood, w.village.Wood)
	need(w.village.Stone >= s.stone, "%d stone (%d now)", s.stone, w.village.Stone)
	return name, s.name, missing
}

// grow takes the village to the next stage when nothing is missing for it.
func (w *World) grow() {
	if name, next, missing := w.Stage(); next != "" && len(missing) == 0 {
		w.stage++
		w.say("The %s is now a %s!", name, next)
	}
}

// allowed reports whether the village's stage knows how to build kind.
func (w *World) allowed(kind string) bool {
	if kind == "quarry_pit" || kind == "henhouse" {
		return w.shiftsOn()
	}
	if kind == "well" { // goal-9 M11: the well needs no stage, only a living knower
		return w.anyKnowsWell()
	}
	if kind == "archive" { // writing: a town and somebody living who can write
		return w.stage >= 2 && w.anyCanWrite()
	}
	if kind == "school" { // school: an archive stands, somebody can write, enough children
		return w.wantsSchool()
	}
	return !w.shiftsOn() || w.wish(kind) != nil
}

func (w *World) wish(kind string) *wish {
	for _, s := range stages[:w.stage+1] {
		for i := range s.builds {
			if s.builds[i].kind == kind {
				return &s.builds[i]
			}
		}
	}
	return nil
}

// wished names a building the stage asks for by number and the village has too
// few of, "" when there is none.
func (w *World) wished() string {
	if !w.shiftsOn() {
		return ""
	}
	have := map[string]int{}
	for _, b := range w.buildings {
		if b.Task != "ruin" { // goal-9 M1: a ruin is none of the village's buildings
			have[b.Kind]++
		}
	}
	for _, s := range stages[:w.stage+1] {
		for _, x := range s.builds {
			if have[x.kind] < x.want {
				return x.kind
			}
		}
	}
	return ""
}

// clearing reports whether a building makes room for one of that kind now.
func (w *World) clearing(kind string) bool {
	return w.move != nil && kind != "" && w.move.For == kind
}

func (w *World) upgrading(kind string) bool {
	return slices.ContainsFunc(w.buildings, func(b Building) bool { return b.Task == "upgrade" && b.Kind == kind })
}

// evolve is what the village decides once a day: food, beds and storage first
// (lacks), then an upgrade, then a move. One thing at a time.
func (w *World) evolve() {
	if !w.shiftsOn() {
		return
	}
	w.grow()
	if w.tooFew() {
		w.dropUpgrades()
	}
	if w.stage == 0 { // a camp is busy enough
		return
	}
	if w.short() {
		return
	}
	// A stone house has the beds that are missing without more land,
	// but only an upgrade that would house a homeless household is
	// worth a day's work: upgrading a full house to stone gives it
	// room for one family, not for a second family beside the
	// people who live there, so when no upgrade fits anybody the
	// village builds a new house instead.
	if _, _, outside := w.people(); (outside > 0 || w.homesShort()) && !w.upgrading("house") {
		if i := w.houseUpgradeForHomeless(); i >= 0 {
			w.beginUpgrade(i)
			w.upgraded = w.tick / DayTicks
			return
		}
	}
	if slices.ContainsFunc(w.buildings, func(b Building) bool { return !b.Done || b.Task != "" }) {
		return
	}
	if lack := w.lacks(); lack != "" {
		if w.Rule("rebuild") > 0 {
			w.makeRoom(lack)
		}
		return
	}
	if day := w.tick / DayTicks; (w.upgraded == 0 || day >= w.upgraded+upgradeEvery) && w.upgradeOne("") {
		return
	}
	if w.Rule("rebuild") > 0 {
		w.moveOne()
	}
}

// uses is how many people building i serves: a house those who live there, a
// store those whose home, or who themselves, are nearest to it.
func (w *World) uses(i int) (n int) {
	if w.buildings[i].Kind != "storehouse" {
		return w.livesIn(i)
	}
	for j := range w.villagers {
		v, best, near := &w.villagers[j], -1, 0
		if v.Dead {
			continue
		}
		x, y := v.X, v.Y
		if v.Home >= 0 {
			x, y = w.buildings[v.Home].X, w.buildings[v.Home].Y
		}
		for k, b := range w.buildings {
			if d := abs(x-b.X) + abs(y-b.Y); b.Kind == "storehouse" && b.Done && (best < 0 || d < near) {
				best, near = k, d
			}
		}
		if best == i {
			n++
		}
	}
	return n
}

// toUpgrade is the building most people use, of one kind or of any (""), among
// those that can be upgraded now. -1 when there is none.
func (w *World) toUpgrade(kind string) int {
	best, most := -1, -1
	if w.tooFew() {
		return best
	}
	for i, b := range w.buildings {
		if kind != "" && b.Kind != kind || w.upgradeReason(i) != "" {
			continue
		}
		if n := w.uses(i); n > most {
			best, most = i, n
		}
	}
	return best
}

func (w *World) upgradeOne(kind string) bool {
	i := w.toUpgrade(kind)
	if i >= 0 {
		w.beginUpgrade(i)
		w.upgraded = w.tick / DayTicks
	}
	return i >= 0
}

// houseUpgradeForHomeless is the most-used house that can be
// upgraded now and whose upgrade would give a homeless household a
// fitting house, -1 when no upgrade would house anybody. The level
// is tried in place and restored, so the check sees the stone
// house's room — sharedRoom beside the people who live there, the
// full room when the household would have it to itself.
func (w *World) houseUpgradeForHomeless() int {
	homeless := w.homelessGroups()
	if len(homeless) == 0 {
		return -1
	}
	type candidate struct{ i, uses int }
	var candidates []candidate
	for i, b := range w.buildings {
		if b.Kind == "house" && w.upgradeReason(i) == "" {
			candidates = append(candidates, candidate{i, w.uses(i)})
		}
	}
	slices.SortStableFunc(candidates, func(a, b candidate) int { return b.uses - a.uses })
	for _, c := range candidates {
		b := &w.buildings[c.i]
		old := b.Level
		b.Level = w.next(*b)
		fits := slices.ContainsFunc(homeless, func(group []int) bool { return w.fittingHouse(c.i, group) })
		b.Level = old
		if fits {
			return c.i
		}
	}
	return -1
}

func (w *World) beginUpgrade(i int) {
	b := &w.buildings[i]
	u := stages[w.next(*b)].upgrades[b.Kind]
	b.Task, b.WoodNeed, b.StoneNeed, b.Work = "upgrade", u.wood, u.stone, 0
}

// busyReason says why nothing can be done to building i now, "" when it can.
func (w *World) busyReason(i int) string {
	switch {
	case !w.shiftsOn():
		return "the rule shifts is off"
	case i < 0 || i >= len(w.buildings):
		return "there is no building"
	case w.move != nil && (w.move.Old == i || w.move.New == i):
		return "it is being moved"
	case w.buildings[i].Task == "ruin": // goal-9 M1
		return "it is a ruin"
	case w.buildings[i].Burn > 0: // goal-9 M1
		return "it is on fire"
	case w.buildings[i].Task != "":
		return "it is being worked on already"
	case !w.buildings[i].Done:
		return "it is not finished yet"
	}
	return ""
}

// upgradeReason says why building i cannot be upgraded now, "" when it can.
func (w *World) upgradeReason(i int) string {
	if why := w.busyReason(i); why != "" {
		return why
	}
	b := w.buildings[i]
	s := w.next(b)
	if s == 0 {
		for _, later := range stages[w.stage+1:] {
			if _, ok := later.upgrades[b.Kind]; ok {
				return "a " + stages[w.stage].name + " cannot do that, it has to become a " + later.name + " first"
			}
		}
		return "there is nothing better than a " + b.name() + " yet"
	}
	u := stages[s].upgrades[b.Kind]
	if wood, stone := w.unclaimed(); wood < u.wood || stone < u.stone {
		return fmt.Sprintf("it takes %d wood and %d stone, and the store has %d and %d to spare", u.wood, u.stone, max(0, wood), max(0, stone))
	}
	return ""
}

// demolishReason says why building i cannot be taken down now, "" when it can.
func (w *World) demolishReason(i int) string {
	if why := w.busyReason(i); why != "" {
		return why
	}
	b := w.buildings[i]
	switch b.Kind {
	case "well":
		return "a well stands for the village" // goal-9 M11: never taken down by itself
	case "archive":
		return "an archive stands for the village" // writing: its books are the village's memory
	case "house":
		if !w.rehome(i, false) {
			return "the people who live there have no other place"
		}
	case "farm_plot":
		all, _, _ := w.people()
		if 10*w.harvests(len(w.field)-len(w.plotFields(i))) < 16*all*DayTicks/w.Rule("eat_relief") {
			return "the village needs the food from its fields"
		}
	case "storehouse":
		var doors []int
		for j, o := range w.buildings {
			if j != i && o.Kind == "storehouse" && usable(o) {
				doors = append(doors, w.doorTile(o))
			}
		}
		if len(doors) == 0 {
			return "it is the last storehouse"
		}
		stock := w.village.Food + w.village.Wood + w.village.Stone + w.village.Fish
		if over := stock - w.villageCapacity() + w.holds(b); over > 0 {
			return fmt.Sprintf("the other storehouses have no room for %d of the goods", over)
		}
		_, way, _ := w.search(doors, nil)
		defer func() { w.spare = way[:cap(way)] }()
		for j := range w.villagers {
			if v := &w.villagers[j]; !v.Dead && way[v.Y*w.size+v.X] < 0 {
				return v.Name + " could not reach another storehouse"
			}
		}
		for j, o := range w.buildings {
			if o.Kind != "farm_plot" && way[w.doorTile(o)] < 0 {
				return "from a " + w.Name(j) + " nobody could reach another storehouse"
			}
		}
	}
	return ""
}

func (w *World) beginDemolish(i int) {
	b := &w.buildings[i]
	if b.Kind == "house" {
		w.rehome(i, true)
	}
	b.Done, b.Task, b.Work = false, "demolish", 0 // not finished: nobody uses it from now on
}

// rehome finds everybody in house old another place, families together, and
// lets them move there when do is set. False: there is no room for all.
func (w *World) rehome(old int, do bool) bool {
	before := make([]int, len(w.villagers))
	for i := range w.villagers {
		before[i] = w.villagers[i].Home
	}
	w.buildings[old].Done = false // so that it does not count as a place
	// houseFor picks the emptiest house the family fits in, with no
	// other family in it when it can; only then any house it fits in.
	houseFor := func(family []int, noOtherFamily bool) int {
		best, fewest := -1, 0
		for h, b := range w.buildings {
			if b.Kind != "house" || !usable(b) {
				continue
			}
			residents := w.residentsOf(h)
			if noOtherFamily && w.hasOtherFamily(residents) {
				continue
			}
			if w.fitsGroup(h, residents, family) && (best < 0 || len(residents) < fewest) {
				best, fewest = h, len(residents)
			}
		}
		return best
	}
	ok := true
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead || v.Home != old {
			continue
		}
		family := []int{i}
		for j := range w.villagers {
			o := &w.villagers[j]
			child := o.IsChild && (slices.Contains(o.shift.Parents[:], i+1) || v.shift.Partner > 0 && slices.Contains(o.shift.Parents[:], v.shift.Partner))
			if j != i && !o.Dead && o.Home == old && (child || j+1 == v.shift.Partner) {
				family = append(family, j)
			}
		}
		h := houseFor(family, true)
		if h < 0 {
			h = houseFor(family, false)
		}
		if h < 0 {
			ok = false
			break
		}
		for _, j := range family {
			w.villagers[j].Home = h
		}
	}
	w.buildings[old].Done = true
	if !ok || !do {
		for i := range w.villagers {
			w.villagers[i].Home = before[i]
		}
	}
	return ok
}

// plotFields lists the places in w.field of the squares farm plot i brought.
func (w *World) plotFields(i int) (out []int) {
	if w.buildings[i].Sized {
		return w.farmFields(i)
	}
	beside := func(b Building, f FieldTile) bool {
		fw, fh := b.Span()
		row, col := f.Y >= b.Y && f.Y < b.Y+fh, f.X >= b.X && f.X < b.X+fw
		return row && (f.X == b.X-1 || f.X == b.X+fw) || col && (f.Y == b.Y-1 || f.Y == b.Y+fh)
	}
	side := int(math.Ceil(math.Sqrt(FieldSize * FieldSize * w.resScale)))
	for k := side * side; k < len(w.field); k++ { // the first ones are the field from the start
		if beside(w.buildings[i], w.field[k]) && !slices.ContainsFunc(w.buildings, func(o Building) bool {
			return o.Kind == "farm_plot" && (o.X != w.buildings[i].X || o.Y != w.buildings[i].Y) && beside(o, w.field[k])
		}) {
			out = append(out, k)
		}
	}
	return out
}

// finishTask ends the work on building i that is not a plain new building.
func (w *World) finishTask(i int) {
	b := &w.buildings[i]
	switch b.Task {
	case "upgrade":
		was := b.name()
		b.Level, b.Task = w.next(*b), ""
		w.say("A %s is now a %s.", was, b.name())
	case "move": // the new one stands: everybody and everything goes over, then the old one goes
		b.Done, b.Task, b.Moved = true, "", w.tick
		b.Why = "Moved here" + strings.TrimPrefix(b.Why, "Moving")
		old := &w.buildings[w.move.Old]
		b.Hens, b.Eggs = old.Hens, old.Eggs // goal-8 M4: a moved henhouse keeps its hens and eggs
		old.Hens, old.Eggs = 0, 0           // the old one is taken down, not slaughtered
		b.Books, old.Books = old.Books, nil // writing: a moved archive keeps its books
		old.Done, old.Task, old.Work = false, "demolish", 0
		for j := range w.villagers {
			if v := &w.villagers[j]; v.Home == w.move.Old {
				v.Home = i
			}
		}
		w.say("A %s has moved%s", b.name(), strings.TrimPrefix(b.Why, "Moved here"))
	case "demolish":
		if b.Kind == "henhouse" { // goal-8 M4: taken down, the hens are slaughtered first
			for ; b.Hens > 0; b.Hens-- {
				if room := w.villageFree(); room > 0 {
					w.village.Food += min(w.Rule("hen_meat"), room)
				}
			}
		}
		c, free := b.cost(), w.villageFree()
		wood := min(c.wood/2, free)
		stone := min(c.stone/2, free-wood)
		w.village.Wood, w.village.Stone = w.village.Wood+wood, w.village.Stone+stone
		if b.Kind == "farm_plot" {
			gone := w.plotFields(i)
			for k := len(gone) - 1; k >= 0; k-- {
				w.field = slices.Delete(w.field, gone[k], gone[k]+1)
				w.fieldGen++
			}
		}
		w.say("A %s is taken down: %d wood and %d stone come back.", b.name(), wood, stone)
		if w.move != nil && w.move.Old == i {
			w.move = nil
		}
		w.removeBuilding(i)
	case "ruin": // goal-9 M7: cleared like a demolition that gives nothing back
		w.say("The ruin at (%d, %d) is cleared.", b.X, b.Y)
		w.removeBuilding(i)
	}
}

// removeBuilding takes building i out of the list. The ones after it move up, so
// everything that keeps a building by its place in the list follows.
func (w *World) removeBuilding(i int) {
	w.buildings = slices.Delete(w.buildings, i, i+1)
	follow := func(at *int) {
		if *at == i {
			*at = -1
		} else if *at > i {
			*at--
		}
	}
	for j := range w.villagers {
		v := &w.villagers[j]
		follow(&v.Home)
		if v.workKind == "build" {
			if follow(&v.workTile); v.workTile < 0 {
				v.workKind = ""
			}
		}
	}
	births := map[int]int{}
	for h, tick := range w.birthCooldown {
		if follow(&h); h >= 0 {
			births[h] = tick
		}
	}
	w.birthCooldown = births
	if w.move != nil {
		follow(&w.move.Old)
		follow(&w.move.New)
	}
}

// movable reports whether building i may move now.
func (w *World) movable(i int) bool {
	b := w.buildings[i]
	return w.busyReason(i) == "" && b.Kind != "farm_plot" && b.Kind != "archive" && (b.Moved == 0 || w.tick-b.Moved >= stayDays*DayTicks)
}

// moveCost is what moving building b takes, in ticks of somebody's work.
func (w *World) moveCost(b Building) int {
	c := b.cost()
	return c.work + max(1, c.work/2) + c.wood*w.Rule("chop_work")/w.Rule("chop_wood") + c.stone*w.Rule("quarry_work") + c.wood + c.stone
}

// canMove reports whether the store has what a new building like b takes.
func (w *World) canMove(b Building) bool {
	wood, stone := w.unclaimed()
	c := b.cost()
	return wood >= c.wood && stone >= c.stone
}

// moveOne moves the building whose move saves the most walking, if that clearly
// pays back the work and the material.
func (w *World) moveOne() {
	speed := w.Rule("path_speed")
	var stores []int
	for i, b := range w.buildings {
		if b.Kind == "storehouse" {
			stores = append(stores, i)
		}
	}
	turn := stores[w.tick/DayTicks%len(stores)] // judging a store takes long, so one a day
	var home func(x, y int) spot
	var hx, hy int
	var free spot
	best, most, bx, by, why := -1, 0, 0, 0, ""
	for i, b := range w.buildings {
		if !w.movable(i) || !w.canMove(b) {
			continue
		}
		var now, then spot
		x, y, people := -1, -1, w.livesIn(i)
		switch {
		case b.Kind == "house" && people > 0:
			if home == nil {
				home = w.rate("house")
				hx, hy, free = w.bestOf("house", home, nil)
			}
			x, y, now, then = hx, hy, home(b.X, b.Y), free
		case i == turn:
			all := w.buildings
			w.buildings = slices.Delete(slices.Clone(all), i, i+1) // judged as if it were gone
			rate := w.rate(b.Kind)
			w.buildings = all
			x, y, then = w.bestOf(b.Kind, rate, nil)
			now, people = rate(b.X, b.Y), w.Survivors()
		}
		if x < 0 || now.score < 0 {
			continue
		}
		saves := (now.score-then.score)*people*stayDays/speed - paysBack*w.moveCost(b)
		if saves > most && max(now.near-then.near, now.far-then.far) >= 1 {
			best, most, bx, by, why = i, saves, x, y, now.closer(then)
		}
	}
	if best >= 0 {
		w.beginMove(best, bx, by, why, "")
	}
}

// closer says in words what the spot then has over now.
func (now spot) closer(then spot) string {
	n, what := now.near-then.near, "the store"
	if far := now.far - then.far; far > n {
		n, what = far, "work"
	}
	if n == 1 {
		return "1 step closer to " + what
	}
	return fmt.Sprintf("%d steps closer to %s", n, what)
}

// makeRoom clears a less important building away when the building the village
// lacks would stand clearly better on its spot, or can stand nowhere else.
func (w *World) makeRoom(kind string) {
	want := w.wish(kind)
	if want == nil || len(want.over) == 0 {
		return
	}
	rate := w.rate(kind)
	x, _, free := w.bestOf(kind, rate, nil)
	best, most, bx, by := -1, 0, 0, 0
	all := w.buildings
	for i, b := range all {
		if !slices.Contains(want.over, b.Kind) || !w.movable(i) || !w.canMove(b) {
			continue
		}
		w.buildings = slices.Delete(slices.Clone(all), i, i+1)
		tx, ty, there := w.bestOf(kind, rate, nil)
		w.buildings = all
		saves := math.MaxInt32 - there.score
		if x >= 0 {
			saves = (free.score-there.score)*w.Survivors()*stayDays/w.Rule("path_speed") - paysBack*w.moveCost(b)
		}
		if tx >= 0 && saves > most {
			best, most, bx, by = i, saves, tx, ty
		}
	}
	if best < 0 {
		return
	}
	// the new spot must leave the cleared one free, with a square around it
	fw, fh, _ := w.newSpan(kind)
	b := all[best]
	bw, bh := b.Span()
	nx, ny, _ := w.bestOf(b.Kind, w.rate(b.Kind), func(x, y int) bool {
		return x > bx+fw || x+bw < bx || y > by+fh || y+bh < by
	})
	if nx >= 0 {
		w.beginMove(best, nx, ny, "makes room for a "+strings.ReplaceAll(kind, "_", " "), kind)
	}
}

// beginMove opens the site of the building that takes the place of building i.
func (w *World) beginMove(i, x, y int, why, room string) {
	b := w.buildings[i]
	if w.cutsOff(b.Kind, x, y) {
		return
	}
	c := b.cost()
	w.buildings = append(w.buildings, Building{
		Kind: b.Kind, X: x, Y: y, Level: b.Level, Task: "move", Sized: true,
		WoodNeed: c.wood, StoneNeed: c.stone, Why: "Moving: " + why + ".",
	})
	w.move = &Move{Old: i, New: len(w.buildings) - 1, For: room}
	w.clearStoneUnder(w.buildings[len(w.buildings)-1])
	w.clearTheWay()
	w.say("A %s moves: %s.", b.name(), why)
}

// AdminUpgrade and AdminDemolish begin to upgrade or take down building i. The
// error says in plain words why they do not.
func (w *World) AdminUpgrade(i int) error {
	if why := w.upgradeReason(i); why != "" {
		return errors.New(why)
	}
	w.beginUpgrade(i)
	w.RecordGod("upgrade", SaveGod{ID: i})
	return nil
}

func (w *World) AdminDemolish(i int) error {
	if why := w.demolishReason(i); why != "" {
		return errors.New(why)
	}
	w.beginDemolish(i)
	w.RecordGod("demolish", SaveGod{ID: i})
	return nil
}

// hashEvolve adds its part to the state hash.
func (w *World) hashEvolve(h *quickHash) {
	fmt.Fprint(h, "evolve", w.Rule("rebuild"), w.stage, w.upgraded)
	if w.move != nil {
		fmt.Fprintf(h, "%+v", *w.move)
	}
	for i := range w.buildings { // as "%d %q %d;"
		b := &w.buildings[i]
		h.text = strconv.AppendInt(h.text[:0], int64(b.Level), 10)
		h.text = strconv.AppendQuote(append(h.text, ' '), b.Task)
		h.text = strconv.AppendInt(append(h.text, ' '), int64(b.Moved), 10)
		h.Write(append(h.text, ';'))
	}
}

// checkEvolve reports what is wrong with the stage, levels and tasks of a
// loaded world.
func (w *World) checkEvolve() error {
	if w.stage < 0 || w.stage >= len(stages) {
		return fmt.Errorf("save: there is no stage %d", w.stage)
	}
	for i, b := range w.buildings {
		if b.Level < 0 || b.Level > w.stage || b.Level > 0 && b.made().name == "" {
			return fmt.Errorf("save: building %d is a %s of level %d", i, b.Kind, b.Level)
		}
		if !slices.Contains([]string{"", "upgrade", "demolish", "move", "ruin"}, b.Task) || b.Task == "upgrade" && w.next(b) == 0 {
			return fmt.Errorf("save: building %d cannot have the task %q", i, b.Task)
		}
		if b.Burn < 0 || b.Wet < 0 || b.Ruined < 0 { // goal-9 M1
			return fmt.Errorf("save: building %d burns for %d with %d wet, ruined at %d", i, b.Burn, b.Wet, b.Ruined)
		}
		if b.Task == "move" && (w.move == nil || w.move.New != i) {
			return fmt.Errorf("save: building %d moves, but the save does not say from where", i)
		}
	}
	if m := w.move; m != nil && (min(m.Old, m.New) < 0 || max(m.Old, m.New) >= len(w.buildings) || m.Old == m.New) {
		return fmt.Errorf("save: the move from building %d to %d does not exist", m.Old, m.New)
	}
	return nil
}

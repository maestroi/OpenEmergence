package sim

import (
	"fmt"
	"slices"
)

// Inventions (rule `inventions`, 0 in a new world; docs/INVENTIONS.md has the
// why and the numbers). Somebody gets an idea from their own work, is asked
// whether to try it, and tries it on a square of the map. It costs hours and
// goods and can fail. What works is knowledge in Villager.Knows, like the well:
// it is learned at work, from a parent, at school and from a book, it dies with
// the last one who knows it, and only who knows it can use it.

// The inventions, as they stand in Villager.Knows and on the archive's books.
const (
	Rotation = "rotation"
	Traps    = "traps"
	Drying   = "drying"
	Pits     = "pits"
	Orchard  = "orchard"
	Ovens    = "ovens"
)

// invention is one line of the table. The trial and making one later take their
// goods from the store when the work begins.
type invention struct {
	key, name         string
	jobs, helps       []string // whose idea it is, and what it helps against (villageProblem)
	hours, chance     int      // ticks of work of a trial, and how often the first one works in %
	food, wood, stone int      // what a trial uses up
	make              int      // ticks of work to make one later, 0 when there is nothing to make
	makeWood          int
	makeStone         int
	wonder            string // "Ben wonders if ..."
	trial             string // "Ben's trial field failed: ..."
	flop              string
	works             string // "Ben's second trial worked: ..."
	hint              string // Discoveries, before it is found
}

var inventionTable = []invention{
	{key: Rotation, name: "crop rotation", jobs: []string{"farmer"}, helps: []string{"hunger", "winter"}, hours: 48, chance: 25, food: 6,
		wonder: "beans between the grain would help", trial: "trial field", flop: "the beans choked the grain",
		works: "a field gives a third more, for more work", hint: "Farmers wonder how the same field could give more."},
	{key: Traps, name: "fish traps", jobs: []string{"fisher"}, helps: []string{"hunger", "winter"}, hours: 30, chance: 35, wood: 4,
		make: 6, makeWood: 2,
		wonder: "a basket in the water would catch fish by itself", trial: "fish trap", flop: "the fish swam out again",
		works: "fish without standing there, in winter too", hint: "Somebody who stands at the water all day has time to think."},
	{key: Drying, name: "drying racks", jobs: []string{"fisher", "forager"}, helps: []string{"room", "winter"}, hours: 30, chance: 35, food: 10, wood: 4,
		make: 8, makeWood: 1,
		wonder: "food dried over smoke would keep and take less room", trial: "drying rack", flop: "the food went bad",
		works: "dried food takes half the room", hint: "Fish and berries do not keep, and they fill the store."},
	{key: Pits, name: "grain pits", jobs: []string{"hauler", "quarrier", "builder"}, helps: []string{"room"}, hours: 36, chance: 35, food: 10, wood: 4,
		make: 24, makeWood: 4,
		wonder: "a pit lined with wood would keep grain under the ground", trial: "grain pit", flop: "water ran in and the grain sprouted",
		works: "food keeps in the ground when the store is full", hint: "The store is full, and food is left lying."},
	{key: Orchard, name: "fruit trees", jobs: []string{"forager"}, helps: []string{"hunger"}, hours: 40, chance: 30, food: 4,
		make: 6, makeWood: 1,
		wonder: "a tree with fruit would grow beside the houses", trial: "young fruit tree", flop: "the young tree dried out",
		works: "in a year it bears fruit, and then every year", hint: "The way to the berries is long."},
	{key: Ovens, name: "better ovens", jobs: []string{"builder", "toolmaker", "hauler", "quarrier"}, helps: []string{"room", "winter"}, hours: 36, chance: 30, food: 4, wood: 4, stone: 4,
		make: 12, makeWood: 2, makeStone: 4,
		wonder: "an oven of stone would get more out of the same grain", trial: "trial oven", flop: "the stones cracked in the heat",
		works: "a home with one eats an eighth less, and hard bread keeps under its roof", hint: "So much grain goes into so little bread."},
}

func inventionOf(key string) *invention {
	for k := range inventionTable {
		if inventionTable[k].key == key {
			return &inventionTable[k]
		}
	}
	return nil
}

// The numbers of the six (docs/INVENTIONS.md).
const (
	ideaDays     = 10 // days in a job before it gives ideas
	againDays    = 3  // after a failure, until the next question
	restDays     = 20 // after giving up, until the next idea
	peoplePer    = 12 // people for each trap, pit and rack of a village
	trapDays     = 20
	trapWater    = 18 // fish a day all traps together can take
	trapFish     = 6  // fish a day one trap can take
	trapHolds    = 12
	pitRoom      = 30
	dryBatch     = 20
	dryPerPerson = 4
	treeDays     = 40 // from planting to the first fruit
	treeFruit    = 4  // a day, in summer and autumn
	treeHolds    = 12
	peoplePerTre = 5
	ovenRoom     = 12 // hard bread under the roof of a home with a warm oven
	ovenWood     = 20 // with less wood in store the ovens stay cold
)

// Made is something an invention put on the map. It stands on a free square and
// blocks nobody.
type Made struct {
	Kind  string `json:"kind"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	By    string `json:"by"`
	Since int    `json:"since"`
	N     int    `json:"n,omitempty"`  // what lies or hangs in it
	HX    int    `json:"hx,omitempty"` // an oven: where its house stands
	HY    int    `json:"hy,omitempty"`
}

// Inventions is the village's part; the save and the state hash carry it.
type Inventions struct {
	Made  []Made `json:"made,omitempty"`
	Dried int    `json:"dried,omitempty"` // how much of the food in store is dried
	// For whoever watches and for the proof.
	Ideas  int `json:"ideas,omitempty"`
	Trials int `json:"trials,omitempty"` // that came to an end
	Failed int `json:"failed,omitempty"`
	Again  int `json:"again,omitempty"` // worked after a failure of the same person
	Asked  int `json:"asked,omitempty"`
}

func (in *Inventions) copy() *Inventions {
	if in == nil {
		return &Inventions{}
	}
	out := *in
	out.Made = slices.Clone(in.Made)
	return &out
}

// Inventor is a villager's part. Idea is what it has on its mind, and Task what
// it is working on at X,Y: the trial of its idea, or making one more of
// something it knows.
type Inventor struct {
	Days  [8]int `json:"days"` // days in each job, in the order of ShiftJobs
	Idea  string `json:"idea,omitempty"`
	Tries int    `json:"tries,omitempty"` // that failed
	Ask   bool   `json:"ask,omitempty"`   // the question is due
	Next  int    `json:"next,omitempty"`  // no idea and no question before this tick
	Task  string `json:"task,omitempty"`
	Trial bool   `json:"trial,omitempty"`
	X     int    `json:"x,omitempty"`
	Y     int    `json:"y,omitempty"`
	Began int    `json:"began,omitempty"`
	Work  int    `json:"work,omitempty"`
	Hours int    `json:"hours,omitempty"` // ticks of work a day the village leaves it
	Fed   bool   `json:"fed,omitempty"`   // bread from a better oven today
}

// IdeaView is what the question is about, in the words the model reads too.
type IdeaView struct {
	Key, Name, Wonder string
	Helps             bool // against what the village is short of now
	Tries             int  // that failed
	Days              int  // in the job
	Hours             int  // ticks of work
	Food, Wood, Stone int
}

// The answers. They must not be the answer to any other question: choices()
// goes by the answer.
var (
	firstTry = []string{"try it", "let it go"}
	nextTry  = []string{"try again", "give up"}
)

func isInventAction(do string) bool {
	return slices.Contains(firstTry, do) || slices.Contains(nextTry, do)
}

func (w *World) inventionsOn() bool { return w.ruleAt(ruleInventions) == 1 && w.shiftsOn() }

func (w *World) knows(i int, key string) bool {
	return !w.villagers[i].Dead && slices.Contains(w.villagers[i].Knows, key)
}

func (w *World) somebodyKnows(key string) bool {
	return slices.ContainsFunc(w.villagers, func(v Villager) bool { return !v.Dead && slices.Contains(v.Knows, key) })
}

func (w *World) learnInvention(i int, key string) {
	if v := &w.villagers[i]; !slices.Contains(v.Knows, key) {
		v.Knows = append(slices.Clone(v.Knows), key)
	}
}

// InventionName is how an invention reads in a sentence; any other word stays.
func InventionName(key string) string {
	if c := inventionOf(key); c != nil {
		return c.name
	}
	return key
}

// --- The two places for the mayor ---------------------------------------------

// villageProblem is what the village is short of now: "hunger", "winter" (too
// little in store to get through it), "room", or "" when all is well.
func (w *World) villageProblem() string {
	reserve := w.foodReserve(w.Survivors())
	switch s := w.Season(); {
	case w.need():
		return "hunger"
	case s.Name == "autumn" && reserve < 10*(s.Until+w.Rule("winter_days")):
		return "winter"
	case 10*w.foodRoom(w.villageFree()) < w.villageCapacity():
		return "room"
	}
	return ""
}

// Means is what somebody gets for a trial.
type Means struct{ Hours, Food, Wood, Stone int } // Hours: ticks a day off from work

// trialMeans is what the village gives villager i for a trial. Without a mayor
// it gives a little by itself, out of a well filled store, and nothing else.
func (w *World) trialMeans(i int) Means {
	if p := w.villageProblem(); p == "hunger" || p == "winter" || w.foodReserve(w.Survivors()) < 50 || w.fire != nil {
		return Means{}
	}
	wood, stone := w.unclaimed()
	return Means{Hours: 12, Food: 10, Wood: max(0, min(10, wood-20)), Stone: max(0, min(10, stone-10))}
}

func (m Means) cover(v *invention) bool {
	return m.Hours > 0 && m.Food >= v.food && m.Wood >= v.wood && m.Stone >= v.stone
}

// --- The idea and the question -------------------------------------------------

// inventDay is the midnight turn: what stands on the map, then the ideas.
func (w *World) inventDay() {
	if !w.inventionsOn() {
		return
	}
	w.keepMade()
	day, problem := w.tick/DayTicks, w.villageProblem()
	known := 0
	busy := map[string]bool{} // known here, in a book, or on somebody's mind
	for _, v := range inventionTable {
		if busy[v.key] = w.somebodyKnows(v.key); busy[v.key] {
			known++
		}
		if v.key == w.noInvention {
			busy[v.key] = true
		}
	}
	if bi, ok := w.archive(); ok {
		for _, b := range w.buildings[bi].Books {
			busy[b.Subject] = true
		}
	}
	for i := range w.villagers {
		if v := &w.villagers[i]; !v.Dead {
			busy[v.inventor.Idea] = true
		}
	}
	for i := range w.villagers {
		v := &w.villagers[i]
		in, k := &v.inventor, slices.Index(ShiftJobs, v.Job)
		if v.Dead || v.IsChild || k < 0 {
			continue
		}
		in.Days[k]++
		level := w.level(v.person.Work[k])
		if in.Idea != "" || w.tick < in.Next || in.Days[k] < ideaDays || level < 1 {
			continue
		}
		for _, c := range inventionTable {
			if busy[c.key] || !slices.Contains(c.jobs, v.Job) {
				continue
			}
			points := (level + 1) * (5 + v.person.Stats[Intelligence]) * w.leaning(c.key)
			if slices.Contains(c.helps, problem) {
				points *= 2
			}
			// The more a village has found, the rarer the next idea.
			if w.dice(12000*(2+known), "idea "+c.key, i, day) >= points {
				continue
			}
			in.Idea, in.Tries, in.Ask, busy[c.key] = c.key, 0, true, true
			w.inventions.Ideas++
			w.say("%s has %s for %d days and wonders if %s.", v.Name, jobDone[v.Job], in.Days[k], c.wonder)
			break
		}
	}
}

var jobDone = map[string]string{"farmer": "farmed", "forager": "foraged", "fisher": "fished", "hauler": "hauled",
	"quarrier": "quarried", "builder": "built", "toolmaker": "made tools"}

// leaning is how near an invention lies to this village, 0 to 4. At 0 nobody
// ever thinks of it; it comes from the seed.
func (w *World) leaning(key string) int {
	return min(4, w.lot("the village", key)/200)
}

// inventAsk is who is asked about an idea in this tick, -1 for nobody: one
// person, in the daytime, and only when the village has the means.
func (w *World) inventAsk(late interface{ Waiting(string) bool }) int {
	if tod := w.tick % DayTicks; !w.inventionsOn() || tod < 60 || tod >= 96 {
		return -1
	}
	for i := range w.villagers {
		v := &w.villagers[i]
		in := &v.inventor
		if v.Dead || !in.Ask || w.tick < in.Next || v.Sleeping || v.shift.Need || v.reactActive || late != nil && late.Waiting(v.Name) {
			continue
		}
		if w.trialMeans(i).cover(inventionOf(in.Idea)) {
			return i
		}
	}
	return -1
}

func (w *World) inventOptions(i int) []string {
	if w.villagers[i].inventor.Tries > 0 {
		return nextTry
	}
	return firstTry
}

func (w *World) ideaView(i int) IdeaView {
	v := &w.villagers[i]
	c := inventionOf(v.inventor.Idea)
	if c == nil {
		return IdeaView{}
	}
	days := 0
	if k := slices.Index(ShiftJobs, v.Job); k >= 0 {
		days = v.inventor.Days[k]
	}
	return IdeaView{Key: c.key, Name: c.name, Wonder: c.wonder, Helps: slices.Contains(c.helps, w.villageProblem()),
		Tries: v.inventor.Tries, Days: days, Hours: c.hours, Food: c.food, Wood: c.wood, Stone: c.stone}
}

// applyInventChoice takes the answer. One that comes too late, or when the store
// has run down meanwhile, is dropped, and the question stays due.
func (w *World) applyInventChoice(i int, c Choice) {
	v := &w.villagers[i]
	in, idea := &v.inventor, inventionOf(v.inventor.Idea)
	if v.Dead || !in.Ask || idea == nil || !slices.Contains(w.inventOptions(i), c.Do) {
		return
	}
	means := w.trialMeans(i)
	if !means.cover(idea) {
		return
	}
	in.Ask = false
	w.inventions.Asked++
	w.askCounts["decision"]++
	w.countSource(c.Source)
	w.countClass(Decision{Source: c.Source}, "decision")
	w.decisions = append(w.decisions, SaveDecision{Tick: w.tick, Villager: v.Name, Action: c.Do, Reason: c.Why, Source: c.Source})
	v.recent = append(v.recent, RecentDecision{Tick: w.tick, Action: c.Do, Reason: c.Why})
	v.recent = v.recent[max(0, len(v.recent)-10):]
	if c.Do == firstTry[1] || c.Do == nextTry[1] {
		if in.Tries > 0 {
			w.say("%s gives up on %s.", v.Name, idea.name)
		}
		in.Idea, in.Tries, in.Next = "", 0, w.tick+restDays*DayTicks
		return
	}
	x, y, ok := w.inventPlace(i, idea.key)
	if !ok { // no square for it today
		in.Ask, in.Next = true, w.tick+DayTicks
		return
	}
	w.village.Food -= idea.food // trialMeans: there is far more than that
	w.village.Wood -= idea.wood
	w.village.Stone -= idea.stone
	in.Task, in.Trial, in.X, in.Y, in.Began, in.Work, in.Hours = idea.key, true, x, y, w.tick, 0, means.Hours
	if in.Tries == 0 {
		w.say("%s starts a trial: a %s.", v.Name, idea.trial)
	} else {
		w.say("%s tries again: a %s %s.", v.Name, nth(in.Tries+1), idea.trial)
	}
}

func nth(n int) string {
	if n < 6 {
		return []string{"", "first", "second", "third", "fourth", "fifth"}[n]
	}
	return fmt.Sprintf("%dth", n)
}

// --- The work -------------------------------------------------------------------

// inventPlace is a free square for an invention: at the water, beside a field,
// near the own home, or near a store.
func (w *World) inventPlace(i int, key string) (x, y int, ok bool) {
	v := &w.villagers[i]
	from := v.Y*w.size + v.X
	if key != Traps && key != Rotation {
		for _, b := range w.buildings {
			if _, fh := b.Span(); b.Kind == "storehouse" && usable(b) {
				from = (b.Y+fh)*w.size + b.X
				break
			}
		}
	}
	if key == Ovens {
		if v.Home < 0 || !usable(w.buildings[v.Home]) {
			return 0, 0, false
		}
		b := w.buildings[v.Home]
		_, fh := b.Span()
		from = (b.Y+fh)*w.size + b.X
	}
	return w.nearestSquare(from, func(t int) bool {
		if key == Traps && !w.nextToWater(t) || key == Rotation && !w.nextToField(t) {
			return false
		}
		return w.freeForMade(t)
	})
}

func (w *World) nextToField(t int) bool {
	for _, d := range dirs {
		if w.fieldAt(t%w.size+d[0], t/w.size+d[1]) >= 0 {
			return true
		}
	}
	return false
}

// freeForMade: nothing stands or grows on the square, nobody's work is on it,
// and it is not on a street or at a door.
func (w *World) freeForMade(t int) bool {
	x, y := t%w.size, t/w.size
	if !w.groundFree(x, y) || 4*w.wear[t] >= w.ruleAt(rulePathSteps) || slices.ContainsFunc(w.inventions.Made, func(m Made) bool { return m.X == x && m.Y == y }) {
		return false
	}
	for i := range w.villagers {
		if in := &w.villagers[i].inventor; in.Task != "" && in.X == x && in.Y == y {
			return false
		}
	}
	for i := range w.buildings {
		if b := &w.buildings[i]; b.Kind != "farm_plot" && b.atDoor(x, y) {
			return false
		}
	}
	return true
}

func (w *World) groundFree(x, y int) bool {
	return w.fieldFits(x, y, 1, 1) && !w.stonePaths[y*w.size+x]
}

// inventWork is a tick of villager i for an invention: the task in hand, else
// what lies ready in the traps and trees, else a new task. "" without a path
// when there is nothing, and the day's job goes on.
func (w *World) inventWork(i int) string {
	v := &w.villagers[i]
	in := &v.inventor
	if in.Task == "" && len(v.Knows) == 0 || !w.inventionsOn() {
		return ""
	}
	look := w.tick%DayTicks == 50+i%40 // once a day: the search for a square is long
	if in.Task == "" && !look && v.shift.Do != "fisher" && v.shift.Do != "forager" || w.fire != nil || w.short() {
		return ""
	}
	if in.Task != "" {
		if in.Work >= in.Hours*(w.tick/DayTicks-in.Began/DayTicks+1) { // enough for today
			return ""
		}
		if v.X != in.X || v.Y != in.Y {
			w.walkTo(i, in.X, in.Y, "")
			return ""
		}
		in.Work++
		v.Action = "try"
		c := inventionOf(in.Task)
		if in.Trial && in.Work >= c.hours {
			w.endTrial(i, c)
		} else if !in.Trial && in.Work >= c.make {
			w.putMade(i, c.key)
			in.Task = ""
		}
		return "try"
	}
	if act := w.empty(i); act != "" || len(v.path) > 0 {
		return act
	}
	if look {
		w.makeMore(i)
	}
	return ""
}

// endTrial says how the trial went. Every try and every bit of skill helps.
func (w *World) endTrial(i int, c *invention) {
	v := &w.villagers[i]
	in, level := &v.inventor, 0
	for _, job := range c.jobs {
		level = max(level, w.level(v.person.Work[slices.Index(ShiftJobs, job)]))
	}
	in.Task, in.Trial = "", false
	w.inventions.Trials++
	chance := c.chance + 20*in.Tries + 2*level + 2*(v.person.Stats[Intelligence]-5)
	if w.dice(100, "trial "+c.key, i, w.tick) >= chance {
		w.inventions.Failed++
		in.Tries++
		in.Ask, in.Next = true, w.tick+againDays*DayTicks
		which := ""
		if in.Tries > 1 {
			which = nth(in.Tries) + " "
		}
		w.say("%s's %s%s failed: %s.", v.Name, which, c.trial, c.flop)
		return
	}
	if in.Tries > 0 {
		w.inventions.Again++
	}
	w.say("%s's %s trial worked: %s.", v.Name, nth(in.Tries+1), c.works)
	w.learnInvention(i, c.key)
	w.lifeNote(i, LifeInvented, 0, in.Tries+1, c.key, "")
	w.recordFound(c.key, w.tick)
	for k := range w.lives.Found {
		if f := &w.lives.Found[k]; f.Key == c.key && f.By == "" {
			f.By = v.Name
		}
	}
	if c.make > 0 {
		w.putMade(i, c.key)
	}
	in.Idea, in.Tries, in.Next = "", 0, w.tick+restDays*DayTicks
}

// putMade puts what villager i made on its square. At a rack that stands there
// already it is a batch of food instead.
func (w *World) putMade(i int, key string) {
	v := &w.villagers[i]
	m := Made{Kind: key, X: v.inventor.X, Y: v.inventor.Y, By: v.Name, Since: w.tick}
	if key == Drying && slices.ContainsFunc(w.inventions.Made, func(o Made) bool { return o.Kind == key && o.X == m.X && o.Y == m.Y }) {
		w.inventions.Dried = min(w.inventions.Dried+dryBatch, w.village.Food+w.village.Fish)
		return
	}
	if key == Ovens {
		if v.Home < 0 {
			return
		}
		m.HX, m.HY = w.buildings[v.Home].X, w.buildings[v.Home].Y
	}
	w.inventions.Made = append(w.inventions.Made, m)
}

func (w *World) countMade(key string) (n int) {
	for _, m := range w.inventions.Made {
		if m.Kind == key {
			n++
		}
	}
	return n
}

// makeMore gives villager i the next thing to make of what it knows and the
// village wants more of.
func (w *World) makeMore(i int) {
	v := &w.villagers[i]
	all := w.Survivors()
	wood, stone := w.unclaimed()
	for k := range inventionTable {
		c := &inventionTable[k]
		if c.make == 0 || !w.knows(i, c.key) || wood < c.makeWood+20 || stone < c.makeStone+5 && c.makeStone > 0 {
			continue
		}
		if c.key != Ovens && !slices.Contains(c.jobs, v.shift.Do) {
			continue
		}
		n, most := w.countMade(c.key), 1+all/peoplePer
		for j := range w.villagers { // what others are making counts
			if in := &w.villagers[j].inventor; !w.villagers[j].Dead && in.Task == c.key && !in.Trial {
				n++
			}
		}
		x, y, ok := 0, 0, false
		switch c.key {
		case Traps:
			ok = n < most
		case Pits:
			ok = n < most && w.villageProblem() == "room"
		case Orchard:
			ok = n < 1+all/peoplePerTre && w.Season().Name != "winter"
		case Ovens:
			ok = v.Home >= 0 && !slices.ContainsFunc(w.inventions.Made, func(m Made) bool { return m.Kind == Ovens && w.ovenOf(i, m) })
			for j := range w.villagers {
				if in := &w.villagers[j].inventor; j != i && in.Task == Ovens && !in.Trial && w.villagers[j].Home == v.Home {
					ok = false
				}
			}
		case Drying:
			if n < 1+all/30 {
				ok = true
			} else if w.villageProblem() == "room" && w.inventions.Dried < dryPerPerson*all { // a batch at a rack nobody works at
				for _, m := range w.inventions.Made {
					if m.Kind == Drying && !slices.ContainsFunc(w.villagers, func(o Villager) bool {
						return o.inventor.Task != "" && o.inventor.X == m.X && o.inventor.Y == m.Y
					}) {
						v.inventor.task(c, m.X, m.Y, w.tick)
						w.village.Wood -= c.makeWood
						return
					}
				}
			}
		}
		if ok {
			if x, y, ok = w.inventPlace(i, c.key); ok {
				v.inventor.task(c, x, y, w.tick)
				w.village.Wood -= c.makeWood
				w.village.Stone -= c.makeStone
				return
			}
		}
	}
}

func (in *Inventor) task(c *invention, x, y, tick int) {
	in.Task, in.Trial, in.X, in.Y, in.Began, in.Work, in.Hours = c.key, false, x, y, tick, 0, c.make
}

// empty fetches what lies in a trap or hangs in a tree: fishers the one and
// foragers the other, when they know how.
func (w *World) empty(i int) string {
	v := &w.villagers[i]
	kind := Traps
	if v.shift.Do == "forager" {
		kind = Orchard
	} else if v.shift.Do != "fisher" {
		return ""
	}
	if !w.knows(i, kind) {
		return ""
	}
	best, near := -1, 0
	for k := range w.inventions.Made {
		m := &w.inventions.Made[k]
		if m.N < 4 || m.Kind != kind {
			continue
		}
		if d := abs(m.X-v.X) + abs(m.Y-v.Y); (best < 0 || d < near) && !w.claimed(i, m.X, m.Y) {
			best, near = k, d
		}
	}
	if best < 0 {
		return ""
	}
	room := w.Rule("carry_cap") - v.carryTotal()
	if room < 4 || w.foodRoom(w.villageFree()) <= 0 {
		return ""
	}
	m := &w.inventions.Made[best]
	if near > 0 {
		w.walkTo(i, m.X, m.Y, "")
		return ""
	}
	n := min(m.N, room)
	m.N -= n
	if kind == Traps {
		v.CarryFish += n
		v.Action = "fish"
		return "fish"
	}
	v.Carry += n
	v.Action = "gather"
	return "gather"
}

// rotated is what somebody who knows crop rotation gets more from field square
// fi, for a tick of extra work. Nobody does that work for a full store.
func (w *World) rotated(i, fi int) int {
	if !w.inventionsOn() || w.field[fi].Roots || !w.knows(i, Rotation) || w.villageProblem() == "room" {
		return 0
	}
	w.villagers[i].person.Spare -= 100
	return 1
}

// extraRoom is the room that the pits, the bread at home and the dried food give.
func (w *World) extraRoom() int {
	if !w.inventionsOn() {
		return 0
	}
	room := 0
	for _, m := range w.inventions.Made {
		switch m.Kind {
		case Pits:
			room += pitRoom
		case Ovens:
			room += m.N
		}
	}
	return room + min(w.inventions.Dried, w.village.Food+w.village.Fish)/2
}

func (w *World) ovenOf(i int, m Made) bool {
	h := w.villagers[i].Home
	return h >= 0 && w.buildings[h].X == m.HX && w.buildings[h].Y == m.HY
}

// keepMade is the midnight turn of what stands on the map: things rot, fill,
// bear fruit and burn wood, and go where something was built over them.
func (w *World) keepMade() {
	in := &w.inventions
	day, season := w.tick/DayTicks, w.Season().Name
	in.Made = slices.DeleteFunc(in.Made, func(m Made) bool {
		age := (w.tick - m.Since) / DayTicks
		if m.Kind == Traps && age >= trapDays || m.Kind == Pits && age >= w.yearDays() || !w.groundFree(m.X, m.Y) {
			return true
		}
		return m.Kind == Ovens && !slices.ContainsFunc(w.buildings, func(b Building) bool {
			return b.Kind == "house" && b.X == m.HX && b.Y == m.HY && b.Task != "ruin"
		})
	})
	for i := range w.villagers {
		v := &w.villagers[i]
		v.inventor.Fed = false
		if t := &v.inventor; t.Task != "" && !w.groundFree(t.X, t.Y) { // built over: somewhere else
			if x, y, ok := w.inventPlace(i, t.Task); ok {
				t.X, t.Y = x, y
			} else {
				t.Task, t.Ask, t.Trial = "", t.Trial, false
			}
		}
	}
	catch := min(trapFish, trapWater/max(1, w.countMade(Traps)))
	if season == "winter" {
		catch /= 2
	}
	for k := range in.Made {
		switch m := &in.Made[k]; m.Kind {
		case Traps:
			m.N = min(trapHolds, m.N+catch)
		case Pits:
			w.village.Food -= min(1, w.village.Food)
		case Orchard:
			if season == "winter" {
				m.N = 0
			} else if season != "spring" && w.tick-m.Since >= treeDays*DayTicks {
				m.N = min(treeHolds, m.N+treeFruit)
			}
		case Ovens:
			baker := false
			m.N = 0
			for i := range w.villagers {
				baker = baker || w.ovenOf(i, *m) && w.knows(i, Ovens)
			}
			if !baker || w.village.Wood < ovenWood {
				continue
			}
			m.N = ovenRoom
			if (day+k)%2 == 0 {
				w.village.Wood--
			}
			for i := range w.villagers {
				if !w.villagers[i].Dead && w.ovenOf(i, *m) {
					w.villagers[i].inventor.Fed = true
				}
			}
		}
	}
	in.Dried = min(in.Dried, w.village.Food+w.village.Fish) // dried food is eaten last
}

// yearDays is how long a year is.
func (w *World) yearDays() int { return 3*seasonDays + w.Rule("winter_days") }

// --- Who knows it -----------------------------------------------------------------

// inventSpread is the midnight turn of what people learn from each other: from
// somebody in the same job, and a child from a parent.
func (w *World) inventSpread() {
	if !w.inventionsOn() {
		return
	}
	day := w.tick / DayTicks
	for _, c := range inventionTable {
		var who []int
		for j := range w.villagers {
			if w.knows(j, c.key) {
				who = append(who, j)
			}
		}
		if len(who) == 0 {
			continue
		}
		for i := range w.villagers {
			v := &w.villagers[i]
			if v.Dead || w.knows(i, c.key) || w.dice(100, "learn "+c.key, i, day) >= 5+v.person.Stats[Intelligence] {
				continue
			}
			for _, j := range who {
				if v.IsChild && !w.Small(i) && w.isParentOf(j, i) ||
					!v.IsChild && !w.villagers[j].IsChild && v.Job == w.villagers[j].Job && (c.key == Ovens || slices.Contains(c.jobs, v.Job)) {
					w.learnInvention(i, c.key)
					if len(who) < 3 { // the first ones are news
						w.say("%s learned about %s from %s.", v.Name, c.name, w.villagers[j].Name)
					}
					break
				}
			}
		}
	}
}

// inventLesson is what child i learns at school beside its job: one invention
// that the teacher knows or the archive has a book about.
func (w *World) inventLesson(i, t int) {
	if !w.inventionsOn() {
		return
	}
	for _, c := range inventionTable {
		book := false
		if bi, ok := w.archive(); ok {
			book = slices.ContainsFunc(w.buildings[bi].Books, func(b Book) bool { return b.Subject == c.key })
		}
		if !w.knows(i, c.key) && (book || w.knows(t, c.key)) {
			w.learnInvention(i, c.key)
			return
		}
	}
}

// lastInventor says so when villager i, who died, was the last who knew an
// invention.
func (w *World) lastInventor(i int) {
	for _, key := range w.villagers[i].Knows {
		if c := inventionOf(key); c != nil && !w.somebodyKnows(key) {
			w.say("%s was the last who knew about %s.", w.villagers[i].Name, c.name)
		}
	}
	w.villagers[i].inventor = Inventor{}
}

// --- For whoever watches -------------------------------------------------------------

// MadeView is one thing on the map for the page.
type MadeView struct {
	Made
	Trial bool
	Full  bool // fish in the trap, fruit in the tree
	Young bool // a tree that bears nothing yet
}

// Inventions lists what stands on the map, the trials among them.
func (w *World) Inventions() (out []MadeView) {
	if !w.inventionsOn() {
		return nil
	}
	for _, m := range w.inventions.Made {
		out = append(out, MadeView{Made: m, Full: m.N > 0, Young: m.Kind == Orchard && w.tick-m.Since < treeDays*DayTicks})
	}
	for i := range w.villagers {
		if v := &w.villagers[i]; !v.Dead && v.inventor.Task != "" && v.inventor.Trial {
			out = append(out, MadeView{Made: Made{Kind: v.inventor.Task, X: v.inventor.X, Y: v.inventor.Y, By: v.Name}, Trial: true})
		}
	}
	return out
}

// InventionStats is the village's part, for the proof and the metrics.
func (w *World) InventionStats() Inventions { return *w.inventions.copy() }

// Inventor is villager i's part.
func (w *World) Inventor(i int) Inventor { return w.villagers[i].inventor }

// TryLine is what somebody has in hand or on its mind, for the panel, "" when
// that is nothing.
func (w *World) TryLine(i int) string {
	v := &w.villagers[i]
	in := &v.inventor
	if v.Dead || !w.inventionsOn() {
		return ""
	}
	if in.Task != "" {
		c := inventionOf(in.Task)
		if !in.Trial {
			return fmt.Sprintf("At work on %s · %d of %d hours", c.name, in.Work/6, max(1, c.make/6))
		}
		return fmt.Sprintf("Tries out an idea: %s · %s try, %d of %d hours", c.name, nth(in.Tries+1), in.Work/6, c.hours/6)
	}
	if c := inventionOf(in.Idea); c != nil {
		if in.Tries > 0 {
			return fmt.Sprintf("The %s failed %s · thinks about trying again", c.trial, map[bool]string{true: "once", false: fmt.Sprintf("%d times", in.Tries)}[in.Tries == 1])
		}
		return "Wonders if " + c.wonder
	}
	return ""
}

// hashInventions adds its part to the state hash: the numbers that change, and
// one sum each for the things on the map and for every villager.
func (w *World) hashInventions(h *quickHash) {
	in := &w.inventions
	for _, n := range [...]int{in.Dried, in.Ideas, in.Trials, in.Failed, in.Again, in.Asked} {
		putInt(h, int64(n))
	}
	if k := &h.made; k.sum == 0 || !slices.Equal(k.of, in.Made) {
		k.of, k.sum = append(k.of[:0], in.Made...), sumMade(in.Made)
	}
	h.add(h.made.sum)
	for i := range w.villagers {
		h.add(h.inventorOf(i, &w.villagers[i]))
	}
}

// add takes a whole sum in one step.
func (h *quickHash) add(sum uint64) { h.sum = (h.sum ^ sum) * fnvPrime }

// inventorOf is the sum of sumInventor for villager i, worked out again only
// when its part is another one.
func (h *quickHash) inventorOf(i int, v *Villager) uint64 {
	for i >= len(h.inventors) {
		h.inventors = append(h.inventors, inventorSum{})
	}
	k := &h.inventors[i]
	if k.sum == 0 || k.of != v.inventor || !slices.Equal(k.knows, v.Knows) {
		k.of, k.knows, k.sum = v.inventor, append(k.knows[:0], v.Knows...), sumInventor(v)
	}
	return k.sum
}

// What hashInventions keeps, with what it was worked out from.
type (
	inventorSum struct {
		of    Inventor
		knows []string
		sum   uint64
	}
	madeSum struct {
		of  []Made
		sum uint64
	}
)

func sumMade(made []Made) uint64 {
	h := &quickHash{sum: fnvStart}
	putInt(h, int64(len(made)))
	for _, m := range made {
		putStr(h, m.Kind)
		putStr(h, m.By)
		for _, n := range [...]int{m.X, m.Y, m.Since, m.N, m.HX, m.HY} {
			putInt(h, int64(n))
		}
	}
	return h.sum
}

func sumInventor(v *Villager) uint64 {
	h, p := &quickHash{sum: fnvStart}, &v.inventor
	for _, n := range p.Days {
		putInt(h, int64(n))
	}
	putStr(h, p.Idea)
	putStr(h, p.Task)
	for _, n := range [...]int{p.Tries, p.Next, p.X, p.Y, p.Began, p.Work, p.Hours} {
		putInt(h, int64(n))
	}
	putByte(h, b2(p.Ask)|b2(p.Trial)<<1|b2(p.Fed)<<2)
	putInt(h, int64(len(v.Knows)))
	for _, k := range v.Knows {
		putStr(h, k)
	}
	return h.sum
}

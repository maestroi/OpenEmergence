package sim

import (
	"fmt"
	"hash/fnv"
	"slices"
	"strings"
)

// The rule `years`: the year has seasons, people grow old and die, and their
// children take over. It needs the rule `shifts`, whose households it changes.
//
// What keeps a village alive is that it never stops having children all at once.
// With a limit of 60 people and nothing else, a village fills up in 40 days and
// then has no births until those 60 people die, all in the same weeks. So a
// couple waits longer for the next child the fewer places are left, people who
// stay alone get less choosy, and those who can have children find each other.

const (
	seasonDays = 10 // spring, summer and autumn; the rule winter_days is the length of winter
	graveDays  = 10 // how long a grave stays
	oldAge     = "old age"
)

var seasonNames = []string{"spring", "summer", "autumn", "winter"}

// calendar is where the village is in time.
type calendar struct {
	Year  int  `json:"year"`  // from 1; 0: the rule is off
	Start int  `json:"start"` // the day this year began
	Ages  bool `json:"ages"`  // everybody has an age
}

func (w *World) yearsOn() bool { return w.ruleAt(ruleYears) > 0 && w.shiftsOn() }

// Season is the time of the year. Until is the days before winter: 0 in winter,
// -1 when there is none.
type Season struct {
	Name                 string
	Day, Of, Year, Until int
}

// Season says which day of which season it is; Name is "" without the rule.
func (w *World) Season() Season {
	if !w.yearsOn() {
		return Season{}
	}
	day, winter := w.tick/DayTicks-w.calendar.Start, w.Rule("winter_days")
	if w.calendar.Year == 0 { // the rule begins with the next tick
		day = 0
	}
	n := min(day/seasonDays, 3)
	s := Season{Name: seasonNames[n], Day: day - n*seasonDays + 1, Of: seasonDays, Year: max(1, w.calendar.Year), Until: 3*seasonDays - day}
	if n == 3 {
		s.Of, s.Until = max(s.Day, winter), 0
	} else if winter == 0 {
		s.Until = -1
	}
	return s
}

// yearsRow adds to a day's row what the rule knows about that day.
func (w *World) yearsRow(d *DayStat) {
	if !w.yearsOn() {
		return
	}
	d.FoodDays = w.FoodDays()
	for i := range w.villagers {
		switch v := &w.villagers[i]; {
		case v.Dead:
		case v.IsChild:
			d.Children++
		case w.Old(i):
			d.Old++
		}
		if p := w.villagers[i].shift.Partner; !w.villagers[i].Dead && p > i+1 {
			d.Couples++
		}
	}
	for _, s := range w.seasons { // the day may be the last one of a season
		if n := d.Day - s.Day + 1; n > 0 {
			d.Season = Season{Name: s.Name, Day: n, Of: seasonDays, Year: s.Year}
			if s.Name == "winter" {
				d.Season.Of = max(n, w.Rule("winter_days"))
			}
		}
	}
}

func (s Season) String() string {
	return fmt.Sprintf("%s, day %d of %d, year %d", s.Name, s.Day, s.Of, s.Year)
}

func (w *World) winter() bool { return w.yearsOn() && w.tick/DayTicks-w.calendar.Start >= 3*seasonDays }

// saving reports whether the food people bring in now is for the winter.
func (w *World) saving() bool {
	s := w.Season()
	return s.Until > 0 && s.Until <= 2*seasonDays
}

// yearsTick moves the calendar.
func (w *World) yearsTick() {
	if !w.yearsOn() {
		w.calendar = calendar{}
		return
	}
	c, day := &w.calendar, w.tick/DayTicks
	if c.Year == 0 {
		*c = calendar{Year: 1, Start: day}
		w.beginYears()
	}
	if w.tick%DayTicks == 0 {
		if day-c.Start >= 3*seasonDays+w.Rule("winter_days") {
			c.Year, c.Start = c.Year+1, day
		}
		if s := w.Season(); s.Day == 1 {
			w.newSeason(s)
		}
	}
	ageing := w.Rule("life_days") > 0
	if ageing {
		w.giveAges(!c.Ages && w.tick > 1)
	}
	c.Ages = ageing
}

// giveAges gives an age to whoever has none: founders and newcomers are young
// adults. In a village that stood before its people began to age, everybody
// grown gets a new one, and the ages are spread over a whole life. Such a village
// filled up in a few weeks and had no births since: by their birthdays most would
// grow too old for children together, and die together. Up to 0.10.0 only those who
// were too old already got a new age; a save from then has no "ages" in its log.
func (w *World) giveAges(standing bool) {
	if standing && !w.oldAges {
		w.godLog = append(w.godLog, SaveGod{Tick: w.tick - 1, Action: "ages"})
	}
	var who, ages []int
	life, child := w.Rule("life_days"), w.childDays()
	span := life // in thirds of a day
	if standing {
		span = 3 * max(1, life*5/6-child)
	}
	for i := range w.villagers {
		if v := &w.villagers[i]; !v.Dead && !v.IsChild && (v.bornTick == 0 || standing && !(w.oldAges && w.parentAge(i))) {
			who, ages = append(who, i), append(ages, child+span*w.lot(v.Name, "age")/3000)
		}
	}
	if standing { // who was there first is the oldest
		slices.SortStableFunc(who, func(a, b int) int { return w.villagers[a].bornTick - w.villagers[b].bornTick })
		slices.SortFunc(ages, func(a, b int) int { return b - a })
	}
	for k := len(who) - 1; k >= 0; k-- { // the children first
		v, age := &w.villagers[who[k]], ages[k]
		for j := range w.villagers {
			if o := &w.villagers[j]; standing && !o.Dead && slices.Contains(o.from[:], v.Name) {
				age = max(age, (w.tick-o.bornTick)/DayTicks+child)
			}
		}
		if v.bornTick = w.tick - age*DayTicks; v.bornTick == 0 {
			v.bornTick = -1
		}
	}
}

// beginYears is the first tick of the rule, in a new world or in an old one.
func (w *World) beginYears() {
	for i := range w.villagers {
		v := &w.villagers[i]
		v.since = w.tick
		for k, p := range v.shift.Parents {
			if p > 0 {
				v.from[k] = w.villagers[p-1].Name
			}
		}
		if v.Dead && v.Name != "" && !slices.ContainsFunc(w.deaths, func(d Death) bool { return d.Name == v.Name }) {
			w.deaths = append(w.deaths, Death{Name: v.Name, Cause: "unknown"}) // from before saves held them
		}
	}
	w.newSeason(w.Season())
}

// SeasonStat is what happened in one season. No is the days on which no child
// was born, by what was missing for one (noChild).
type SeasonStat struct {
	Name      string            `json:"name"`
	Year      int               `json:"year"`
	Day       int               `json:"day"`    // its first day
	People    int               `json:"people"` // on that day
	Food      int               `json:"food"`   // in store that day, in tenths of a day
	Born      int               `json:"born"`
	Old       int               `json:"old"` // died of old age
	Starved   int               `json:"starved"`
	Exhausted int               `json:"exhausted"`
	No        [len(noChild)]int `json:"no"`
}

// noChild says what a birth waited for, in the order in which a couple gets there.
var noChild = [...]string{
	"there was no couple young enough for children",
	"the couples had no room at home",
	"the couples had a small child already",
	"there was too little food in store",
	"the village was full",
}

// The indexes of noChild.
const (
	noCouple = iota
	noRoom
	tooSoon
	noFood
	noPlace
)

func (w *World) newSeason(s Season) {
	food := w.foodReserve(w.Survivors())
	w.seasons = append(w.seasons, SeasonStat{Name: s.Name, Year: s.Year, Day: w.tick / DayTicks, People: w.Survivors(), Food: food})
	store := fmt.Sprintf("There is food for %d.%d days in store.", food/10, food%10)
	switch s.Name {
	case "spring":
		w.say("Spring of year %d begins: crops and berries grow again. %s", s.Year, store)
	case "summer":
		w.say("Summer begins. %s", store)
	case "autumn":
		if s.Until < 0 {
			w.say("Autumn begins. %s", store)
		} else {
			w.say("Autumn begins: winter comes in %d days. %s", s.Until, store)
		}
	case "winter":
		w.say("Winter begins: nothing grows for %d days. %s", s.Of, store)
	}
}

// lot draws a number below 1000 for a name, the same every time. No two people
// ever have the same name (birthName).
func (w *World) lot(name, what string) int {
	h := fnv.New64a()
	fmt.Fprintf(h, "%d:%s:%s", w.seed, name, what)
	return int(h.Sum64() % 1000)
}

// Age is villager i's age in days, -1 when nobody ages.
func (w *World) Age(i int) int {
	if !w.yearsOn() || !w.calendar.Ages {
		return -1
	}
	return (w.tick - w.villagers[i].bornTick) / DayTicks
}

// dueToDie reports whether villager i has lived its life: life_days, a sixth
// more or less.
func (w *World) dueToDie(i int) bool {
	v, life := &w.villagers[i], w.Rule("life_days")*DayTicks
	if !w.yearsOn() || !w.calendar.Ages || life == 0 || w.tick-v.bornTick < life*5/6 {
		return false
	}
	return w.tick-v.bornTick >= life+life*(w.lot(v.Name, "life")-500)/3000
}

// parentAge reports whether villager i is young enough to have children: under
// two thirds of the average life. Later it is old.
func (w *World) parentAge(i int) bool {
	life := w.ruleAt(ruleLife) * DayTicks
	return life == 0 || !w.yearsOn() || w.tick-w.villagers[i].bornTick < life*2/3
}

// Old reports whether villager i is old, Gone whether nothing is left of it, not
// even the grave: its place is free for the next child.
func (w *World) Old(i int) bool  { return w.Age(i) >= 0 && !w.parentAge(i) }
func (w *World) Gone(i int) bool { return w.villagers[i].Dead && w.villagers[i].Name == "" }

// suits is what the rule adds to couldPair: nobody becomes a couple with a parent, a child, a
// brother or a sister, also when the parents are long dead, and those who can
// have children do so with each other.
func (w *World) suits(i, j int) bool {
	if !w.yearsOn() {
		return true
	}
	a, b := &w.villagers[i], &w.villagers[j]
	for _, p := range a.from {
		if p != "" && (p == b.Name || slices.Contains(b.from[:], p)) {
			return false
		}
	}
	return !slices.Contains(b.from[:], a.Name) && w.parentAge(i) == w.parentAge(j)
}

// asks is the score villager i asks of a partner. After choosy_days alone it
// asks for less every day, until after three times that it takes anybody it
// likes at all.
func (w *World) asks(i int) int {
	if !w.yearsOn() {
		return BirthScoreMin
	}
	v, choosy := &w.villagers[i], w.Rule("choosy_days")*DayTicks
	alone := w.tick - max(v.since, v.bornTick+w.childDays()*DayTicks)
	return max(1, min(BirthScoreMin, BirthScoreMin-BirthScoreMin*(alone-choosy)/(2*choosy)))
}

// peopleMax is the rule people_max: a village with so many people has no births.
func (w *World) peopleMax() int { return w.ruleAt(rulePeopleMax) }

// birthGap is how long a couple waits for its next child, in ticks. While fewer
// than crowd_places places are left of the limit it grows with every one taken.
func (w *World) birthGap(people int) int {
	gap := w.Rule("birth_gap_days") * DayTicks
	if crowd := w.Rule("crowd_places"); w.yearsOn() && people < w.peopleMax() {
		quiet := w.quiet() // people.go: 0 without the rule
		gap = max(gap, gap*max(1, crowd-quiet)/max(1, w.peopleMax()-quiet-people))
	}
	return gap
}

// birthReserve is the food in store a birth takes, in tenths of a day. In winter
// it has to last until spring as well.
func (w *World) birthReserve() int {
	need := w.Rule("birth_reserve")
	if s := w.Season(); s.Name == "winter" {
		need += 10 * (s.Of - s.Day)
	}
	return need + w.careReserve()
}

// yearRound is the food a day that fields and bushes have to give while they
// grow for a village that eats that much all year.
func (w *World) yearRound(food int) int {
	if !w.yearsOn() {
		return food
	}
	return food * (3*seasonDays + w.Rule("winter_days")) / (3 * seasonDays)
}

// roomForWinter reports whether the stores can hold the food of one season, or
// there are as many of them as people can look after: one for six. It is the same
// room whatever winter_days says: a village is ready for a winter as it knows it,
// and a much longer one is a danger.
func (w *World) roomForWinter(stores, all, food int) bool {
	return !w.yearsOn() || w.Rule("winter_days") == 0 || stores >= 1+all/6 ||
		w.villageCapacity()*(100-w.Rule("material_share"))/100 >= food*seasonDays
}

// bequeath gives what a dying villager carries to those who live with it, as far
// as they can carry it. The store gets the rest.
func (w *World) bequeath(i int) {
	if !w.yearsOn() {
		return
	}
	v := &w.villagers[i]
	for _, j := range w.heirs(i) {
		o := &w.villagers[j]
		for _, c := range [][2]*int{{&v.Carry, &o.Carry}, {&v.CarryFish, &o.CarryFish}, {&v.CarryWood, &o.CarryWood}, {&v.CarryStone, &o.CarryStone}} {
			n := max(0, min(*c[0], w.Rule("carry_cap")-o.carryTotal()))
			*c[0], *c[1] = *c[0]-n, *c[1]+n
		}
	}
}

// heirs are those who keep villager i's home: the partner, else the children
// who live there, else whoever does.
func (w *World) heirs(i int) []int {
	v := &w.villagers[i]
	var partner, children, others []int
	for j := range w.villagers {
		o := &w.villagers[j]
		switch {
		case j == i || o.Dead || v.Home < 0 || o.Home != v.Home:
		case v.shift.Partner == j+1:
			partner = append(partner, j)
		case slices.Contains(o.from[:], v.Name):
			children = append(children, j)
		default:
			others = append(others, j)
		}
	}
	for _, who := range [][]int{partner, children, others} {
		if len(who) > 0 {
			return who
		}
	}
	return nil
}

// farewell counts villager i's death and says how old it was and who has the
// home now.
func (w *World) farewell(i int, cause string) string {
	v, age, home := &w.villagers[i], "", ""
	v.since = w.tick
	w.tally(func(s *SeasonStat) {
		switch cause {
		case oldAge:
			s.Old++
		case "starved":
			s.Starved++
		case "fire": // goal-9 M8b: a fire death counts in no column
		default:
			s.Exhausted++
		}
	})
	if n := w.Age(i); n >= 0 {
		age = fmt.Sprintf("%d days old", n)
	}
	if v.Home >= 0 {
		var names []string
		for _, j := range w.heirs(i) {
			names = append(names, w.villagers[j].Name)
		}
		switch last := len(names) - 1; {
		case last < 0:
			home = "the " + w.Name(v.Home) + " stands empty now"
		case last == 0:
			home = names[0] + " keeps the " + w.Name(v.Home)
		default:
			home = strings.Join(names[:last], ", ") + " and " + names[last] + " keep the " + w.Name(v.Home)
		}
	}
	return strings.Trim(age+"; "+home, "; ")
}

// clearGraves takes away the graves that have been there for graveDays, and all
// that is kept about the dead. Their place in the lists waits for a child, so
// that the lists grow with the village and not with time.
func (w *World) clearGraves() {
	if !w.yearsOn() {
		return
	}
	for i := range w.villagers {
		v := &w.villagers[i]
		if !v.Dead || v.Name == "" || w.tick-v.since < graveDays*DayTicks {
			continue
		}
		*v = Villager{ID: i, Dead: true, Home: -1, Action: "gone", Job: "none", workTile: -1, stoneTile: -1, bridgeTile: -1, planIdx: -1}
		w.forget(i)
	}
}

// forget clears what others know and feel about place i of the list.
func (w *World) forget(i int) {
	w.lastAsk[i] = -1
	for j := range w.villagers {
		w.relations[i][j], w.relations[j][i] = 0, 0
		w.metToday[i][j], w.metToday[j][i] = false, false
		s := &w.villagers[j].shift
		for k := range s.Parents {
			if s.Parents[k] == i+1 {
				s.Parents[k] = 0
			}
		}
	}
}

// settle gives a new villager a place in the lists, one that is free or a new
// one at the end, and returns it.
func (w *World) settle(v Villager) int {
	if v.workKind != "bridge" { // a fresh villager holds no bridge claim (bridges.go)
		v.bridgeTile = -1
	}
	v.since = w.tick
	for i := range w.villagers {
		if w.Gone(i) {
			v.ID = i
			w.villagers[i] = v
			return i
		}
	}
	v.ID = len(w.villagers)
	w.villagers = append(w.villagers, v)
	for k := range w.relations {
		w.relations[k] = append(w.relations[k], 0)
	}
	w.relations = append(w.relations, make([]int, len(w.villagers)))
	w.lastAsk = append(w.lastAsk, -1)
	for k := range w.metToday {
		w.metToday[k] = append(w.metToday[k], false)
	}
	w.metToday = append(w.metToday, make([]bool, len(w.villagers)))
	return v.ID
}

// parents names villager i's parents for the panel, the dead ones too.
func (w *World) parents(i int) (out []string) {
	for _, p := range w.villagers[i].from {
		// A parent's name can be reused by somebody born after this
		// child; only a person born no later than the child can be one.
		if j := w.villagerByName(p); p != "" && j >= 0 && !w.villagers[j].Dead && w.villagers[j].bornTick <= w.villagers[i].bornTick {
			out = append(out, p+" (parent)")
		} else if p != "" {
			out = append(out, p+" (parent, died)")
		}
	}
	return out
}

// taken are the names nobody can get any more: of the people and of the dead.
func (w *World) taken() map[string]bool {
	names := map[string]bool{}
	for _, v := range w.villagers {
		names[v.Name] = true
	}
	if w.yearsOn() {
		for _, d := range w.deaths {
			names[d.Name] = true
		}
	}
	return names
}

// homesEmpty reports whether a finished house has nobody in it: then nobody
// builds another.
func (w *World) homesEmpty() bool {
	return w.yearsOn() && w.house(1, func(h int) bool { return w.livesIn(h) == 0 }) >= 0
}

// tooFew reports whether the village has shrunk so far that its people have
// better things to do than to upgrade: under half of what its stage took.
func (w *World) tooFew() bool {
	return w.yearsOn() && 2*w.Survivors() < stages[w.stage].people
}

// dropUpgrades ends the upgrades under way; the buildings stay what they were.
func (w *World) dropUpgrades() {
	for i := range w.buildings {
		if b := &w.buildings[i]; b.Task == "upgrade" {
			b.Task, b.WoodNeed, b.StoneNeed, b.Work = "", 0, 0, 0
		}
	}
}

// tally counts a death, or a day by what a birth waited for.
func (w *World) tally(count func(s *SeasonStat)) {
	if n := len(w.seasons); n > 0 && w.yearsOn() {
		count(&w.seasons[n-1])
	}
}

// FoodDays is the food in store, in tenths of a day for everybody.
func (w *World) FoodDays() int { return w.foodReserve(w.Survivors()) }

// Seasons is what happened in each season so far.
func (w *World) Seasons() []SeasonStat { return slices.Clone(w.seasons) }

// Decline says in a line or two why a village has died out, or has lost half of
// its people; "" for one that does well. It counts from its best season on.
func (w *World) Decline() string {
	people, best := w.Survivors(), 0
	for k, s := range w.seasons {
		if s.People >= w.seasons[best].People {
			best = k
		}
	}
	if len(w.seasons) == 0 || 2*people > w.seasons[best].People {
		return ""
	}
	top, sum := w.seasons[best], SeasonStat{}
	hungry := map[string]int{}
	for _, s := range w.seasons[best:] {
		sum.Born, sum.Old, sum.Starved, sum.Exhausted = sum.Born+s.Born, sum.Old+s.Old, sum.Starved+s.Starved, sum.Exhausted+s.Exhausted
		hungry[s.Name] += s.Starved
		for k, n := range s.No {
			sum.No[k] += n
		}
	}
	last := 0
	for _, d := range w.deaths {
		last = max(last, d.Tick)
	}
	// goal-9 M8b: a fire death counts in no SeasonStat column, so the fires
	// that ended since the best season are counted from their records.
	fire := 0
	for _, r := range w.fires {
		if r.End >= w.seasons[best].Day*DayTicks {
			fire += len(r.Died)
		}
	}
	line := fmt.Sprintf("The village shrank to %d people. ", people)
	if people == 0 {
		line = fmt.Sprintf("The village died out on day %d. ", last/DayTicks+1)
	}
	line += fmt.Sprintf("In the %s of year %d it had %d people; since then %d died of old age, %d of hunger", top.Name, top.Year, top.People, sum.Old, sum.Starved)
	if sum.Exhausted > 0 {
		line += fmt.Sprintf(", %d of exhaustion", sum.Exhausted)
	}
	if fire > 0 {
		line += fmt.Sprintf(", %d of fire", fire)
	}
	if sum.Born == 1 {
		line += " and 1 child was born."
	} else {
		line += fmt.Sprintf(" and %d children were born.", sum.Born)
	}
	if sum.Starved > sum.Old {
		line += " Hunger did it"
		if 2*hungry["winter"] > sum.Starved {
			line += fmt.Sprintf(": %d of them starved in winter, when nothing grows", hungry["winter"])
		}
		return line + "."
	}
	why := 0
	for k, n := range sum.No {
		if n > sum.No[why] {
			why = k
		}
	}
	return line + fmt.Sprintf(" Too few children came after the old: on %d days %s.", sum.No[why], noChild[why])
}

// hashYears adds what the rule knows to the state hash.
func (w *World) hashYears(h *quickHash) {
	fmt.Fprintf(h, "years %+v %d", w.calendar, len(w.seasons))
	if n := len(w.seasons); n > 0 {
		fmt.Fprintf(h, "%+v", w.seasons[n-1])
	}
	for i := range w.villagers {
		v := &w.villagers[i]
		putInt(h, int64(v.since))
		putStr(h, v.from[0])
		putStr(h, v.from[1])
	}
}

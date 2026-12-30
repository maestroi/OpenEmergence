package sim

import (
	"slices"
	"strings"
)

// The rule `people`: no two people are alike, so no two villages are. Everybody
// has a few stats, gets better at the work it does, and has a job it likes best.
// It needs the rule `shifts`, whose work it is about.
//
// Two things make whole villages differ. The founders come from one stock, which
// is strong in one village and shy in another, and children take after their
// parents. And a village with plenty of food does what its people like to do.

// The stats, from 1 to 10, as indexes of Person.Stats.
const (
	Strength = iota
	Dexterity
	Intelligence
	Charisma
)

// StatNames are the stats in the order of Person.Stats.
var StatNames = [4]string{"strength", "dexterity", "intelligence", "charisma"}

// statWords are the words for a high and for a low stat.
var statWords = [4][2]string{{"strong", "weak"}, {"deft", "clumsy"}, {"clever", "slow to learn"}, {"sociable", "shy"}}

const (
	statMax  = 10
	maxLevel = 5
	taught   = 2 // the highest level a child can learn from somebody else
	skilled  = 2 // from this level on somebody knows a job
	quietAt  = 6 // the average charisma with which a village is crowded as without the rule
)

// Person is what makes a villager different. The save and, with the rule on, the
// state hash carry it.
type Person struct {
	Stats [4]int `json:"stats"` // all 0: not given yet
	// Work is the experience in each job, in the order of ShiftJobs: the ticks
	// that the work it finished takes. A new job goes at the end of that list.
	Work  [8]int `json:"work"`
	Spare int    `json:"spare,omitempty"` // hundredths of a tick of work it is ahead
	Likes string `json:"likes,omitempty"` // its favourite job
}

// jobStat is the stat that helps in each job, in the order of ShiftJobs.
var jobStat = [8]int{Intelligence, Dexterity, Dexterity, Strength, Strength, Intelligence, Charisma, Dexterity}

func (w *World) peopleOn() bool { return w.ruleAt(rulePeople) > 0 && w.shiftsOn() }

// Person returns what villager i is like; false when the rule is off.
func (w *World) Person(i int) (Person, bool) {
	p := w.villagers[i].person
	return p, w.peopleOn() && p.Likes != ""
}

// level is the level that so much experience gives, from 0 to maxLevel. Each
// takes longer than the one before.
func (w *World) level(work int) int {
	n := 0
	for n < maxLevel && work >= w.Rule("level_work")*(n+1)*(n+1) {
		n++
	}
	return n
}

// Skills are the jobs villager i has a level in.
func (w *World) Skills(i int) map[string]int {
	out := map[string]int{}
	for k, work := range w.villagers[i].person.Work {
		if n := w.level(work); n > 0 {
			out[ShiftJobs[k]] = n
		}
	}
	return out
}

// peopleTick closes a tick for the rule: whoever is new gets its stats, and at
// midnight children learn and everybody thinks about what it likes to do.
func (w *World) peopleTick() {
	if !w.peopleOn() {
		return
	}
	var fresh []int
	for i := range w.villagers {
		switch v := &w.villagers[i]; {
		case v.Dead:
		case v.person.Stats == [4]int{}:
			fresh = append(fresh, i)
		case v.IsChild && w.tick%DayTicks == 0:
			w.learnFrom(i, w.teacher(i))
		}
	}
	// In a village that stood before the rule: the parents before the children.
	slices.SortStableFunc(fresh, func(a, b int) int { return w.villagers[a].bornTick - w.villagers[b].bornTick })
	for _, i := range fresh {
		w.beSomebody(i)
	}
	if w.tick%DayTicks != 0 {
		return
	}
	for i := range w.villagers {
		if v := &w.villagers[i]; !v.Dead {
			v.person.Likes = w.tastes(i)[0]
		}
	}
}

// beSomebody gives villager i its stats: about the average of its parents, or of
// the stock the village comes from, and some chance.
func (w *World) beSomebody(i int) {
	v := &w.villagers[i]
	var parents []*Person
	for _, p := range v.shift.Parents {
		if p > 0 && w.villagers[p-1].person.Stats != [4]int{} {
			parents = append(parents, &w.villagers[p-1].person)
		}
	}
	for s, name := range StatNames {
		// in tenths; the stock is 3 to 8, a founder up to 2 off, a child up to 1
		mean, off := 30+w.lot("", name)*51/1000, w.lot(v.Name, name)*41/1000-20
		if len(parents) > 0 {
			sum := 0
			for _, p := range parents {
				sum += p.Stats[s]
			}
			mean, off = 10*sum/len(parents), w.lot(v.Name, name)*31/1000-15
		}
		v.person.Stats[s] = max(1, min(statMax, (mean+off+5)/10))
	}
	if len(parents) > 0 { // it wants to become what its mother or its father likes to be
		v.person.Likes = parents[w.lot(v.Name, "parent")*len(parents)/1000].Likes
	}
	v.person.Likes = w.tastes(i)[0]
}

// tastes are the jobs in the order in which villager i likes them: what it has
// the stat for, what it is good at, a bent of its own, and what it wanted so far
// (for a child: what its parent likes).
func (w *World) tastes(i int) []string {
	v, out := &w.villagers[i], slices.Clone(ShiftJobs)
	score := map[string]int{}
	for k, job := range ShiftJobs {
		score[job] = 10*v.person.Stats[jobStat[k]] + 10*w.level(v.person.Work[k]) + w.lot(v.Name, job)*30/1000
		if job == v.person.Likes {
			score[job] += 15
		}
	}
	slices.SortStableFunc(out, func(a, b string) int { return score[b] - score[a] })
	return out
}

// teacher is who child i learns from: the parent who knows most of any job, else
// the best worker of the village. -1 when nobody knows anything.
func (w *World) teacher(i int) int {
	if old := w.mentor(i); old >= 0 { // care.go
		return old
	}
	best, most := -1, 0
	for _, family := range []bool{true, false} {
		for j := range w.villagers {
			o := &w.villagers[j]
			if o.Dead || o.IsChild || family != slices.Contains(w.villagers[i].shift.Parents[:], j+1) {
				continue
			}
			if m := slices.Max(o.person.Work[:]); w.level(m) > 0 && m > most {
				best, most = j, m
			}
		}
		if best >= 0 {
			break
		}
	}
	return best
}

// learnFrom is a day of child i beside villager j: it learns j's best job,
// faster from a better worker and when it is clever.
func (w *World) learnFrom(i, j int) {
	if j < 0 {
		return
	}
	p, best := &w.villagers[i].person, w.villagers[j].person.Work
	k := slices.Index(best[:], slices.Max(best[:]))
	most := min(best[k], w.Rule("level_work")*taught*taught)
	gain := w.Rule("teach_work") * w.level(best[k]) * (5 + p.Stats[Intelligence]) / 10
	if w.careOn() && w.Old(j) {
		gain /= fromOld
	} else if w.careOn() {
		gain /= fromParent
	}
	p.Work[k] = max(p.Work[k], min(most, p.Work[k]+gain))
}

// workAs is one tick of villager i's job, and now and then a second one for
// somebody who is good at it.
func (w *World) workAs(i int) (act, note string) {
	if act = w.pause(i); act != "" { // care.go
		return act, ""
	}
	if act, note = w.work(i); !w.peopleOn() {
		return act, note
	}
	p := &w.villagers[i].person
	k := w.practise(i, act)
	if k < 0 {
		return act, note
	}
	p.Spare += w.Rule("stat_speed")*p.Stats[jobStat[k]] + w.Rule("level_speed")*w.level(p.Work[k])
	if miss := w.missing(i); miss > 0 { // care.go
		p.Spare -= 100 * miss / (100 - miss)
	}
	if p.Spare < 100 {
		return act, note
	}
	p.Spare -= 100
	if again, more := w.work(i); again != "" {
		w.practise(i, again)
		if act = again; more != "" {
			note = more
		}
	}
	return act, note
}

// practise counts what villager i has just done as experience, once it is
// finished, and returns the job it belongs to, -1 for what is no work.
func (w *World) practise(i int, act string) int {
	v := &w.villagers[i]
	job, points := "", 0
	switch act {
	case "gather":
		job, points = "forager", 4
	case "plant", "harvest":
		job, points = "farmer", 4
	case "fish":
		if job = "fisher"; v.fishWork == 0 {
			points = w.Rule("fish_work")
		}
	case "chop":
		if job = "woodcutter"; v.workKind == "" {
			points = w.Rule("chop_work")
		}
	case "plant_tree":
		if job = "woodcutter"; v.workKind == "" {
			points = w.Rule("plant_work")
		}
	case "quarry":
		if job = "quarrier"; v.workKind == "" {
			points = w.Rule("quarry_work")
		}
	case "toolmake":
		if job = "toolmaker"; v.workKind == "" {
			points = w.Rule("tool_work")
		}
	case "build":
		job, points = "builder", 1
	case "deliver":
		if job, points = "hauler", 6; v.shift.Do == "builder" {
			job = "builder"
		}
	default:
		return -1
	}
	k := slices.Index(ShiftJobs, job)
	before := w.level(v.person.Work[k])
	v.person.Work[k] += points
	if n := w.level(v.person.Work[k]); n == maxLevel && before < n {
		w.say("%s is a master %s now.", v.Name, job)
	}
	return k
}

// lost says so when villager i, who dies, was the last one who knew a job.
func (w *World) lost(i int) {
	if !w.peopleOn() {
		return
	}
	for k, work := range w.villagers[i].person.Work {
		if w.level(work) < skilled || slices.ContainsFunc(w.villagers, func(o Villager) bool {
			return !o.Dead && w.level(o.person.Work[k]) >= skilled
		}) {
			continue
		}
		w.say("%s was the last skilled %s: nobody here knows that work well any more.", w.villagers[i].Name, ShiftJobs[k])
	}
}

// keepRoom is how much more wood or stone the store takes when it holds so much
// of it. Under the rule neither gets more than two thirds of the room for both: a
// village of woodcutters would fill it all, and then there is no stone for tools.
func (w *World) keepRoom(share, held int) int {
	if !w.peopleOn() {
		return share
	}
	return share*2/3 - held
}

// materialRoom is how much wood or stone the store still takes when it holds so
// much of it.
func (w *World) materialRoom(held int) int {
	share := w.villageCapacity() * w.Rule("material_share") / 100
	return min(w.villageFree(), share-w.village.Wood-w.village.Stone, w.keepRoom(share, held))
}

// plantsInstead reports whether a woodcutter leaves the trees alone: under the
// rules people and nature nobody fells for a store that takes no more wood, but
// plants until no stump is left, and then looks for other work.
func (w *World) plantsInstead(i int) bool {
	return w.peopleOn() && w.natureOn() && w.villagers[i].shift.Do == "woodcutter" && w.materialRoom(w.village.Wood) <= 0
}

// charm is what the charisma of two people adds to a talk that they enjoy.
func (w *World) charm(i, j, warmth int) int {
	if !w.peopleOn() || warmth <= 0 {
		return warmth
	}
	return warmth + (w.villagers[i].person.Stats[Charisma]+w.villagers[j].person.Stats[Charisma])/8
}

// average is a stat of the adults on average, in tenths.
func (w *World) average(stat int) int {
	sum, n := 0, 0
	for i := range w.villagers {
		if v := &w.villagers[i]; !v.Dead && !v.IsChild && v.person.Stats[stat] > 0 {
			sum, n = sum+10*v.person.Stats[stat], n+1
		}
	}
	return sum / max(1, n)
}

// quiet is how many places of the village its people would rather keep empty: a
// shy village feels crowded sooner, and couples wait longer for the next child. A
// sociable one feels crowded later, and it is less than 0. The limits
// keep a village between about 38 and 56 people.
func (w *World) quiet() int {
	if !w.peopleOn() || !w.yearsOn() {
		return 0
	}
	crowd := w.Rule("crowd_places")
	return max(-crowd/6, min(crowd*3/5, w.Rule("quiet_places")*(10*quietAt-w.average(Charisma))/10))
}

// Character says in a line what the people of the village are like, "" without
// the rule: the two stats furthest from the middle, and what the shy ones mean
// for how big the village gets.
func (w *World) Character() string {
	if !w.peopleOn() || w.Survivors() == 0 {
		return ""
	}
	words := []string{}
	for s := range StatNames {
		if n := w.average(s); n >= 65 {
			words = append(words, statWords[s][0])
		} else if n > 0 && n <= 45 {
			words = append(words, statWords[s][1])
		}
	}
	line := "The people here are much like people everywhere."
	if n := len(words); n > 0 {
		line = "The people here are " + strings.Join(words, ", ") + "."
	}
	switch q := w.quiet(); {
	case q >= 5:
		line += " They like their quiet: couples wait longer for the next child, and the village stays smaller."
	case q <= -5:
		line += " They like company: couples wait less long for the next child, and the village grows bigger."
	}
	return line
}

// tellPerson adds to a choice what villager i is like.
func (w *World) tellPerson(i int, c *ChoiceView) {
	if _, ok := w.Person(i); ok {
		c.Nature, c.Tastes, c.Skills = w.Nature(i), w.tastes(i), w.Skills(i)
		c.WoodRoom, c.StoneRoom, c.Stumps = w.materialRoom(w.village.Wood), w.materialRoom(w.village.Stone), -1
		if w.natureOn() {
			c.Stumps = w.stumpsToPlant()
		}
	}
}

// Nature says what villager i is like in a word or two: "strong, shy".
func (w *World) Nature(i int) string {
	var words []string
	for s, n := range w.villagers[i].person.Stats {
		if n >= 8 {
			words = append(words, statWords[s][0])
		} else if n > 0 && n <= 3 {
			words = append(words, statWords[s][1])
		}
	}
	return strings.Join(words, ", ")
}

// hashPeople adds what the rule knows to the state hash.
func (w *World) hashPeople(h *quickHash) {
	for i := range w.villagers {
		p := &w.villagers[i].person
		for _, n := range p.Stats {
			h.int(int64(n))
		}
		for _, n := range p.Work {
			h.int(int64(n))
		}
		h.int(int64(p.Spare))
		putStr(h, p.Likes)
	}
}

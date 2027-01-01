package sim

// Shifts (rule `shifts`, docs/GOAL-6-PROPOSAL.md). A villager chooses a job
// each morning and how to spend the evening; the engine carries the choice out
// tick by tick, sees to the body first and goes back to the job afterwards.

import (
	"errors"
	"fmt"
	"slices"
)

// ShiftJobs are the jobs a villager can choose for the day. The hauler is the
// GOAL "Jobs" leg that carries goods between the storehouse, the sites and the
// workers (goal-4 GOAL; README ships the name) — it answers the material
// need a site leaves while the storehouse holds the materials. The toolmaker
// (goal-7 M3, GOAL "The new job") is on offer only when a
// workshop stands; slotOptions keeps it out of every other world's list.
var ShiftJobs = []string{"farmer", "forager", "fisher", "woodcutter", "quarrier", "builder", "hauler", "toolmaker"}

// EveningChoices are what a villager can choose for the evening.
var EveningChoices = []string{"company", "rest", "work on"}

// Choice is what a Chooser answers: one of the view's options and why.
type Choice struct{ Do, Why, Source string }

// ChoiceView is what a villager knows when it chooses.
type ChoiceView struct {
	Name, Personality      string
	Slot                   string // "morning", "evening", or "again" when the work ran out
	Options                []string
	Tick                   int
	Hunger, Energy, Health int
	Home                   bool
	Last                   string // the job it did last
	Failed                 string // the job that ran out of work
	Pop, Adults, Outside   int    // Outside: adults without a bed
	Food, Wood, Stone      int    // the store; Food counts fish too
	Free, Cap              int
	Reserve                int // food in store, in tenths of a day for everyone
	Tiles, Ripe, Bare      int // the field
	Berries                int
	Site                   string // the open building site, "" when none
	SiteWood, SiteStone    int
	Task                   string         // evolve: the site is a building that stands, and this is done to it: there is no hurry
	Lacks                  string         // the building the village lacks most, "" when none or a site is open
	Jobs                   map[string]int // what the other adults do now
	Places                 map[string]int // sizes.go: how many places a job has; only the jobs with a limit
	Friends                []string       // warmest first
	Partner                string
	Children               int // living and not grown up
	Caring                 int // care.go: small children it looks after, and % of its work it does in a day
	Works                  int
	Closest                string // the warmest person it could become a couple with
	ClosestAt              int    // of BirthScoreMin
	Carry                  int    // the food it carries
	// NearestFood is the nearest food the villager knows of (a bush with
	// berries, a ripe field crop, a storehouse holding food), with the
	// walking distance to reach it; NearestFoodDist is -1 when nothing is
	// known. GOAL.md "What comes first for an AI" keeps goal 5's promise
	// that the model is told these.
	NearestFood     string
	NearestFoodX    int
	NearestFoodY    int
	NearestFoodDist int
	// ToolsWanted reports whether the village wants tools now (town.go);
	// the stub, handsFor and jobLines ask for 1 toolmaker while it is true.
	ToolsWanted bool
	// school.go: the teacher job is on offer (TeacherOn) and wanted while
	// there are pupils (TeacherWanted); CanWrite and Old say whether this
	// villager may take it and whether it goes first. Pupils is how many
	// older children live.
	TeacherOn, TeacherWanted bool
	CanWrite                 bool
	Old                      bool
	OldWriter                bool // an old person who can write lives
	SchoolDist               int  // steps from here to the school's door, -1 without a school
	NearWriter               bool // another old writer lives within reach of the school
	Pupils                   int
	// years.go: the season ("" without shifts), the days until winter (0 in
	// winter, -1 without one), how long winter lasts or goes on, and the own
	// age in days (-1 when nobody ages).
	Season                  string
	Winter, WinterDays, Age int
	// people.go: what it is like in a few words, its jobs from the one it likes
	// best to the one it likes least, and its levels; empty without shifts.
	Nature string
	Tastes []string
	Skills map[string]int
	// WoodRoom and StoneRoom are what the store still takes.
	WoodRoom, StoneRoom int
	// Stumps is how many stumps wait for a sapling.
	Stumps int
	// React is what the choice is about, when Slot is "react": a birth,
	// a death or a burned building. Mind is one short line about what
	// stays on the person's mind, for every slot.
	React ReactionView
	Mind  string
	// Charisma is the person's own sociability (people.go), 0 without it.
	Charisma int
	// Plan is the plan of their own the villager holds (ownplans.go),
	// for the job and evening slots; Candidates are the plans offered
	// when Slot is "plan".
	Plan       PlanView
	Candidates []OwnPlanCandidate
	Idea       IdeaView // inventions.go: what the question is about when Slot is "invent"
}

// ReactionView is what a villager knows when asked to go there or carry
// on: what happened, to whom, and how it feels about that person.
type ReactionView struct {
	Kind    string // "birth", "death" or "fire"
	Subject string
	Other   string
	Tick    int
	Feeling int  // what it feels for the person it happened to
	Close   bool // family, not only friends
}

// Chooser is a Brain that answers choices. ErrChoicePending says that the
// answer comes later, through ChoiceArrivals.
type Chooser interface {
	Choose(v ChoiceView) (Choice, error)
}

// ErrChoicePending reports a choice whose answer is still on its way.
var ErrChoicePending = errors.New("choice pending")

// ChoiceArrival is an answer that landed in the background.
type ChoiceArrival struct {
	Name   string
	Choice Choice
}

// ShiftState is a villager's part in the shifts; the save and the state hash
// carry it. People are stored as ID+1, so that 0 means nobody.
type ShiftState struct {
	Do       string `json:"do,omitempty"`     // the job, or the evening's company or rest
	Why      string `json:"why,omitempty"`    // the chooser's reason
	Last     string `json:"last,omitempty"`   // the last job
	Failed   string `json:"failed,omitempty"` // the job that ran out of work today
	Slot     string `json:"slot,omitempty"`   // which choice is due or was made last
	Need     bool   `json:"need,omitempty"`   // a choice is due
	Goal     string `json:"goal,omitempty"`   // what the walk is for: "meal", "visit" or ""
	TX       int    `json:"tx,omitempty"`     // where the walk ends
	TY       int    `json:"ty,omitempty"`
	AskedAt  int    `json:"askedAt,omitempty"`  // tick of the last "again"
	LastTalk int    `json:"lastTalk,omitempty"` // tick of the last talk it began
	Partner  int    `json:"partner,omitempty"`
	Parents  [2]int `json:"parents,omitempty"`
	LastKid  int    `json:"lastKid,omitempty"` // tick of the last birth
}

// Shift returns villager i's shift state.
func (w *World) Shift(i int) ShiftState { return w.villagers[i].shift }

func (w *World) shiftsOn() bool { return w.ruleAt(ruleShifts) == 1 }

// eveningStagger spreads the evening choice over 8 ticks, or by a
// per-person offset with spread_day on (spread.go): the evening keeps
// its time, only the asking is widened.
func eveningStagger(w *World, i int) int {
	if w.spreadOn() {
		return w.spreadExtra(i, "evening", 24)
	}
	return i % 8
}

// The body's needs, in points of 100.
const (
	eatAtDay     = 60
	eatAtSupper  = 40 // 20:00 to 22:00: nobody goes to bed hungry
	eatAtNight   = 85
	wakeToEatAt  = 90
	napUntil     = 70
	againEvery   = 24 // ticks between two choices when the work runs out
	companyEvery = 6  // ticks between two talks in company
	homeEvery    = 12 // and at rest at home
	lookAgain    = 6  // ticks between two looks for work by somebody whose work ran out
	materialLoad = 8  // wood or stone a woodcutter or quarrier brings at once
)

// shiftTick is what the rule `shifts` puts in place of the event asks: first
// the choices that are due, then one step for everybody.
func (w *World) shiftTick(events []Event) []Event {
	tod, evening := w.tick%DayTicks, w.Rule("evening_at")
	if tod == planAt {
		w.evolve()
	}
	if w.ownPlansOn() {
		w.checkOwnPlans()
		w.planAsksDue()
	}
	teacherWanted := w.teacherOn() && w.pupils() > 0 // once for the whole morning loop
	for i := range w.villagers {
		v, s := &w.villagers[i], &w.villagers[i].shift
		if v.Dead || v.IsChild {
			continue
		}
		morn := 36 + i%8
		if w.spreadOn() && !(teacherWanted && v.CanWrite) { // the teacher's pick keeps the common hour, so a lesson still starts on time
			morn = 36 + w.ShiftOf(i) + i%8 // spread.go: the wake hour, plus the old eight-tick stagger
		}
		switch { // spread over 8 ticks, so that a model never gets 20 requests at once
		case tod == morn, s.Do == "" && !s.Need && tod >= morn+8 && tod < evening:
			if slices.Contains(ShiftJobs, s.Do) || s.Do == "teacher" {
				s.Last = s.Do
			}
			v.wasTeacher = false // school.go: yesterday's teacher is over
			s.Do, s.Failed, s.Slot, s.Need = "", "", "morning", true
		case tod == evening+eveningStagger(w, i) && !v.Sleeping && !(w.spreadOn() && len(v.path) > 0 && (s.Do == "quarrier" || s.Do == "woodcutter")):
			// With spread on, a quarrier or woodcutter still walking
			// to a far rock or tree at the evening hour keeps its
			// job and its path: asking would reset both, and a
			// walk started late in the day never finishes.
			s.Slot, s.Need = "evening", true
		}
	}
	events = append(events, w.choices()...)
	w.reactPendingStep() // react.go: after the job choices, queue reactions for the next tick
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead {
			continue
		}
		act, note := w.shiftStep(i)
		w.schoolPresence(i) // school.go: a tick at the school's door in the morning
		if act == "" {
			continue
		}
		w.dayActions[act]++
		w.classCounts["routine"]++
		if act == "eat" {
			w.dayRoutines++ // work carries out a choice, a meal does not
		}
		if note != "" {
			ev := Event{Tick: w.tick, Villager: v.Name, Action: act, Reason: note, Source: "routine"}
			w.pushFeed(ev)
			events = append(events, ev)
		}
	}
	events, w.news = append(events, w.news...), nil
	return events
}

// choices applies the answers that landed and asks whoever has a choice due. A
// replay applies the recorded ones instead, at this same point of the tick.
func (w *World) choices() []Event {
	var events []Event
	apply := func(name string, c Choice, react bool) {
		if i := w.villagerByName(name); i >= 0 {
			if isPlanAction(c.Do) {
				events = append(events, w.applyPlanChoice(i, c)...)
				return
			}
			if isInventAction(c.Do) {
				w.applyInventChoice(i, c)
				return
			}
			events = append(events, w.applyChoice(i, c, react)...)
		}
	}
	if rb, ok := w.brain.(*replayBrain); ok {
		for _, d := range rb.queue {
			apply(d.Villager, Choice{Do: d.Action, Why: d.Reason, Source: d.Source}, d.Action == "go there" || d.Action == "carry on")
		}
		return events
	}
	ch, ok := w.brain.(Chooser)
	if !ok {
		return nil
	}
	late, _ := w.brain.(interface {
		ChoiceArrivals() []ChoiceArrival
		Waiting(name string) bool
	})
	if late != nil {
		for _, a := range late.ChoiceArrivals() {
			apply(a.Name, a.Choice, a.Choice.Do == "go there" || a.Choice.Do == "carry on")
		}
	}
	asked := 0
	// With spread_day on, start the scan at tick % len: the cap of
	// five a tick then falls on different people each tick, so nobody
	// always waits longest. The start comes from the tick alone, so
	// a save and load changes nothing and no random numbers are used.
	// With it off the scan starts at 0, exactly the old game.
	start := 0
	if w.spreadOn() && len(w.villagers) > 0 {
		start = w.tick % len(w.villagers)
	}
	// One scan collects who has a job choice due and who has a
	// reaction due (react.go); the asks then run in three phases over
	// that list: job and evening choices first (up to four of the
	// five), reactions with the fifth, then jobs again. A job choice
	// never waits for a reaction, and a reaction never starves behind
	// a busy morning: the spread_day cap of five a tick still holds.
	// The ask order is the old three-pass order, but one scan.
	var jobs, reacts, plans []int
	for off := range len(w.villagers) {
		i := (start + off) % len(w.villagers)
		v := &w.villagers[i]
		if v.Dead || v.Sleeping || v.reactActive || late != nil && late.Waiting(v.Name) {
			continue
		}
		if v.shift.Need {
			jobs = append(jobs, i)
		}
		if v.reactNeed {
			reacts = append(reacts, i)
		}
		if v.ownPlanNeed {
			plans = append(plans, i)
		}
	}
	ask := func(i int, react bool, limit int) {
		if w.spreadOn() && asked >= limit {
			return
		}
		slot := w.villagers[i].shift.Slot
		if react {
			slot = "react"
		}
		if c, err := ch.Choose(w.choiceViewSlot(i, slot)); err == nil {
			asked++
			apply(w.villagers[i].Name, c, react)
		}
	}
	askedJobs := 0
	for _, i := range jobs {
		if w.spreadOn() && asked >= 4 {
			break
		}
		ask(i, false, 4)
		askedJobs++
	}
	for _, i := range reacts {
		if w.reactScarce() {
			break // scarce: no react ask this tick, so a job choice keeps the fifth slot
		}
		if w.spreadOn() && asked >= 5 {
			break
		}
		ask(i, true, 5)
	}
	// Plan asks (ownplans.go) take the fifth slot only, after job and
	// reaction asks: a plan never waits for a job choice, and a job
	// choice never waits for a plan. A plan ask that does not fit
	// stays due for the next tick.
	for _, i := range plans {
		if w.spreadOn() && asked >= 5 {
			break
		}
		if c, err := ch.Choose(w.choiceViewSlot(i, "plan")); err == nil {
			asked++
			apply(w.villagers[i].Name, c, false)
		}
	}
	// Jobs not yet attempted, plus any attempted ask that failed and
	// left the choice due — as the old third pass re-scanned.
	for _, i := range jobs[:askedJobs] {
		if w.villagers[i].shift.Need {
			if w.spreadOn() && asked >= 5 {
				break
			}
			ask(i, false, 5)
		}
	}
	for _, i := range jobs[askedJobs:] {
		if w.spreadOn() && asked >= 5 {
			break
		}
		ask(i, false, 5)
	}
	if len(jobs) == 0 && asked < 5 { // inventions.go: never beside a job choice
		if i := w.inventAsk(late); i >= 0 {
			if c, err := ch.Choose(w.choiceViewSlot(i, "invent")); err == nil {
				apply(w.villagers[i].Name, c, false)
			}
		}
	}
	return events
}

// slotOptions are the answers a villager can give in this slot. The morning's
// list carries the toolmaker only when the job is on offer (town.go), so no
// prompt or option changes in a world without the town's workshop, and the
// teacher (school.go) only while a school stands. Person.Work stays the
// eight jobs of ShiftJobs: teacher is a job a day, not an experience.
func (w *World) slotOptions(slot string) []string {
	if slot == "react" {
		return []string{"go there", "carry on"}
	}
	if slot == "evening" {
		return EveningChoices
	}
	out := slices.Clone(ShiftJobs)
	if !w.toolmakerOn() {
		out = slices.DeleteFunc(out, func(j string) bool { return j == "toolmaker" })
	}
	if w.teacherOn() {
		out = append(out, "teacher")
	}
	return out
}

// offeredJobs are the answers villager i may actually take now: the slot's
// options with the places taken out, and teacher out for somebody who
// cannot write.
func (w *World) offeredJobs(i int, slot string) []string {
	if slot == "plan" {
		return w.planOptions(i)
	}
	if slot == "invent" {
		return w.inventOptions(i)
	}
	out := w.openJobs(i, w.slotOptions(slot))
	if !w.villagers[i].CanWrite {
		out = slices.DeleteFunc(slices.Clone(out), func(j string) bool { return j == "teacher" })
	}
	return out
}

// applyChoice starts what villager i chose. An answer that is not on offer now
// is dropped, like a morning's answer that lands in the evening; the choice
// stays due and is asked again.
func (w *World) applyChoice(i int, c Choice, react bool) []Event {
	v, s := &w.villagers[i], &w.villagers[i].shift
	if react && v.reactNeed {
		// A reaction keeps the job it was doing: only the walk changes.
		// First things first: if the village has turned scarce since
		// the ask was queued, the ask stays pending instead of being
		// answered, so nobody sets out while the store is short. A
		// `go there` answered while hungry, carrying water or while a
		// building still burns is recorded but starts no trip.
		if v.Dead || v.reactAsk.ID == 0 || !slices.Contains(w.offeredJobs(i, "react"), c.Do) || w.reactScarce() {
			return nil
		}
		ev2 := v.reactAsk
		v.reactAsk = Reaction{}
		v.reactNeed = false
		w.reactAsked++
		if c.Do == "go there" {
			w.reactWent++
		}
		w.askCounts["decision"]++
		w.countSource(c.Source)
		w.countClass(Decision{Source: c.Source}, "decision")
		w.decisions = append(w.decisions, SaveDecision{Tick: w.tick, Villager: v.Name, Action: c.Do, Reason: c.Why, Source: c.Source})
		v.recent = append(v.recent, RecentDecision{Tick: w.tick, Action: c.Do, Reason: c.Why})
		if len(v.recent) > 10 {
			v.recent = v.recent[len(v.recent)-10:]
		}
		ev := Event{Tick: w.tick, Villager: v.Name, Action: c.Do, Reason: c.Why, Source: c.Source}
		w.pushFeed(ev)
		if c.Do == "go there" && ev2.ID != 0 && w.fire == nil && !w.reactExcluded(i, ev2) && w.canVisit(i, ev2) {
			if w.startReactTrip(i, ev2) {
				w.reactFeedLine(v.Name, ev2)
			}
		}
		return []Event{ev}
	}
	if v.Dead || !s.Need || !slices.Contains(w.offeredJobs(i, s.Slot), c.Do) {
		return nil
	}
	s.Need, s.Failed = false, ""
	if c.Do != "work on" {
		if slices.Contains(ShiftJobs, s.Do) || s.Do == "teacher" {
			s.Last = s.Do
		}
		s.Do, s.Why = c.Do, c.Why
		if s.Goal != "meal" && !v.reactActive {
			v.path = nil // a trip keeps its own walk (react.go)
		}
	}
	if slices.Contains(ShiftJobs, c.Do) || c.Do == "teacher" {
		v.Job = c.Do
	}
	if c.Do == "teacher" {
		v.wasTeacher = true // school.go: the evening choice overwrites Do
		if !w.teacherAnnounced {
			w.teacherAnnounced = true
			w.say("%s is the first teacher.", v.Name)
		}
	}
	w.askCounts["decision"]++
	w.countSource(c.Source)
	w.countClass(Decision{Source: c.Source}, "decision")
	w.decisions = append(w.decisions, SaveDecision{Tick: w.tick, Villager: v.Name, Action: c.Do, Reason: c.Why, Source: c.Source})
	v.recent = append(v.recent, RecentDecision{Tick: w.tick, Action: c.Do, Reason: c.Why})
	if len(v.recent) > 10 {
		v.recent = v.recent[len(v.recent)-10:]
	}
	ev := Event{Tick: w.tick, Villager: v.Name, Action: c.Do, Reason: c.Why, Source: c.Source}
	w.pushFeed(ev)
	return []Event{ev}
}

// shiftStep is one villager's tick: the body first, then the walk it is on,
// then the job or the evening. It reports what was done and, for the few
// things worth a line in the feed, a note.
func (w *World) shiftStep(i int) (act, note string) {
	if w.fightStep(i) { // goal-9 M4: the fire comes before every other tick
		return "carry_water", ""
	}
	v, s := &w.villagers[i], &w.villagers[i].shift
	sh := w.ShiftOf(i) // spread.go: this person's hours, 0 with the rule off
	tod, night, relief := w.tick%DayTicks, w.spreadNight(i), w.ruleAt(ruleEatRelief)
	atStore := w.nextToStorehouse(v.Y*w.size + v.X)
	carried, stock := v.Carry+v.CarryFish, w.village.Food+w.village.Fish
	if v.Sleeping {
		// A rested child sleeper whose store walk would reach the
		// health line wakes now: sleeping to wakeToEatAt and then
		// walking there climbs past 90 (seen live: Sloli slept to
		// 92). Waking un-rested or grown-up sleepers on the
		// projection broke a town seed, so both are kept out.
		nearMeal := false
		if w.schoolOn() && v.Hunger >= 85 {
			if d, ok := w.ticksToStore(i); ok && d <= 5 && v.Hunger+w.ruleAt(ruleHungerTick)*d >= HealthHungerAt-1 {
				nearMeal = true
			}
		}
		// A child sleeper whose store walk would reach the health
		// line wakes now, when the walk still leaves energy in
		// hand (seen live: Uato slept to 90 beside a 7-tick walk).
		// Waking on energy alone stranded children far from a
		// store in a town seed, so the energy guard stays.
		safeMeal := false
		if v.IsChild && v.Hunger >= 70 && w.wouldPassHungerLine(i) {
			if d, ok := w.ticksToStore(i); ok && v.Energy-d >= 15 {
				safeMeal = true
			}
		}
		starving := (v.Hunger >= wakeToEatAt || w.schoolBreakfast(i) && v.Hunger >= relief || nearMeal || safeMeal || w.earlyBreakfast(i) || v.Energy >= 95 && w.wouldPassHungerLine(i)) && carried+stock > 0 && v.Energy > 15
		// school.go: the lesson runs 08:00-12:00. A morning
		// participant rests before 08:00; from 08:00 it wakes
		// even below the nap line, instead of sleeping through
		// the lesson (seen live: a pupil asleep at the door at
		// 10:00 with energy 34, napping to energy 70).
		morning := tod >= schoolMorningStart && w.schoolOpen() && w.schoolMorningParticipant(i)
		if !starving && !morning && (night || v.Energy < napUntil) {
			// A nap that runs into the night does not stay
			// where it fell — wake and walk home instead. At home
			// (at the door) goHomeToSleep says no and the sleep holds.
			if v.Energy >= 5 && (night || tod >= 120+sh && w.homeFar(i, 138+sh-tod)) && w.goHomeToSleep(i) {
				return "", ""
			}
			// school.go: a school-goer (a pupil or the teacher)
			// sleeps at home like everybody else. One who fell
			// asleep away from home rises overnight once rested
			// and walks home, so the 06:00 walk to the school
			// starts from home (a school is placed near homes)
			// instead of from the store, where a tired child may
			// have fallen asleep. A school-goer asleep at home
			// stays asleep until 06:00.
			homeRise := night && w.schoolGoer(i) && w.farFromHome(i)
			if !(w.teacherOn() && v.Energy >= napUntil && homeRise) {
				return "", ""
			}
		}
		v.Sleeping, v.Action = false, "idle"
	}
	eatAt := eatAtDay
	if night {
		eatAt = eatAtNight
	} else if tod >= 120+sh { // spread.go: supper hangs on the person's clock
		eatAt = eatAtSupper
	}
	hungry := v.Hunger >= max(eatAt, relief) || w.schoolBreakfast(i) && v.Hunger >= relief || w.earlyBreakfast(i) || v.IsChild && len(v.path) == 0 && stock > 0 && carried == 0 && w.wouldPassHungerLine(i) // below relief a bite is partly wasted; a breakfast eats at relief, not at the day line; an idle child whose store walk would reach the health line eats now
	if hungry && (carried > 0 || atStore && stock > 0) {
		for v.Hunger >= relief && w.bite(v, atStore) {
			v.Hunger -= relief
		}
		v.Action = "eat"
		if s.Goal == "meal" {
			v.path, s.Goal = nil, ""
		}
		return "eat", ""
	}
	// The archive is exempt only while a store walk from here would still
	// land at or below the health line: a book takes writing_work ticks,
	// and a writer at the door climbs past 90 while writing (seen live:
	// Vpisi at 91-97 beside a full store). Once the projection passes,
	// the meal comes first and the book resumes afterwards.
	if hungry && s.Goal != "meal" && (!w.schoolBreakfast(i) || s.Goal != "school") && (!w.schoolMorningParticipant(i) || !w.schoolOpen() || w.schoolBreakfast(i)) && ((s.Goal != "archive" && !w.atArchiveNow(i)) || w.wouldPassHungerLine(i)) {
		if act, found := w.seekMeal(i, stock > 0); found {
			return act, ""
		}
	}
	if stock > 0 && carried == 0 && len(v.path) > 0 && s.Goal != "meal" && w.wouldPassHungerLine(i) {
		// A routine walk started below the day's eat line still
		// climbs: far from the store it would reach the health line
		// by arrival, so turn round for a store meal now. The
		// hunger floor for this turn-round (children at eat_relief,
		// grown-ups at 80) lives in wouldPassHungerLine. A walk to
		// school or to the archive turns too — the projection is
		// about the store walk from here, not about the destination
		// being kept — while an idle participant at school keeps
		// its breakfast gate. With shifts off nothing here changes.
		if act, found := w.seekMeal(i, true); found {
			return act, ""
		}
	}
	// At night or on low energy, a villager with a standing
	// house turns for home before it walks any further — a work walk that
	// started in the day must not carry it past bedtime and drop it where
	// it stands. Only at the very end of its strength (energy below 5)
	// may it fall asleep where it is. A walk to a meal is finished first, or
	// the hungry turn round for the meal and for bed at every other step; and a
	// pupil or the teacher stays with the open school by day.
	if s.Goal != "meal" && !(w.schoolOpen() && w.schoolMorningParticipant(i)) && !w.schoolEarly(i) && !w.isHomeWalk(i) && v.Energy >= 5 && (night || v.Energy < w.ruleAt(ruleEnergyAt) || tod >= 120+sh && w.homeFar(i, 138+sh-tod)) && w.goHomeToSleep(i) {
		return "", ""
	}
	// A visit has its turn here, behind the meal, the bed and the walk to
	// either (react.go).
	if v.reactActive && s.Goal != "meal" && !night && v.Energy >= w.ruleAt(ruleEnergyAt) && (s.Goal == "visit" || !w.isHomeWalk(i)) {
		if act := w.reactStep(i, tod < 120+sh); act != "" {
			return act, ""
		}
		// the visit is over, or it waits for the morning
	}
	if v.dayTalkUntil > w.tick {
		// daytalk.go: a day talk pauses a walk for its few ticks; the
		// path is kept and resumed when it is over.
		v.Action = "talk"
		return "talk", ""
	}
	if len(v.path) > 0 {
		if v.Energy == 0 && v.Hunger < wakeToEatAt && !(len(v.path) <= 5 && w.isHomeWalk(i)) {
			// The end of its strength: it sleeps where it is and keeps its
			// path, whatever it was up to. Only the last steps to bed are
			// walked all the same.
			v.Sleeping, v.Action = true, "sleep"
			return "sleep", ""
		} else if night && w.teacherOn() && w.schoolGoer(i) && v.Energy < w.ruleAt(ruleEnergyAt) {
			// school.go: a school-goer never walks itself to
			// energy 0 at night on a daytime errand. It sleeps
			// where it stands and keeps its path, resuming it
			// rested — a school-goer that walks all night dies
			// of hunger and tiredness.
			v.Sleeping, v.Action = true, "sleep"
			return "sleep", ""
		} else if w.schoolOpen() && w.schoolMorningParticipant(i) && s.Goal != "school" && s.Goal != "meal" {
			// school.go: the morning belongs to the school; a walk
			// started before the walk began does not keep the teacher
			// or a pupil away from the door. A walk to a meal goes on
			// (a breakfast), and with the school closed a walk is a walk.
			v.path, s.Goal = nil, ""
		} else {
			w.walk(i)
			v.Action = "move_to" // also after a bite on the way
			if len(v.path) == 0 {
				s.Goal = ""
			}
			return "", ""
		}
	}
	if night || v.Energy < w.ruleAt(ruleEnergyAt) {
		if !night && w.schoolOpen() && w.schoolMorningParticipant(i) {
			// school.go: a tired morning participant stands at
			// the school's door for the lesson, not asleep
			// where it stands — a meal round trip drains
			// energy below this line on the way back.
			if w.goSchoolDoor(i) {
				if v.IsChild {
					v.Action = "school"
				} else {
					v.Action = "teach"
				}
			}
			return "", ""
		}
		if night && w.schoolEarly(i) { // school.go: had breakfast, waits for 06:00
			v.Action = "idle"
			return "", ""
		}
		if v.Energy >= 5 && w.goHomeToSleep(i) {
			return "", ""
		}
		v.Sleeping, v.Action = true, "sleep"
		return "sleep", ""
	}
	if !v.IsChild && s.Do == "teacher" && w.teacherOn() && w.schoolOpen() && tod < schoolMorningEnd {
		// school.go: the teacher goes to the school when chosen, so the
		// morning finds it there and no empty work asks for another job.
		// When the school is not open (short food, a building burning)
		// the teacher helps like everybody else instead.
		if w.goSchoolDoor(i) {
			v.Action = "teach"
		}
		return "", ""
	}
	if w.teacherOn() && w.schoolOpen() && tod >= schoolWalkStart && tod < schoolMorningEnd {
		if v.IsChild && w.olderChild(i) { // school.go: pupils go to school
			if w.goSchoolDoor(i) {
				v.Action = "school"
			}
			return "", ""
		}
	}
	if v.IsChild { // plays near the store, where the food is
		v.Action = "idle"
		if act = w.helps(i); act != "" || len(v.path) > 0 { // care.go
			return act, ""
		}
		if v.carryTotal() > 0 {
			return "", ""
		}
		if x, y, ok := w.findStore(i); ok && abs(x-v.X)+abs(y-v.Y) > 4 {
			w.walkTo(i, x, y, "")
		}
		return "", ""
	}
	if act = w.dayTalk(i); act != "" {
		return act, ""
	}
	idle := v.Action == "idle"
	defer func() {
		if act == "" && len(v.path) == 0 {
			v.Action = "idle" // or the page still shows the last meal
		}
	}()
	switch s.Do {
	case "company":
		return w.company(i), ""
	case "rest":
		if v.Home >= 0 {
			if w.goHome(i, 3) {
				return "", ""
			}
			if w.tick-s.LastTalk >= homeEvery {
				if act := w.chat(i); act != "" {
					return act, ""
				}
			}
		}
		v.Action = "idle"
		return "", ""
	}
	if act = w.inventWork(i); act != "" || len(v.path) > 0 { // inventions.go
		return act, ""
	}
	if idle && s.Failed != "" && (w.tick+i)%lookAgain != 0 {
		return "", "" // all work was too far or gone a moment ago: the search over the map can wait
	}
	if act, note = w.archiveBuildWork(i); act != "" || len(v.path) > 0 {
		return act, note
	}
	if act, note = w.archiveWork(i); act != "" || len(v.path) > 0 {
		return act, note
	}
	if v.workKind == "bridge" || v.workKind == "" && v.bridgeTile >= 0 { // in flight: finish the square before other work; bridgeTile is the claim, kept through hunger errands that clear workKind
		if act = w.bridgeWork(i); act != "" || len(v.path) > 0 {
			return act, ""
		}
	}
	if v.workKind == "stone" { // in flight: finish the square before other work
		if act = w.stoneWork(i); act != "" || len(v.path) > 0 {
			return act, ""
		}
	}
	w.tooTired, w.tooHungry = false, false
	act, note = w.workAs(i)
	if act == "" && len(v.path) == 0 {
		// The work ran out: bridges come before stone paths, and both
		// before picking berries or hauling, which almost always find
		// something and would starve them out.
		if act = w.bridgeWork(i); act != "" || len(v.path) > 0 {
			return act, note
		}
		if act = w.stoneWork(i); act != "" || len(v.path) > 0 {
			return act, note
		}
	}
	if act == "" && len(v.path) == 0 && s.Do != "" && !s.Need {
		later := w.tooTired || w.tooHungry
		if later {
			if act = w.bodyFirst(i); act != "" || len(v.path) > 0 {
				return act, note
			}
		}
		// The work ran out: ask for something else and pick berries meanwhile.
		if !later {
			s.Failed = s.Do
		}
		if !later && w.tick-s.AskedAt >= againEvery && w.tick-s.AskedAt >= againEvery+w.spreadExtra(i, "again", 24) { // spread.go: re-asks spread like the rest
			s.Need, s.Slot, s.AskedAt = true, "again", w.tick
		}
		if act = w.forage(i, 5, ""); act == "" && len(v.path) == 0 {
			act = w.haul(i)
		}
	}
	return act, note
}

// bite takes one piece of food from the hands, else from the store beside it.
func (w *World) bite(v *Villager, atStore bool) bool {
	from := []*int{&v.CarryFish, &v.Carry}
	if atStore {
		from = append(from, &w.village.Fish, &w.village.Food)
	}
	for _, n := range from {
		if *n > 0 {
			*n--
			return true
		}
	}
	return false
}

// wouldPassHungerLine reports whether villager i, walking to the
// storehouse door now, would reach the health hunger line
// (HealthHungerAt) by arrival. Hunger climbs hunger_per_tick a
// tick; the walk takes ticksToStore ticks, and the tick that sets
// the walk climbs hunger too, so arrival is one more than
// hunger+d — the projection therefore fires at HealthHungerAt-1.
// Only a villager already hungry enough to be worth a bite is
// turned round: a child at eat_relief or above, a grown-up at 80
// or above. Without shifts there is no school and this never fires.
func (w *World) wouldPassHungerLine(i int) bool {
	if !w.schoolOn() {
		return false
	}
	v := &w.villagers[i]
	floor := 80
	if v.IsChild {
		floor = w.ruleAt(ruleEatRelief)
	}
	if v.Hunger < floor {
		return false
	}
	d, ok := w.ticksToStore(i)
	return ok && v.Hunger+w.ruleAt(ruleHungerTick)*d >= HealthHungerAt-1
}

// ticksToStore is how many ticks villager i walks to the nearest
// storehouse door, by the exact path when one can be planned.
func (w *World) ticksToStore(i int) (int, bool) {
	v := &w.villagers[i]
	if n := w.stepsToStore(v.Y*w.size + v.X); n > 0 {
		return n, true
	}
	manhattan := -1
	for _, b := range w.buildings {
		if b.Kind != "storehouse" || !usable(b) {
			continue
		}
		fw, fh := b.Span()
		for x := b.X; x < b.X+fw; x++ {
			if d := abs(x-v.X) + abs(b.Y+fh-v.Y); manhattan < 0 || d < manhattan {
				manhattan = d
			}
		}
	}
	return max(0, manhattan), manhattan >= 0
}

// seekMeal sends a hungry villager to the store when it holds food, else to
// the nearest berries. It reports false when there is nothing to eat anywhere:
// then working for food is the best it can do.
func (w *World) seekMeal(i int, stored bool) (act string, found bool) {
	if stored {
		if x, y, ok := w.findStore(i); ok && w.walkTo(i, x, y, "meal") {
			return "", true
		}
	}
	v := &w.villagers[i]
	if v.carryTotal() >= w.Rule("carry_cap") {
		return "", false
	}
	act = w.forage(i, 1, "meal")
	return act, act != "" || v.shift.Goal == "meal"
}

// walkTo sets villager i on its way; goal is "meal", "visit", "school",
// "archive" or "". All walking by shifts starts here, so this is where work that
// is too far is refused, like work no way leads to (canMake).
func (w *World) walkTo(i, x, y int, goal string) bool {
	v := &w.villagers[i]
	p := w.pathFor(i, x, y)
	if len(p) == 0 || (goal == "" || goal == "archive") && !w.canMake(i, p) {
		return false
	}
	v.path, v.Action, v.Sleeping = p, "move_to", false
	v.shift.Goal, v.shift.TX, v.shift.TY = goal, x, y
	w.markFieldWalk(i, x, y)
	return true
}

// goHome walks villager i home when it has one more than near tiles away. A
// home that burns is no home from this tick: the villager stays where it is
// and sleeps outside (goal-9 M3).
func (w *World) goHome(i, near int) bool {
	v := &w.villagers[i]
	if v.Home < 0 || !usable(w.buildings[v.Home]) {
		return false
	}
	return w.visit(i, w.buildings[v.Home], near)
}

// doorDist is the straight-line steps from villager i to the nearest
// square at its house's front door (the row just south of the footprint,
// over its squares), so a real walk is never shorter.
func (w *World) doorDist(i int) (int, bool) {
	v := &w.villagers[i]
	if v.Home < 0 || v.Home >= len(w.buildings) || !usable(w.buildings[v.Home]) {
		return 0, false
	}
	b := w.buildings[v.Home]
	fw, fh := b.Span()
	dx := 0
	if v.X < b.X {
		dx = b.X - v.X
	} else if v.X >= b.X+fw {
		dx = v.X - (b.X + fw - 1)
	}
	return dx + abs(v.Y-(b.Y+fh)), true
}

// homeFar reports whether villager i's front door is more than budget
// steps away.
func (w *World) homeFar(i, budget int) bool {
	d, ok := w.doorDist(i)
	return ok && d > budget
}

// goHomeToSleep walks villager i to a square at its house's front door,
// where the page shows it asleep inside. Returns false when already at
// the door, when there is no standing house, or when no door square can
// be reached (the caller then sleeps where it is).
func (w *World) goHomeToSleep(i int) bool {
	v := &w.villagers[i]
	if v.Home < 0 || v.Home >= len(w.buildings) || !usable(w.buildings[v.Home]) {
		return false
	}
	b := w.buildings[v.Home]
	if b.atDoor(v.X, v.Y) {
		return false
	}
	if d, ok := w.doorDist(i); !ok || v.Energy <= d {
		return false // the walk would spend the last of its strength; sleep where it is
	}
	fw, fh := b.Span()
	for x := b.X; x < b.X+fw; x++ {
		if w.walkTo(i, x, b.Y+fh, "") {
			return true
		}
	}
	return w.goHome(i, 2) // no door square reachable: nearer than the street
}

// claimed reports whether another living villager is walking to (x,y).
func (w *World) claimed(i, x, y int) bool {
	for j := range w.villagers {
		v := &w.villagers[j]
		if j != i && !v.Dead && len(v.path) > 0 && v.shift.TX == x && v.shift.TY == y {
			return true
		}
	}
	return false
}

// find returns the nearest reachable tile that fits, villager i's own first.
func (w *World) find(i int, fits func(tile int) bool) (int, int, bool) {
	v := &w.villagers[i]
	if fits(v.Y*w.size + v.X) {
		return v.X, v.Y, true
	}
	return w.nearestSquare(v.Y*w.size+v.X, fits)
}

// goWork walks villager i to the nearest tile that fits and nobody else walks to.
func (w *World) goWork(i int, fits func(tile int) bool) bool {
	x, y, ok := w.find(i, func(t int) bool { return fits(t) && !w.claimed(i, t%w.size, t/w.size) })
	return ok && w.walkTo(i, x, y, "")
}

// canMake reports whether villager i has the strength to walk p and then to a
// store, comes to the work before it wants a meal, and to the store before it is
// very hungry. A bite it carries counts, and hunger only matters while there is
// a meal in store. Else it eats or sleeps first, or does something nearer: the
// next rock can be a hundred squares away. The way to a store, to bed or to a
// fire is always right.
func (w *World) canMake(i int, p [][2]int) bool {
	v, to := &w.villagers[i], p[len(p)-1]
	t := to[1]*w.size + to[0]
	if v.fights || w.nextToStorehouse(t) || v.Home >= 0 && usable(w.buildings[v.Home]) && w.buildings[v.Home].atDoor(to[0], to[1]) {
		return true
	}
	there, back := w.ticksAlong(p), w.stepsToStore(t)
	arrive, home := there*w.ruleAt(ruleHungerTick), (there+back)*w.ruleAt(ruleHungerTick)
	hunger := max(0, v.Hunger-(v.Carry+v.CarryFish)*w.ruleAt(ruleEatRelief))
	tired := v.Energy-there-back < HealthEnergyAt
	hungry := w.village.Food+w.village.Fish > 0 && (hunger+arrive >= eatAtDay || hunger+home >= HealthHungerAt)
	if (tired || hungry) && there+back <= 100-HealthEnergyAt && arrive < eatAtDay && home < HealthHungerAt {
		w.tooTired, w.tooHungry = w.tooTired || tired, w.tooHungry || hungry
	}
	return !tired && !hungry
}

// bodyFirst lets villager i, who could do its work but is too tired or too
// hungry for the way (canMake), eat or sleep now. "" without a walk begun means
// that it is too early for either.
func (w *World) bodyFirst(i int) string {
	v := &w.villagers[i]
	stock, relief := w.village.Food+w.village.Fish, w.ruleAt(ruleEatRelief)
	if d, ok := w.ticksToStore(i); w.tooHungry && ok && stock > 0 && v.Hunger+d*w.ruleAt(ruleHungerTick) >= relief {
		if !w.nextToStorehouse(v.Y*w.size + v.X) {
			act, _ := w.seekMeal(i, true)
			return act
		}
		for v.Hunger >= relief && w.bite(v, true) {
			v.Hunger -= relief
		}
		v.Action = "eat"
		return "eat"
	}
	if w.tooTired && v.Energy < napUntil && !w.goHomeToSleep(i) {
		v.Sleeping, v.Action = true, "sleep"
		return "sleep"
	}
	return ""
}

// ticksAlong is how long the walk along p takes.
func (w *World) ticksAlong(p [][2]int) int {
	cost := 0
	for _, q := range p {
		cost += w.stepCost(q[1]*w.size + q[0])
	}
	return cost/w.ruleAt(rulePathSpeed) + 1
}

// company spends the evening with others: a couple at home on two evenings of
// three, everybody else at the store.
func (w *World) company(i int) string {
	v, s := &w.villagers[i], &w.villagers[i].shift
	if v.Home >= 0 && s.Partner > 0 && w.tick/DayTicks%3 > 0 {
		if w.goHome(i, 3) {
			return ""
		}
	} else if b := w.eveningStore(i); b.Kind == "storehouse" && usable(b) && w.visit(i, b, 3) {
		return ""
	}
	if w.tick-s.LastTalk < companyEvery {
		return ""
	}
	return w.chat(i)
}

// chat talks to someone awake within three tiles: a single first to whoever
// could become a partner, then by score.
func (w *World) chat(i int) string {
	v := &w.villagers[i]
	best, bj := 0, -1
	for j := range w.villagers {
		o := &w.villagers[j]
		if j == i || o.Dead || o.IsChild || o.Sleeping || !w.nearEnough(i, j) {
			continue
		}
		score := w.Relation(i, j)
		if w.couldPair(i, j) {
			score += 2 * RelationMax
		}
		if v.ownPlan.Kind == "closer" && j == v.ownPlan.Other-1 { // ownplans.go: spend the evening with the one it wants to know better
			score += 2 * RelationMax
		}
		if bj < 0 || score > best {
			best, bj = score, j
		}
	}
	if bj < 0 {
		return ""
	}
	v.shift.LastTalk = w.tick
	d := w.charm(i, bj, w.pairWarmth(v.Name, w.villagers[bj].Name))
	w.adjustRelation(i, bj, d)
	w.adjustRelation(bj, i, d)
	w.noteChat(i, bj, d, false) // talk.go: for whoever watches
	v.Action = "talk"
	return "talk"
}

// haul brings what villager i carries to the store: food first, wood and stone
// up to their share of the room. Materials that do not fit are put down and
// lost, or full hands would keep the villager from all other work.
func (w *World) haul(i int) string {
	v := &w.villagers[i]
	free := w.villageFree()
	if free == 0 {
		v.CarryWood, v.CarryStone = 0, 0
	}
	if v.carryTotal() == 0 || free == 0 {
		return ""
	}
	if v.Carry+v.CarryFish > 0 && w.foodRoom(free) <= 0 {
		if !gathersFood(v.shift.Do) { // there is plenty, and full hands would keep it from its work
			v.Carry, v.CarryFish = 0, 0
		}
		if v.CarryWood+v.CarryStone == 0 && v.carryTotal() == 0 {
			v.Action = "deposit"
			return "deposit"
		} else if v.CarryWood+v.CarryStone == 0 {
			return ""
		}
	}
	if !w.nextToStorehouse(v.Y*w.size + v.X) {
		if x, y, ok := w.findStore(i); ok {
			w.walkTo(i, x, y, "")
		}
		return ""
	}
	put := func(from, to *int, most int) {
		n := max(0, min(*from, free, most))
		*from, *to, free = *from-n, *to+n, free-n
	}
	put(&v.Carry, &w.village.Food, w.foodRoom(free))
	put(&v.CarryFish, &w.village.Fish, w.foodRoom(free))
	share := w.villageCapacity() * w.Rule("material_share") / 100
	put(&v.CarryWood, &w.village.Wood, min(share-w.village.Wood-w.village.Stone, w.keepRoom(share, w.village.Wood)))
	before := w.village.Stone
	put(&v.CarryStone, &w.village.Stone, min(share-w.village.Wood-w.village.Stone, w.keepRoom(share, w.village.Stone)))
	w.dayStoneIn += w.village.Stone - before // goal-7 M6: the metrics row carries the stone brought in
	v.CarryWood, v.CarryStone = 0, 0
	v.Action = "deposit"
	return "deposit"
}

// forage picks a berry here, else walks to a bush holding at least least
// berries, else to a poorer one.
func (w *World) forage(i, least int, goal string) string {
	v := &w.villagers[i]
	if bi, ok := w.eggHenhouse(); ok && v.carryTotal() < w.Rule("carry_cap") { // goal-8 M4: the eggs before the berries
		b := &w.buildings[bi]
		if b.atDoor(v.X, v.Y) {
			b.Eggs--
			w.dayEggs++ // goal-8 M6: the metrics row carries the day's gathered eggs
			v.Carry++
			v.Action = "gather"
			return "gather"
		}
		w.visit(i, *b, 0)
		return ""
	}
	if bi := w.adjacentBush(i); bi >= 0 && v.carryTotal() < w.Rule("carry_cap") {
		w.bushes[bi].Berries--
		v.Carry++
		v.Action = "gather"
		return "gather"
	}
	for ; least > 0; least -= 2 {
		if x, y, ok := w.findBush(i, least); ok {
			w.walkTo(i, x, y, goal)
			return ""
		}
	}
	return ""
}

// do carries out one action where villager i stands.
func (w *World) do(i int, action, target string) bool {
	return w.execute(i, Decision{Action: action, Target: target})
}

// work is one tick of the job. "" means a walk began or there is nothing to
// do; villagers who wait for their choice pick berries.
func (w *World) work(i int) (act, note string) {
	v := &w.villagers[i]
	here, room := v.Y*w.size+v.X, w.Rule("carry_cap")-v.carryTotal()
	switch v.shift.Do {
	case "farmer":
		if w.do(i, "plant", "") { // before the haul, or the bare tile costs a second trip
			return "plant", ""
		}
		roomWant := w.Rule("harvest_food")
		if _, _, ok := w.nearestFieldTileMatching(v.X, v.Y, func(f FieldTile) bool {
			return f.Ripe() && f.Roots
		}); ok {
			roomWant = w.Rule("root_food") // goal-8 M3: the ripe tile is roots
		}
		if room < roomWant {
			return w.haul(i), ""
		}
		if w.do(i, "harvest", "") {
			return "harvest", ""
		}
		for _, ripe := range []bool{true, false} {
			if x, y, ok := w.nearestFieldTileMatching(v.X, v.Y, func(f FieldTile) bool {
				return (ripe && f.Ripe() || !ripe && !f.Planted) && !w.claimed(i, f.X, f.Y)
			}); ok && w.walkTo(i, x, y, "") {
				return "", ""
			}
		}
		if v.Carry > 0 {
			return w.haul(i), ""
		}
	case "fisher":
		if room <= 0 {
			return w.haul(i), ""
		}
		if w.nextToWater(here) && w.do(i, "fish", "") {
			return "fish", ""
		}
		w.goWork(i, w.nextToWater)
	case "woodcutter":
		return w.cut(i, true, materialLoad), ""
	case "quarrier":
		return w.cut(i, false, materialLoad), ""
	case "builder":
		return w.buildWork(i, room)
	case "hauler":
		return w.haulWork(i, room)
	case "toolmaker":
		return w.toolWork(i), ""
	case "teacher": // school.go: after the morning, harvest or berries
		if w.schoolOpen() && w.tick%DayTicks < schoolMorningEnd {
			return "", "" // shiftStep keeps the teacher at the school
		}
		if w.do(i, "harvest", "") {
			return "harvest", ""
		}
		if x, y, ok := w.nearestFieldTileMatching(v.X, v.Y, func(f FieldTile) bool { return f.Ripe() }); ok && w.walkTo(i, x, y, "") {
			return "", ""
		}
		if room > 0 {
			if act := w.forage(i, 5, ""); act != "" || len(v.path) > 0 {
				return act, ""
			}
		}
		return w.haul(i), ""
	default: // forager, or waiting for an answer
		if room > 0 {
			if act := w.forage(i, 5, ""); act != "" || len(v.path) > 0 {
				return act, ""
			}
		}
		return w.haul(i), ""
	}
	return "", ""
}

// cut chops wood or quarries stone and brings in every load.
func (w *World) cut(i int, wood bool, load int) string {
	v := &w.villagers[i]
	act, have, beside := "quarry", v.CarryStone, w.adjacentRock
	if wood {
		act, have, beside = "chop", v.CarryWood, w.adjacentTree
		if w.plantsInstead(i) { // people.go
			if w.do(i, "plant_tree", "") {
				return "plant_tree"
			}
			w.goWork(i, func(t int) bool { return w.adjacentStumpToPlant(t) >= 0 })
			return ""
		}
		if w.forestThin() {
			// goal-8 M2: the forest is thin — plant a sapling where a tree
			// fell, before the load check: planting needs nothing in hand.
			if w.adjacentStumpToPlant(v.Y*w.size+v.X) >= 0 {
				if w.do(i, "plant_tree", "") {
					return "plant_tree"
				}
			} else if _, _, ok := w.find(i, func(t int) bool { return beside(t) >= 0 }); !ok {
				// no tree to reach: walk to the nearest stump without a
				// sapling and plant there.
				if x, y, ok := w.find(i, func(t int) bool { return w.adjacentStumpToPlant(t) >= 0 }); ok && w.walkTo(i, x, y, "") {
					return ""
				}
			}
		}
	}
	if have >= load || w.Rule("carry_cap")-v.carryTotal() < 2 {
		return w.haul(i)
	}
	if beside(v.Y*w.size+v.X) >= 0 && w.do(i, act, "") {
		return act
	}
	if wood {
		w.goWork(i, func(t int) bool { return beside(t) >= 0 })
	} else if x, y, ok := w.findRock(i); ok && w.walkTo(i, x, y, "") {
		return ""
	} else if bi, ok := w.pit(); ok { // town.go: no rock within reach — the pit's door gives stone
		if w.do(i, act, "") {
			return act
		}
		w.visit(i, w.buildings[bi], 0)
	}
	return ""
}

// buildWork brings an open site what it needs and builds it. Without a site it
// gathers for what the village lacks and proposes that.
func (w *World) buildWork(i, room int) (act, note string) {
	v := &w.villagers[i]
	sites, kind := w.openSites(), ""
	if len(sites) == 0 || w.buildings[sites[0]].Task != "" { // a new building comes before work on an old one
		if kind = w.lacks(); w.clearing(kind) {
			kind = ""
		}
	}
	sp := w.specFor(kind)
	if kind != "" && w.village.Wood >= sp.wood && w.village.Stone >= sp.stone {
		if x, y := w.firstBuildTile(kind); x >= 0 && w.do(i, "propose", fmt.Sprintf("%s,%d,%d", kind, x, y)) {
			return "propose", kind
		}
		kind = ""
	}
	if len(sites) == 0 {
		if kind == "" {
			return "", ""
		}
		wood := v.CarryWood+w.village.Wood >= sp.wood || v.CarryWood >= 6
		stone := v.CarryStone+w.village.Stone >= sp.stone || v.CarryStone >= 4
		if v.CarryWood+v.CarryStone > 0 && wood && stone || v.Carry+v.CarryFish > 4 {
			return w.haul(i), ""
		}
		return w.cut(i, w.village.Wood+v.CarryWood < sp.wood, 6), ""
	}
	b := &w.buildings[sites[0]]
	ready := b.WoodNeed+b.StoneNeed == 0
	if ready || b.WoodNeed > 0 && v.CarryWood > 0 || b.StoneNeed > 0 && v.CarryStone > 0 {
		beside := func(t int) bool { return w.siteAdjacentTo(t) == sites[0] }
		if beside(v.Y*w.size + v.X) {
			if !ready && w.do(i, "deliver", "") {
				return "deliver", ""
			}
			if w.finishKind = ""; ready && w.do(i, "build", "") {
				if w.finishKind != "" {
					note = w.finishKind + " finished"
				}
				return "build", note
			}
		}
		if x, y, ok := w.find(i, beside); ok {
			w.walkTo(i, x, y, "")
		}
		return "", ""
	}
	if b.WoodNeed > 0 && w.village.Wood > 0 || b.StoneNeed > 0 && w.village.Stone > 0 {
		if v.Carry+v.CarryFish > 0 && room < 4 {
			return w.haul(i), ""
		}
		if !w.nextToStorehouse(v.Y*w.size + v.X) {
			if x, y, ok := w.findStore(i); ok {
				w.walkTo(i, x, y, "")
			}
			return "", ""
		}
		wood := min(room, b.WoodNeed, w.village.Wood)
		stone := min(room-wood, b.StoneNeed, w.village.Stone)
		w.village.Wood, v.CarryWood = w.village.Wood-wood, v.CarryWood+wood
		w.village.Stone, v.CarryStone = w.village.Stone-stone, v.CarryStone+stone
		v.Action = "take"
		return "take", ""
	}
	return w.cut(i, b.WoodNeed > 0, 6), ""
}

// haulWork carries materials from the storehouse to the open site (GOAL
// "Jobs": the hauler carries goods between storehouse, sites and workers).
// Without a site, or with nothing the site still needs, it deposits what it
// carries at the storehouse and picks berries meanwhile.
func (w *World) haulWork(i, room int) (act, note string) {
	v := &w.villagers[i]
	sites := w.openSites()
	if len(sites) > 0 {
		b := &w.buildings[sites[0]]
		beside := func(t int) bool { return w.siteAdjacentTo(t) == sites[0] }
		needs := room > 0 && (b.WoodNeed > 0 && w.village.Wood > 0 || b.StoneNeed > 0 && w.village.Stone > 0)
		switch {
		case v.CarryWood > 0 || v.CarryStone > 0:
			if beside(v.Y*w.size + v.X) {
				if w.do(i, "deliver", "") {
					return "deliver", ""
				}
			} else if x, y, ok := w.find(i, beside); ok {
				w.walkTo(i, x, y, "")
				return "", ""
			}
		case needs:
			if !w.nextToStorehouse(v.Y*w.size + v.X) {
				if x, y, ok := w.findStore(i); ok {
					w.walkTo(i, x, y, "")
				}
				return "", ""
			}
			wood := min(room, b.WoodNeed, w.village.Wood)
			stone := min(room-wood, b.StoneNeed, w.village.Stone)
			w.village.Wood, v.CarryWood = w.village.Wood-wood, v.CarryWood+wood
			w.village.Stone, v.CarryStone = w.village.Stone-stone, v.CarryStone+stone
			v.Action = "take"
			return "take", ""
		}
	}
	if v.carryTotal() > 0 {
		return w.haul(i), ""
	}
	if room > 0 {
		if act := w.forage(i, 5, ""); act != "" || len(v.path) > 0 {
			return act, ""
		}
	}
	return "", ""
}

// people counts the living, the adults among them and the adults without a bed.
func (w *World) people() (all, adults, outside int) {
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead {
			continue
		}
		all++
		if !v.IsChild {
			adults++
			if v.Home < 0 {
				outside++
			}
		}
	}
	return all, adults, outside
}

// harvests is the food a day that so many field squares and all bushes give.
func (w *World) harvests(fields int) int {
	return fields*w.Rule("harvest_food")*DayTicks/CropRipeTicks + len(w.bushes)*DayTicks/w.BushRegrowEvery()
}

// lacks names the building the village needs most, "" when a site is open or
// nothing is missing. It informs; a villager still has to propose it.
func (w *World) lacks() string {
	for _, b := range w.buildings {
		if !b.Done && b.Task == "" {
			return ""
		}
	}
	all, _, outside := w.people()
	need := all * DayTicks / w.ruleAt(ruleEatRelief) // food a day
	supply, crops := w.harvests(len(w.field)), w.yearRound(need)
	stores := 0
	for _, b := range w.buildings {
		if b.Kind == "storehouse" && b.Task != "demolish" && b.Task != "ruin" { // goal-9 M1: a ruin stores nothing
			stores++
		}
	}
	switch {
	case supply*10 < crops*13:
		return "farm_plot"
	case w.wantsPit(): // town.go: the loose rocks it can reach are nearly used up
		return "quarry_pit"
	case w.villageCapacity() < 3*need && stores < 1+all/12,
		stores < min(2, 1+all/12): // the second one shortens the ways the most
		return "storehouse"
	case (outside > 0 || w.homesShort()) && !w.homesEmpty() && w.toUpgrade("house") < 0 && !w.upgrading("house"):
		return "house"
	case stores < 1+all/12, !w.roomForWinter(stores, all, need): // also with room left, for the ways
		return "storehouse"
	case supply*10 < crops*16:
		return "farm_plot"
	}
	if w.wantsWell() { // goal-9 M11: food, stores and homes go first
		return "well"
	}
	if w.wantsArchive() { // writing: after food, stores, homes and wells
		return "archive"
	}
	if w.wantsSchool() { // school: after the archive
		return "school"
	}
	return w.wished()
}

// foodReserve is the food in store, in tenths of a day for all n people.
func (w *World) foodReserve(n int) int {
	if n == 0 {
		return 0
	}
	return 10 * (w.village.Food + w.village.Fish) * w.ruleAt(ruleEatRelief) / (n * DayTicks)
}

func (w *World) choiceView(i int) ChoiceView {
	return w.choiceViewSlot(i, w.villagers[i].shift.Slot)
}

// choiceViewSlot builds the view for one ask: the job or evening slot,
// or "react" (react.go) with the event it is about.
func (w *World) choiceViewSlot(i int, slot string) ChoiceView {
	v, s := &w.villagers[i], &w.villagers[i].shift
	c := ChoiceView{
		Name: v.Name, Personality: v.Personality, Slot: slot, Options: w.offeredJobs(i, slot), Places: w.placesOf(), Tick: w.tick,
		Hunger: v.Hunger, Energy: v.Energy, Health: v.Health, Home: v.Home >= 0, Last: s.Last, Failed: s.Failed,
		Food: w.village.Food + w.village.Fish, Wood: w.village.Wood, Stone: w.village.Stone,
		Free: w.villageFree(), Cap: w.villageCapacity(), Tiles: len(w.field), Lacks: w.lacks(), Jobs: map[string]int{},
		ToolsWanted: w.toolsWanted(),
		TeacherOn:   w.teacherOn(),
		CanWrite:    v.CanWrite,
		Old:         w.Old(i),
		Pupils:      w.pupils(),
	}
	if w.teacherOn() && w.pupils() > 0 {
		c.TeacherWanted = true
	}
	for j, o := range w.villagers {
		if j != i && !o.Dead && !o.IsChild && o.CanWrite && w.Old(j) {
			c.OldWriter = true
		}
	}
	if bi, ok := w.school(); ok {
		b := w.buildings[bi]
		_, fh := b.Span()
		doorX, doorY := b.X, b.Y+fh
		c.SchoolDist = abs(v.X-doorX) + abs(v.Y-doorY)
		for j, o := range w.villagers {
			if j != i && !o.Dead && !o.IsChild && o.CanWrite && w.Old(j) && abs(o.X-doorX)+abs(o.Y-doorY) <= SchoolReach {
				c.NearWriter = true
			}
		}
	} else {
		c.SchoolDist = -1
	}
	if slot == "react" && v.reactAsk.ID != 0 {
		c.React = w.reactionView(i, v.reactAsk)
	}
	if slot == "plan" {
		c.Candidates = w.ownPlanCandidates(i)
	}
	if slot == "invent" {
		c.Idea = w.ideaView(i)
	}
	if w.ownPlansOn() && v.ownPlan.Kind != "" && slot != "plan" {
		c.Plan = w.planView(i)
	}
	if mind, ok := w.Mind(i); ok {
		c.Mind = mind.About
	}
	if p, ok := w.Person(i); ok {
		c.Charisma = p.Stats[Charisma]
	}
	c.Pop, c.Adults, c.Outside = w.people()
	c.Reserve = w.foodReserve(c.Pop)
	c.Carry = v.Carry
	c.Age = w.Age(i)
	kids, _ := w.Care(i)
	c.Caring, c.Works = len(kids), 100-w.missing(i)
	w.tellPerson(i, &c)
	if s := w.Season(); s.Name == "winter" {
		c.Season, c.WinterDays = s.Name, s.Of-s.Day+1
	} else if s.Name != "" {
		c.Season, c.Winter, c.WinterDays = s.Name, s.Until, w.Rule("winter_days")
	}
	if what, fx, fy, d := w.nearestFoodSource(v.X, v.Y); d >= 0 {
		c.NearestFood, c.NearestFoodX, c.NearestFoodY, c.NearestFoodDist = what, fx, fy, d
	} else {
		c.NearestFoodDist = -1
	}
	for j := range w.villagers {
		if o := &w.villagers[j]; j != i && !o.Dead && !o.IsChild {
			c.Jobs[o.shift.Do]++
		}
	}
	for _, f := range w.field {
		if f.Ripe() {
			c.Ripe++
		} else if !f.Planted {
			c.Bare++
		}
	}
	for _, b := range w.bushes {
		c.Berries += b.Berries
	}
	for _, b := range w.buildings { // goal-8 M4: the eggs lying ready count with the berries
		if b.Kind == "henhouse" && b.Done {
			c.Berries += b.Eggs
		}
	}
	if sites := w.openSites(); len(sites) > 0 {
		b := w.buildings[sites[0]]
		c.Site, c.SiteWood, c.SiteStone = b.Kind, b.WoodNeed, b.StoneNeed
		if b.Task != "" && c.Lacks == "" { // no hurry
			c.Site, c.Task = w.Name(sites[0])+" ("+b.Task+")", b.Task
		}
	}
	friends := w.Friends(i)
	slices.SortStableFunc(friends, func(a, b Relation) int { return b.Score - a.Score })
	for _, r := range friends {
		c.Friends = append(c.Friends, r.Name)
	}
	if s.Partner > 0 {
		c.Partner = w.villagers[s.Partner-1].Name
	}
	for j := range w.villagers {
		o := &w.villagers[j]
		if !o.Dead && o.IsChild && slices.Contains(o.shift.Parents[:], i+1) {
			c.Children++
		}
		if warm := min(w.Relation(i, j), w.Relation(j, i)); w.couldPair(i, j) && warm > c.ClosestAt {
			c.Closest, c.ClosestAt = o.Name, warm
		}
	}
	return c
}

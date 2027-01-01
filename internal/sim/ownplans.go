package sim

import (
	"fmt"
	"slices"
	"strings"
)

// Own plans (rule `own_plans`, 1 in a new world): a grown-up without a
// plan is asked about one, like a job choice, with at most four that are
// possible for it now and "no plan". Four kinds: a trade (reach the
// next level in a job it is not the best in yet), the teacher (teach
// at the school, learning to write first when it cannot write yet),
// live near (a home at most own_plans_near squares from a parent, a
// grown-up child, a sibling or a close friend), and get closer
// (become friends with somebody it knows a little). The plan is a
// wish, not an order: it is one short line in the job and evening
// choices, and hunger, small children and the village's lack come
// first, as today. A plan ends reached, given up because it became
// impossible, or given up after own_plans_days; each end is said once
// in the feed. After an end or a "no plan", the person is not asked
// again for own_plans_gap days.

const noPlanOption = "no plan"

// levelWords are the words for the levels in a job (llm/people.go keeps
// its own copy for the model prompts).
var ownLevelWords = []string{"", "beginning", "fair", "good", "very good", "master"}

// OwnPlan is one plan of a villager's own. Kind "" means no plan.
// Other is a villager index plus one, like ShiftState.Partner, so 0
// means nobody. Target is the level to reach for a trade; for the
// teacher it is the stage: 0 learning to write, 1 teaching. Rel is
// how the other person is related to the holder, for live near.
type OwnPlan struct {
	Kind    string `json:"kind"`
	Job     string `json:"job,omitempty"`
	Other   int    `json:"other,omitempty"`
	Target  int    `json:"target,omitempty"`
	Started int    `json:"started"`
	Why     string `json:"why,omitempty"`
	Source  string `json:"source,omitempty"`
	Rel     string `json:"rel,omitempty"`
}

// OwnPlanCandidate is one plan offered to a villager, in the words the
// built-in brain and the model see it: Level and Score are where it
// stands now, Target where it wants to get.
type OwnPlanCandidate struct {
	Kind   string
	Job    string // trade
	Other  string // closer and near: the name
	Rel    string // near: parent, child, sibling or close friend
	Level  int    // trade: its level now; teacher: 1 if it can write
	Target int    // trade: the next level; teacher: 1 (teaching)
	Score  int    // closer: its score of the other; near: squares between the homes
}

// PlanView is what a job or evening choice is told of the plan the
// villager holds, in one short line's worth of facts.
type PlanView struct {
	Kind   string
	Job    string
	Other  string
	Rel    string // near: how the other person is related
	Dist   int    // near: squares between the two homes, -1 when either has no home
	Level  int
	Target int
	Score  int
	Day    int // days since it began, counting the first day as 1
	Why    string
}

func (w *World) ownPlansOn() bool { return w.ruleAt(ruleOwnPlans) == 1 && w.shiftsOn() }

// OwnPlanStats are the plans begun, reached and given up so far.
func (w *World) OwnPlanStats() (begun, reached, givenUp int) {
	return w.ownPlanBegun, w.ownPlanReached, w.ownPlanGivenUp
}

// OwnPlanBegunByKind reports how many plans of each kind have begun.
func (w *World) OwnPlanBegunByKind() map[string]int {
	out := make(map[string]int, len(w.ownPlanBegunBy))
	for k, n := range w.ownPlanBegunBy {
		out[k] = n
	}
	return out
}

// OwnPlanReachedByKind reports how many plans of each kind were reached.
func (w *World) OwnPlanReachedByKind() map[string]int {
	out := make(map[string]int, len(w.ownPlanReachedBy))
	for k, n := range w.ownPlanReachedBy {
		out[k] = n
	}
	return out
}

// OwnPlanNearBad counts "live near" plans called reached while the two
// homes were more than own_plans_near squares apart. It is always 0 when
// the check that ends plans uses the same rule the move uses.
func (w *World) OwnPlanNearBad() int { return w.ownPlanNearBad }

// OwnPlan returns villager i's current plan, or an empty plan.
func (w *World) OwnPlan(i int) OwnPlan {
	if i < 0 || i >= len(w.villagers) {
		return OwnPlan{}
	}
	return w.villagers[i].ownPlan
}

func ownPlanOption(c OwnPlanCandidate) string {
	switch c.Kind {
	case "trade":
		return "trade:" + c.Job
	case "near":
		return "near:" + c.Other
	case "teacher":
		// "teach", not "teacher": the morning job answer is "teacher",
		// and the choices route by the answer, so the plan answer must
		// not collide with it.
		return "teach"
	}
	return "closer:" + c.Other
}

// isPlanAction reports whether a choice answer is a plan answer.
func isPlanAction(do string) bool {
	return do == noPlanOption || do == "teach" || len(do) > 6 && do[:6] == "trade:" || len(do) > 7 && do[:7] == "closer:" || len(do) > 5 && do[:5] == "near:"
}

// schoolComing reports whether a school stands, is being built, or the
// village wants one: teaching is in reach, though perhaps not today.
func (w *World) schoolComing() bool {
	if _, ok := w.school(); ok {
		return true
	}
	for _, b := range w.buildings {
		if b.Kind == "school" && b.Task != "ruin" {
			return true
		}
	}
	return w.wantsSchool()
}

// schoolBurned reports whether a school has burned down (a ruin) and no
// usable school stands: a teacher plan can never be reached any more
// the way it was begun.
func (w *World) schoolBurned() bool {
	if _, ok := w.school(); ok {
		return false
	}
	for _, b := range w.buildings {
		if b.Kind == "school" && b.Task == "ruin" {
			return true
		}
	}
	return false
}

// teacherCandidate is the "the teacher" plan for villager i, when it is
// possible for it now: somebody who can write once a school is in
// reach, and somebody who cannot write yet — learning to write is the
// first step, on an archive site beside a writer or by reading a
// book, whenever writing comes to the village.
func (w *World) teacherCandidate(i int) (OwnPlanCandidate, bool) {
	if !w.schoolOn() {
		return OwnPlanCandidate{}, false
	}
	if w.villagers[i].CanWrite {
		if w.villagers[i].wasTeacher {
			// Already the teacher: wasTeacher is set by the morning
			// choice and stands until the next one, so this person
			// taught yesterday or this morning. Offering it a plan
			// to become the teacher would end on the next check,
			// with the wish and the reaching side by side.
			return OwnPlanCandidate{}, false
		}
		if !w.schoolComing() {
			return OwnPlanCandidate{}, false
		}
		return OwnPlanCandidate{Kind: "teacher", Level: 1, Target: 1}, true
	}
	return OwnPlanCandidate{Kind: "teacher", Level: 0, Target: 1}, true
}

// parentByName reports whether j is a parent of i by name, for people
// born before the shift records kept parent numbers.
func (w *World) parentByName(i, j int) bool {
	for _, p := range w.villagers[i].from {
		if p != "" && p == w.villagers[j].Name && w.villagers[j].bornTick <= w.villagers[i].bornTick {
			return true
		}
	}
	return false
}

// siblingsByParents reports whether a and b share a parent number.
func (w *World) siblingsByParents(a, b int) bool {
	for _, p := range w.villagers[a].shift.Parents {
		if p > 0 && slices.Contains(w.villagers[b].shift.Parents[:], p) {
			return true
		}
	}
	return false
}

// nearRelation is how j is related to i for a "live near" plan —
// "parent", "child", "sibling" or "close friend" — or "" when j is
// none of those.
func (w *World) nearRelation(i, j int) string {
	if w.isParentOf(j, i) || w.parentByName(i, j) {
		return "parent"
	}
	if w.isParentOf(i, j) {
		return "child"
	}
	if w.siblings(i, j) || w.siblingsByParents(i, j) {
		return "sibling"
	}
	if w.Relation(i, j) >= FriendAt && w.Relation(j, i) >= FriendAt {
		return "close friend"
	}
	return ""
}

// homeDist is the squares between the homes of i and j, by the homes'
// corners, or -1 when either has no standing home.
func (w *World) homeDist(i, j int) int {
	a, b := w.villagers[i].Home, w.villagers[j].Home
	if a < 0 || b < 0 || a >= len(w.buildings) || b >= len(w.buildings) || !usable(w.buildings[a]) || !usable(w.buildings[b]) {
		return -1
	}
	return abs(w.buildings[a].X-w.buildings[b].X) + abs(w.buildings[a].Y-w.buildings[b].Y)
}

// nearCandidate is the best "live near" plan for villager i: the
// farthest relative or close friend whose home is more than
// own_plans_near squares away, family before friends at the same
// distance.
func (w *World) nearCandidate(i int) (OwnPlanCandidate, bool) {
	var best OwnPlanCandidate
	found := false
	for j := range w.villagers {
		o := &w.villagers[j]
		if j == i || o.Dead || o.IsChild {
			continue
		}
		if w.villagers[i].shift.Partner == j+1 || o.shift.Partner == i+1 {
			continue // a partner already lives with it
		}
		rel := w.nearRelation(i, j)
		if rel == "" {
			continue
		}
		d := w.homeDist(i, j)
		if d < 0 || d <= w.ruleAt(ruleOwnPlansNear) {
			continue // already near, or no home to be near
		}
		c := OwnPlanCandidate{Kind: "near", Other: o.Name, Rel: rel, Score: d}
		if !found || c.Score > best.Score || c.Score == best.Score && rel != "close friend" && best.Rel == "close friend" {
			best, found = c, true
		}
	}
	return best, found
}

// ownPlanCandidates are the plans possible for villager i now, at most
// four: one teacher and one live-near plan first, then trades and
// people to get closer to, interleaved.
func (w *World) ownPlanCandidates(i int) []OwnPlanCandidate {
	var trades, closers []OwnPlanCandidate
	if w.shiftsOn() {
		best := 0
		for k := range ShiftJobs {
			if n := w.level(w.villagers[i].person.Work[k]); n > best {
				best = n
			}
		}
		type tradeCand struct {
			c     OwnPlanCandidate
			taste int
		}
		var ts []tradeCand
		tastes := w.tastes(i)
		for k, job := range ShiftJobs {
			n := w.level(w.villagers[i].person.Work[k])
			if n < best && n < maxLevel {
				ts = append(ts, tradeCand{OwnPlanCandidate{Kind: "trade", Job: job, Level: n, Target: n + 1}, slices.Index(tastes, job)})
			}
		}
		slices.SortStableFunc(ts, func(a, b tradeCand) int {
			if a.c.Target-b.c.Target != 0 {
				return b.c.Target - a.c.Target
			}
			return a.taste - b.taste
		})
		for _, t := range ts[:min(2, len(ts))] {
			trades = append(trades, t.c)
		}
	}
	for j := range w.villagers {
		o := &w.villagers[j]
		if j == i || o.Dead || o.IsChild {
			continue
		}
		if w.villagers[i].shift.Partner == j+1 || o.shift.Partner == i+1 {
			continue // a partner is already closest
		}
		score := w.Relation(i, j)
		if score < 1 || score >= FriendAt || w.Relation(j, i) < 0 {
			continue // not known a little, already a friend, or disliked back
		}
		closers = append(closers, OwnPlanCandidate{Kind: "closer", Other: o.Name, Score: score})
	}
	slices.SortStableFunc(closers, func(a, b OwnPlanCandidate) int { return b.Score - a.Score })
	closers = closers[:min(2, len(closers))]
	var teachers, nears []OwnPlanCandidate
	if c, ok := w.teacherCandidate(i); ok {
		teachers = append(teachers, c)
	}
	if c, ok := w.nearCandidate(i); ok {
		nears = append(nears, c)
	}
	pools := [][]OwnPlanCandidate{teachers, nears, trades, closers, trades, closers}
	var out []OwnPlanCandidate
	// Walk the pools in order, taking the next untaken candidate of
	// each, until four are taken or the pools run out.
	seen := map[*OwnPlanCandidate]bool{}
	for _, pool := range pools {
		if len(out) >= 4 {
			break
		}
		for k := range pool {
			c := &pool[k]
			if seen[c] {
				continue
			}
			seen[c] = true
			out = append(out, *c)
			break
		}
	}
	return out
}

// planOptions are the answers a plan ask offers villager i: the
// candidates, plus "no plan".
func (w *World) planOptions(i int) []string {
	out := make([]string, 0, 5)
	for _, c := range w.ownPlanCandidates(i) {
		out = append(out, ownPlanOption(c))
	}
	return append(out, noPlanOption)
}

// planAsksDue puts a plan ask due for grown-ups without a plan whose
// gap has run, in the daytime. A grown-up with nothing possible now
// waits until tomorrow instead of being asked about nothing.
func (w *World) planAsksDue() {
	tod := w.tick % DayTicks
	if tod < 36 || tod >= w.Rule("evening_at") {
		return
	}
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead || v.IsChild || v.ownPlan.Kind != "" || v.ownPlanNeed || w.tick < v.ownPlanNext {
			continue
		}
		if len(w.ownPlanCandidates(i)) > 0 {
			v.ownPlanNeed = true
		} else {
			v.ownPlanNext = (w.tick/DayTicks + 1) * DayTicks
		}
	}
}

// planWhyRestatesWish reports whether a "why" only repeats the wish
// the plan states: "wants to become a beginning builder" for a trade,
// "wants to get closer to Ada", "wants to become the teacher" (or, for
// a non-writer, "wants to learn to write, then become the teacher"),
// or "wants to live near Ana". The panel line states the wish once,
// so such a why is not a reason.
func planWhyRestatesWish(kind, job, other, why string) bool {
	lower := strings.ToLower(why)
	switch kind {
	case "trade":
		return strings.HasPrefix(lower, "wants to become a ") && strings.Contains(lower, strings.ToLower(job))
	case "closer":
		return lower == "wants to get closer to "+strings.ToLower(other)
	case "teacher":
		return lower == "wants to become the teacher" || lower == "wants to learn to write, then become the teacher"
	case "near":
		return lower == "wants to live near "+strings.ToLower(other)
	}
	return false
}

// recentCloseLoss is the name of somebody close to villager i who died
// in the last mindDays days, or "" when nobody did.
func (w *World) recentCloseLoss(i int) string {
	v := &w.villagers[i]
	for k := len(w.deaths) - 1; k >= 0; k-- {
		d := w.deaths[k]
		if (w.tick-d.Tick)/DayTicks > mindDays {
			break
		}
		if slices.Contains(v.from[:], d.Name) {
			return d.Name
		}
		j := w.villagerByName(d.Name)
		if j < 0 || j == i {
			continue
		}
		if slices.Contains(w.villagers[j].from[:], v.Name) || w.familyOf(i, j) || w.Relation(i, j) >= FriendAt {
			return d.Name
		}
	}
	return ""
}

// ownPlanReason is the reason a begun plan keeps: the chooser's why
// when it says why, and a reason read off the world when it only
// repeats the wish. It is a function of the world at the tick the
// plan begins, so a replay derives the same reason.
func (w *World) ownPlanReason(i int, p OwnPlan, why string) string {
	v := &w.villagers[i]
	other := ""
	if p.Other > 0 && p.Other <= len(w.villagers) {
		other = w.villagers[p.Other-1].Name
	}
	if why != "" && !planWhyRestatesWish(p.Kind, p.Job, other, why) {
		return why
	}
	switch p.Kind {
	case "trade":
		if slices.Index(w.tastes(i), p.Job) < 4 {
			return "likes " + p.Job
		}
		k := slices.Index(ShiftJobs, p.Job)
		if k >= 0 && w.level(v.person.Work[k]) > 0 {
			return "has worked at " + p.Job
		}
		return "has a bent for " + p.Job
	case "closer":
		if other != "" && p.Other > 0 && p.Other <= len(w.villagers) && w.Relation(i, p.Other-1) >= 15 {
			return "likes " + other + " a lot"
		}
		if other != "" {
			return "has met " + other
		}
		return "wants company"
	case "teacher":
		if !v.CanWrite {
			return "the children need a teacher who can write"
		}
		if w.pupils() > 0 {
			return "the children need a teacher"
		}
		return "likes the children"
	case "near":
		if lost := w.recentCloseLoss(i); lost != "" {
			return "just lost " + lost
		}
		if p.Rel != "" && p.Rel != "close friend" {
			return "misses its " + p.Rel
		}
		if other != "" {
			return "is close to " + other
		}
		return "misses its family"
	}
	return why
}

// applyPlanChoice takes a plan answer. An answer that is not on offer
// now is dropped and the ask stays due. "no plan" sets the next ask
// back by the gap; a chosen plan is said in the feed and counts from
// this tick. The answer is recorded as a decision, like a job choice,
// so a replay re-applies it at this tick.
func (w *World) applyPlanChoice(i int, c Choice) []Event {
	v := &w.villagers[i]
	if v.Dead || !v.ownPlanNeed || !slices.Contains(w.planOptions(i), c.Do) {
		return nil
	}
	v.ownPlanNeed = false
	w.askCounts["decision"]++
	w.countSource(c.Source)
	w.countClass(Decision{Source: c.Source}, "decision")
	w.decisions = append(w.decisions, SaveDecision{Tick: w.tick, Villager: v.Name, Action: c.Do, Reason: c.Why, Source: c.Source})
	v.recent = append(v.recent, RecentDecision{Tick: w.tick, Action: c.Do, Reason: c.Why})
	if len(v.recent) > 10 {
		v.recent = v.recent[len(v.recent)-10:]
	}
	if c.Do == noPlanOption {
		v.ownPlanNext = w.tick + w.ruleAt(ruleOwnPlansGap)*DayTicks
		return nil
	}
	p := OwnPlan{Started: w.tick, Why: c.Why, Source: c.Source}
	switch {
	case len(c.Do) > 6 && c.Do[:6] == "trade:":
		job := c.Do[6:]
		k := slices.Index(ShiftJobs, job)
		if k < 0 {
			v.ownPlanNeed = true // not a job at all: ask again
			return nil
		}
		p.Kind, p.Job, p.Target = "trade", job, w.level(v.person.Work[k])+1
		w.say("%s wants to become a %s %s.", v.Name, ownLevelWords[min(p.Target, maxLevel)], job)
	case len(c.Do) > 7 && c.Do[:7] == "closer:":
		j := w.villagerByName(c.Do[7:])
		if j < 0 || j == i {
			v.ownPlanNeed = true
			return nil
		}
		p.Kind, p.Other = "closer", j+1
		w.say("%s wants to get closer to %s.", v.Name, w.villagers[j].Name)
	case c.Do == "teach":
		p.Kind, p.Target = "teacher", 0
		if v.CanWrite {
			p.Target = 1
		}
		if p.Target == 1 {
			w.say("%s wants to become the teacher.", v.Name)
		} else {
			w.say("%s wants to become the teacher, and first to learn to write.", v.Name)
		}
	case len(c.Do) > 5 && c.Do[:5] == "near:":
		j := w.villagerByName(c.Do[5:])
		if j < 0 || j == i || w.nearRelation(i, j) == "" {
			v.ownPlanNeed = true
			return nil
		}
		p.Kind, p.Other, p.Rel = "near", j+1, w.nearRelation(i, j)
		w.say("%s wants to live near %s, its %s.", v.Name, w.villagers[j].Name, p.Rel)
	default:
		v.ownPlanNeed = true
		return nil
	}
	p.Why = w.ownPlanReason(i, p, c.Why)
	v.ownPlan = p
	w.ownPlanBegun++
	if w.ownPlanBegunBy == nil {
		w.ownPlanBegunBy = map[string]int{}
	}
	w.ownPlanBegunBy[p.Kind]++
	return nil
}

// checkOwnPlans ends plans that are reached, impossible or too old.
// It runs at the head of shiftTick, before the choices of the tick.
func (w *World) checkOwnPlans() {
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.ownPlan.Kind == "" {
			continue
		}
		if v.Dead || v.IsChild {
			v.ownPlan = OwnPlan{} // silently: a dead person's plan is no plan
			continue
		}
		switch v.ownPlan.Kind {
		case "trade":
			k := slices.Index(ShiftJobs, v.ownPlan.Job)
			if k >= 0 && w.level(v.person.Work[k]) >= v.ownPlan.Target {
				w.endOwnPlan(i, true)
			} else if w.tick-v.ownPlan.Started >= w.ruleAt(ruleOwnPlansDay)*DayTicks {
				w.endOwnPlan(i, false)
			}
		case "closer":
			j := v.ownPlan.Other - 1
			if j < 0 || j >= len(w.villagers) || w.villagers[j].Dead {
				w.endOwnPlan(i, false) // impossible: the other person is gone
			} else if w.Relation(i, j) >= FriendAt {
				w.endOwnPlan(i, true)
			} else if w.tick-v.ownPlan.Started >= w.ruleAt(ruleOwnPlansDay)*DayTicks {
				w.endOwnPlan(i, false)
			}
		case "teacher":
			switch {
			case w.schoolBurned():
				w.endOwnPlan(i, false) // impossible: the school burned down
			case v.CanWrite && v.wasTeacher && v.atSchoolTicks >= schoolMinTicks:
				w.endOwnPlan(i, true) // taught a counted morning
			case w.tick-v.ownPlan.Started >= w.ruleAt(ruleOwnPlansDay)*DayTicks:
				w.endOwnPlan(i, false)
			}
		case "near":
			j := v.ownPlan.Other - 1
			switch {
			case j < 0 || j >= len(w.villagers) || w.villagers[j].Dead:
				w.endOwnPlan(i, false) // impossible: the other person is gone
			case w.homeDist(i, j) >= 0 && w.homeDist(i, j) <= w.ruleAt(ruleOwnPlansNear):
				w.endOwnPlan(i, true)
			case w.tick-v.ownPlan.Started >= w.ruleAt(ruleOwnPlansDay)*DayTicks:
				w.endOwnPlan(i, false)
			}
		default:
			v.ownPlan = OwnPlan{}
		}
	}
}

// endOwnPlan clears villager i's plan, counts the end and says it
// once in the feed.
func (w *World) endOwnPlan(i int, reached bool) {
	v := &w.villagers[i]
	p := v.ownPlan
	// The life story keeps the ended plan, like the feed says it once.
	// The book only looks, so this never touches the state hash.
	if p.Kind != "" {
		var what string
		switch p.Kind {
		case "trade":
			what = fmt.Sprintf("trade:%s:%d", p.Job, p.Target)
		case "teacher":
			what = "teacher"
		case "closer":
			what = "closer"
		case "near":
			what = "near:" + p.Rel
		}
		who := 0
		if p.Other > 0 && p.Other <= len(w.lives.Places) {
			who = w.lives.Places[p.Other-1]
		}
		n := 0
		if reached {
			n = 1
		}
		w.lifeNote(i, LifePlan, who, n, what, "")
	}
	v.ownPlan = OwnPlan{}
	v.ownPlanNext = w.tick + w.ruleAt(ruleOwnPlansGap)*DayTicks
	if reached {
		w.ownPlanReached++
		if w.ownPlanReachedBy == nil {
			w.ownPlanReachedBy = map[string]int{}
		}
		w.ownPlanReachedBy[p.Kind]++
		if p.Kind == "near" {
			if j := p.Other - 1; j >= 0 && j < len(w.villagers) {
				if d := w.homeDist(i, j); d > w.ruleAt(ruleOwnPlansNear) {
					w.ownPlanNearBad++
				}
			}
		}
		switch p.Kind {
		case "trade":
			w.say("%s is a %s %s now, as wanted.", v.Name, ownLevelWords[min(p.Target, maxLevel)], p.Job)
		case "closer":
			if j := p.Other - 1; j >= 0 && j < len(w.villagers) {
				w.say("%s and %s are friends now, as %s wanted.", v.Name, w.villagers[j].Name, v.Name)
			}
		case "teacher":
			w.say("%s is the teacher now, as wanted.", v.Name)
		case "near":
			if j := p.Other - 1; j >= 0 && j < len(w.villagers) {
				w.say("%s lives near %s now, as wanted.", v.Name, w.villagers[j].Name)
			}
		}
		return
	}
	w.ownPlanGivenUp++
	switch p.Kind {
	case "trade":
		w.say("%s gave up getting better at %s.", v.Name, p.Job)
	case "closer":
		if j := p.Other - 1; j >= 0 && j < len(w.villagers) {
			w.say("%s gave up getting closer to %s.", v.Name, w.villagers[j].Name)
		}
	case "teacher":
		w.say("%s gave up becoming the teacher.", v.Name)
	case "near":
		if j := p.Other - 1; j >= 0 && j < len(w.villagers) {
			w.say("%s gave up living near %s.", v.Name, w.villagers[j].Name)
		}
	}
}

// planView builds the PlanView for villager i's current plan, for a
// job or evening choice.
func (w *World) planView(i int) PlanView {
	v := &w.villagers[i]
	p := v.ownPlan
	pv := PlanView{Kind: p.Kind, Job: p.Job, Day: w.tick/DayTicks - p.Started/DayTicks + 1, Why: p.Why}
	if k := slices.Index(ShiftJobs, p.Job); k >= 0 {
		pv.Level, pv.Target = w.level(v.person.Work[k]), p.Target
	}
	if p.Kind == "closer" {
		if j := p.Other - 1; j >= 0 && j < len(w.villagers) {
			pv.Other, pv.Score = w.villagers[j].Name, w.Relation(i, j)
		}
	}
	if p.Kind == "teacher" {
		if v.CanWrite {
			pv.Level, pv.Target = 1, 1
		} else {
			pv.Level, pv.Target = 0, 1
		}
	}
	if p.Kind == "near" {
		if j := p.Other - 1; j >= 0 && j < len(w.villagers) {
			pv.Other = w.villagers[j].Name
			pv.Dist = w.homeDist(i, j)
		}
		pv.Rel = p.Rel
		if pv.Rel == "" {
			if j := p.Other - 1; j >= 0 && j < len(w.villagers) {
				pv.Rel = w.nearRelation(i, j)
			}
		}
	}
	return pv
}

// OwnPlanLine is the panel line for villager i's plan — what it
// wants, why, and how far it is — or "" when it has none.
func (w *World) OwnPlanLine(i int) string {
	if !w.ownPlansOn() || i < 0 || i >= len(w.villagers) || w.villagers[i].ownPlan.Kind == "" {
		return ""
	}
	pv := w.planView(i)
	day := fmt.Sprintf("day %d", pv.Day)
	switch pv.Kind {
	case "trade":
		line := fmt.Sprintf("Wants to become a %s %s · level %d of %d · %s", ownLevelWords[min(pv.Target, maxLevel)], pv.Job, pv.Level, pv.Target, day)
		if pv.Why != "" && !planWhyRestatesWish(pv.Kind, pv.Job, pv.Other, pv.Why) {
			line += " · " + pv.Why
		}
		return line
	case "closer":
		line := fmt.Sprintf("Wants to get closer to %s · %d of %d · %s", pv.Other, pv.Score, FriendAt, day)
		if pv.Why != "" && !planWhyRestatesWish(pv.Kind, pv.Job, pv.Other, pv.Why) {
			line += " · " + pv.Why
		}
		return line
	case "teacher":
		if pv.Level < 1 {
			line := fmt.Sprintf("Wants to become the teacher · learning to write first · step 1 of 2 · %s", day)
			if pv.Why != "" && !planWhyRestatesWish(pv.Kind, pv.Job, pv.Other, pv.Why) {
				line += " · " + pv.Why
			}
			return line
		}
		line := fmt.Sprintf("Wants to become the teacher · teaching at the school · step 2 of 2 · %s", day)
		if pv.Why != "" && !planWhyRestatesWish(pv.Kind, pv.Job, pv.Other, pv.Why) {
			line += " · " + pv.Why
		}
		return line
	case "near":
		rel := pv.Rel
		if rel == "" {
			rel = "somebody"
		}
		if pv.Dist >= 0 {
			line := fmt.Sprintf("Wants to live near its %s %s · %d squares from its home · looking for a place · %s", rel, pv.Other, pv.Dist, day)
			if pv.Why != "" && !planWhyRestatesWish(pv.Kind, pv.Job, pv.Other, pv.Why) {
				line += " · " + pv.Why
			}
			return line
		}
		line := fmt.Sprintf("Wants to live near its %s %s · looking for a place · %s", rel, pv.Other, day)
		if pv.Why != "" && !planWhyRestatesWish(pv.Kind, pv.Job, pv.Other, pv.Why) {
			line += " · " + pv.Why
		}
		return line
	}
	return ""
}

// hashOwnPlans adds the plans to the state hash. It runs only with
// own_plans on, so a world with it off keeps the hash from before.
func (w *World) hashOwnPlans(h *quickHash) {
	putInt(h, int64(w.Rule("own_plans")))
	putInt(h, int64(w.Rule("own_plans_days")))
	putInt(h, int64(w.Rule("own_plans_gap")))
	putInt(h, int64(w.Rule("own_plans_near")))
	putInt(h, int64(w.ownPlanBegun))
	putInt(h, int64(w.ownPlanReached))
	putInt(h, int64(w.ownPlanGivenUp))
	for _, kind := range []string{"trade", "teacher", "near", "closer"} {
		putInt(h, int64(w.ownPlanBegunBy[kind]))
		putInt(h, int64(w.ownPlanReachedBy[kind]))
	}
	putInt(h, int64(w.ownPlanNearBad))
	for i := range w.villagers {
		v := &w.villagers[i]
		kind := 0
		switch v.ownPlan.Kind {
		case "trade":
			kind = 1
		case "closer":
			kind = 2
		case "teacher":
			kind = 3
		case "near":
			kind = 4
		}
		putInt(h, int64(kind))
		putStr(h, v.ownPlan.Job)
		putInt(h, int64(v.ownPlan.Other))
		putInt(h, int64(v.ownPlan.Target))
		putInt(h, int64(v.ownPlan.Started))
		putStr(h, v.ownPlan.Why)
		putStr(h, v.ownPlan.Source)
		putStr(h, v.ownPlan.Rel)
		putByte(h, b2(v.ownPlanNeed))
		putInt(h, int64(v.ownPlanNext))
	}
}

// planMoves is the midnight half of a "live near" plan, called from
// households() after assignHomes(): a holder whose other person lives
// more than own_plans_near squares away moves, with its partner and
// its small children, into a free place in a house within reach of
// the other's home. Only a finished, usable house with room for the
// whole group counts, so nobody else loses a bed by it; a house that
// would be overfull with the couple, or full after a single adult
// joins a couple, is not taken. The next checkOwnPlans ends the
// plan as reached.
func (w *World) planMoves() {
	if !w.ownPlansOn() {
		return
	}
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead || v.IsChild || v.ownPlan.Kind != "near" {
			continue
		}
		j := v.ownPlan.Other - 1
		if j < 0 || j >= len(w.villagers) || w.villagers[j].Dead {
			continue
		}
		d := w.homeDist(i, j)
		if d < 0 || d <= w.ruleAt(ruleOwnPlansNear) {
			continue
		}
		// The moving group: the holder, its partner, and its small
		// children (its partner's too, when coupled).
		group := []int{i}
		parents := []int{i}
		couple := false
		if p := v.shift.Partner - 1; p >= 0 && p < len(w.villagers) && !w.villagers[p].Dead {
			group = append(group, p)
			parents = append(parents, p)
			couple = true
		}
		for k := range w.villagers {
			c := &w.villagers[k]
			if c.Dead || !c.IsChild {
				continue
			}
			for _, p := range parents {
				if slices.Contains(c.shift.Parents[:], p+1) {
					group = append(group, k)
					break
				}
			}
		}
		otherHome := w.villagers[j].Home
		best, bestDist, fewest := -1, 0, 0
		for h, b := range w.buildings {
			if b.Kind != "house" || !usable(b) || h == otherHome {
				continue
			}
			here := false
			for _, g := range group {
				if w.villagers[g].Home == h {
					here = true
					break
				}
			}
			if here {
				continue // already lives here
			}
			dist := abs(b.X-w.buildings[otherHome].X) + abs(b.Y-w.buildings[otherHome].Y)
			if dist > w.ruleAt(ruleOwnPlansNear) {
				continue
			}
			lives := w.livesIn(h)
			if w.room(h)-lives < len(group) {
				continue // not a free place for the whole group
			}
			if couple && w.couplesIn(h)+1 > w.couplesFit(h) {
				continue // the house is not made for another couple
			}
			if w.couplesIn(h) > 0 && w.room(h)-lives-len(group) < 1 {
				continue // a single adult joining a couple must leave a bed spare
			}
			if best < 0 || dist < bestDist || dist == bestDist && lives < fewest {
				best, bestDist, fewest = h, dist, lives
			}
		}
		if best >= 0 {
			for _, g := range group {
				w.villagers[g].Home = best
			}
		}
	}
}

package sim

import (
	"fmt"
	"slices"
)

// Own plans (rule `own_plans`, 1 in a new world): a grown-up without a
// plan is asked about one, like a job choice, with at most four that are
// possible for it now and "no plan". Part 1 builds two kinds: a trade
// (reach the next level in a job it is not the best in yet) and get
// closer (become friends with somebody it knows a little). The plan is
// a wish, not an order: it is one short line in the job and evening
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
// means nobody. Target is the level to reach for a trade.
type OwnPlan struct {
	Kind    string `json:"kind"`
	Job     string `json:"job,omitempty"`
	Other   int    `json:"other,omitempty"`
	Target  int    `json:"target,omitempty"`
	Started int    `json:"started"`
	Why     string `json:"why,omitempty"`
	Source  string `json:"source,omitempty"`
}

// OwnPlanCandidate is one plan offered to a villager, in the words the
// built-in brain and the model see it: Level and Score are where it
// stands now, Target where it wants to get.
type OwnPlanCandidate struct {
	Kind   string
	Job    string // trade
	Other  string // closer: the name
	Level  int    // trade: its level now
	Target int    // trade: the next level
	Score  int    // closer: its score of the other
}

// PlanView is what a job or evening choice is told of the plan the
// villager holds, in one short line's worth of facts.
type PlanView struct {
	Kind   string
	Job    string
	Other  string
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

func ownPlanOption(c OwnPlanCandidate) string {
	if c.Kind == "trade" {
		return "trade:" + c.Job
	}
	return "closer:" + c.Other
}

// isPlanAction reports whether a choice answer is a plan answer.
func isPlanAction(do string) bool {
	return do == noPlanOption || len(do) > 6 && do[:6] == "trade:" || len(do) > 7 && do[:7] == "closer:"
}

// ownPlanCandidates are the plans possible for villager i now, at most
// four: trades and people to get closer to, interleaved, closest first.
func (w *World) ownPlanCandidates(i int) []OwnPlanCandidate {
	var trades, closers []OwnPlanCandidate
	if w.peopleOn() {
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
	var out []OwnPlanCandidate
	for k := 0; k < 2; k++ {
		if k < len(trades) {
			out = append(out, trades[k])
		}
		if k < len(closers) {
			out = append(out, closers[k])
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
	default:
		v.ownPlanNeed = true
		return nil
	}
	v.ownPlan = p
	w.ownPlanBegun++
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
	v.ownPlan = OwnPlan{}
	v.ownPlanNext = w.tick + w.ruleAt(ruleOwnPlansGap)*DayTicks
	if reached {
		w.ownPlanReached++
		switch p.Kind {
		case "trade":
			w.say("%s is a %s %s now, as wanted.", v.Name, ownLevelWords[min(p.Target, maxLevel)], p.Job)
		case "closer":
			if j := p.Other - 1; j >= 0 && j < len(w.villagers) {
				w.say("%s and %s are friends now, as %s wanted.", v.Name, w.villagers[j].Name, v.Name)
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
		if pv.Why != "" {
			line += " · " + pv.Why
		}
		return line
	case "closer":
		line := fmt.Sprintf("Wants to get closer to %s · %d of %d · %s", pv.Other, pv.Score, FriendAt, day)
		if pv.Why != "" {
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
	putInt(h, int64(w.ownPlanBegun))
	putInt(h, int64(w.ownPlanReached))
	putInt(h, int64(w.ownPlanGivenUp))
	for i := range w.villagers {
		v := &w.villagers[i]
		kind := 0
		switch v.ownPlan.Kind {
		case "trade":
			kind = 1
		case "closer":
			kind = 2
		}
		putInt(h, int64(kind))
		putStr(h, v.ownPlan.Job)
		putInt(h, int64(v.ownPlan.Other))
		putInt(h, int64(v.ownPlan.Target))
		putInt(h, int64(v.ownPlan.Started))
		putStr(h, v.ownPlan.Why)
		putStr(h, v.ownPlan.Source)
		putByte(h, b2(v.ownPlanNeed))
		putInt(h, int64(v.ownPlanNext))
	}
}

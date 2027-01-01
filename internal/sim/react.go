package sim

import (
	"fmt"
	"slices"
)

// Reactions (under rule `day_talk`): a birth, a death or a building that
// burns down is heard by at most react_max close people. Each is asked,
// through the ordinary choice queue, `go there` or `carry on`. Who goes
// walks to the parents' home, the grave or the burned building, stands
// with the others for react_ticks ticks, talks about it, and goes back
// to work. The event stays on the mind of whoever heard for react_days
// days, and conversations put it first. With day_talk off nothing here
// runs, and the state hash is the one from before this rule.
//
// The close people are the family and the friends of whom it happened
// to — for a building, who lived or worked there and their friends —
// the closest first. Sleepers are asked after waking, nobody while a
// building still burns, and nobody who is very hungry, looks after
// small children, teaches or goes to school that morning, or carries
// water.

const reactGain = 5 // how much better the one it happened to likes a visitor

// reactKnowAt is how close a person must be to hear of an event: a
// family score counts as close at any relation, and a friend or a
// good acquaintance at reactKnowAt and above. The closest react_max
// hear of it.
const reactKnowAt = 15

// Reaction is one birth, death or fire, as the people who heard of it
// know it. It rides the save and, while day_talk is on, the state hash.
type Reaction struct {
	ID        int    `json:"id"`
	Tick      int    `json:"tick"`
	Kind      string `json:"kind"`    // "birth", "death" or "fire"
	Subject   string `json:"subject"` // the child, the one who died, or the building's kind
	Other     string `json:"other"`   // the parents, or where it happened
	Building  int    `json:"building,omitempty"`
	Grave     int    `json:"grave,omitempty"` // the dead villager's index
	X         int    `json:"x,omitempty"`     // where the visitors go
	Y         int    `json:"y,omitempty"`
	Parents   [2]int `json:"parents,omitempty"`
	Residents []int  `json:"residents,omitempty"` // who lived or worked in the burned building
}

// reactNotice is an event whose close people have not all been asked yet.
type reactNotice struct {
	Event Reaction
	Left  []int // candidates not yet asked, closest first
}

// ReactionMind is what one person has on its mind: one event, in words,
// for the panel and for conversations. Panel is the line the selected
// villager's panel shows, mood first: "Sad · its friend Per died
// yesterday", "Happy · Ada had a child today".
type ReactionMind struct {
	About string
	Kind  string // "birth", "death" or "fire"
	Panel string
	Sad   bool
	Days  int
}

// reactOn: reactions belong to day talk, and day talk needs shifts.
func (w *World) reactOn() bool { return w.dayTalkOn() }

// Mind returns what villager i has on its mind, or false when nothing
// recent enough is on it. It only reads the world.
func (w *World) Mind(i int) (ReactionMind, bool) {
	m := w.villagers[i].mind
	if m.Tick == 0 || w.tick-m.Tick >= w.ruleAt(ruleReactDays)*DayTicks {
		return ReactionMind{}, false
	}
	days := (w.tick - m.Tick) / DayTicks
	return ReactionMind{About: w.mindLine(m), Kind: m.Kind, Panel: w.mindPanel(i, m, days), Sad: m.Kind == "death", Days: days}, true
}

// mindPanel is the panel line for what villager i has on its mind:
// the mood, then what happened in a few words and when.
func (w *World) mindPanel(i int, m Reaction, days int) string {
	when := "today"
	if days == 1 {
		when = "yesterday"
	} else if days > 1 {
		when = fmt.Sprintf("%d days ago", days)
	}
	switch m.Kind {
	case "birth":
		if m.Other != "" {
			return fmt.Sprintf("Happy · %s had a child %s", m.Other, when)
		}
		return fmt.Sprintf("Happy · %s was born %s", m.Subject, when)
	case "death":
		who := m.Subject
		if w.familyOf(i, m.Grave) {
			who = "its relative " + m.Subject
		} else if max(w.Relation(i, m.Grave), w.Relation(m.Grave, i)) >= 30 {
			who = "its friend " + m.Subject
		}
		return fmt.Sprintf("Sad · %s died %s", who, when)
	case "fire":
		return fmt.Sprintf("Sad · %s %s", w.mindLine(m), when)
	}
	return w.mindLine(m)
}

// mindLine is the event in one short line, as the person heard it.
func (w *World) mindLine(r Reaction) string {
	switch r.Kind {
	case "birth":
		if r.Other != "" {
			return fmt.Sprintf("%s had a child: %s", r.Other, r.Subject)
		}
		return fmt.Sprintf("%s was born", r.Subject)
	case "death":
		return fmt.Sprintf("%s died", r.Subject)
	case "fire":
		if r.Other != "" {
			return fmt.Sprintf("the %s at %s burned down", r.Subject, r.Other)
		}
		return fmt.Sprintf("the %s burned down", r.Subject)
	}
	return r.Subject
}

// Reacting reports whether villager i is walking to, or standing with,
// people after a birth, death or fire. It only reads the world.
func (w *World) Reacting(i int) bool { return w.villagers[i].reactActive }

// ReactKind reports the kind of event villager i is reacting to —
// "birth", "death" or "fire" — while it walks there or stands with the
// others, so the page can draw a heart, a tear or a flame above it.
// It only reads the world.
func (w *World) ReactKind(i int) (string, bool) {
	v := &w.villagers[i]
	if !v.reactActive {
		return "", false
	}
	return v.reactTrip.Kind, true
}

// noteBirth records a birth for the close people: the friends of the two
// parents, and their family. The parents themselves are not asked.
func (w *World) noteBirth(bi, i, j, child int) {
	if !w.reactOn() {
		return
	}
	x, y := w.villagers[i].X, w.villagers[i].Y // no home building: go to the parents
	if bi >= 0 && bi < len(w.buildings) {
		b := w.buildings[bi]
		x, y = b.X, w.doorTile(b)/w.size
	}
	ev := Reaction{Kind: "birth", Tick: w.tick, Subject: w.villagers[child].Name,
		Other:    w.villagers[i].Name + " and " + w.villagers[j].Name,
		Building: bi, X: x, Y: y, Parents: [2]int{i, j}}
	var cands []int
	for c := range w.villagers {
		v := &w.villagers[c]
		if v.Dead || v.IsChild || c == i || c == j {
			continue
		}
		score := max(w.Relation(c, i), w.Relation(c, j), w.Relation(i, c), w.Relation(j, c))
		if w.isParentOf(c, i) || w.isParentOf(c, j) {
			score += 60 // a grandparent
		} else if w.siblings(c, i) || w.siblings(c, j) {
			score += 40 // a brother or sister of a parent
		}
		if score >= reactKnowAt {
			cands = append(cands, c)
		}
	}
	ev = w.pushReaction(ev, cands)
	// The parents are not asked, but the birth stays on their minds too,
	// so their conversations come back to it first.
	w.villagers[i].mind, w.villagers[j].mind = ev, ev
}

// noteDeath records a death for the family and the friends of the dead.
func (w *World) noteDeath(i int) {
	if !w.reactOn() {
		return
	}
	v := &w.villagers[i]
	ev := Reaction{Kind: "death", Tick: w.tick, Subject: v.Name, Grave: i, X: v.X, Y: v.Y}
	var cands []int
	for c := range w.villagers {
		o := &w.villagers[c]
		if o.Dead || o.IsChild || c == i {
			continue
		}
		score := max(w.Relation(c, i), w.Relation(i, c))
		if w.familyOf(c, i) {
			score += 100
		}
		if score >= reactKnowAt {
			cands = append(cands, c)
		}
	}
	w.pushReaction(ev, cands)
}

// noteFire records a burned building for the friends of who lived or
// worked there. The residents and workers themselves are not asked.
func (w *World) noteFire(bi int) {
	if !w.reactOn() || bi < 0 || bi >= len(w.buildings) {
		return
	}
	b := w.buildings[bi]
	var residents []int
	for c := range w.villagers {
		v := &w.villagers[c]
		if !v.Dead && !v.IsChild && (v.Home == bi || w.workedThere(c, bi)) {
			residents = append(residents, c)
		}
	}
	if len(residents) == 0 {
		return
	}
	x, y := b.X, w.doorTile(b)/w.size
	ev := Reaction{Kind: "fire", Tick: w.tick, Subject: b.Kind,
		Other: fmt.Sprintf("(%d, %d)", b.X, b.Y), Building: bi, X: x, Y: y, Residents: residents}
	var cands []int
	for c := range w.villagers {
		v := &w.villagers[c]
		if v.Dead || v.IsChild || slices.Contains(residents, c) {
			continue
		}
		score := 0
		for _, r := range residents {
			score = max(score, w.Relation(c, r), w.Relation(r, c))
			if w.familyOf(c, r) {
				score += 100 // the family of who lived or worked there
			}
		}
		if score >= reactKnowAt {
			cands = append(cands, c)
		}
	}
	ev = w.pushReaction(ev, cands)
	// Who lived or worked there is not asked, but the fire stays on
	// their minds too.
	for _, r := range residents {
		w.villagers[r].mind = ev
	}
}

// workedThere reports whether villager i was at building bi when it
// burned: its work or its walk ended there.
func (w *World) workedThere(i, bi int) bool {
	v := &w.villagers[i]
	if v.workTile == bi {
		return true
	}
	b := w.buildings[bi]
	fw, fh := b.Span()
	near := func(x, y int) bool {
		return x >= b.X-1 && x < b.X+fw+1 && y >= b.Y-1 && y < b.Y+fh+1
	}
	if near(v.shift.TX, v.shift.TY) && (v.shift.Goal != "" || len(v.path) > 0) {
		return true
	}
	return len(v.path) > 0 && near(v.path[len(v.path)-1][0], v.path[len(v.path)-1][1])
}

// isParentOf reports whether a is a parent of b.
func (w *World) isParentOf(a, b int) bool {
	return slices.Contains(w.villagers[b].shift.Parents[:], a+1)
}

// siblings reports whether a and b share a parent.
func (w *World) siblings(a, b int) bool {
	for _, p := range w.villagers[a].from[:] {
		if p != "" && slices.Contains(w.villagers[b].from[:], p) {
			return true
		}
	}
	return false
}

// familyOf reports whether a is a partner, parent, child or sibling of b.
func (w *World) familyOf(a, b int) bool {
	if w.villagers[a].shift.Partner == b+1 || w.villagers[b].shift.Partner == a+1 {
		return true
	}
	if w.isParentOf(a, b) || w.isParentOf(b, a) {
		return true
	}
	return w.siblings(a, b)
}

// ReactStats are the reaction counters for outcome 3 and 4
// measurement: events with somebody close, asks, `go there` answers,
// and events with at least one visitor who set out.
func (w *World) ReactStats() (events, asked, went, visited, askedEvents, expired, trips, activeTicks int) {
	return w.reactEvents, w.reactAsked, w.reactWent, w.reactVisitedEvents, w.reactAskedEvents, w.reactExpiredEvents, w.reactTrips, w.reactActiveTicks
}

// pushReaction caps the candidates at react_max, closest first, and
// queues the event for asking. Ties keep villager order. It returns
// the event with its ID, even when nobody is close enough to hear of
// it, so the people it happened to can keep it on their minds.
func (w *World) pushReaction(ev Reaction, cands []int) Reaction {
	w.reactSeq++
	ev.ID = w.reactSeq
	if len(cands) == 0 {
		return ev
	}
	w.reactEvents++
	sortReactions(w, &ev, cands)
	if len(cands) > w.ruleAt(ruleReactMax) {
		cands = cands[:w.ruleAt(ruleReactMax)]
	}
	w.reactPending = append(w.reactPending, reactNotice{Event: ev, Left: cands})
	return ev
}

// sortReactions ranks candidates by how close they are to whom it
// happened to, closest first, villager order on ties.
func sortReactions(w *World, ev *Reaction, cands []int) {
	score := func(c int) int {
		switch ev.Kind {
		case "birth":
			s := max(w.Relation(c, ev.Parents[0]), w.Relation(c, ev.Parents[1]),
				w.Relation(ev.Parents[0], c), w.Relation(ev.Parents[1], c))
			if w.isParentOf(c, ev.Parents[0]) || w.isParentOf(c, ev.Parents[1]) {
				s += 60
			} else if w.siblings(c, ev.Parents[0]) || w.siblings(c, ev.Parents[1]) {
				s += 40
			}
			return s
		case "death":
			s := max(w.Relation(c, ev.Grave), w.Relation(ev.Grave, c))
			if w.familyOf(c, ev.Grave) {
				s += 100
			}
			return s
		case "fire":
			s := 0
			for _, r := range ev.Residents {
				s = max(s, w.Relation(c, r), w.Relation(r, c))
				if w.familyOf(c, r) {
					s += 100
				}
			}
			return s
		}
		return 0
	}
	slices.SortStableFunc(cands, func(a, b int) int { return score(b) - score(a) })
}

// reactPendingStep queues the close people who are awake and free for a
// reaction ask. It runs after the choices of the tick, so job choices
// go first; the reaction is then asked in the next tick's second pass,
// still under the five-a-tick cap. Sleepers, the hungry, carers, people at
// school that morning, water carriers, those too tired or hungry for the way
// there and back (canVisit) and anybody while a building
// still burns keep waiting in the queue; the queue is dropped at the
// end of the next day.
func (w *World) reactPendingStep() {
	if !w.reactOn() || len(w.reactPending) == 0 {
		return
	}
	var kept []reactNotice
	for _, n := range w.reactPending {
		if w.tick >= reactEnds(n.Event) {
			if len(n.Left) > 0 {
				w.reactExpiredEvents++
			}
			continue // the same or the next day is over
		}
		if w.fire != nil {
			kept = append(kept, n) // nobody goes while a building burns
			continue
		}
		if w.reactScarce() {
			kept = append(kept, n) // first things first: feed the village
			continue
		}
		var left []int
		for _, c := range n.Left {
			v := &w.villagers[c]
			if v.Dead || v.IsChild {
				continue
			}
			if v.Sleeping || v.reactActive || v.reactNeed || v.reactAsk.ID != 0 || !w.canVisit(c, n.Event) || w.reactExcluded(c, n.Event) {
				left = append(left, c)
				continue
			}
			if w.reactAskedSet == nil {
				w.reactAskedSet = map[int]bool{}
			}
			if !w.reactAskedSet[n.Event.ID] {
				w.reactAskedSet[n.Event.ID] = true
				w.reactAskedEvents++
			}
			v.mind, v.reactAsk, v.reactNeed = n.Event, n.Event, true
		}
		if len(left) > 0 {
			kept = append(kept, reactNotice{Event: n.Event, Left: left})
		}
	}
	w.reactPending = kept
}

// reactScarce reports whether the village is short of food (less
// than six days in store) and somebody is already getting hungry:
// then nobody sets out for a visit, and the notice waits. An empty
// store with nobody hungry (a fresh village, a morning after a
// meal) does not hold a visit. The ask is held at the queue and
// again at the answer, so a village that turns scarce midday does
// not send its people walking.
func (w *World) reactScarce() bool {
	if w.foodReserve(w.Survivors()) >= 60 {
		return false
	}
	for i := range w.villagers {
		if v := &w.villagers[i]; !v.Dead && !v.IsChild && v.Hunger >= 20 {
			return true
		}
	}
	return false
}

// reactExcluded reports whether villager i must not go for ev: very
// hungry, looking after small children, teaching or at school that
// morning, or carrying water.
func (w *World) reactExcluded(i int, ev Reaction) bool {
	v := &w.villagers[i]
	if v.Hunger >= HealthHungerAt || v.bucket {
		return true
	}
	if kids, _ := w.Care(i); len(kids) > 0 && v.person.Spare <= -100 {
		return true // their care duty falls due: they mind the child now
	}
	tod := w.tick % DayTicks
	if v.shift.Do == "teacher" && w.teacherOn() && w.schoolOpen() && tod < schoolMorningEnd {
		return true
	}
	return w.schoolMorningParticipant(i)
}

// reactionView is what the chooser is told about a reaction ask.
func (w *World) reactionView(i int, ev Reaction) ReactionView {
	r := ReactionView{Kind: ev.Kind, Subject: ev.Subject, Other: ev.Other, Tick: ev.Tick}
	switch ev.Kind {
	case "birth":
		r.Feeling = max(w.Relation(i, ev.Parents[0]), w.Relation(i, ev.Parents[1]))
		r.Close = w.familyOf(i, ev.Parents[0]) || w.familyOf(i, ev.Parents[1])
	case "death":
		r.Feeling = max(w.Relation(i, ev.Grave), w.Relation(ev.Grave, i))
		r.Close = w.familyOf(i, ev.Grave)
	case "fire":
		for _, resident := range ev.Residents {
			r.Feeling = max(r.Feeling, w.Relation(i, resident), w.Relation(resident, i))
			if w.familyOf(i, resident) {
				r.Close = true
			}
		}
	}
	return r
}

// reactFeedLine says in one line that a visitor has set out for an
// event: the feed's record of the reaction.
func (w *World) reactFeedLine(name string, ev Reaction) {
	switch ev.Kind {
	case "birth":
		if ev.Other != "" {
			w.say("%s goes to %s, who had a child.", name, ev.Other)
		} else {
			w.say("%s goes to see %s.", name, ev.Subject)
		}
	case "death":
		w.say("%s goes to the grave of %s.", name, ev.Subject)
	case "fire":
		w.say("%s goes to the burned %s.", name, ev.Subject)
	}
}

// visitSquares are the squares a visitor of ev can stand on, the best first:
// the door, the grave, or the first free square around a ruin, whose door
// squares are blocked (layout.go).
func (w *World) visitSquares(i int, ev Reaction) [][2]int {
	if ev.Kind == "death" || ev.Building < 0 || ev.Building >= len(w.buildings) {
		return [][2]int{{ev.X, ev.Y}}
	}
	b := w.buildings[ev.Building]
	squares := [][2]int{{b.X + i%2, w.doorTile(b) / w.size}, {ev.X, ev.Y}}
	if ev.Kind == "fire" {
		fw, fh := b.Span()
		for x := b.X - 1; x <= b.X+fw; x++ {
			squares = append(squares, [2]int{x, b.Y + fh + 1}, [2]int{x, b.Y - 1})
		}
		for y := b.Y; y < b.Y+fh; y++ {
			squares = append(squares, [2]int{b.X - 1, y}, [2]int{b.X + fw, y})
		}
	}
	return squares
}

func (w *World) atVisit(i int, ev Reaction) bool {
	v := &w.villagers[i]
	return abs(v.X-ev.X)+abs(v.Y-ev.Y) <= 1
}

// canVisit reports whether villager i has the strength to walk to ev, stand
// there and walk back, and comes from there to a store before it is very hungry;
// a bite it carries counts. Where no way leads it says yes: the visit then ends
// where it begins.
func (w *World) canVisit(i int, ev Reaction) bool {
	v := &w.villagers[i]
	stay, speed := w.ruleAt(ruleReactTicks), w.ruleAt(rulePathSpeed)
	energy := v.Energy - HealthEnergyAt - stay
	if w.atVisit(i, ev) {
		return energy >= 0
	}
	hunger := max(0, v.Hunger-(v.Carry+v.CarryFish)*w.ruleAt(ruleEatRelief)) + stay*w.ruleAt(ruleHungerTick)
	least := (abs(v.X-ev.X) + abs(v.Y-ev.Y) - 2) * min(100, w.ruleAt(ruleStoneSpeed)) / speed
	if 2*least > energy || hunger+least*w.ruleAt(ruleHungerTick) >= HealthHungerAt {
		return false // even on the best of paths: spares the search
	}
	for _, s := range w.visitSquares(i, ev) {
		p := w.pathFor(i, s[0], s[1])
		if len(p) == 0 {
			continue
		}
		cost := 0
		for _, q := range p {
			cost += w.stepCost(q[1]*w.size + q[0])
		}
		there := cost/speed + 1
		if 2*there > energy {
			return false
		}
		hunger += (there + w.stepsToStore(s[1]*w.size+s[0])) * w.ruleAt(ruleHungerTick)
		return hunger < HealthHungerAt
	}
	return true
}

// startReactTrip sends villager i to the event, if it can walk there.
// The job is left alone: the walk only replaces the path.
func (w *World) startReactTrip(i int, ev Reaction) bool {
	v := &w.villagers[i]
	if !w.walkToVisit(i, ev) {
		return false
	}
	if w.reactVisited == nil {
		w.reactVisited = map[int]bool{}
	}
	if !w.reactVisited[ev.ID] {
		w.reactVisited[ev.ID] = true
		w.reactVisitedEvents++
	}
	w.reactTrips++
	v.reactActive, v.reactTrip, v.reactUntil, v.reactArrived = true, ev, 0, false
	if len(v.path) == 0 {
		w.reactArrive(i)
	}
	return true
}

// walkToVisit sets villager i on its way to ev; without a path it is there.
func (w *World) walkToVisit(i int, ev Reaction) bool {
	v := &w.villagers[i]
	if w.atVisit(i, ev) {
		v.path, v.shift.Goal = nil, ""
		return true
	}
	for _, s := range w.visitSquares(i, ev) {
		if w.walkTo(i, s[0], s[1], "visit") {
			return true
		}
	}
	return false
}

// reactArrive brings the standing time in: the one it happened to likes
// a visitor better for coming, and the visitor stands for react_ticks.
func (w *World) reactArrive(i int) {
	v := &w.villagers[i]
	if v.reactArrived {
		return
	}
	v.reactArrived = true
	v.reactUntil = w.tick + w.ruleAt(ruleReactTicks)
	for _, s := range w.likingSubjects(v.reactTrip) {
		if s != i && !w.villagers[s].Dead {
			w.adjustRelation(s, i, reactGain)
		}
	}
}

// likingSubjects are the people who like a visitor better for coming:
// the parents, the family of the dead, or who lived or worked there.
func (w *World) likingSubjects(ev Reaction) []int {
	switch ev.Kind {
	case "birth":
		return ev.Parents[:]
	case "death":
		var out []int
		for c := range w.villagers {
			if w.familyOf(c, ev.Grave) {
				out = append(out, c)
			}
		}
		return out
	case "fire":
		return ev.Residents
	}
	return nil
}

// reactStep is one tick of a visit, in shiftStep behind eating and sleeping.
// It walks, then stands with the others and talks about it, then lets
// the day's work resume. After a meal or a night the walk goes on, when it
// still can be made there and back and the next day is not over; otherwise the
// visitor gives up. In the evening no walk begins (fresh is false). "" means
// that the tick goes on with the day's work.
func (w *World) reactStep(i int, fresh bool) string {
	w.reactActiveTicks++
	v := &w.villagers[i]
	if !v.reactArrived && (len(v.path) == 0 || v.shift.Goal != "visit") {
		if !fresh && w.tick < reactEnds(v.reactTrip) {
			return ""
		}
		v.path, v.shift.Goal = nil, ""
		if w.tick >= reactEnds(v.reactTrip) || w.reactExcluded(i, v.reactTrip) || !w.canVisit(i, v.reactTrip) || !w.walkToVisit(i, v.reactTrip) {
			w.endVisit(i)
			return ""
		}
		if len(v.path) == 0 {
			w.reactArrive(i)
		}
	}
	if len(v.path) > 0 {
		w.walk(i)
		v.Action = "move_to"
		if len(v.path) == 0 {
			v.shift.Goal = ""
			w.reactArrive(i)
		}
		return "move_to"
	}
	if w.tick < v.reactUntil {
		near := false
		for j := range w.villagers {
			if j != i && w.villagers[j].reactActive && w.villagers[j].reactTrip.ID == v.reactTrip.ID &&
				abs(w.villagers[j].X-v.X) <= 3 && abs(w.villagers[j].Y-v.Y) <= 3 {
				near = true
				w.resetDayTalk(i)
				w.resetDayTalk(j)
				if w.tick%3 == 0 && w.dayTalkWindow() && !slices.Contains(v.dayTalkPartners, j) {
					// the same two do not talk by day again
					w.noteChat(i, j, 2, true)
					w.dayTalkPartners(i, j)
				}
				break
			}
		}
		if near && w.dayTalkWindow() {
			v.Action = "talk"
			return "talk"
		}
		v.Action = "idle"
		return "idle"
	}
	w.endVisit(i)
	return ""
}

func (w *World) endVisit(i int) {
	v := &w.villagers[i]
	v.reactActive, v.reactTrip, v.reactUntil, v.reactArrived = false, Reaction{}, 0, false
}

// reactEnds is when it is too late for a visit: the next day is over.
func reactEnds(ev Reaction) int { return (ev.Tick/DayTicks + 2) * DayTicks }

// hashReaction adds one event — everything a person carries about it,
// so two worlds that differ in parents, destination or residents
// hash differently. StateHash runs every tick, so the fields are
// packed: an empty event is one int, and the small numbers share
// one (ids, ticks, parents and indices all fit in 16 or 32 bits in
// any village this game builds).
//
// An event never changes once pushReaction has numbered it, and everybody who
// heard of it carries the same one, so its sum is worked out once a number.
func hashReaction(h *quickHash, r *Reaction) {
	if r.ID == 0 && r.Tick == 0 && r.Kind == "" {
		putInt(h, 0)
		return
	}
	for r.ID >= len(h.events) {
		h.events = append(h.events, 0)
	}
	if h.events[r.ID] == 0 {
		one := quickHash{sum: fnvStart}
		sumReaction(&one, r)
		h.events[r.ID] = one.sum
	}
	h.sum = (h.sum ^ h.events[r.ID]) * fnvPrime
}

func sumReaction(h *quickHash, r *Reaction) {
	putInt(h, int64(uint64(r.ID)<<32|uint64(r.Tick)))
	kind := 0
	switch r.Kind {
	case "birth":
		kind = 1
	case "death":
		kind = 2
	case "fire":
		kind = 3
	}
	putInt(h, int64(kind))
	putStr(h, r.Subject)
	putStr(h, r.Other)
	// Low 16 bits of each number: a building of -1 (no home) keeps its
	// own bits instead of sign-extending over the grave and the
	// destination, which the fields would then share.
	putInt(h, int64(uint64(r.Building)&0xffff<<48|uint64(r.Grave)&0xffff<<32|uint64(r.X)&0xffff<<16|uint64(r.Y)&0xffff))
	putInt(h, int64(uint64(r.Parents[0])<<32|uint64(r.Parents[1])))
	putInt(h, int64(len(r.Residents)))
	for _, r2 := range r.Residents {
		putInt(h, int64(r2))
	}
}

// hashReact adds the reactions to the state hash. It runs only with
// day_talk on, so a world with it off keeps the hash from before.
func (w *World) hashReact(h *quickHash) {
	putInt(h, int64(w.ruleAt(ruleReactMax)))
	putInt(h, int64(w.ruleAt(ruleReactDays)))
	putInt(h, int64(w.ruleAt(ruleReactTicks)))
	putInt(h, int64(w.reactSeq))
	putInt(h, int64(len(w.reactPending)))
	for _, n := range w.reactPending {
		hashReaction(h, &n.Event)
		putInt(h, int64(len(n.Left)))
		for _, c := range n.Left {
			putInt(h, int64(c))
		}
	}
	for i := range w.villagers {
		v := &w.villagers[i]
		hashReaction(h, &v.mind)
		hashReaction(h, &v.reactAsk)
		putByte(h, b2(v.reactNeed))
		putByte(h, b2(v.reactActive))
		hashReaction(h, &v.reactTrip)
		putInt(h, int64(v.reactUntil))
		putByte(h, b2(v.reactArrived))
	}
}

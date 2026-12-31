package sim

import (
	"hash/fnv"
	"slices"
	"strings"
)

// Conversations: who talks with whom in the evening, and what is true about the
// two, for whoever watches. The game has decided how the talk went when it is
// noted here. Nothing in this file changes the world, and the save and the state
// hash leave w.talks out: a village lives the same with and without watchers.

// talkPause is after how many ticks without a word a conversation is over: two
// people at rest at home talk every homeEvery ticks.
const talkPause = homeEvery + 1

// Talk is a conversation of villagers A, who began it, and B.
type Talk struct {
	A, B        int
	Since, Last int  // ticks
	Closer      bool // they like each other better for it
	Day         bool // begun by day (daytalk.go), not in the evening
	Until       int  // day talks only: the tick the talk runs to (Since +
	// day_talk_ticks). Evening talks have no Until; they end by
	// talkPause after their last word instead.
}

// nearEnough reports whether villagers i and j can talk.
func (w *World) nearEnough(i, j int) bool {
	a, b := &w.villagers[i], &w.villagers[j]
	return abs(a.X-b.X) <= 3 && abs(a.Y-b.Y) <= 3
}

// noteChat keeps that i has just talked to j.
func (w *World) noteChat(i, j, warmth int, day bool) {
	w.talks = slices.DeleteFunc(w.talks, func(t Talk) bool {
		if t.Day && t.Until > 0 {
			return w.tick >= t.Until
		}
		return w.tick-t.Last > talkPause
	})
	if day {
		// A day talk is noted once, when it begins, and lasts
		// day_talk_ticks ticks (daytalk.go sets the same end on
		// dayTalkUntil). Start a fresh entry for the pair so an
		// older entry keeps neither its Since nor its evening
		// pause: Talks() must not list a day talk for talkPause
		// ticks after it began.
		w.talks = slices.DeleteFunc(w.talks, func(t Talk) bool {
			return t.A == i && t.B == j || t.A == j && t.B == i
		})
		w.talks = append(w.talks, Talk{A: i, B: j, Since: w.tick, Last: w.tick, Closer: warmth > 0, Day: true, Until: w.tick + w.ruleAt(ruleDayTalkLen)})
		return
	}
	for k := range w.talks {
		if t := &w.talks[k]; t.A == i && t.B == j || t.A == j && t.B == i {
			t.Last, t.Closer = w.tick, warmth > 0
			return
		}
	}
	w.talks = append(w.talks, Talk{A: i, B: j, Since: w.tick, Last: w.tick, Closer: warmth > 0, Day: day})
}

// Talks are the conversations going on now, the longest first. Nobody is in two
// of them.
func (w *World) Talks() []Talk {
	var out []Talk
	busy := map[int]bool{}
	for _, t := range w.talks {
		a, b := &w.villagers[t.A], &w.villagers[t.B]
		if (t.Day && t.Until > 0 && w.tick >= t.Until) || w.tick-t.Last > talkPause || busy[t.A] || busy[t.B] || a.Dead || b.Dead || a.IsChild || b.IsChild ||
			a.Sleeping || b.Sleeping || !w.nearEnough(t.A, t.B) {
			continue
		}
		busy[t.A], busy[t.B] = true, true
		out = append(out, t)
	}
	return out
}

// TalkView is all that whoever writes a conversation knows. Every word is true.
type TalkView struct {
	Pair   [2]TalkPerson // the first one begins
	Closer bool
	Tie    string // what the two are to each other
	Season string // "" without the rule years
	Winter int    // days until winter, 0 in winter, -1 without one
	Day    bool   // a day talk (daytalk.go), not an evening one
	Tod    int    // tick of the day it began
	Rain   bool
	Pop    int
	Food   int      // in store, in tenths of a day for everybody
	Site   string   // what is being built, "" when nothing
	News   []string // the last days, newest first, whole sentences
	Lot    uint64   // picks among the built-in lines, the same every time
}

// TalkPerson is one of the two.
type TalkPerson struct {
	Name, Personality, Nature string
	Job, Why                  string // the last job it chose, and its reason
	Before                    string // the job before that one, if another
	Likes                     string // the job it likes best
	Skill                     int    // its level in Job
	Partner                   string
	Children                  []string // living and not grown up
	Score                     int      // what it feels for the other, −100 to 100
	Old, Outside              bool     // Outside: it has no bed
	Hungry, Tired             bool
	Born                      []Kin // its children of the last days
	Lost                      []Kin // who died in the last days and was close to it
	Memories                  []string
	Mind                      ReactionMind // react.go: what it has heard of, still on its mind
	MindSet                   bool
	// The plan of their own (ownplans.go), when they hold one. The
	// fields are the planView numbers, so what is said about it in a
	// conversation matches the panel line.
	PlanSet    bool
	Plan       string // trade, teacher, near or closer
	PlanJob    string // trade: the job
	PlanOther  string // closer and near: the other person's name
	PlanRel    string // near: parent, child, sibling or close friend
	PlanLevel  int    // trade: level now; teacher: 1 when it can write
	PlanTarget int    // trade: the level it wants; teacher: 1 (teaching)
	PlanScore  int    // closer: its score of the other person now
	PlanDist   int    // near: squares between the homes, -1 when either has no home
	PlanDay    int    // days since it began, counting the first day as 1
	PlanWhy    string
}

// Kin is somebody close, and how many days ago it was born or died.
type Kin struct {
	Name, As string // As: "child", "parent" or "friend"
	Days     int
}

// How many days a birth or a death stays on people's minds, and other news.
const (
	mindDays = 6
	newsDays = 3
)

// TalkView gathers what is true about conversation t now.
func (w *World) TalkView(t Talk) TalkView {
	s := w.Season()
	c := TalkView{
		Closer: t.Closer, Tie: w.tie(t.A, t.B), Season: s.Name, Winter: s.Until, Rain: w.IsRaining(),
		Day: t.Day, Tod: t.Since % DayTicks,
		Pop: w.Survivors(), Food: w.FoodDays(), News: w.recentNews(),
	}
	if s.Name == "" {
		c.Winter = -1
	}
	if sites := w.openSites(); len(sites) > 0 && w.buildings[sites[0]].Task == "" {
		c.Site = w.Name(sites[0])
	}
	c.Pair[0], c.Pair[1] = w.talkPerson(t.A, t.B), w.talkPerson(t.B, t.A)
	h := fnv.New64a()
	h.Write([]byte(c.Pair[0].Name + c.Pair[1].Name))
	c.Lot = h.Sum64() + uint64(t.Since)*0x9E3779B97F4A7C15
	return c
}

// tie is what villagers i and j are to each other.
func (w *World) tie(i, j int) string {
	a, b := &w.villagers[i], &w.villagers[j]
	child := func(c, p *Villager, id int) bool {
		return slices.Contains(c.from[:], p.Name) || slices.Contains(c.shift.Parents[:], id+1)
	}
	low := min(w.Relation(i, j), w.Relation(j, i))
	switch {
	case a.shift.Partner == j+1:
		return "couple"
	case child(b, a, i):
		return a.Name + " is the parent of " + b.Name
	case child(a, b, j):
		return b.Name + " is the parent of " + a.Name
	case slices.ContainsFunc(a.from[:], func(p string) bool { return p != "" && slices.Contains(b.from[:], p) }):
		return "siblings"
	case low >= FriendAt:
		return "friends"
	case low <= RivalAt:
		return "rivals"
	case low < 0:
		return "cool"
	}
	return "neighbours"
}

func (w *World) talkPerson(i, other int) TalkPerson {
	v := &w.villagers[i]
	p := TalkPerson{
		Name: v.Name, Personality: v.Personality, Score: w.Relation(i, other), Old: w.Old(i), Outside: v.Home < 0,
		Hungry: v.Hunger >= eatAtDay, Tired: v.Energy < 25,
	}
	if who, ok := w.Person(i); ok {
		p.Nature, p.Likes = w.Nature(i), who.Likes
	}
	for k := len(v.recent) - 1; k >= 0 && p.Before == ""; k-- {
		switch d := v.recent[k]; {
		case !slices.Contains(ShiftJobs, d.Action):
		case p.Job == "":
			p.Job, p.Skill = d.Action, w.Skills(i)[d.Action]
			if !strings.Contains(d.Reason, "fallback:") {
				p.Why = d.Reason
			}
		case d.Action != p.Job:
			p.Before = d.Action
		}
	}
	if v.shift.Partner > 0 {
		p.Partner = w.villagers[v.shift.Partner-1].Name
	}
	for j := range w.villagers {
		o := &w.villagers[j]
		if o.Dead || !o.IsChild || !slices.Contains(o.shift.Parents[:], i+1) {
			continue
		}
		p.Children = append(p.Children, o.Name)
		if days := (w.tick - o.bornTick) / DayTicks; days <= mindDays {
			p.Born = append(p.Born, Kin{Name: o.Name, As: "child", Days: days})
		}
	}
	for k := len(w.deaths) - 1; k >= 0; k-- {
		d := w.deaths[k]
		days, as := (w.tick-d.Tick)/DayTicks, ""
		if days > mindDays {
			break
		}
		if slices.Contains(v.from[:], d.Name) {
			as = "parent"
		} else if j := w.villagerByName(d.Name); j < 0 {
			continue
		} else if slices.Contains(w.villagers[j].from[:], v.Name) {
			as = "child"
		} else if w.Relation(i, j) >= FriendAt {
			as = "friend"
		}
		if as != "" {
			p.Lost = append(p.Lost, Kin{Name: d.Name, As: as, Days: days})
		}
	}
	if mind, ok := w.Mind(i); ok {
		p.Mind, p.MindSet = mind, true
	}
	if w.ownPlansOn() && v.ownPlan.Kind != "" {
		pv := w.planView(i)
		p.PlanSet, p.Plan, p.PlanJob, p.PlanOther, p.PlanRel = true, pv.Kind, pv.Job, pv.Other, pv.Rel
		p.PlanLevel, p.PlanTarget, p.PlanScore, p.PlanDist, p.PlanDay, p.PlanWhy = pv.Level, pv.Target, pv.Score, pv.Dist, pv.Day, pv.Why
	}
	for _, m := range w.Memories(i) { // newest first
		if len(p.Memories) < 3 && w.tick-m.Tick <= mindDays*DayTicks &&
			(m.Kind == MemReceived || m.Kind == MemDeath || m.Kind == MemRain) {
			p.Memories = append(p.Memories, m.Text)
		}
	}
	return p
}

// recentNews is what the village talks about, from the feed.
func (w *World) recentNews() []string {
	var out []string
	for k := len(w.feed) - 1; k >= 0 && len(out) < 4; k-- {
		e := w.feed[k]
		if !isNews(e) || w.tick-e.Tick > newsDays*DayTicks {
			continue
		}
		line := e.Reason
		switch {
		case e.Action == "died":
			cause := line // "starved: was idle 3 tiles from food, …"
			if d := slices.IndexFunc(w.deaths, func(d Death) bool { return d.Name == e.Villager && d.Tick == e.Tick }); d >= 0 {
				cause = w.deaths[d].Cause
			}
			line = e.Villager + " died (" + cause + ")"
		case e.Villager != villageVoice && strings.HasSuffix(line, " finished"):
			line = "a new " + strings.ReplaceAll(line, "_", " ")
			line = strings.TrimSuffix(line, " finished") + " is finished"
		case strings.Contains(line, " begins"): // the season is told anyway, and its food is of that day
			continue
		}
		out = append(out, strings.TrimRight(line, ".!"))
	}
	return out
}

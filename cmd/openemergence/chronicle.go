package main

import (
	"cmp"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"

	"openemergence/internal/sim"
)

// The village's own story for the game page, read from the book of lives
// (sim/lives.go). For watching only, beside /api/life; looking changes nothing
// and no model is asked: the words are the teller's (lives.go).
//
// GET /api/chronicle?before=TICK&limit=N&kind=K,K  what happened, newest first
// GET /api/chronicle?after=TICK                    only what is new since TICK
// GET /api/population                              the people of each day so far

type chronicleJSON struct {
	Village string       `json:"village"`
	Tick    int          `json:"tick"`
	Events  []momentJSON `json:"events"`
	More    bool         `json:"more"` // older ones are left out
}

type momentJSON struct {
	storyJSON
	Day    int       `json:"day"` // counted from 1, as in When
	Season string    `json:"season,omitempty"`
	Year   int       `json:"year,omitempty"`
	Kind   string    `json:"kind"`
	Big    bool      `json:"big,omitempty"` // a milestone of the whole village
	People []whoJSON `json:"people"`        // whom it is about, the main one first
}

type whoJSON struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Alive    bool   `json:"alive"`
	Villager *int   `json:"villager"`         // its id in /api/state, null when it is not there any more
	Family   int    `json:"family,omitempty"` // the number of its family name
}

const chronicleMost = 300 // events in one answer

// moment is an event before it is put into words: only what one answer shows is.
type moment struct {
	tick int
	kind string
	p    *sim.Life // nil: the village's
	e    sim.LifeEvent
	with int // the other person, 0 for none
}

// moments collects what belongs in the chronicle, newest first. What is written
// down in more than one life is there once: a couple, and a birth, which is the
// child's own. Moving house, a first skill and mourning stay in the life stories.
func (t teller) moments(after, before int, want map[string]bool) []moment {
	var out []moment
	add := func(m moment) {
		if m.tick > after && m.tick < before && (len(want) == 0 || want[m.kind]) {
			out = append(out, m)
		}
	}
	for i := range t.l.People {
		p := &t.l.People[i]
		switch p.Start {
		case sim.Born:
			add(moment{p.Since, "birth", p, sim.LifeEvent{Tick: p.Since}, 0})
		case sim.Came:
			add(moment{p.Since, "arrival", p, sim.LifeEvent{Tick: p.Since}, 0})
		}
		for _, e := range p.Events {
			switch {
			case e.Kind == sim.LifeDied:
				add(moment{e.Tick, "death", p, e, 0})
			case e.Kind == sim.LifeCouple && (p.ID < e.Who || t.l.Find(e.Who) == nil):
				add(moment{e.Tick, "couple", p, e, e.Who})
			case e.Kind == sim.LifeGrown:
				add(moment{e.Tick, "grown", p, e, 0})
			case e.Kind == sim.LifeSkill && e.N >= 5:
				add(moment{e.Tick, "craft", p, e, 0})
			case e.Kind == sim.LifeIdea || e.Kind == sim.LifeWrote || e.Kind == sim.LifeInvented:
				add(moment{e.Tick, "craft", p, e, 0})
			}
		}
	}
	for _, e := range t.l.News {
		add(moment{e.Tick, "village", nil, e, 0})
	}
	for _, f := range t.w.Families() {
		if f.DiedOut && f.Ever > 1 { // a founder without children is a death, not the end of a line
			add(moment{f.LastTick, "family", nil, sim.LifeEvent{Tick: f.LastTick, What: f.Name, By: f.LastName}, 0})
		}
	}
	slices.SortStableFunc(out, func(a, b moment) int { return cmp.Compare(b.tick, a.tick) })
	return out
}

func (t teller) who(id int) (whoJSON, bool) {
	p := t.l.Find(id)
	if p == nil {
		return whoJSON{}, false
	}
	_, dead := p.Death()
	return whoJSON{ID: p.ID, Name: p.Name, Alive: !dead, Villager: t.place(p.ID), Family: p.Family}, true
}

func (t teller) tell(m moment) momentJSON {
	on := t.w.SeasonOn(max(m.tick, 0) / sim.DayTicks)
	out := momentJSON{Kind: m.kind, Day: max(m.tick, 0)/sim.DayTicks + 1, Season: on.Name, Year: on.Year, People: []whoJSON{}}
	about := []int{m.with}
	switch {
	case m.kind == "family":
		out.storyJSON = t.line(m.tick, "The "+familyPluralName(m.e.What)+" have died out: "+m.e.By+" was the last.")
	case m.p == nil:
		out.storyJSON, out.Big = t.line(m.tick, t.news(m.e)), m.e.Kind != sim.VillageLost
		if m.e.Kind == sim.VillageLost {
			about = append(about, m.e.Who)
		}
	case m.kind == "birth" || m.kind == "arrival":
		out.storyJSON = t.line(m.tick, m.p.Name+" "+t.begins(m.p)+".")
		about = append([]int{m.p.ID}, m.p.Parents...)
	default:
		out.storyJSON = t.line(m.tick, m.p.Name+" "+t.says(m.p, m.e)+".")
		about = []int{m.p.ID, m.with}
	}
	for _, id := range about {
		if w, ok := t.who(id); ok {
			out.People = append(out.People, w)
		}
	}
	return out
}

type populationJSON struct {
	Village string `json:"village"`
	From    int    `json:"from"` // the first day, counted from 1, of which the book still knows everybody
	People  []int  `json:"people"`
	Born    []int  `json:"born"`
	Died    []int  `json:"died"`
}

// population counts the people at the end of each day. The book forgets who died
// longest ago (sim keptDead); days it can't count any more are left out.
func (t teller) population() populationJSON {
	today := t.w.CurrentTick() / sim.DayTicks
	came, born, died := make([]int, today+1), make([]int, today+1), make([]int, today+1)
	from, dead, oldest := 0, 0, today
	for i := range t.l.People {
		p := &t.l.People[i]
		day := min(max(p.Since, 0)/sim.DayTicks, today)
		came[day]++
		if p.Start == sim.Born {
			born[day]++
		}
		if e, gone := p.Death(); gone {
			day := min(max(e.Tick, 0)/sim.DayTicks, today)
			died[day]++
			dead, oldest = dead+1, min(oldest, day)
		}
	}
	if dead < len(t.w.Deaths()) {
		from = oldest
	}
	out := populationJSON{Village: t.l.Village, From: from + 1, People: []int{}, Born: born[from:], Died: died[from:]}
	for day, n := 0, 0; day <= today; day++ {
		if n += came[day] - died[day]; day >= from {
			out.People = append(out.People, n)
		}
	}
	return out
}

func registerChronicle(mux *http.ServeMux, box *worldBox, mu *sync.Mutex) {
	get := func(path string, answer func(t teller, r *http.Request) (any, string)) {
		mux.HandleFunc(path, func(rw http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				http.Error(rw, "GET only", http.StatusMethodNotAllowed)
				return
			}
			if mu != nil {
				mu.Lock()
				defer mu.Unlock()
			}
			out, bad := answer(teller{w: box.get(), l: box.get().Lives()}, r)
			if bad != "" {
				http.Error(rw, bad, http.StatusBadRequest)
				return
			}
			writeJSON(rw, out)
		})
	}
	get("/api/population", func(t teller, r *http.Request) (any, string) { return t.population(), "" })
	get("/api/chronicle", func(t teller, r *http.Request) (any, string) {
		q := map[string]int{"after": -2, "before": t.w.CurrentTick() + 1, "limit": 80}
		for name := range q {
			if s := r.URL.Query().Get(name); s != "" {
				n, err := strconv.Atoi(s)
				if err != nil || n < 0 {
					return nil, name + " must be a number"
				}
				q[name] = n
			}
		}
		want := map[string]bool{}
		for _, k := range strings.FieldsFunc(r.URL.Query().Get("kind"), func(c rune) bool { return c == ',' }) {
			want[k] = true
		}
		all := t.moments(q["after"], q["before"], want)
		// A page ends between two ticks, or `before` would skip the rest of one.
		n := min(len(all), max(1, min(q["limit"], chronicleMost)))
		for n < len(all) && all[n].tick == all[n-1].tick {
			n++
		}
		out := chronicleJSON{Village: t.l.Village, Tick: t.w.CurrentTick(), Events: []momentJSON{}, More: n < len(all)}
		for _, m := range all[:n] {
			out.Events = append(out.Events, t.tell(m))
		}
		return out, ""
	})
}

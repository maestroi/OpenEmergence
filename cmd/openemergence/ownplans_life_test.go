package main

import (
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// The life story keeps the ended plans, in the same kind and end
// the feed said: reached, or given up.
func TestLifeStorySaysEndedPlans(t *testing.T) {
	w := sim.NewWorld(1)
	l := w.Lives()
	l.People[0] = sim.Life{ID: 1, Name: "Ana", Start: sim.Founder}
	l.People[1] = sim.Life{ID: 2, Name: "Bo", Start: sim.Founder}
	cases := []struct {
		ev   sim.LifeEvent
		want string
	}{
		{sim.LifeEvent{Tick: 1, Kind: sim.LifePlan, N: 1, What: "trade:builder:2"}, "fair builder"},
		{sim.LifeEvent{Tick: 2, Kind: sim.LifePlan, N: 0, What: "trade:builder:2"}, "gave up"},
		{sim.LifeEvent{Tick: 3, Kind: sim.LifePlan, N: 1, What: "teacher"}, "as wanted"},
		{sim.LifeEvent{Tick: 4, Kind: sim.LifePlan, N: 0, What: "teacher"}, "gave up becoming the teacher"},
		{sim.LifeEvent{Tick: 5, Kind: sim.LifePlan, Who: 2, N: 1, What: "closer"}, "Bo"},
		{sim.LifeEvent{Tick: 6, Kind: sim.LifePlan, Who: 2, N: 0, What: "closer"}, "gave up getting closer to Bo"},
		{sim.LifeEvent{Tick: 7, Kind: sim.LifePlan, Who: 2, N: 1, What: "near:parent"}, "their parent Bo"},
		{sim.LifeEvent{Tick: 8, Kind: sim.LifePlan, Who: 2, N: 0, What: "near:sibling"}, "gave up living near their sibling Bo"},
	}
	for _, c := range cases {
		got := (teller{w, l}).says(&l.People[0], c.ev)
		if !strings.Contains(got, c.want) {
			t.Errorf("%+v says %q, want it to contain %q", c.ev, got, c.want)
		}
		if end, ok := "as wanted", c.ev.N == 1; ok && !strings.Contains(got, end) {
			t.Errorf("%+v says %q, want %q for a reached plan", c.ev, got, end)
		} else if c.ev.N == 0 && !strings.Contains(got, "gave up") {
			t.Errorf("%+v says %q, want gave up for a given-up plan", c.ev, got)
		}
	}
}

// A plan that ends in a played village shows up in /api/life's story
// for that person, with the day it ended.
func TestLifeStoryKeepsPlansFromPlay(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	for w.CurrentTick() < 30*sim.DayTicks {
		w.Tick()
	}
	box := newWorldBox(w)
	found := 0
	for _, p := range w.Lives().People {
		s := askLife(t, box, "person="+str(p.ID))
		for _, line := range s.Story {
			// The story sentences start capitalised, so a given-up
			// plan reads "Gave up …"; "as wanted" stays lower-case.
			if strings.Contains(line.Text, "as wanted") || strings.Contains(strings.ToLower(line.Text), "gave up") {
				found++
				if line.When == "" || !strings.HasSuffix(line.Text, ".") {
					t.Errorf("%s: plan line %+v", p.Name, line)
				}
			}
		}
	}
	if found == 0 {
		t.Error("no ended plan in any life story after 30 days")
	}
}

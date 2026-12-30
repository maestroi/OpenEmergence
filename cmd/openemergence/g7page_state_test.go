package main

// goal-7 M7 (GOAL "How a person uses it", PLAN M7): the page's data —
// /api/state carries the tools in store and whether a villager has one, and
// the feed tells of the first quarry pit and the first tool (the town line
// already came with M2). This test plays seed 512 to a town (M6: town by day
// 79) and reads the same stateJSON the serve handler sends.

import (
	"slices"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

func TestG7PageState(t *testing.T) {
	w := sim.NewWorld(512)
	if err := w.SetRule("nature", 0); err != nil { // the page pins the world before the nature rule (goal-8 M5)
		t.Fatal(err)
	}
	if err := w.SetRule("disasters", 0); err != nil { // and before fires (M14)
		t.Fatal(err)
	}
	w.RulesFromBefore("go_home")            // seed 512 is a town by day 140 only without it
	brain, err := newBrain("stub", "", 512) // the run command's own wiring
	if err != nil {
		t.Fatal(err)
	}
	w.SetBrain(brain)
	w.SetSafetyNet(true) // run's default (--safety-net on)
	seenPit, seenTool, seenTown := false, false, false
	pitTick, toolTick := -1, -1
	for day := 0; day < 140 && !(seenPit && seenTool && seenTown); day++ {
		for w.TickCount() < (day+1)*sim.DayTicks {
			for _, e := range w.Tick() {
				r := e.Reason
				switch {
				case !seenPit && strings.Contains(r, "quarry pit is finished"):
					seenPit, pitTick = true, w.TickCount()
				case !seenTool && strings.Contains(r, "first tool is made"):
					seenTool, toolTick = true, w.TickCount()
				case !seenTown && strings.Contains(r, "is now a town"):
					seenTown = true
				}
			}
		}
	}
	if !seenTown {
		t.Fatal("seed 512 never became a town in 140 days")
	}
	if !seenPit {
		t.Fatal("the feed never told of the first quarry pit")
	}
	if !seenTool {
		t.Fatal("the feed never told of the first tool")
	}
	t.Logf("pit at tick %d, town seen, first tool at tick %d", pitTick, toolTick)

	inHand := func() bool {
		return slices.ContainsFunc(w.Villagers(), func(v sim.Villager) bool { return v.Tool > 0 })
	}
	for range 10 * sim.DayTicks { // a tool lies in store until a worker who uses one comes by
		if inHand() && w.VillageStock().Tools > 0 {
			break
		}
		w.Tick()
	}
	st := stateOf(w, nil)
	if st.Village.Tools <= 0 {
		t.Fatalf("the state carries %d tools in store, want some", st.Village.Tools)
	}
	toolless := 0
	for _, v := range st.Villagers {
		if !v.Tool {
			toolless++
		}
	}
	if toolless == len(st.Villagers) {
		t.Fatal("no villager in /api/state has a tool")
	}
	kinds := map[string]bool{}
	for _, b := range st.Buildings {
		kinds[b.Kind] = true
		if b.Kind == "workshop" && b.Gives == "" {
			t.Error("the workshop says nothing about what it gives")
		}
		if b.Kind == "quarry_pit" && b.Gives == "" {
			t.Error("the quarry pit says nothing about what it gives")
		}
	}
	if !kinds["quarry_pit"] || !kinds["workshop"] {
		t.Fatalf("the state lacks the town's buildings: %v", kinds)
	}
}

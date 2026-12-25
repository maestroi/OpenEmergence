package llm

// toolmaker_test.go — goal-7 M3 (GOAL "The new job", PLAN M3): the stub,
// handsFor and jobLines ask for 1 toolmaker while tools are wanted, and the
// prompt has one more line for the job and nothing else.

import (
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// toolView is a morning view; wanted turns the tools line on or off.
func toolView(wanted bool) sim.ChoiceView {
	v := sim.ChoiceView{
		Name: "Ada", Personality: "calm", Slot: "morning",
		Options: sim.ShiftJobs, Tick: 40, Hunger: 10, Energy: 100, Health: 100,
		Home: true, Pop: 45, Adults: 45, Food: 600, Wood: 80, Stone: 60,
		Free: 100, Cap: 300, Reserve: 46, Tiles: 20, Berries: 40,
		ToolsWanted: wanted,
		Jobs:        map[string]int{},
	}
	if !wanted {
		v.Options = sim.ShiftJobs[:len(sim.ShiftJobs)-1] // no toolmaker on offer
	}
	return v
}

func TestToolmakerChoice(t *testing.T) {
	// --- the prompt has one more line for the job while tools are wanted ---
	wanted, plain := choicePrompt(toolView(true)), choicePrompt(toolView(false))
	if !strings.Contains(wanted, "- toolmaker:") {
		t.Fatal("the prompt has no toolmaker line while tools are wanted")
	}
	if strings.Contains(plain, "toolmaker") {
		t.Fatal("the prompt changed although tools are not wanted")
	}
	if strings.Count(wanted, "- toolmaker:") != 1 {
		t.Fatal("the prompt has more than one toolmaker line")
	}

	// --- handsFor asks for 1 toolmaker while tools are wanted ---
	if n := handsFor(toolView(true))["toolmaker"]; n != 1 {
		t.Fatalf("handsFor asks %d toolmakers, want 1", n)
	}
	if n := handsFor(toolView(false))["toolmaker"]; n != 0 {
		t.Fatalf("handsFor asks %d toolmakers without wanting tools, want 0", n)
	}

	// --- the stub asks for a toolmaker while tools are wanted (with every
	// other hand at work it is the job the village misses most), and never
	// when the job is not on offer ---
	filled := toolView(true)
	filled.Pop, filled.Adults, filled.Tiles, filled.Berries = 3, 3, 0, 0
	filled.Jobs = map[string]int{"farmer": 1, "forager": 1} // the two hands at work
	seen := false
	for seed := 0; seed < 20; seed++ {
		c, err := NewStub(int64(seed)).Choose(filled)
		if err != nil {
			t.Fatal(err)
		}
		if c.Do == "toolmaker" {
			seen = true
			break
		}
	}
	if !seen {
		t.Fatal("the stub never asks for a toolmaker while tools are wanted")
	}
	off := toolView(false)
	off.Pop, off.Adults, off.Tiles, off.Berries = 3, 3, 0, 0
	off.Jobs = filled.Jobs
	for seed := 0; seed < 20; seed++ {
		c, _ := NewStub(int64(seed)).Choose(off)
		if c.Do == "toolmaker" {
			t.Fatal("the stub asks for a toolmaker although the job is not on offer")
		}
	}
}

package llm

// The live decision path is the jobs engine's choice prompt (T3 item 1:
// main's jobs system wins where the two differ in how villagers choose work).
// GOAL.md "What comes first for an AI" keeps goal 5's promise for it: "It is
// told what goal 5 lists, and the village's needs in the same words the panel
// uses." Goal 5 lists (goals/05 GOAL outcome 4): the villager's hunger,
// energy and health, the food it carries, the nearest food it knows of with
// the distance, the village's stock and how many days it lasts, and what it
// may do. The T3 merge's choicePrompt lost carry, the nearest food's
// distance, the word "stock" and the word "actions" — the M6a capture gate
// (hunger/energy/health/carry/distance/stock/days/actions) went red. This
// test pins all of them on the live prompt.

import (
	"strings"
	"testing"

	"openemergence/internal/sim"
)

func TestG6ChoicePromptCarriesTheVillagersWorld(t *testing.T) {
	v := sim.ChoiceView{
		Name: "Mira", Personality: "quiet and steady", Slot: "morning",
		Options: sim.ShiftJobs, Tick: 20,
		Hunger: 57, Energy: 99, Health: 100,
		Carry: 3,
		Food:  8, Wood: 10, Stone: 0, Free: 290, Cap: 300, Reserve: 3,
		Tiles: 16, Ripe: 0, Bare: 16, Berries: 100,
		NearestFood:     "berry bush",
		NearestFoodX:    35,
		NearestFoodY:    20,
		NearestFoodDist: 6,
	}
	p := choicePrompt(v)
	for _, want := range []string{
		"Hunger 57", "energy 99", "health 100",
		"Carry: 3",
		"berry bush at 35,20", "distance 6 steps",
		"stock",
		"Actions:",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("no %q in:\n%s", want, p)
		}
	}
	// No known food: the line says so, it does not disappear.
	v.NearestFood, v.NearestFoodDist = "", -1
	if p := choicePrompt(v); !strings.Contains(p, "Nearest food: none known") {
		t.Errorf("no 'none known' line in:\n%s", p)
	}
}

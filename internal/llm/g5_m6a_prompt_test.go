package llm

// M6a (GOAL.md "AI decides for itself"): the prompt carries the villager's
// hunger, energy and health, the food it carries, the nearest food it knows
// of with the distance, the village's stock and how many days it lasts, and
// what it may do. The expected words and the distance value are GOAL.md's
// list and simple tile arithmetic, never this code's output.

import (
	"strings"
	"testing"

	"openemergence/internal/sim"
)

func TestG5M6aPromptCarriesTheVillagersWorld(t *testing.T) {
	v := sim.VillagerView{
		Name: "Mira", Personality: "brave",
		Hunger: 55, Energy: 60, Health: 90, Carry: 3,
		X: 31, Y: 18,
		// A berry bush 6 steps away (|35-31| + |20-18|).
		NearestBushX: 35, NearestBushY: 20,
		VillageFood: 40, Villagers: 20, VillageStockDays: 5,
	}
	p := userPrompt(v)
	low := strings.ToLower(p)
	for _, word := range []string{"hunger", "energy", "health", "carry", "stock", "days"} {
		if !strings.Contains(low, word) {
			t.Errorf("the prompt lacks %q: %q", word, p)
		}
	}
	if !strings.Contains(low, "distance 6") {
		t.Errorf("the nearest food must carry its distance (6 steps to 35,20): %q", p)
	}
	// What it may do is named in the system message (the request body the
	// fake captures carries both messages).
	if !strings.Contains(strings.ToLower(systemPrompt()), "allowed actions") {
		t.Error("the system prompt does not list the allowed actions")
	}
}

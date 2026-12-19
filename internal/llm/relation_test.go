package llm

import (
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// M4b (GOAL.md: "the model gets the scores of the villagers next to it"):
// the model's user message lists the adjacent villagers' relation scores.
func TestRelationPromptListsAdjacentScores(t *testing.T) {
	v := sim.VillagerView{
		Name: "Mira", Personality: "quiet and steady",
		AdjacentRelations: []sim.Relation{
			{Name: "Tomas", Score: 12, Reverse: -7},
		},
	}
	p := userPrompt(v)
	for _, want := range []string{"Tomas", "12", "-7"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt must carry the adjacent relation score %q: got %q", want, p)
		}
	}
}

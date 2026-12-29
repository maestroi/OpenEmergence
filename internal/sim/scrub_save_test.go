package sim

import (
	"strings"
	"testing"
)

func TestScrubOldSaveReason(t *testing.T) {
	leak := `model failed (Post "http://127.0.0.1:8081/v1/chat/completions": dial tcp 127.0.0.1:8081: connect: connection refused), fallback: sleepy`
	doc := SaveDoc{
		Decisions: []SaveDecision{{Villager: "Mira", Reason: leak}},
		Villagers: []SaveVillager{{Name: "Mira", Recent: []SaveDecision{{Villager: "Mira", Reason: leak}}}},
	}
	out := scrubSaveDoc(doc)
	if !strings.Contains(out.Decisions[0].Reason, "The AI did not answer, so Mira went by habit.") || strings.Contains(out.Decisions[0].Reason, "127.0.0.1") {
		t.Errorf("scrubbed %q", out.Decisions[0].Reason)
	}
	if !strings.Contains(out.Villagers[0].Recent[0].Reason, "The AI did not answer, so Mira went by habit.") || strings.Contains(out.Villagers[0].Recent[0].Reason, "127.0.0.1") {
		t.Errorf("recent scrubbed %q", out.Villagers[0].Recent[0].Reason)
	}
}

package sim

import (
	"strings"
	"testing"
)

func TestScrubOldSaveReason(t *testing.T) {
	doc := SaveDoc{Decisions: []SaveDecision{{Villager: "Mira", Reason: `model failed (Post "http://127.0.0.1:8081/v1/chat/completions": dial tcp 127.0.0.1:8081: connect: connection refused), fallback: sleepy`}}}
	out := scrubSaveDoc(doc)
	if !strings.Contains(out.Decisions[0].Reason, "The AI did not answer, so Mira went by habit.") || strings.Contains(out.Decisions[0].Reason, "127.0.0.1") {
		t.Errorf("scrubbed %q", out.Decisions[0].Reason)
	}
}

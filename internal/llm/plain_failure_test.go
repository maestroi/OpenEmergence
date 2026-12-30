package llm

import (
	"strings"
	"testing"

	"openemergence/internal/sim"
)

func TestDeadServerReasonIsPlain(t *testing.T) {
	c := NewHTTP("http://127.0.0.1:9/v1", "m")
	c.Timeout = 1000000000 // 1s
	d, err := c.Decide(sim.VillagerView{Name: "Mira", Hunger: 10, Energy: 80})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(d.Reason, "The AI did not answer, so Mira went by habit.") {
		t.Errorf("reason %q", d.Reason)
	}
	for _, bad := range []string{"127.0.0.1", ":9", "connection refused", "Post "} {
		if strings.Contains(d.Reason, bad) {
			t.Errorf("reason leaks %q: %q", bad, d.Reason)
		}
	}
}

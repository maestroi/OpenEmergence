package llm

// M2a (GOAL outcome 5 + "How a person uses it"): a day-plan ask must not
// starve a decision ask behind the request gate. When more requests are
// waiting than there are slots, a decision takes the next free slot before
// queued day-plan asks. Against a slow server (3 s replies in
// checks/M5.sh), the 10 morning plan asks would otherwise hold both slots
// for 30 s and no model decision would land within M5's 25 s window.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"openemergence/internal/sim"
)

func TestDecisionPriorityOverPlans(t *testing.T) {
	started := make(chan string, 64)
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			MaxTokens int `json:"max_tokens"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		kind := "plan"
		if req.MaxTokens == DecisionMaxTokens {
			kind = "decision"
		}
		started <- kind
		<-release
		out := `{"choices":[{"message":{"content":"{\"action\":\"idle\",\"target\":\"\",\"say\":\"\",\"reason\":\"model said so\"}"}}]}`
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(out))
	}))
	t.Cleanup(func() {
		close(release)
		srv.Close()
	})

	c := NewHTTP(srv.URL+"/v1", "fake")
	c.Parallel = 2

	// Six day-plan asks first: two take the slots, four wait on the gate.
	for i := 0; i < 6; i++ {
		go func(i int) {
			_, _ = c.Plan(sim.VillagerView{Name: fmt.Sprintf("plan%d", i)})
		}(i)
	}
	for i := 0; i < 2; i++ {
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("two plan requests never reached the fake server")
		}
	}

	// A decision arrives while the slots are full and plans are queued.
	decided := make(chan struct{})
	go func() {
		_, _ = c.Decide(sim.VillagerView{Name: "decider"})
		close(decided)
	}()
	time.Sleep(100 * time.Millisecond) // let the decision register on the gate

	// Free one slot: the next request the server sees must be the decision,
	// not the queued plan asks.
	release <- struct{}{}
	select {
	case kind := <-started:
		if kind != "decision" {
			t.Fatalf("a queued plan ask took the free slot before the decision: next request was %q", kind)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no request reached the fake server after a slot freed")
	}
}

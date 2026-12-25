package main

// M4b-2 (GOAL outcome 5, PLAN "Model-first day cadence"): when the day plan
// is unusable the game asks the model for the next action instead of routine
// rules filling the day, so against a 0.5 s fake at 1x the panel's model
// share is above 70% and the feed marks those acts `(model)`. The fake is
// the checks/G3M4.sh shape: every reply is the decision
// `{"action":"idle",...}` after a fixed delay — never a real model.

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// fastFake answers every POST after delay with an idle decision (the G3M4
// fast fake, in-process).
func fastFake(delay time.Duration) *httptest.Server {
	var mu sync.Mutex
	n := 0
	return httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		mu.Lock()
		n++
		mu.Unlock()
		time.Sleep(delay)
		msg, _ := json.Marshal(map[string]any{"action": "idle", "target": "", "say": "", "reason": "model said so"})
		out, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{
			"message": map[string]any{"content": string(msg)},
		}}})
		rw.Header().Set("Content-Type", "application/json")
		rw.Write(out)
	}))
}

func TestFastFakeShare(t *testing.T) {
	srv := fastFake(500 * time.Millisecond)
	defer srv.Close()

	c := llm.NewHTTP(srv.URL+"/v1", "fake")
	c.Parallel = 8 // serve's 8-slot fake wiring (checks/G3M4.sh)
	tracker := newAskTracker()
	tracker.setModel()
	w := sim.NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(newAsyncBrain(c, tracker))

	// 1x is 2 ticks/s (GOAL.md L23): run one full game day like the pace loop.
	deadline := time.Now().Add(110 * time.Second)
	for w.CurrentTick() < sim.DayTicks+6 && time.Now().Before(deadline) {
		w.Tick()
		time.Sleep(500 * time.Millisecond)
	}
	st := stateOf(w, tracker)
	if st.Model.Shares.Model <= 70 {
		t.Fatalf("model share %d%% with the 0.5s fake at 1x, want >70%% (routine %d%%, fallback %d%%, tick %d)",
			st.Model.Shares.Model, st.Model.Shares.Routine, st.Model.Shares.Fallback, st.Tick)
	}
	var marked bool
	for _, f := range st.Feed {
		if strings.HasSuffix(f, " (model)") {
			marked = true
			break
		}
	}
	if !marked {
		t.Fatalf("the feed marks no act (model): %v", st.Feed)
	}
}

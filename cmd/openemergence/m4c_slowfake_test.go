package main

// M4c (GOAL outcome 5, "The model panel is honest"): against the G3M4 slow
// fake — every reply the decision `{"action":"idle",...}` after 5 s, the
// no-/props wiring that uses 2 slots — the panel's model share drops below
// the fast run's and the fallback share rises: asks that wait past
// --llm-timeout for a free slot fail and the feed marks them
// `(fallback: timeout)`. Never a real model.

import (
	"strings"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestSlowFakeShare(t *testing.T) {
	srv := fastFake(5 * time.Second)
	defer srv.Close()

	c := llm.NewHTTP(srv.URL+"/v1", "fake")
	c.Timeout = llmTimeoutDefault // serve's default: the gate must be reachable
	c.Parallel = 2                // no /props total_slots → "using 2" (GOAL outcome 3)
	tracker := newAskTracker()
	tracker.setModel()
	w := sim.NewWorld(1)
	w.SetBrain(newAsyncBrain(c, tracker))

	// One full game day at 1x (2 ticks/s), like checks/G3M4.sh's slow run.
	// Shares are per completed day and timeouts land in real time, so a
	// single day can show 0 fallbacks (QA-FAIL flake): keep running through
	// day boundaries until the outcome-5 condition holds, up to four days.
	deadline := time.Now().Add(330 * time.Second)
	for time.Now().Before(deadline) {
		if w.CurrentTick() >= sim.DayTicks+6 {
			s := stateOf(w, tracker)
			if s.Model.Shares.Model < 70 && s.Model.Shares.Fallback > 0 {
				break
			}
			if w.CurrentTick() >= sim.DayTicks+3*sim.DayTicks+6 {
				break
			}
		}
		w.Tick()
		time.Sleep(500 * time.Millisecond)
	}
	st := stateOf(w, tracker)
	// GOAL outcome 5: the model share drops (the fast run reaches >70%) and
	// the fallback share rises above its 0%.
	if st.Model.Shares.Model >= 70 {
		t.Fatalf("model share %d%% with the 5s fake at 1x must drop below the fast run's >70%% (routine %d%%, fallback %d%%, tick %d)",
			st.Model.Shares.Model, st.Model.Shares.Routine, st.Model.Shares.Fallback, st.Tick)
	}
	if st.Model.Shares.Fallback <= 0 {
		t.Fatalf("fallback share %d%% with the 5s fake at 1x must rise above the fast run's 0%% (model %d%%, tick %d)",
			st.Model.Shares.Fallback, st.Model.Shares.Model, st.Tick)
	}
	// The timed-out asks say so in the feed: GOAL's `(fallback: timeout)`.
	var marked bool
	for _, f := range st.Feed {
		if strings.HasSuffix(f, " (fallback: timeout)") {
			marked = true
			break
		}
	}
	if !marked {
		t.Fatalf("no timed-out ask is marked (fallback: timeout): %v", st.Feed)
	}
}

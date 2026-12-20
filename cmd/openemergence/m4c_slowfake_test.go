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
	// Shares are per completed day, the idle fake starves the village by day
	// 3, and no single day reliably carries both GOAL changes (measured: day
	// 1 {model 26, routine 73, fallback 0}, day 2 {model 87, routine 0,
	// fallback 12}) — so accumulate the best observation over completed days
	// with decisions (zero-decision days are skipped, never a vacuous pass)
	// until the outcome-5 condition holds, bounded to three days.
	minModel, maxFallback := 100, 0
	marked := false
	deadline := time.Now().Add(330 * time.Second)
	for time.Now().Before(deadline) {
		if w.CurrentTick() >= sim.DayTicks+6 {
			s := stateOf(w, tracker)
			sh := s.Model.Shares
			if sh.Model+sh.Routine+sh.Fallback > 0 {
				if sh.Model < minModel {
					minModel = sh.Model
				}
				if sh.Fallback > maxFallback {
					maxFallback = sh.Fallback
				}
			}
			for _, f := range s.Feed {
				if strings.HasSuffix(f, " (fallback: timeout)") {
					marked = true
					break
				}
			}
			if minModel < 70 && maxFallback > 0 && marked {
				break
			}
			if w.CurrentTick() >= sim.DayTicks+2*sim.DayTicks+6 {
				break
			}
		}
		w.Tick()
		time.Sleep(500 * time.Millisecond)
	}
	// GOAL outcome 5: the model share drops (the fast run reaches >70%) and
	// the fallback share rises above its 0%, observed on completed days.
	if minModel >= 70 {
		t.Fatalf("model share never dropped below the fast run's >70%% with the 5s fake at 1x (best %d%%, fallback %d%%, tick %d)",
			minModel, maxFallback, w.CurrentTick())
	}
	if maxFallback <= 0 {
		t.Fatalf("fallback share never rose above the fast run's 0%% with the 5s fake at 1x (model %d%%, tick %d)",
			minModel, w.CurrentTick())
	}
	// The timed-out asks say so in the feed: GOAL's `(fallback: timeout)`.
	if !marked {
		t.Fatalf("no timed-out ask is marked (fallback: timeout)")
	}
}

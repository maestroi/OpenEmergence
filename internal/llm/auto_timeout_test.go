package llm

// Auto-mode timeout (goal-3 GOAL.md L40, outcome 7): in auto mode a villager
// waiting for the model keeps its current action and never falls back because
// the model is slow, only on a timeout or an invalid reply. A request that
// queued for a free slot is slow, not timed out: the timeout must run from
// slot acquisition, so a 5 s reply behind a queue still lands from the model
// when the day has lengthened. Outside auto the timeout keeps its old shape
// (queue wait included, GOAL outcome 5's fallback-for-slowness leg).

import (
	"sync"
	"testing"
	"time"

	"openemergence/internal/sim"
)

func TestAutoTimeoutRunsFromSlotAcquisition(t *testing.T) {
	// Reply 1.2 s, timeout 2 s, one slot: the second ask queues ~1.2 s
	// behind the first and its own reply takes another 1.2 s — 2.4 s from
	// chat() but 1.2 s from acquisition. Auto: both model. Not auto: the
	// queued ask expires in the queue and falls back.
	srv := replyServer(t, 1200*time.Millisecond, new(int32), new(int32))
	defer srv.Close()
	for _, auto := range []bool{true, false} {
		c := NewHTTP(srv.URL+"/v1", "fake")
		c.Parallel = 1
		c.Timeout = 2 * time.Second
		c.Auto = auto
		ds := make([]sim.Decision, 2)
		var wg sync.WaitGroup
		for i := range ds {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				ds[i], _ = c.Decide(m5View())
			}(i)
		}
		wg.Wait()
		// Order is not guaranteed: exactly one ask is the queued one.
		for i, d := range ds {
			if auto && d.Source != "model" {
				t.Errorf("auto: ask %d source %q, want model (queue wait is not a timeout)", i, d.Source)
			}
			if !auto && d.Source != "model" && d.Source != "fallback" {
				t.Errorf("not auto: ask %d source %q, want model or fallback", i, d.Source)
			}
		}
		if !auto {
			models, fallbacks := 0, 0
			for _, d := range ds {
				switch d.Source {
				case "model":
					models++
				case "fallback":
					fallbacks++
				}
			}
			if models != 1 || fallbacks != 1 {
				t.Errorf("not auto: sources %q/%q, want one model and one queue-expired fallback", ds[0].Source, ds[1].Source)
			}
		}
	}
}

package llm

// M5 (GOAL outcome 5): never more than --llm-parallel requests are open at
// once; a slow server still yields the model's decision (headless run waits
// for each reply); a timed-out request counts as a failed reply marked
// "(fallback: timeout)". httptest fake OpenAI servers only — never a real
// model. The yardstick's 3 s server is scaled to milliseconds here; the
// references are GOAL.md's outcome-5 numbers and L10's mark shape.

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"openemergence/internal/sim"
)

func replyServer(t *testing.T, delay time.Duration, cur, max *int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(cur, 1)
		for {
			m := atomic.LoadInt32(max)
			if n <= m || atomic.CompareAndSwapInt32(max, m, n) {
				break
			}
		}
		if delay > 0 {
			time.Sleep(delay) // fixed sleep (LESSONS: never block on request context)
		}
		atomic.AddInt32(cur, -1)
		out := `{"choices":[{"message":{"content":"{\"action\":\"idle\",\"target\":\"\",\"say\":\"\",\"reason\":\"model said so\"}"}}]}`
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(out))
	}))
}

func m5View() sim.VillagerView {
	return sim.VillagerView{Name: "Mira", Hunger: 20, Energy: 80, Health: 100, Carry: 3}
}

// TestParallelRequestsGate: with Parallel=2, ten concurrent asks never have
// more than 2 requests open at once (GOAL outcome 5's bound), and every ask
// still gets its model decision.
func TestParallelRequestsGate(t *testing.T) {
	var cur, max int32
	srv := replyServer(t, 40*time.Millisecond, &cur, &max)
	defer srv.Close()
	c := NewHTTP(srv.URL+"/v1", "fake")
	c.Parallel = 2
	decisions := make([]sim.Decision, 10)
	errs := make([]error, 10)
	done := make(chan struct{}, 10)
	for i := 0; i < 10; i++ {
		go func(i int) {
			decisions[i], errs[i] = c.Decide(m5View())
			done <- struct{}{}
		}(i)
	}
	for i := 0; i < 10; i++ {
		<-done
	}
	if m := atomic.LoadInt32(&max); m > 2 {
		t.Fatalf("more than 2 requests open at once: %d", m)
	}
	for i := range decisions {
		if errs[i] != nil || decisions[i].Source != "model" {
			t.Fatalf("ask %d: decision %+v, err %v", i, decisions[i], errs[i])
		}
	}
}

// TestSlowServerWaitsForReply: a slow server (the yardstick's 3 s, scaled to
// 300 ms) still yields the model's decision — the client waits for the reply
// (GOAL: "In headless run, the world waits for each reply"), it does not fall
// back.
func TestSlowServerWaitsForReply(t *testing.T) {
	var cur, max int32
	srv := replyServer(t, 300*time.Millisecond, &cur, &max)
	defer srv.Close()
	c := NewHTTP(srv.URL+"/v1", "fake")
	start := time.Now()
	d, err := c.Decide(m5View())
	if err != nil {
		t.Fatalf("a slow-but-valid reply must not error: %v", err)
	}
	if d.Source != "model" || d.Action != "idle" {
		t.Fatalf("want the model's decision, got %+v", d)
	}
	if el := time.Since(start); el < 250*time.Millisecond {
		t.Fatalf("the client must wait for the slow reply, returned after %s", el)
	}
}

// TestTimeoutMarkedFallback: a request that outlives the timeout counts as a
// failed reply — the fallback decision, and the feed mark names the timeout
// (GOAL L10: `(fallback: timeout)`).
func TestTimeoutMarkedFallback(t *testing.T) {
	var cur, max int32
	srv := replyServer(t, 500*time.Millisecond, &cur, &max)
	defer srv.Close()
	c := NewHTTP(srv.URL+"/v1", "fake")
	c.Timeout = 100 * time.Millisecond
	d, err := c.Decide(m5View())
	if err != nil {
		t.Fatalf("Decide must never error (GOAL L19): %v", err)
	}
	if d.Source != "fallback" {
		t.Fatalf("a timed-out reply must fall back, got source %q", d.Source)
	}
	if mark := SourceMark(d.Source, d.Reason); mark != " (fallback: timeout)" {
		t.Fatalf("the feed mark must name the timeout, got %q", mark)
	}
}

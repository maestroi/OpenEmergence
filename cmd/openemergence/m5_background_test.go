package main

// M5 (GOAL outcome 5 + PLAN contract): `--llm-parallel N` / `--llm-timeout D`
// on serve and run; against a fake OpenAI server, requests run in the
// background — never more than N open at once, waiters keep their current
// action, replies are applied at the tick they arrive, and over 600 ticks
// most decisions come from the model. httptest fakes only — never a real
// model; GOAL outcome 5 is the reference (its 3 s server is scaled to ms).

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// m5Fake is a fake OpenAI server that counts how many requests are open at
// once; delay 0 answers immediately, delay > 0 sleeps first (fixed sleep —
// LESSONS: never block on the request context).
type m5Fake struct {
	srv         *httptest.Server
	cur, max, n int32
	release     chan struct{}
	blocking    bool
}

func newM5Fake(t *testing.T, delay time.Duration, blocking bool) *m5Fake {
	t.Helper()
	f := &m5Fake{release: make(chan struct{}), blocking: blocking}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&f.n, 1)
		c := atomic.AddInt32(&f.cur, 1)
		for {
			m := atomic.LoadInt32(&f.max)
			if c <= m || atomic.CompareAndSwapInt32(&f.max, m, c) {
				break
			}
		}
		if delay > 0 {
			time.Sleep(delay)
		}
		if f.blocking {
			<-f.release // held until the test lets the replies land
		}
		atomic.AddInt32(&f.cur, -1)
		out := `{"choices":[{"message":{"content":"{\"action\":\"idle\",\"target\":\"\",\"say\":\"\",\"reason\":\"model said so\"}"}}]}`
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(out))
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *m5Fake) unblock() { close(f.release) }

// drain steps the world a bounded number of ticks so backgrounded replies
// land and the engine applies them (a world past hunger 70 re-asks every
// tick by design — GOAL.md L27's need loop — so global quiescence is not a
// criterion; the counts below are).
func drain(t *testing.T, w *sim.World, ticks int) {
	t.Helper()
	for i := 0; i < ticks; i++ {
		w.Tick()
	}
}

// TestParallelFlagsOnRun: the goal-2 flags exist on run and wire through
// (PLAN contract: --llm-parallel default 2, --llm-timeout default 10s (M4c)), and
// the metrics carry the source counts (GOAL outcome 5).
func TestParallelFlagsOnRun(t *testing.T) {
	f := newM5Fake(t, 0, false)
	metrics := filepath.Join(t.TempDir(), "m.json")
	out, code := captureRun(t, "--seed", "1", "--ticks", "5", "--rules", oldWorldRules(t),
		"--llm", f.srv.URL+"/v1", "--model", "fake",
		"--llm-parallel", "1", "--llm-timeout", "5s", "--metrics", metrics)
	if code != 0 {
		t.Fatalf("run with the new flags exited %d: %s", code, out)
	}
	b, err := os.ReadFile(metrics)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Sources map[string]int `json:"sources"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	// The spawn event asks all ten villagers; the fake answers every one.
	if doc.Sources["model"] < 10 || doc.Sources["stub"] != 0 || doc.Sources["fallback"] != 0 {
		t.Fatalf("metrics sources must count the model's decisions: %v", doc.Sources)
	}
}

// TestParallelBackgroundedAsks: against a server holding every request, the
// world never waits on the model — the asks go out in the background bounded
// by --llm-parallel, the waiting villagers keep their current action and
// record nothing, and when the replies land they are applied at the tick they
// arrive (GOAL outcome 5 + "Model requests").
func TestParallelBackgroundedAsks(t *testing.T) {
	f := newM5Fake(t, 0, true) // blocking: requests stay open until unblocked
	tracker := newAskTracker()
	c := llm.NewHTTP(f.srv.URL+"/v1", "fake")
	c.Parallel = 2
	w := sim.NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	b := newAsyncBrain(c, tracker)
	w.SetBrain(b)

	w.Tick() // the spawn event asks all ten; every ask is backgrounded
	// Exactly --llm-parallel requests may be open: wait for the two that got
	// through the gate, then prove no third ever arrives while they hold.
	deadline := time.Now().Add(3 * time.Second)
	for atomic.LoadInt32(&f.n) < 2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := atomic.LoadInt32(&f.n); n != 2 {
		t.Fatalf("want exactly 2 open requests (the --llm-parallel bound), server saw %d", n)
	}
	if evs := w.Feed(); len(evs) != 0 {
		t.Fatalf("a waiting villager records nothing, feed: %+v", evs)
	}
	for _, v := range w.Villagers() {
		if v.Action != "idle" {
			t.Fatalf("waiter %s must keep its current action, got %q", v.Name, v.Action)
		}
		if !tracker.waiting(v.Name) {
			t.Fatalf("waiter %s must show thinking while its ask is in flight", v.Name)
		}
	}

	f.unblock() // the replies land; the gate lets the rest through
	// Poll on real progress (a drain loop runs faster than the localhost
	// round-trips): all ten asks reach the server, then all ten spawn
	// decisions are applied — both within milliseconds, capped at 3 s.
	deadline = time.Now().Add(3 * time.Second)
	for atomic.LoadInt32(&f.n) < 10 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	for w.SourceCounts()["model"] < 10 && time.Now().Before(deadline) {
		w.Tick()
		time.Sleep(2 * time.Millisecond)
	}
	if n := atomic.LoadInt32(&f.n); n < 10 {
		t.Fatalf("all ten asks must reach the model, server saw %d", n)
	}
	if m := atomic.LoadInt32(&f.max); m > 2 {
		t.Fatalf("more than 2 requests open at once: %d", m)
	}
	sc := w.SourceCounts()
	if sc["model"] < 10 || sc["stub"] != 0 || sc["fallback"] != 0 {
		t.Fatalf("every decision must come from the model: %v", sc)
	}
	// The waiting state cleared: the world keeps deciding — the hunger-70 /
	// 06:00 re-ask cycles add decisions within milliseconds; poll for the
	// growth (a villager stranded in `waiting` would never add any).
	deadline = time.Now().Add(3 * time.Second)
	for w.SourceCounts()["model"] <= sc["model"] && time.Now().Before(deadline) {
		w.Tick()
		time.Sleep(time.Millisecond)
	}
	if w.SourceCounts()["model"] <= sc["model"] {
		t.Fatal("decisions stopped flowing — a villager may be stranded waiting")
	}
}

// TestParallel600TicksMostFromModel: over 600 ticks against the fake model,
// most decisions come from the model (GOAL outcome 5), and the parallel bound
// holds throughout.
func TestParallel600TicksMostFromModel(t *testing.T) {
	f := newM5Fake(t, 0, false)
	tracker := newAskTracker()
	c := llm.NewHTTP(f.srv.URL+"/v1", "fake")
	c.Parallel = 2
	w := sim.NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	b := newAsyncBrain(c, tracker)
	w.SetBrain(b)
	for i := 0; i < 600; i++ {
		w.Tick()
	}
	drain(t, w, 60) // let the last in-flight replies land and be applied
	if m := atomic.LoadInt32(&f.max); m > 2 {
		t.Fatalf("more than 2 requests open at once over 600 ticks: %d", m)
	}
	sc := w.SourceCounts()
	total := sc["model"] + sc["stub"] + sc["fallback"]
	if sc["model"]*2 <= total {
		t.Fatalf("most decisions must come from the model over 600 ticks: %v", sc)
	}
}

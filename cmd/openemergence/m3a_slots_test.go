package main

// M3a (GOAL outcome 3 + "Model server"): `serve` with a model URL asks the
// server's slots at GET /props (field total_slots on the server root, not
// under /v1), prints `model server: 8 slots`, and never has more requests
// open than the server has slots. The fake is an in-process httptest server;
// never a real model.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

type slotsFake struct {
	srv        *httptest.Server
	mu         sync.Mutex
	propsPath  []string
	cur, max   int32
	n          int32
	replyDelay time.Duration
}

func newSlotsFake(t *testing.T, totalSlots int, replyDelay time.Duration) *slotsFake {
	t.Helper()
	f := &slotsFake{replyDelay: replyDelay}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			f.mu.Lock()
			f.propsPath = append(f.propsPath, r.URL.Path)
			f.mu.Unlock()
			if r.URL.Path != "/props" {
				http.NotFound(w, r)
				return
			}
			out, _ := json.Marshal(map[string]any{"total_slots": totalSlots})
			w.Header().Set("Content-Type", "application/json")
			w.Write(out)
			return
		}
		atomic.AddInt32(&f.n, 1)
		c := atomic.AddInt32(&f.cur, 1)
		for {
			m := atomic.LoadInt32(&f.max)
			if c <= m || atomic.CompareAndSwapInt32(&f.max, m, c) {
				break
			}
		}
		if f.replyDelay > 0 {
			time.Sleep(f.replyDelay)
		}
		atomic.AddInt32(&f.cur, -1)
		out, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{
			"message": map[string]any{"content": `{"action":"idle","target":"","say":"","reason":"model said so"}`},
		}}})
		w.Header().Set("Content-Type", "application/json")
		w.Write(out)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

// TestSlotsLine: serve's model wiring asks GET /props on the server root and
// gets the slot count, prints `model server: 8 slots`, and the HTTP client
// never lets more than 8 requests open at once (GOAL outcome 3).
func TestSlotsLine(t *testing.T) {
	f := newSlotsFake(t, 8, 100*time.Millisecond)
	base := f.srv.URL + "/v1"
	c := llm.NewHTTP(base, "fake")
	c.Timeout = 5 * time.Second

	line := wireModelSlots(c, base, 0, 2*time.Second)
	if line != "model server: 8 slots" {
		t.Fatalf("startup line: got %q, want %q", line, "model server: 8 slots")
	}
	if c.Parallel != 8 {
		t.Fatalf("request bound: got %d, want 8 (the server's total_slots)", c.Parallel)
	}
	f.mu.Lock()
	paths := append([]string(nil), f.propsPath...)
	f.mu.Unlock()
	if len(paths) == 0 || paths[0] != "/props" {
		t.Fatalf("must ask GET /props on the server root (not under /v1), got %v", paths)
	}

	// Twelve asks against an 8-slot server: exactly 8 open at the peak and
	// never more (GOAL outcome 3).
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.Decide(sim.VillagerView{Name: "Mira"}); err != nil {
				t.Errorf("Decide: %v", err)
			}
		}()
	}
	wg.Wait()
	if got := atomic.LoadInt32(&f.max); got != 8 {
		t.Fatalf("server saw %d requests open at once, want 8 (the server's slots)", got)
	}
}

package main

// M3b (GOAL outcome 3+4): against a fake OpenAI-compatible server with no
// GET /props, serve prints `model server: slot count unknown, using 2`,
// uses 2 slots (never more than 2 requests open at once), and every request
// still carries max_tokens 300/600 and chat_template_kwargs
// {"enable_thinking": false}. In-process httptest fake; never a real model.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestNoPropsSlots(t *testing.T) {
	var propsHits, n int32
	var maxOpen, cur int32
	var mu sync.Mutex
	var bad []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			atomic.AddInt32(&propsHits, 1)
			http.NotFound(w, r)
			return
		}
		var req struct {
			MaxTokens int            `json:"max_tokens"`
			Kwargs    map[string]any `json:"chat_template_kwargs"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		et, hasET := req.Kwargs["enable_thinking"].(bool)
		if (req.MaxTokens != llm.DecisionMaxTokens && req.MaxTokens != llm.PlanMaxTokens) || !hasET || et {
			mu.Lock()
			bad = append(bad, fmt.Sprintf("max_tokens=%d kwargs=%v", req.MaxTokens, req.Kwargs))
			mu.Unlock()
		}
		atomic.AddInt32(&n, 1)
		c := atomic.AddInt32(&cur, 1)
		for {
			m := atomic.LoadInt32(&maxOpen)
			if c <= m || atomic.CompareAndSwapInt32(&maxOpen, m, c) {
				break
			}
		}
		time.Sleep(50 * time.Millisecond)
		atomic.AddInt32(&cur, -1)
		out, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{
			"message": map[string]any{"content": `{"action":"idle","target":"","say":"","reason":"model said so"}`},
		}}})
		w.Header().Set("Content-Type", "application/json")
		w.Write(out)
	}))
	t.Cleanup(srv.Close)

	base := srv.URL + "/v1"
	c := llm.NewHTTP(base, "fake")
	c.Timeout = 5 * time.Second
	line := wireModelSlots(c, base, 0, 2*time.Second)
	if line != "model server: slot count unknown, using 2" {
		t.Fatalf("startup line: got %q, want %q", line, "model server: slot count unknown, using 2")
	}
	if c.Parallel != 2 {
		t.Fatalf("request bound: got %d, want 2", c.Parallel)
	}
	if atomic.LoadInt32(&propsHits) == 0 {
		t.Fatalf("must have asked GET /props on the server root")
	}

	// Six concurrent asks: the no-/props default of 2 bounds them.
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.Decide(sim.VillagerView{Name: "Mira"}); err != nil {
				t.Errorf("Decide: %v", err)
			}
		}()
	}
	wg.Wait()
	if got := atomic.LoadInt32(&maxOpen); got != 2 {
		t.Fatalf("server saw %d requests open at once, want 2 (the no-/props default)", got)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(bad) > 0 {
		t.Fatalf("request fields wrong: %v", bad)
	}
}

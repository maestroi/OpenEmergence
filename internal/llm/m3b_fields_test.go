package llm

// M3b (GOAL outcomes 3+4, "Model server"): every request carries
// max_tokens (300 for a decision, 600 for a day plan) and
// chat_template_kwargs {"enable_thinking": false} unless Think is on;
// servers ignoring either still answer; an HTTP 503 counts as "no free
// slot" (not a failed model). The fake is an in-process httptest server;
// never a real model.

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"openemergence/internal/sim"
)

type fieldsFake struct {
	srv       *httptest.Server
	mu        sync.Mutex
	status    int // reply status for chat completions (default 200)
	reqs      []map[string]any
	ignoreAll bool // answer even with no kwargs/max_tokens support
}

func newFieldsFake(t *testing.T) *fieldsFake {
	t.Helper()
	f := &fieldsFake{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		f.mu.Lock()
		f.reqs = append(f.reqs, req)
		status := f.status
		f.mu.Unlock()
		if status == 0 {
			status = http.StatusOK
		}
		if status != http.StatusOK {
			w.WriteHeader(status)
			return
		}
		content := `{"action":"idle","target":"","say":"","reason":"model said so"}`
		if toks, ok := req["max_tokens"].(float64); ok && toks == PlanMaxTokens {
			content = `{"goal":"stock up berries for Ana","steps":[` +
				`{"action":"gather","target":"bush 31,18","why":"berries"},` +
				`{"action":"eat","target":"","why":"hungry"},` +
				`{"action":"move_to","target":"30,30","why":"home"}]}`
		}
		out, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{
			"message": map[string]any{"content": content},
		}}})
		w.Header().Set("Content-Type", "application/json")
		w.Write(out)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fieldsFake) snapshot() []map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]map[string]any(nil), f.reqs...)
}

func TestRequestFields(t *testing.T) {
	f := newFieldsFake(t)
	v := sim.VillagerView{Name: "Mira"}

	// Default: thinking off, decision max_tokens 300.
	c := NewHTTP(f.srv.URL+"/v1", "fake")
	c.Timeout = 5 * time.Second
	d, err := c.Decide(v)
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if d.Source != "model" {
		t.Fatalf("a server ignoring the fields must still answer: source %q", d.Source)
	}
	// Day plan: max_tokens 600.
	if _, err := c.Plan(v); err != nil {
		t.Fatalf("Plan: %v", err)
	}
	reqs := f.snapshot()
	if len(reqs) != 2 {
		t.Fatalf("requests: got %d, want 2 (decision + plan)", len(reqs))
	}
	for i, want := range []float64{DecisionMaxTokens, PlanMaxTokens} {
		r := reqs[i]
		if r["max_tokens"] != want {
			t.Errorf("request %d max_tokens: got %v, want %v", i, r["max_tokens"], want)
		}
		kw, ok := r["chat_template_kwargs"].(map[string]any)
		if !ok {
			t.Fatalf("request %d lacks chat_template_kwargs: %v", i, r)
		}
		if et, ok := kw["enable_thinking"].(bool); !ok || et {
			t.Errorf("request %d enable_thinking: got %v, want false", i, kw["enable_thinking"])
		}
	}

	// --llm-think on: requests do not ask for thinking off.
	on := NewHTTP(f.srv.URL+"/v1", "fake")
	on.Timeout = 5 * time.Second
	on.Think = true
	if _, err := on.Decide(v); err != nil {
		t.Fatalf("Decide (think on): %v", err)
	}
	reqs = f.snapshot()
	last := reqs[len(reqs)-1]
	if kw, ok := last["chat_template_kwargs"].(map[string]any); ok {
		if et, ok := kw["enable_thinking"].(bool); ok && !et {
			t.Errorf("--llm-think on sent enable_thinking false: %v", last["chat_template_kwargs"])
		}
	}
	if last["max_tokens"] != float64(DecisionMaxTokens) {
		t.Errorf("think on decision max_tokens: got %v, want %v", last["max_tokens"], DecisionMaxTokens)
	}

	// HTTP 503: no free slot, not a failed model.
	f.mu.Lock()
	f.status = http.StatusServiceUnavailable
	f.mu.Unlock()
	if _, err := c.Decide(v); err != nil {
		t.Fatalf("Decide (503): %v", err)
	}
	if got := atomic.LoadInt64(&c.noSlot); got != 1 {
		t.Errorf("503 count: got %d, want 1 (counts as no free slot)", got)
	}
	if _, err := c.chat("s", "u", DecisionMaxTokens, true); !errors.Is(err, ErrNoFreeSlot) {
		t.Errorf("503 error: got %v, want ErrNoFreeSlot", err)
	}
	if got := c.NoSlotCount(); got != 2 {
		t.Errorf("NoSlotCount after a second 503: got %d, want 2", got)
	}
	// The 503 decision is the fallback, with "no free slot" in its reason
	// and never "model failed".
	d503, _ := c.Decide(v)
	if d503.Source != "fallback" {
		t.Errorf("503 decision source: got %q, want fallback", d503.Source)
	}
	if !contains(d503.Reason, "no free slot") || contains(d503.Reason, "model failed") {
		t.Errorf("503 reason must say no free slot, not model failed: %q", d503.Reason)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

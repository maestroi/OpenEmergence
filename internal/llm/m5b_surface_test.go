package llm

// M5b (GOAL.md "Model requests" + "Facts about the target"): requests send
// `response_format: {"type": "json_object"}` — measured on 2026-12-19 against
// an OpenAI-compatible server running Qwen 35B, which ignored goal 1's
// json_schema form and answered in prose (GOAL.md L46; checks/M5.sh asserts
// the same exact value) — and the reply's fields and allowed actions are
// described in the system message. Thinking models put their reasoning in
// `reasoning_content`; only `content` is parsed. A prose reply counts as a
// failed reply and triggers the fallback (GOAL outcome 5). Expected values
// come from GOAL.md and the M5 yardstick, never from this code.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// TestJsonObjectResponseFormat pins the request's response_format to the
// measured reference behaviour: exactly {"type": "json_object"}.
func TestJsonObjectResponseFormat(t *testing.T) {
	content := `{"action":"idle","target":"","say":"","reason":"model said so"}`
	srv, last := fakeOpenAI(t, http.StatusOK, content)
	got, err := NewHTTP(srv.URL+"/v1", "fake-model").Decide(testView())
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if got.Action != "idle" || got.Source != "model" {
		t.Fatalf("reply not applied: %+v", got)
	}
	_, body := last()
	var req map[string]any
	if err := json.Unmarshal([]byte(body), &req); err != nil {
		t.Fatalf("request body not JSON: %v", err)
	}
	rf, _ := req["response_format"].(map[string]any)
	if !reflect.DeepEqual(rf, map[string]any{"type": "json_object"}) {
		t.Fatalf("response_format: want {\"type\":\"json_object\"} (GOAL.md L46), got %v", rf)
	}
	// GOAL.md L46: the reply's fields and the allowed actions are described
	// in the system message (json_object constrains the shape, not the fields).
	msgs, _ := req["messages"].([]any)
	sys, _ := msgs[0].(map[string]any)
	sc, _ := sys["content"].(string)
	for _, want := range []string{"action", "target", "say", "reason"} {
		if !strings.Contains(sc, want) {
			t.Errorf("system message must describe the reply field %q: %q", want, sc)
		}
	}
}

// TestReasoningContentIgnored pins GOAL.md "Facts about the target": only
// `content` is parsed — a thinking model's `reasoning_content` neither
// replaces nor leaks into the decision.
func TestReasoningContentIgnored(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		env := map[string]any{"choices": []map[string]any{{"message": map[string]any{
			"content":           `{"action":"eat","target":"","say":"yum","reason":"berry time"}`,
			"reasoning_content": "Let me think step by step. Hunger is 80, so the villager should eat first and talk later.",
		}}}}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(env)
	}))
	t.Cleanup(srv.Close)
	got, err := NewHTTP(srv.URL+"/v1", "fake-model").Decide(testView())
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if got.Action != "eat" || got.Reason != "berry time" {
		t.Fatalf("only content is parsed: %+v", got)
	}
	if strings.Contains(got.Reason, "think") || strings.Contains(got.Reason, "Hunger") {
		t.Errorf("reasoning_content leaked into the decision: %q", got.Reason)
	}
}

// TestProseReplyCountsAsFailed pins GOAL outcome 5: a server that answers in
// prose instead of JSON counts as a failed reply and triggers the fallback.
// The prose is the one checks/M5.sh's prose fake answers.
func TestProseReplyCountsAsFailed(t *testing.T) {
	srv, _ := fakeOpenAI(t, http.StatusOK, "sure thing, I am idle")
	v := sim.VillagerView{Name: "Mira", Hunger: 20, Energy: 50, Carry: 3, Night: true}
	want := Fallback(v) // night → sleep
	if want.Action != "sleep" {
		t.Fatalf("test view must fall back to sleep, got %q", want.Action)
	}
	got, err := NewHTTP(srv.URL+"/v1", "fake-model").Decide(v)
	if err != nil {
		t.Fatalf("Decide never errors (GOAL.md L19): %v", err)
	}
	if got.Action != want.Action {
		t.Fatalf("prose reply must trigger the fallback: got %q, want %q", got.Action, want.Action)
	}
	if got.Source != "fallback" {
		t.Errorf("source: want fallback, got %q", got.Source)
	}
	if !strings.Contains(got.Reason, "fallback") {
		t.Errorf("the feed must say so: %q", got.Reason)
	}
}

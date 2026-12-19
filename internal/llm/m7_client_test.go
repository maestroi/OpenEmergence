package llm

// M7 (GOAL.md L11/L19/L28): the OpenAI chat-completions client, tested
// against httptest fake servers only — never a real model. Expected values
// come from GOAL.md: the reply JSON shape and the request shape (L28), the
// fallback rule (L29) and the eight allowed actions (L26).

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"openemergence/internal/sim"
)

// fakeOpenAI answers every POST with an OpenAI chat-completions envelope
// whose message content is `content` (status 200) and records the request.
func fakeOpenAI(t *testing.T, status int, content string) (*httptest.Server, func() (string, string)) {
	t.Helper()
	var mu sync.Mutex
	var path, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		path, body = r.URL.Path, string(b)
		mu.Unlock()
		if status != http.StatusOK {
			w.WriteHeader(status)
			return
		}
		resp := map[string]any{"choices": []map[string]any{{"message": map[string]string{"content": content}}}}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(srv.Close)
	return srv, func() (string, string) {
		mu.Lock()
		defer mu.Unlock()
		return path, body
	}
}

func testView() sim.VillagerView {
	return sim.VillagerView{
		Name: "Mira", Personality: "loves berries", Hunger: 80, Energy: 50, Health: 90,
		Carry: 3, Night: false, Time: "14:30", TileUnder: "grass",
		AdjacentTiles: []string{"tree", "grass", "water", "grass"},
		AdjacentName:  "Tomas",
		Recent:        []sim.RecentDecision{{Tick: 10, Action: "gather", Reason: "hungry"}},
	}
}

// TestM7ClientRequestShapeAndReply pins the request (GOAL.md L28 +
// REFERENCES.md: chat completions with model, system+user messages,
// response_format) and the reply application ({"action","target","say",
// "reason"} applied as-is when the action is allowed).
func TestM7ClientRequestShapeAndReply(t *testing.T) {
	content := `{"action":"eat","target":"","say":"yum","reason":"berry time"}`
	srv, last := fakeOpenAI(t, http.StatusOK, content)
	got, err := NewHTTP(srv.URL+"/v1", "fake-model").Decide(testView())
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if got.Action != "eat" || got.Say != "yum" || got.Reason != "berry time" {
		t.Fatalf("reply not applied: %+v", got)
	}
	path, body := last()
	if path != "/v1/chat/completions" {
		t.Errorf("path: want /v1/chat/completions, got %q", path)
	}
	var req map[string]any
	if err := json.Unmarshal([]byte(body), &req); err != nil {
		t.Fatalf("request body not JSON: %v", err)
	}
	if req["model"] != "fake-model" {
		t.Errorf("model: want fake-model, got %v", req["model"])
	}
	msgs, _ := req["messages"].([]any)
	if len(msgs) != 2 {
		t.Fatalf("messages: want 2, got %v", req["messages"])
	}
	sys, _ := msgs[0].(map[string]any)
	usr, _ := msgs[1].(map[string]any)
	if sys["role"] != "system" || usr["role"] != "user" {
		t.Fatalf("roles: want system+user, got %v+%v", sys["role"], usr["role"])
	}
	sc, _ := sys["content"].(string)
	if !strings.Contains(sc, "world") && !strings.Contains(sc, "rules") {
		t.Errorf("system message carries no world rules: %q", sc)
	}
	for _, a := range sim.ActionNames {
		if !strings.Contains(sc, a) {
			t.Errorf("system message lacks allowed action %q", a)
		}
	}
	uc, _ := usr["content"].(string)
	for _, want := range []string{"Mira", "loves berries", "Hunger: 80", "energy: 50", "health: 90", "Carry: 3", "14:30", "tree", "Tomas", "gather", "hungry"} {
		if !strings.Contains(uc, want) {
			t.Errorf("user message lacks %q: %q", want, uc)
		}
	}
	rf, _ := req["response_format"].(map[string]any)
	if rf == nil || rf["type"] != "json_schema" {
		t.Fatalf("response_format: want json_schema, got %v", req["response_format"])
	}
	js, _ := rf["json_schema"].(map[string]any)
	schema, _ := js["schema"].(map[string]any)
	props, _ := schema["properties"].(map[string]any)
	act, _ := props["action"].(map[string]any)
	enum, _ := act["enum"].([]any)
	if len(enum) != len(sim.ActionNames) {
		t.Errorf("schema action enum: want %d actions, got %v", len(sim.ActionNames), enum)
	}
}

// TestM7ClientBrokenRepliesFallBack pins GOAL.md L19/L28/L29: invalid JSON
// and a disallowed action count as failures and answer the fallback, with
// the feed saying so ("fallback" in the reason).
func TestM7ClientBrokenRepliesFallBack(t *testing.T) {
	v := sim.VillagerView{Name: "Mira", Hunger: 20, Energy: 50, Carry: 3, Night: true}
	want := Fallback(v) // night → sleep
	if want.Action != "sleep" {
		t.Fatalf("test view must fall back to sleep, got %q", want.Action)
	}
	cases := []struct{ name, content string }{
		{"disallowed action", `{"action":"dance","reason":"x"}`},
		{"invalid JSON", `not json at all`},
		{"empty action", `{"action":"","reason":"x"}`},
	}
	for _, c := range cases {
		srv, _ := fakeOpenAI(t, http.StatusOK, c.content)
		got, err := NewHTTP(srv.URL+"/v1", "m").Decide(v)
		if err != nil {
			t.Fatalf("%s: Decide must not error (the world never stops): %v", c.name, err)
		}
		if got.Action != want.Action || !strings.Contains(got.Reason, "fallback") {
			t.Errorf("%s: want fallback %q with 'fallback' in the reason, got %+v", c.name, want.Action, got)
		}
	}
}

// TestM7ClientUnreachableFallsBack: a server that is down triggers the
// fallback and the run keeps going (GOAL.md L11/L19).
func TestM7ClientUnreachableFallsBack(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	url := srv.URL
	srv.Close() // nothing listens on it anymore
	got, err := NewHTTP(url+"/v1", "m").Decide(sim.VillagerView{Night: true})
	if err != nil {
		t.Fatalf("Decide must not error on an unreachable server: %v", err)
	}
	if got.Action != "sleep" || !strings.Contains(got.Reason, "fallback") {
		t.Errorf("want sleep fallback with 'fallback' in the reason, got %+v", got)
	}
}

// TestM7ClientTimeoutFallsBack: a slow server triggers the fallback within
// the client timeout (GOAL.md L19 "times out").
func TestM7ClientTimeoutFallsBack(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(400 * time.Millisecond) // slower than the client's 150ms timeout
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	c := NewHTTP(srv.URL+"/v1", "m")
	c.Timeout = 150 * time.Millisecond
	start := time.Now()
	got, err := c.Decide(sim.VillagerView{Night: true})
	if err != nil {
		t.Fatalf("Decide must not error on a timeout: %v", err)
	}
	if got.Action != "sleep" || !strings.Contains(got.Reason, "fallback") {
		t.Errorf("want sleep fallback with 'fallback' in the reason, got %+v", got)
	}
	if el := time.Since(start); el > 2*time.Second {
		t.Errorf("timeout not applied: Decide took %v", el)
	}
}

package main

// M7 (GOAL.md L11/L12/L19): `run --llm URL --model NAME` against a fake
// OpenAI server, the safe fallback against a dead server, the panel carrying
// the model's reasons, and a save from a model run replaying without the
// model. httptest fakes only — never a real model.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// fakeModel answers every chat-completions POST with `content` as the
// message content (GOAL.md L28's reply shape).
func fakeModel(t *testing.T, content string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]any{"choices": []map[string]any{{"message": map[string]string{"content": content}}}}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// deadURL is a 127.0.0.1 URL nothing listens on (connection refused).
func deadURL(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	url := fmt.Sprintf("http://%s", l.Addr().String())
	l.Close()
	return url
}

// TestM7RunLLMFlag: run applies the model's replies (GOAL.md L12), the feed
// carries the model's stated reason (L19), the world ticks to the end, and a
// save from the model run replays without calling the model (outcome 4).
func TestM7RunLLMFlag(t *testing.T) {
	srv := fakeModel(t, `{"action":"idle","target":"","say":"hello","reason":"model said so"}`)
	save := filepath.Join(t.TempDir(), "m7-save.json")
	out, code := captureRun(t, "--seed", "1", "--ticks", "60", "--rules", oldWorldRules(t),
		"--llm", srv.URL+"/v1", "--model", "fake-model", "--save", save)
	if code != 0 {
		t.Fatalf("run against the fake model exited %d: %s", code, out)
	}
	if !strings.Contains(out, "model said so") {
		t.Errorf("feed lacks the model's reason:\n%s", out)
	}
	if !strings.Contains(out, "state: ") {
		t.Errorf("world did not tick to the end:\n%s", out)
	}
	var buf bytes.Buffer
	if rc := replay([]string{save}, &buf); rc != 0 {
		t.Fatalf("replay of the model run exited %d: %s", rc, buf.String())
	}
	if !strings.Contains(buf.String(), "replay ok") {
		t.Errorf("replay: %s", buf.String())
	}
}

// TestM7RunDeadServerFallsBack: an unreachable model server triggers the
// fallback, the feed says so, and the world never stops (GOAL.md L11/L19).
func TestM7RunDeadServerFallsBack(t *testing.T) {
	out, code := captureRun(t, "--seed", "1", "--ticks", "60",
		"--llm", deadURL(t)+"/v1", "--model", "fake-model")
	if code != 0 {
		t.Fatalf("run against a dead model exited %d: %s", code, out)
	}
	if !strings.Contains(out, "fallback") {
		t.Errorf("feed does not report the fallback:\n%s", out)
	}
	if !strings.Contains(out, "state: ") {
		t.Errorf("world did not tick to the end:\n%s", out)
	}
}

// TestM7PanelCarriesModelReason: the selected-villager panel's last[]
// decisions carry the model's stated reason (GOAL.md L8/L19) — /api/state's
// last[] is what the page renders.
func TestM7PanelCarriesModelReason(t *testing.T) {
	srv := fakeModel(t, `{"action":"idle","target":"","say":"hello","reason":"model said so"}`)
	w := sim.NewWorld(1)
	pinOldWorld(t, w) // T3a: the panel golden measures the ask-driven world (the rules-less world lives by thriving)
	w.SetBrain(llm.NewHTTP(srv.URL+"/v1", "fake-model"))
	stepRun(w, 5, -1, nil)
	rec := httptest.NewRecorder()
	newHandler(w).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))
	var st struct {
		Villagers []struct {
			Last []struct {
				Action string `json:"action"`
				Reason string `json:"reason"`
			} `json:"last"`
		} `json:"villagers"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, v := range st.Villagers {
		for _, d := range v.Last {
			if d.Reason == "model said so" {
				found = true
			}
		}
	}
	if !found {
		t.Error("panel last[] lacks the model's stated reason")
	}
}

// TestM7NewBrainWiring pins the --llm/--model wiring (GOAL.md L11): stub is
// the default stand-in, an http(s) URL is the chat-completions client, and a
// URL without --model or an unknown spec is an error.
func TestM7NewBrainWiring(t *testing.T) {
	if _, err := newBrain("stub", "", 1); err != nil {
		t.Errorf("stub: %v", err)
	}
	b, err := newBrain("http://x/v1", "m", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := b.(*llm.HTTPClient); !ok {
		t.Errorf("want *llm.HTTPClient for an http --llm, got %T", b)
	}
	if _, err := newBrain("http://x/v1", "", 1); err == nil {
		t.Error("an http --llm without --model must error")
	}
	if _, err := newBrain("gpt-4", "m", 1); err == nil {
		t.Error("an unknown --llm must error")
	}
}

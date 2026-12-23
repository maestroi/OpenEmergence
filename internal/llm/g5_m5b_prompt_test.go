package llm

// M5b (GOAL.md L10 "Brain"): the panel shows what the selected villager was
// told and answered — the HTTP client keeps the last prompt it sent and the
// last reply content it read. Expected values come from GOAL.md and the
// prompt's own documented shape ("Villager <name>"), never from this code's
// output.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

func TestG5M5bClientKeepsLastPromptAndAnswer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		_, _ = rw.Write([]byte(`{"choices":[{"message":{"content":"{\"action\":\"idle\",\"target\":\"\",\"say\":\"\",\"reason\":\"model said so\"}"}}]}`))
	}))
	t.Cleanup(srv.Close)
	c := NewHTTP(srv.URL+"/v1", "fake")
	v := sim.VillagerView{Name: "Mira", Personality: "brave", Hunger: 55, Energy: 60, Health: 100}
	d, err := c.Decide(v)
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if d.Action != "idle" || d.Source != "model" {
		t.Fatalf("decision: %+v", d)
	}
	if !strings.Contains(c.LastPrompt(), "Villager Mira") {
		t.Errorf("the prompt the villager was told is not kept: %q", c.LastPrompt())
	}
	if c.LastAnswer() == "" || !strings.Contains(c.LastAnswer(), "model said so") {
		t.Errorf("the reply the model answered is not kept: %q", c.LastAnswer())
	}
}

func TestG5M5bLastPromptSurvivesAFailedAnswer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		rw.WriteHeader(http.StatusInternalServerError) // the ask fails: the panel still shows what was told
	}))
	t.Cleanup(srv.Close)
	c := NewHTTP(srv.URL+"/v1", "fake")
	v := sim.VillagerView{Name: "Rosa", Personality: "calm", Hunger: 40}
	if _, err := c.Decide(v); err != nil {
		t.Fatalf("Decide must fall back, not error: %v", err)
	}
	if !strings.Contains(c.LastPrompt(), "Villager Rosa") {
		t.Errorf("a failed answer must still keep the prompt: %q", c.LastPrompt())
	}
	if c.LastAnswer() != "" {
		t.Errorf("a failed answer keeps no answer: %q", c.LastAnswer())
	}
}

package main

// M2a (PLAN: plans reach the page; GOAL "How a person uses it" + "Day
// plan"): /api/state carries each villager's plan (goal/steps/current), the
// feed shows morning plan asks (marked (model) when the model answered) and
// (routine) marks, the selected villager's panel shows today's plan with the
// current step marked, and with no model the model panel says stub. The
// fake OpenAI server is in-process (httptest) and never a real model; the
// expected shapes come from GOAL.md (goal + 3-6 steps of action/target/why,
// target forms [31, 18] and {"x": 31, "y": 18}, invalid plan -> decision ->
// fallback).

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

type planSurfaceState struct {
	Feed  []string `json:"feed"`
	Model struct {
		Mode       string         `json:"mode"`
		Open       int            `json:"open"`
		Waiting    int            `json:"waiting"`
		AvgReplyMS float64        `json:"avg_reply_ms"`
		Shares     map[string]int `json:"shares"`
	} `json:"model"`
	Villagers []struct {
		Name string `json:"name"`
		Plan *struct {
			Goal    string `json:"goal"`
			Current int    `json:"current"`
			Steps   []struct {
				Action string `json:"action"`
				Target string `json:"target"`
				Why    string `json:"why"`
			} `json:"steps"`
		} `json:"plan"`
	} `json:"villagers"`
}

func fetchPlanSurface(t *testing.T, url string) planSurfaceState {
	t.Helper()
	resp, err := http.Get(url + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var st planSurfaceState
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		t.Fatal(err)
	}
	return st
}

// planRequest is one request the fake OpenAI server received.
type planRequest struct {
	maxTokens float64
	hasMax    bool
	content   string
}

// planFake is a fake OpenAI-compatible server: it answers a plan request
// (max_tokens 600) with the configured plan content and a decision request
// otherwise. planJSON is the content for plan asks; decisionJSON for
// decisions; empty string means an invalid reply.
type planFake struct {
	srv          *httptest.Server
	mu           sync.Mutex
	planJSON     string
	decisionJSON string
	reqs         []planRequest
}

func newPlanFake(t *testing.T, planJSON, decisionJSON string) *planFake {
	t.Helper()
	f := &planFake{planJSON: planJSON, decisionJSON: decisionJSON}
	f.srv = httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			MaxTokens *float64 `json:"max_tokens"`
			Messages  []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.Unmarshal(body, &req)
		rec := planRequest{content: string(body)}
		if req.MaxTokens != nil {
			rec.hasMax, rec.maxTokens = true, *req.MaxTokens
		}
		f.mu.Lock()
		f.reqs = append(f.reqs, rec)
		content := f.decisionJSON
		if req.MaxTokens != nil && *req.MaxTokens == 600 {
			content = f.planJSON
		}
		f.mu.Unlock()
		out, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{
			"message": map[string]any{"content": content},
		}}})
		rw.Header().Set("Content-Type", "application/json")
		rw.Write(out)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *planFake) requests() []planRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]planRequest(nil), f.reqs...)
}

const fakeModelPlan = `{"goal":"stock up berries for Ana","steps":[` +
	`{"action":"move_to","target":[31,18],"why":"walk to the field"},` +
	`{"action":"move_to","target":{"x":32,"y":19},"why":"walk the field row"},` +
	`{"action":"gather","target":"bush 31,18","why":"stock up berries"},` +
	`{"action":"talk","target":"Mira","why":"say hello"}]}`

func TestPlanSurface(t *testing.T) {
	t.Run("stub state, feed and page plan panel", func(t *testing.T) {
		w := sim.NewWorld(1)
		w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
		w.SetBrain(llm.NewStub(1))
		srv := httptest.NewServer(newHandler(w))
		defer srv.Close()

		// Run to the morning re-plan (06:00 = tick 36) and then until a
		// routine event has been produced (the (routine) mark on the feed).
		for i := 0; i < 40; i++ {
			w.Tick()
		}
		st := fetchPlanSurface(t, srv.URL)
		if st.Model.Mode != "stub" {
			t.Errorf("model panel mode with no model URL: got %q, want stub", st.Model.Mode)
		}
		if len(st.Villagers) != 20 {
			t.Fatalf("want 20 villagers, got %d", len(st.Villagers))
		}
		running := 0
		for _, v := range st.Villagers {
			if v.Plan == nil {
				t.Fatalf("villager %s lacks plan:{goal,steps,current}", v.Name)
			}
			p := v.Plan
			if p.Current < -1 || p.Current >= len(p.Steps) {
				t.Errorf("%s: plan.current %d out of range for %d steps", v.Name, p.Current, len(p.Steps))
			}
			if len(p.Steps) == 0 {
				continue
			}
			if p.Goal == "" {
				t.Errorf("%s: plan has steps but no goal", v.Name)
			}
			if len(p.Steps) < sim.PlanStepsMin || len(p.Steps) > sim.PlanStepsMax {
				t.Errorf("%s: plan must have 3-6 steps, got %d", v.Name, len(p.Steps))
			}
			for _, s := range p.Steps {
				allowed := false
				for _, a := range sim.ActionNames {
					if a == s.Action {
						allowed = true
					}
				}
				if !allowed {
					t.Errorf("%s: plan step action %q is not allowed", v.Name, s.Action)
				}
				if s.Why == "" {
					t.Errorf("%s: plan step %s lacks why", v.Name, s.Action)
				}
			}
			if p.Current >= 0 {
				running++
			}
		}
		if running == 0 {
			t.Error("no villager is running a plan step after the morning plan (current >= 0)")
		}
		feed := strings.Join(st.Feed, "\n")
		if !strings.Contains(feed, "plans: ") {
			t.Errorf("feed lacks a morning plans line:\n%s", feed)
		}
		hasRoutine := false
		for i := 0; i < 400 && !hasRoutine; i++ {
			for _, ev := range w.Tick() {
				if ev.Source == "routine" {
					hasRoutine = true
				}
			}
		}
		if !hasRoutine {
			t.Fatal("no routine event in 400 stub ticks")
		}
		st = fetchPlanSurface(t, srv.URL)
		if !strings.Contains(strings.Join(st.Feed, "\n"), "(routine)") {
			t.Errorf("/api/state feed lacks a (routine) mark:\n%s", strings.Join(st.Feed, "\n"))
		}

		// Page: the selected villager's panel shows the plan with the current
		// step marked, and the model panel says stub (tools/oe-mapshot runs
		// the real web/app.js headlessly).
		node, err := exec.LookPath("node")
		if err != nil {
			t.Skip("node not available; the headless panel drive needs it")
		}
		statePath := filepath.Join(t.TempDir(), "state.json")
		b, err := json.Marshal(map[string]any{
			"tick": 500, "day": 3, "time": "14:20", "rain": false,
			"tiles": make([]int, 4096), "bushes": []any{}, "field": []any{},
			"model": map[string]any{"mode": "stub", "open": 0, "waiting": 0, "avg_reply_ms": 0,
				"shares": map[string]any{"model": 0, "routine": 0, "fallback": 0}},
			"villagers": []any{map[string]any{
				"id": 0, "name": "Mira", "x": 10, "y": 10,
				"hunger": 50, "energy": 60, "health": 100, "carry": 3,
				"action": "harvest", "thinking": false,
				"last": []any{}, "memories": []any{}, "relations": []any{},
				"plan": map[string]any{"goal": "stock up berries for Ana", "current": 1, "steps": []any{
					map[string]any{"action": "move_to", "target": "field", "why": "walk to the field"},
					map[string]any{"action": "harvest", "target": "field", "why": "harvest ripe crops"},
					map[string]any{"action": "gather", "target": "31,18", "why": "stock up berries"},
				}},
			}},
			"feed": []any{"Mira plans: stock up berries for Ana (model)", "Mira: eat (hunger above 70 with food carried) (routine)"},
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(statePath, b, 0o644); err != nil {
			t.Fatal(err)
		}
		root := filepath.Join("..", "..")
		out, err := exec.Command(node, filepath.Join(root, "tools", "oe-mapshot"),
			filepath.Join(root, "web", "app.js"), statePath, "--tap", "84", "84").CombinedOutput()
		if err != nil {
			t.Fatalf("oe-mapshot: %v\n%s", err, out)
		}
		var sum struct {
			Texts map[string]string `json:"texts"`
		}
		if err := json.Unmarshal(out, &sum); err != nil {
			t.Fatalf("bad oe-mapshot output %q: %v", out, err)
		}
		sel := sum.Texts["person-plan-details"]
		if !strings.Contains(sel, "stock up berries for Ana") {
			t.Errorf("selected panel must show the plan's goal line: got %q", sel)
		}
		if !strings.Contains(sel, "Current step · 2. harvest field") {
			t.Errorf("selected panel must mark the current step (step 2, harvest): got %q", sel)
		}
		if !strings.Contains(sel, "1. walk to the field") || strings.Count(sel, "Current step · ") != 1 {
			t.Errorf("selected panel must mark only the current step: got %q", sel)
		}
		if !strings.Contains(sel, "3. gather 31,18") {
			t.Errorf("selected panel must list every step: got %q", sel)
		}
		if m := strings.TrimSpace(sum.Texts["model-stub"]); m != "stub" {
			t.Errorf("model panel with no model URL must say stub: got %q", m)
		}
	})

	t.Run("model plan parses, reaches /api/state and the feed (model)", func(t *testing.T) {
		f := newPlanFake(t, fakeModelPlan,
			`{"action":"idle","target":"","say":"","reason":"model said so"}`)
		tracker := newAskTracker()
		c := llm.NewHTTP(f.srv.URL+"/v1", "fake")
		c.Parallel = 2
		tracker.setModel()
		b := newAsyncBrain(c, tracker)
		w := sim.NewWorld(1)
		w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
		w.SetBrain(b)
		// The plan ask runs in the background like a decision; tick until
		// the model's plan has landed and been recorded.
		deadline := time.Now().Add(3 * time.Second)
		got := false
		for !got && time.Now().Before(deadline) {
			w.Tick()
			for i := range w.Villagers() {
				if p, cur := w.Plan(i); p.Goal == "stock up berries for Ana" && cur >= 0 {
					got = true
				}
			}
			time.Sleep(2 * time.Millisecond)
		}
		if !got {
			t.Fatal("the model's plan never reached the world (Plan ask not wired for serve)")
		}
		srv := httptest.NewServer(newHandlerLocked(w, nil, &paceCtrl{speed: 1}, "", tracker))
		defer srv.Close()
		st := fetchPlanSurface(t, srv.URL)
		if st.Model.Mode != "model" {
			t.Errorf("model panel mode with a model URL: got %q, want model", st.Model.Mode)
		}
		var plan *struct {
			Goal    string `json:"goal"`
			Current int    `json:"current"`
			Steps   []struct {
				Action string `json:"action"`
				Target string `json:"target"`
				Why    string `json:"why"`
			} `json:"steps"`
		}
		who := ""
		for i := range st.Villagers {
			v := &st.Villagers[i]
			if v.Plan != nil && v.Plan.Goal == "stock up berries for Ana" {
				plan, who = v.Plan, v.Name
				break
			}
		}
		if plan == nil {
			t.Fatal("/api/state carries no villager with the model's plan")
		}
		if len(plan.Steps) != 4 {
			t.Fatalf("%s: plan must carry the model's 4 steps, got %d", who, len(plan.Steps))
		}
		// GOAL "What the model is told": the engine accepts a tile sent as
		// [31, 18] or {"x": 31, "y": 18} and targets as a name, place name
		// (bush 31,18) or "x,y" tile.
		wantTargets := []string{"31,18", "32,19", "bush 31,18", "Mira"}
		for i, want := range wantTargets {
			if plan.Steps[i].Target != want {
				t.Errorf("%s step %d target: got %q, want %q", who, i, plan.Steps[i].Target, want)
			}
			if plan.Steps[i].Action == "" || plan.Steps[i].Why == "" {
				t.Errorf("%s step %d lacks action/why: %+v", who, i, plan.Steps[i])
			}
		}
		if plan.Current < 0 || plan.Current >= len(plan.Steps) {
			t.Errorf("%s: plan.current %d out of range", who, plan.Current)
		}
		feed := strings.Join(st.Feed, "\n")
		if !strings.Contains(feed, "plans: stock up berries for Ana (model)") {
			t.Errorf("feed lacks the model's plan line `Mira plans: stock up berries for Ana (model)`:\n%s", feed)
		}
		// Every request carries max_tokens (300 decision / 600 plan) and
		// the plan prompt asks for the {"goal","steps"} JSON.
		reqs := f.requests()
		saw600, sawPrompt := false, false
		for _, r := range reqs {
			if !r.hasMax {
				t.Fatalf("a request carried no max_tokens: %s", r.content)
			}
			if r.maxTokens == 600 {
				saw600 = true
				if strings.Contains(r.content, "steps") && strings.Contains(r.content, "goal") {
					sawPrompt = true
				}
			} else if r.maxTokens != 300 {
				t.Errorf("unexpected max_tokens %v (want 300 decision / 600 plan)", r.maxTokens)
			}
		}
		if !saw600 {
			t.Error("no plan request (max_tokens 600) reached the model")
		}
		if !sawPrompt {
			t.Error("the plan prompt does not ask for the {\"goal\",\"steps\"} JSON reply")
		}

		// Headless run with the same fake: the model's plan goal prints on
		// the feed marked (model) (GOAL: `Mira plans: stock up berries for
		// Ana (model)`).
		out, code := captureRunDrain(t, "--seed", "1", "--ticks", "40", "--rules", oldWorldRules(t),
			"--llm", f.srv.URL+"/v1", "--model", "fake")
		if code != 0 {
			t.Fatalf("run with the fake model exited %d", code)
		}
		if !strings.Contains(out, "plans: stock up berries for Ana (model)") {
			t.Errorf("run feed lacks the model's plan line:\n%s", lastLines(out, 12))
		}
	})

	t.Run("invalid plan triggers a decision, and an invalid decision falls back", func(t *testing.T) {
		// Invalid plan, valid decision: the engine asks a decision instead.
		f := newPlanFake(t, `not json at all`,
			`{"action":"idle","target":"","say":"","reason":"model said so"}`)
		w := sim.NewWorld(1)
		w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
		w.SetBrain(llm.NewHTTP(f.srv.URL+"/v1", "fake"))
		w.Tick()
		feed := w.Feed()
		if len(feed) == 0 {
			t.Fatal("no feed events after an invalid plan")
		}
		sawDecision := false
		for _, ev := range feed {
			if ev.Action == "plans" {
				t.Errorf("an invalid plan must not be kept: %+v", ev)
			}
			if ev.Action == "idle" && ev.Source == "model" {
				sawDecision = true
			}
		}
		if !sawDecision {
			t.Errorf("an invalid plan must trigger a model decision instead: %+v", feed)
		}
		if sc := w.SourceCounts(); sc["fallback"] != 0 {
			t.Errorf("a valid decision after an invalid plan must not fall back: %v", sc)
		}
		sawPlanReq := false
		for _, r := range f.requests() {
			if !r.hasMax {
				t.Fatalf("a request carried no max_tokens: %s", r.content)
			}
			if r.maxTokens == 600 {
				sawPlanReq = true
			}
		}
		if !sawPlanReq {
			t.Error("no plan request (max_tokens 600) was sent before the invalid-plan decision")
		}

		// Invalid plan and invalid decision: the fallback.
		f2 := newPlanFake(t, `not json at all`, `not json at all`)
		w2 := sim.NewWorld(1)
		pinOldWorld(t, w2) // T3a: the fallback golden measures the ask-driven world
		w2.SetBrain(llm.NewHTTP(f2.srv.URL+"/v1", "fake"))
		w2.Tick()
		fb := false
		for _, ev := range w2.Feed() {
			if ev.Source == "fallback" {
				fb = true
			}
		}
		if !fb {
			t.Errorf("an invalid plan and decision must fall back: %+v", w2.Feed())
		}
		if sc := w2.SourceCounts(); sc["fallback"] == 0 {
			t.Errorf("fallback source not counted: %v", sc)
		}
	})
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return fmt.Sprintf("%s", strings.Join(lines, "\n"))
}

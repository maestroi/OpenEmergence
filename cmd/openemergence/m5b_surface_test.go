package main

// M5b (GOAL.md "How a person uses it" L10): the event feed marks where each
// decision came from — `Mira: eat — hunger 75, eating a berry (model)`,
// `(stub)`, or `(fallback: timeout)` — and while a villager waits for the
// model its panel says `thinking…`. Expected values come from GOAL.md and
// the fakes checks/M5.sh uses (the "model said so" decision, the prose
// "sure thing, I am idle"), never from this code's own output.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// ownPlansOffRules writes a rules file with only plans off.
func ownPlansOffRules(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "own-plans-off.json")
	if err := os.WriteFile(p, []byte(`{"rules":[{"name":"own_plans","value":0}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestSourceMarkFeedLines pins the three feed marks in both places the feed
// is shown — the headless run's lines and /api/state's feed[] entries.
func TestSourceMarkFeedLines(t *testing.T) {
	feedLines := func(out string) []string {
		var lines []string
		for _, l := range strings.Split(out, "\n") {
			if feedLine.MatchString(l) {
				lines = append(lines, l)
			}
		}
		return lines
	}
	stateFeed := func(t *testing.T, w *sim.World, tracker *askTracker) []string {
		t.Helper()
		srv := httptest.NewServer(newHandlerLocked(w, nil, &paceCtrl{speed: 1}, "", tracker))
		t.Cleanup(srv.Close)
		resp, err := http.Get(srv.URL + "/api/state")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var st struct {
			Feed []string `json:"feed"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
			t.Fatal(err)
		}
		return st.Feed
	}

	// (a) stub decisions carry (stub) — run output and /api/state alike.
	// Plans off: a plan's begin line is not a decision and carries no mark.
	out, code := captureRun(t, "--seed", "1", "--ticks", "40", "--rules", ownPlansOffRules(t))
	if code != 0 {
		t.Fatalf("run exited %d: %s", code, out)
	}
	lines := feedLines(out)
	if len(lines) == 0 {
		t.Fatal("the run printed no feed lines")
	}
	for _, l := range lines {
		if !strings.HasSuffix(l, " (stub)") && !strings.HasSuffix(l, " (routine)") {
			t.Errorf("stub decision unmarked in run output: %q", l)
		}
	}
	w := sim.NewWorld(1)
	w.SetRule("own_plans", 0)
	w.SetBrain(llm.NewStub(1))
	for i := 0; i < 40; i++ {
		w.Tick()
	}
	for _, e := range stateFeed(t, w, nil) {
		if strings.HasPrefix(e, "Spring of year 1 begins") { // nobody's decision
			continue
		}
		if !strings.HasSuffix(e, " (stub)") && !strings.HasSuffix(e, " (routine)") {
			t.Errorf("stub decision unmarked in /api/state: %q", e)
		}
	}

	// (b) model decisions carry (model) — the fake answers what checks/M5.sh's
	// slow fake answers once its 3 s reply lands.
	msrv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		_, _ = rw.Write([]byte(`{"choices":[{"message":{"content":"{\"action\":\"idle\",\"target\":\"\",\"say\":\"\",\"reason\":\"model said so\"}"}}]}`))
	}))
	t.Cleanup(msrv.Close)
	out, code = captureRun(t, "--seed", "1", "--ticks", "40", "--rules", oldWorldRules(t), "--llm", msrv.URL+"/v1", "--model", "fake")
	if code != 0 {
		t.Fatalf("run --llm exited %d: %s", code, out)
	}
	if len(feedLines(out)) == 0 {
		t.Fatal("the model run printed no feed lines")
	}
	for _, l := range feedLines(out) {
		if !strings.HasSuffix(l, " (model)") && !strings.HasSuffix(l, " (routine)") {
			t.Errorf("model decision unmarked in run output: %q", l)
		}
	}

	// (c) a reply that times out carries (fallback: timeout) — the client's
	// deadline beats a slow server (GOAL.md L10's `(fallback: timeout)`).
	tsrv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond) // fixed short sleep (LESSONS: never block on the request context)
		rw.Header().Set("Content-Type", "application/json")
		_, _ = rw.Write([]byte(`{"choices":[{"message":{"content":"idle"}}]}`))
	}))
	t.Cleanup(tsrv.Close)
	wf := sim.NewWorld(1)
	pinOldWorld(t, wf) // T3a: the timeout goldens measure the ask-driven world (the rules-less world lives by thriving)
	wf.SetBrain(&llm.HTTPClient{BaseURL: tsrv.URL + "/v1", Model: "fake", Timeout: 30 * time.Millisecond})
	evs := 0
	stepRun(wf, 1, -1, func(ev sim.Event) {
		evs++
		if ev.Source != "fallback" && ev.Source != "routine" {
			t.Errorf("timed-out decision source: want fallback, got %q", ev.Source)
		}
	})
	if evs == 0 {
		t.Fatal("the timed-out run produced no events")
	}
	for _, e := range stateFeed(t, wf, nil) {
		if !strings.HasSuffix(e, " (fallback: timeout)") && !strings.HasSuffix(e, " (routine)") {
			t.Errorf("timeout fallback unmarked in /api/state: %q", e)
		}
	}
}

// blockingBrain stands in for a slow model: Decide announces the villager it
// was asked for and then blocks until released — the request is in flight.
type blockingBrain struct {
	entered chan string
	release chan struct{}
}

func (b blockingBrain) Decide(v sim.VillagerView) (sim.Decision, error) {
	b.entered <- v.Name
	<-b.release
	return sim.Decision{Action: "idle", Reason: "model said so", Source: "model"}, nil
}

// TestThinkingPanelWhileWaiting pins GOAL.md L10: while a villager waits its
// model reply, /api/state says so for that villager alone and the panel
// renders `thinking…` (driven headlessly through the real web/app.js).
func TestThinkingPanelWhileWaiting(t *testing.T) {
	tracker := newAskTracker()
	release := make(chan struct{})
	w := sim.NewWorld(1)
	w.Rules().Set("shifts", 0)                         // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	entered := make(chan string, len(w.Villagers())+1) // every spawn ask announces, one send each
	w.SetBrain(trackedBrain(blockingBrain{entered: entered, release: release}, tracker))
	done := make(chan struct{})
	go func() { w.Tick(); close(done) }() // tick 1 spawns: every villager is asked; the first blocks
	name := <-entered
	if !tracker.waiting(name) {
		t.Fatalf("%s waits a reply but is not tracked", name)
	}
	think := 0
	for _, v := range stateOf(w, tracker).Villagers {
		if v.Thinking {
			think++
			if v.Name != name {
				t.Errorf("%s is not waiting but the state says thinking", v.Name)
			}
		}
	}
	if think != 1 {
		t.Fatalf("thinking villagers: %d, want 1 (only %s)", think, name)
	}
	close(release)
	<-done
	if tracker.waiting(name) {
		t.Fatal("the reply landed but the villager still waits")
	}
	for _, v := range stateOf(w, tracker).Villagers {
		if v.Thinking {
			t.Fatalf("%s still thinks after the reply landed", v.Name)
		}
	}

	// The panel: the real web/app.js renders `thinking…` for a waiting
	// villager (GOAL.md L10), tapped into selection through oe-mapshot.
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless panel drive needs it")
	}
	root := filepath.Join("..", "..")
	statePath := filepath.Join(t.TempDir(), "state.json")
	b, err := json.Marshal(map[string]any{
		"tick": 5, "day": 0, "time": "00:50",
		"tiles": make([]int, 4096), "bushes": []any{}, "rain": false,
		"field": []any{}, "feed": []any{},
		"villagers": []any{map[string]any{
			"id": 0, "name": "Mira", "x": 10, "y": 10,
			"hunger": 50, "energy": 60, "health": 100, "carry": 3,
			"action": "idle", "thinking": true,
			"last": []any{}, "memories": []any{}, "relations": []any{},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, b, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(node,
		filepath.Join(root, "tools", "oe-mapshot"),
		filepath.Join(root, "web", "app.js"), statePath,
		"--tap", "84", "84",
	).CombinedOutput()
	if err != nil {
		t.Fatalf("oe-mapshot: %v\n%s", err, out)
	}
	var sum struct {
		Texts map[string]string `json:"texts"`
	}
	if err := json.Unmarshal(out, &sum); err != nil {
		t.Fatalf("bad oe-mapshot output %q: %v", out, err)
	}
	if !strings.Contains(sum.Texts["sel"], "thinking…") {
		t.Errorf("the waiting villager's panel must say `thinking…`: got %q", sum.Texts["sel"])
	}
}

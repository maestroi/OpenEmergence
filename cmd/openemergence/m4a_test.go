package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// stateFeedLine matches every shape /api/state's feed[] carries: goal 2's
// "Name: action (reason)" decision lines plus M1a's two new shapes — the
// plan ask ("Mira plans: <goal>", GOAL.md L9) and the refused-step note
// ("Name: skipped <action> (reason)", GOAL "Day plan reply"). m2_metrics_test's
// feedLine stays the narrow one: the metrics invariant counts only decision
// lines, and these two carry no dayActions count.
var stateFeedLine = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9]*: [a-z_]+ \(.*\)|[A-Za-z][A-Za-z0-9]*: skipped [a-z_]+ \(.*\)|[A-Za-z][A-Za-z0-9]* plans: .+\(.+\))$`)

// m4aState decodes GET /api/state into the shapes M4a pins. (The feed-line
// shape reference feedLine is pinned in m2_metrics_test.go.)
type m4aState struct {
	Feed      []string `json:"feed"`
	Villagers []struct {
		ID     int              `json:"id"`
		Name   string           `json:"name"`
		Action string           `json:"action"`
		Carry  int              `json:"carry"`
		Last   []map[string]any `json:"last"`
	} `json:"villagers"`
}

func fetchM4AState(t *testing.T, url string) m4aState {
	t.Helper()
	resp, err := http.Get(url + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var st m4aState
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		t.Fatal(err)
	}
	return st
}

// TestM4aFeedStringsCarryReason: the side panel's feed shows the latest
// decisions with their reasons (GOAL.md L7: "Mira: gather berries
// (hungry)"), so /api/state's feed[] entries are strings in one of the feed
// shapes (goal 2's decision lines, M1a's plan-ask and skipped-step lines) —
// the item check requires '(' and ')' in every entry, which object entries
// cannot satisfy.
func TestM4aFeedStringsCarryReason(t *testing.T) {
	w := sim.NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(llm.NewStub(1))
	for i := 0; i < 20; i++ {
		w.Tick()
	}
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()
	st := fetchM4AState(t, srv.URL)
	if len(st.Feed) == 0 {
		t.Fatal("feed must not be empty after 20 ticks")
	}
	for _, e := range st.Feed {
		if !stateFeedLine.MatchString(e) {
			t.Errorf("feed entry must be a feed line (decision, plan ask or skip): got %q", e)
		}
	}
}

// TestM4aLastDecisionsCarryReason: every villager's last[] entries carry
// the action and the reason it gave (PLAN contract last[{tick, action,
// target, say, reason}]); the field existed but was always empty.
func TestM4aLastDecisionsCarryReason(t *testing.T) {
	w := sim.NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(llm.NewStub(1))
	for i := 0; i < 20; i++ {
		w.Tick()
	}
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()
	st := fetchM4AState(t, srv.URL)
	withHistory := 0
	for _, v := range st.Villagers {
		for _, x := range v.Last {
			if a, _ := x["action"].(string); a == "" {
				t.Errorf("villager %s: last entry missing action: %v", v.Name, x)
			}
			if r, _ := x["reason"].(string); r == "" {
				t.Errorf("villager %s: last entry missing reason: %v", v.Name, x)
			}
		}
		if len(v.Last) > 0 {
			withHistory++
		}
	}
	if withHistory == 0 {
		t.Error("after 20 ticks at least one villager must carry last decisions")
	}
}

// TestM4aPanelFeedAndSelectHeadless drives the real web/app.js through
// tools/oe-mapshot with a known state: the panel's feed shows the latest
// decisions with reasons, and a pointertap on the villager at tile (10,10)
// — pixel (84,84) — selects it and shows its name, current action and
// carry in the panel (GOAL.md L8, M4a; M1b wires selection through
// eventMode 'static' + pointertap on the villager's PIXI.Container).
func TestM4aPanelFeedAndSelectHeadless(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless panel drive needs it")
	}
	statePath := filepath.Join(t.TempDir(), "state.json")
	b, err := json.Marshal(map[string]any{
		"tick": 500, "day": 3, "time": "14:20",
		"tiles": make([]int, 4096), "bushes": []any{},
		"villagers": []any{map[string]any{
			"id": 0, "name": "Mira", "x": 10, "y": 10,
			"hunger": 50, "energy": 60, "health": 100, "carry": 3,
			"action": "gather",
			"last":   []any{map[string]any{"tick": 490, "action": "gather", "target": "bush 3", "say": "", "reason": "hungry"}},
		}},
		"feed": []any{"Mira: gather (hungry)", "Tomas: sleep (night)"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, b, 0o644); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join("..", "..")
	cmd := exec.Command(node, filepath.Join(root, "tools", "oe-mapshot"),
		filepath.Join(root, "web", "app.js"), statePath,
		"--tap", "84", "84")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("oe-mapshot: %v\n%s", err, out)
	}
	var sum struct {
		Texts map[string]string `json:"texts"`
	}
	if err := json.Unmarshal(out, &sum); err != nil {
		t.Fatalf("bad oe-mapshot output %q: %v", out, err)
	}
	if f := sum.Texts["feed"]; !strings.Contains(f, "Mira hungry") {
		t.Errorf("panel feed must show the latest decisions with reasons: got %q", f)
	}
	if s := sum.Texts["sel"]; !strings.Contains(s, "Mira") || !strings.Contains(s, "gathering berries") || !strings.Contains(s, "Food carried · 3") {
		t.Errorf("clicking the villager must select it and show name, action and carry: got %q", s)
	}
}

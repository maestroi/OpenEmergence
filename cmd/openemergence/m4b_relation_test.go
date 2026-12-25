package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// M4b (GOAL.md "Relationships" + L9, PLAN contract): /api/state carries each
// villager's `relations` — friends (≥30) and rivals (≤−30) with their
// scores — and the selected villager's panel lists them.

type m4bRelState struct {
	Villagers []struct {
		ID        int    `json:"id"`
		Name      string `json:"name"`
		Relations []struct {
			Name  string `json:"name"`
			Score int    `json:"score"`
			Kind  string `json:"kind"`
		} `json:"relations"`
	} `json:"villagers"`
}

// TestM4bRelationsInState: after a long stub run the stub talks enough for
// pairs to form relations; /api/state lists them with scores matching the
// sim and the right kind (GOAL.md: "A score of 30 or more is a friend, −30
// or less a rival"; PLAN contract: per villager `relations`).
func TestM4bRelationsInState(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	for i := 0; i < 10000; i++ {
		w.Tick()
	}
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()
	resp, err := srv.Client().Get(srv.URL + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var st m4bRelState
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		t.Fatal(err)
	}
	if len(st.Villagers) < 20 {
		// M3-pre re-recorded: the rebalanced economy feeds the village well
		// enough for births to land (measured: 35 villagers at 10000 ticks,
		// was 20) — the list must carry the spawn population and any births.
		t.Fatalf("want at least 20 villagers, got %d", len(st.Villagers))
	}
	total := 0
	ws := w.Villagers()
	for _, v := range st.Villagers {
		if v.Relations == nil {
			t.Errorf("%s: relations must be present (empty list allowed)", v.Name)
			continue
		}
		total += len(v.Relations)
		for _, r := range v.Relations {
			// The API's score must be the sim's one-sided score of the pair.
			j := -1
			for k := range ws {
				if ws[k].Name == r.Name {
					j = k
				}
			}
			if j < 0 || w.Relation(v.ID, j) != r.Score {
				t.Errorf("%s: relation %s score %d must match the sim (%d)", v.Name, r.Name, r.Score, w.Relation(v.ID, j))
			}
			switch {
			case r.Score >= 30 && r.Kind != "friend":
				t.Errorf("%s: score %d of %s must be a friend, got kind %q", v.Name, r.Score, r.Name, r.Kind)
			case r.Score <= -30 && r.Kind != "rival":
				t.Errorf("%s: score %d of %s must be a rival, got kind %q", v.Name, r.Score, r.Name, r.Kind)
			case r.Score > -30 && r.Score < 30:
				t.Errorf("%s: relations must list only friends and rivals, got %s %d", v.Name, r.Name, r.Score)
			}
		}
	}
	if total == 0 {
		t.Fatal("after 10000 ticks the stub's talking must have formed relations")
	}
}

// TestM4bPanelRelationsHeadless drives the real web/app.js through
// tools/oe-mapshot: the selected villager's panel lists its friends and
// rivals with their scores (GOAL.md L9).
func TestM4bPanelRelationsHeadless(t *testing.T) {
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
			"action": "idle",
			"last":   []any{},
			"relations": []any{
				map[string]any{"name": "Tomas", "score": 40, "kind": "friend"},
				map[string]any{"name": "Bea", "score": -35, "kind": "rival"},
			},
		}},
		"feed": []any{},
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
	sel := sum.Texts["sel"]
	if !strings.Contains(sel, "friend Tomas +40") {
		t.Errorf("panel must list the friend with its score: got %q", sel)
	}
	if !strings.Contains(sel, "rival Bea -35") {
		t.Errorf("panel must list the rival with its score: got %q", sel)
	}
}

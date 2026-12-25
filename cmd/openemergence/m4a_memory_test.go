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

// M4a (GOAL.md "Memory" + L9): /api/state carries each villager's memories
// newest-first (≤20, oldest dropped first), and the selected villager's
// panel shows them.

type m4aMemState struct {
	Villagers []struct {
		Name     string `json:"name"`
		Memories []struct {
			Tick int    `json:"tick"`
			Kind string `json:"kind"`
			Text string `json:"text"`
		} `json:"memories"`
	} `json:"villagers"`
}

// TestMemoryInStateNewestFirst: after 60 ticks the stub has eaten
// (hunger passes 70 on the same tick for everyone — GOAL.md: a meal is
// remembered), so /api/state lists memories newest-first, capped at 20,
// with the meal among them (GOAL.md L9: the panel's memories are newest
// first; PLAN contract: memories[] newest first, ≤20).
func TestMemoryInStateNewestFirst(t *testing.T) {
	w := sim.NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(llm.NewStub(1))
	for i := 0; i < 60; i++ {
		w.Tick()
	}
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()
	resp, err := srv.Client().Get(srv.URL + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var st m4aMemState
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		t.Fatal(err)
	}
	if len(st.Villagers) != 20 {
		t.Fatalf("want 20 villagers, got %d", len(st.Villagers))
	}
	withMem := 0
	withAte := 0
	for _, v := range st.Villagers {
		if len(v.Memories) == 0 {
			continue
		}
		withMem++
		if len(v.Memories) > 20 {
			t.Errorf("%s: memories must cap at 20: got %d", v.Name, len(v.Memories))
		}
		for i := 1; i < len(v.Memories); i++ {
			if v.Memories[i].Tick > v.Memories[i-1].Tick {
				t.Errorf("%s: memories must be newest first: %+v then %+v",
					v.Name, v.Memories[i-1], v.Memories[i])
			}
		}
		for _, m := range v.Memories {
			if m.Kind == "" || m.Text == "" {
				t.Errorf("%s: memory entry incomplete: %+v", v.Name, m)
			}
			if m.Kind == "ate" {
				withAte++
			}
		}
	}
	if withMem == 0 {
		t.Fatal("after 60 ticks at least one villager must carry memories")
	}
	if withAte == 0 {
		t.Error("the stub's meal (hunger passing 70) must be remembered")
	}
}

// TestMemoryPanelHeadless drives the real web/app.js through
// tools/oe-mapshot: selecting a villager shows its memories newest-first
// in the panel (GOAL.md L9).
func TestMemoryPanelHeadless(t *testing.T) {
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
			"memories": []any{
				map[string]any{"tick": 500, "kind": "ate", "text": "ate food"},
				map[string]any{"tick": 490, "kind": "met", "text": "met Tomas"},
				map[string]any{"tick": 480, "kind": "rain", "text": "rain started"},
				map[string]any{"tick": 470, "kind": "ate", "text": "ate food"},
				map[string]any{"tick": 426, "kind": "ate", "text": "ate food"},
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
	iAte := strings.Index(sel, "11:20 ate food ×2 today")
	if !strings.Contains(sel, "Day 3 23:00 ate food") || strings.Count(sel, "ate food") != 2 {
		t.Errorf("repeat grouping must respect day boundaries: %q", sel)
	}
	iMet := strings.Index(sel, "09:40 met Tomas")
	iRain := strings.Index(sel, "08:00 rain started")
	if iAte < 0 || iMet < 0 || iRain < 0 {
		t.Fatalf("panel must show the memories: got %q", sel)
	}
	if !(iAte < iMet && iMet < iRain) {
		t.Errorf("memories must be newest first: got %q", sel)
	}
}

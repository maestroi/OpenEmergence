package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// m4State fixture: a known /api/state for the headless page drive. Mira at
// tile (10,10) with GOAL.md L8/L24-25 reference needs (hunger 70, energy 60,
// health 100), carry 3 and a 12-entry history so the panel's "last 10" cap is
// observable.
func m4Fixture(t *testing.T) string {
	t.Helper()
	last := make([]any, 0, 12)
	for i := 0; i < 12; i++ {
		last = append(last, map[string]any{
			"tick": 100 + i, "action": "gather", "target": fmt.Sprintf("bush %d", i),
			"say": "", "reason": fmt.Sprintf("reason%02d", i),
		})
	}
	statePath := filepath.Join(t.TempDir(), "state.json")
	b, err := json.Marshal(map[string]any{
		"tick": 500, "day": 3, "time": "14:20",
		"tiles": make([]int, 4096), "bushes": []any{},
		"villagers": []any{map[string]any{
			"id": 0, "name": "Mira", "x": 10, "y": 10,
			"hunger": 70, "energy": 60, "health": 100, "carry": 3,
			"action": "gather", "last": last,
		}},
		"feed": []any{"Mira: gather (reason11)"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return statePath
}

type panelMeter struct {
	Value int `json:"value"`
	Min   int `json:"min"`
	Max   int `json:"max"`
}

func m4Sel(t *testing.T, statePath string) (string, map[string]panelMeter) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless panel drive needs it")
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
		Texts  map[string]string     `json:"texts"`
		Meters map[string]panelMeter `json:"meters"`
	}
	if err := json.Unmarshal(out, &sum); err != nil {
		t.Fatalf("bad oe-mapshot output %q: %v", out, err)
	}
	return sum.Texts["sel"], sum.Meters
}

// TestM4PanelBarsHeadless pins the three bars and their values for hunger 70,
// energy 60 and health 100, on the full 0–100 scale.
func TestM4PanelBarsHeadless(t *testing.T) {
	sel, meters := m4Sel(t, m4Fixture(t))
	for id, value := range map[string]int{"fullness": 30, "energy": 60, "health": 100} {
		want := panelMeter{Value: value, Min: 0, Max: 100}
		if got := meters["person-meter-"+id]; got != want {
			t.Errorf("%s meter: got %+v, want %+v", id, got, want)
		}
	}
	if !strings.Contains(sel, "Mira") || !strings.Contains(sel, "gathering berries") || !strings.Contains(sel, "Food carried · 3") {
		t.Errorf("selection must keep name, action and carry: got %q", sel)
	}
}

// TestM4PanelLastTenHeadless: GOAL.md L8 — the panel shows the last 10
// decisions with the reason given; a 12-entry history must render only the
// newest 10 (reason02..reason11 present, reason00/reason01 gone).
func TestM4PanelLastTenHeadless(t *testing.T) {
	sel, _ := m4Sel(t, m4Fixture(t))
	for i := 2; i < 12; i++ {
		want := fmt.Sprintf("reason%02d", i)
		if !strings.Contains(sel, want) {
			t.Errorf("panel must show the last 10 decisions with reasons; missing %q in %q", want, sel)
		}
	}
	for _, gone := range []string{"reason00", "reason01"} {
		if strings.Contains(sel, gone) {
			t.Errorf("panel must show only the last 10 decisions; %q must be gone: %q", gone, sel)
		}
	}
}

func TestSpectatorHistoryAndDestination(t *testing.T) {
	path := m4Fixture(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var state map[string]any
	if err := json.Unmarshal(data, &state); err != nil {
		t.Fatal(err)
	}
	state["bushes"] = []any{map[string]int{"x": 4, "y": 10, "berries": 4}}
	v := state["villagers"].([]any)[0].(map[string]any)
	v["action"] = "eat"
	v["plan"] = map[string]any{"goal": "find berries", "current": 0, "steps": []any{map[string]string{"action": "move_to", "target": "5,10"}}}
	v["last"] = []any{
		map[string]any{"tick": 467, "action": "gather", "reason": "stocking the pantry"},
		map[string]any{"tick": 468, "action": "gather", "reason": "stocking the pantry"},
	}
	data, err = json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	got, _ := m4Sel(t, path)
	for _, want := range []string{"Mira is eating", "Current step · 1. walk to the berry bushes (west)", "06:00 gather · stocking the pantry ×2 today", "Fullness"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
}

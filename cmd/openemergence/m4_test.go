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

func m4SelText(t *testing.T, statePath string) string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless panel drive needs it")
	}
	root := filepath.Join("..", "..")
	cmd := exec.Command(node, filepath.Join(root, "tools", "oe-mapshot"),
		filepath.Join(root, "web", "app.js"), statePath,
		"--clickat", "map", "84", "84")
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
	return sum.Texts["sel"]
}

// TestM4PanelBarsHeadless: GOAL.md L8 — the selected villager's hunger,
// energy and health show as bars. The bar is 10 cells, filled = value/10
// (GOAL.md L24: needs are 0–100), so the fixture's 70/60/100 must render
// exactly 7, 6 and 10 filled cells.
func TestM4PanelBarsHeadless(t *testing.T) {
	sel := m4SelText(t, m4Fixture(t))
	for _, want := range []string{
		"███████░░░ 70",  // hunger
		"██████░░░░ 60",  // energy
		"██████████ 100", // health
	} {
		if !strings.Contains(sel, want) {
			t.Errorf("selected panel must show the need as a bar %q: got %q", want, sel)
		}
	}
	if !strings.Contains(sel, "Mira") || !strings.Contains(sel, "gather") || !strings.Contains(sel, "carry 3") {
		t.Errorf("selection must keep name, action and carry: got %q", sel)
	}
}

// TestM4PanelLastTenHeadless: GOAL.md L8 — the panel shows the last 10
// decisions with the reason given; a 12-entry history must render only the
// newest 10 (reason02..reason11 present, reason00/reason01 gone).
func TestM4PanelLastTenHeadless(t *testing.T) {
	sel := m4SelText(t, m4Fixture(t))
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

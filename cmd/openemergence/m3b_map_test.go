package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestM3BAppJSDrawsMapHeadless runs the real web/app.js against a recording
// DOM shim (tools/oe-mapshot, since M1a recording the vendored PixiJS draw
// API) with a known state and asserts the map is actually DRAWN: every tile
// rect, every bush sprite, the layers on the PixiJS stage. QA
// reopened M3b because drawMap existed but was never called — the greps and
// the state JSON passed while the screen stayed blank (LESSONS.md: greps
// can't see rendering). Expected counts come from the known state the test
// feeds the page, not from the page's own output.
func TestM3BAppJSDrawsMapHeadless(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless map drive needs it")
	}
	// Known state (GOAL.md L6/L25 reference data: 64x64 map, 20 bushes):
	// tiles cycle grass/tree/water; bushes 0..19 hold berries = i%5.
	tiles := make([]int, 64*64)
	for i := range tiles {
		tiles[i] = i % 3 // 0 grass, 1 tree, 2 water
	}
	bushes := make([]map[string]int, 0, 20)
	wantBerryArcs := 0
	for i := 0; i < 20; i++ {
		b := i % 5
		if b > 0 {
			wantBerryArcs++
		}
		bushes = append(bushes, map[string]int{"x": i, "y": i, "berries": b})
	}
	villagers := make([]map[string]any, 0, 10)
	for i := 0; i < 10; i++ {
		villagers = append(villagers, map[string]any{
			"id": i, "name": fmt.Sprintf("V%d", i), "x": i % 8, "y": i % 8,
		})
	}
	statePath := filepath.Join(t.TempDir(), "state.json")
	b, err := json.Marshal(map[string]any{
		"tick": 3, "tiles": tiles, "bushes": bushes, "villagers": villagers,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, b, 0o644); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join("..", "..")
	cmd := exec.Command(node, filepath.Join(root, "tools", "oe-mapshot"),
		filepath.Join(root, "web", "app.js"), statePath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("oe-mapshot: %v\n%s", err, out)
	}
	var sum struct {
		Sprites   map[string]int `json:"sprites"`
		FillTexts []string       `json:"fillTexts"` // the drawn strings since goal-4 M3b
		Pixi      struct {
			Graphics      int `json:"graphics"`
			StageChildren int `json:"stageChildren"`
		} `json:"pixi"`
	}
	if err := json.Unmarshal(out, &sum); err != nil {
		t.Fatalf("bad oe-mapshot output %q: %v", out, err)
	}
	// Exact terrain sprite counts for the known state: i%3 over 4096 tiles.
	want := map[string]int{"grass": 1366, "forest": 1365, "tree": 1365, "river": 1365, "bush": 20 - wantBerryArcs, "berries": wantBerryArcs, "villager": 10}
	for kind, count := range want {
		if sum.Sprites[kind] != count {
			t.Errorf("%s sprites: want %d, got %d", kind, count, sum.Sprites[kind])
		}
	}
	if sum.Sprites["bank"] == 0 {
		t.Error("missing water transitions")
	}
	// Since M1a rung-1 second half the map draws through the vendored PixiJS
	// (no canvas blit): the compositing claim becomes "the tile layer and the
	// live layer are children of the PixiJS stage".
	if sum.Pixi.Graphics < 1 || sum.Pixi.StageChildren < 2 {
		t.Errorf("map must draw through PIXI.Graphics onto the stage: graphics %d, stage children %d, want >= 1 / >= 2",
			sum.Pixi.Graphics, sum.Pixi.StageChildren)
	}
	if len(sum.FillTexts) < 10 {
		t.Errorf("villager names: want >= 10 fillText, got %d", len(sum.FillTexts))
	}
}

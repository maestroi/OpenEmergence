package main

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
	"testing"

	"openemergence/internal/sim"
)

// TestM1a2AppJSUsesRealPixi: GOAL Success 1 / PLAN M1a rung-1 second half —
// the vendored PixiJS is the only renderer: the served app.js builds a
// PIXI.Application and draws with PIXI.Graphics, and the canvas 2d drawing
// (getContext) is gone from web/index.html and web/app.js (the item check's
// greps, plus the state polling the page keeps).
func TestM1a2AppJSUsesRealPixi(t *testing.T) {
	w := sim.NewWorld(1)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()

	get := func(path string) string {
		t.Helper()
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return string(body)
	}

	appJS := get("/app.js")
	for _, want := range []string{"PIXI.Application", "PIXI.Graphics", "api/state"} {
		if !strings.Contains(appJS, want) {
			t.Errorf("/app.js must contain %q (real PixiJS renderer + state polling)", want)
		}
	}
	for _, s := range []struct{ name, body string }{
		{"/app.js", appJS}, {"/", get("/")},
	} {
		if strings.Contains(s.body, "getContext") {
			t.Errorf("%s must not contain getContext (the canvas 2d drawing is gone; PLAN M1a ruling)", s.name)
		}
	}
}

// TestM1a2MapDrawnThroughPixi drives the real web/app.js through
// tools/oe-mapshot (whose DOM shim now records the vendored PixiJS draw API)
// against a known state and asserts the map is drawn THROUGH PIXI objects:
// the exact tile-rect counts and bush/berry circle counts from the known
// state (GOAL.md L6/L25 reference data, the same fixture values as
// TestM3BAppJSDrawsMapHeadless), plus PIXI.Graphics layers on the stage and
// one PIXI.Text name per villager. Red on the pre-migration tree: the
// look-alike canvas drawing leaves the shim's PIXI counters at zero.
func TestM1a2MapDrawnThroughPixi(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless map drive needs it")
	}
	tiles := make([]int, 64*64)
	for i := range tiles {
		tiles[i] = i % 3 // 0 grass, 1 tree, 2 water
	}
	bushes := make([]map[string]int, 0, 20)
	wantBerries := 0
	for i := 0; i < 20; i++ {
		if b := i % 5; b > 0 {
			wantBerries++
		}
		bushes = append(bushes, map[string]int{"x": i, "y": i, "berries": i % 5})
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
	out, err := exec.Command(node, filepath.Join(root, "tools", "oe-mapshot"),
		filepath.Join(root, "web", "app.js"), statePath).CombinedOutput()
	if err != nil {
		t.Fatalf("oe-mapshot: %v\n%s", err, out)
	}
	var sum struct {
		Rects map[string]int `json:"rects"`
		Arcs  map[string]int `json:"arcs"`
		Pixi  struct {
			Graphics      int `json:"graphics"`
			Texts         int `json:"texts"`
			StageChildren int `json:"stageChildren"`
		} `json:"pixi"`
	}
	if err := json.Unmarshal(out, &sum); err != nil {
		t.Fatalf("bad oe-mapshot output %q: %v", out, err)
	}
	if sum.Pixi.Graphics < 1 {
		t.Errorf("the map must be drawn through PIXI.Graphics: shim counted %d", sum.Pixi.Graphics)
	}
	if sum.Pixi.StageChildren < 2 {
		t.Errorf("map + live layers must be on the PixiJS stage: want >= 2 children, got %d", sum.Pixi.StageChildren)
	}
	if sum.Pixi.Texts < 10 {
		t.Errorf("villager names must be PIXI.Text objects: want >= 10, got %d", sum.Pixi.Texts)
	}
	// Exact tile-rect counts for the known state: i%3 over 4096 tiles.
	want := map[string]int{"#3a7d2c": 1366, "#1f4d1f": 1365, "#2b5f8a": 1365}
	total := 0
	for c, w := range want {
		total += w
		if sum.Rects[c] != w {
			t.Errorf("tile rects %s: want %d, got %d", c, w, sum.Rects[c])
		}
	}
	if got := sum.Rects["#3a7d2c"] + sum.Rects["#1f4d1f"] + sum.Rects["#2b5f8a"]; got != total {
		t.Errorf("tile rects total: want %d, got %d", total, got)
	}
	if sum.Rects["#222"] < 1 {
		t.Errorf("map background rect: want >= 1, got %d", sum.Rects["#222"])
	}
	if sum.Arcs["#274e13"] != 20 {
		t.Errorf("bush circles: want 20, got %d", sum.Arcs["#274e13"])
	}
	if sum.Arcs["#c0392b"] != wantBerries {
		t.Errorf("berry circles: want %d, got %d", wantBerries, sum.Arcs["#c0392b"])
	}
}

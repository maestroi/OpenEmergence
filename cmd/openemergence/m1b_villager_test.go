package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// m1bFixture writes a known state for the headless page drive: tiles cycle
// grass/tree/water, 20 empty bushes, 10 villagers with Mira (id 0) at tile
// (10,10) — pixel centre (84,84) — and the rest on the i%8 diagonal (the
// same reference fixture TestM1a2MapDrawnThroughPixi uses). rain toggles
// state.rain.
func m1bFixture(t *testing.T, rain bool) string {
	t.Helper()
	tiles := make([]int, 64*64)
	for i := range tiles {
		tiles[i] = i % 3
	}
	bushes := make([]map[string]int, 0, 20)
	for i := 0; i < 20; i++ {
		bushes = append(bushes, map[string]int{"x": i, "y": i, "berries": 0})
	}
	villagers := make([]map[string]any, 0, 10)
	for i := 0; i < 10; i++ {
		x, y := i%8, i%8
		if i == 0 {
			x, y = 10, 10
		}
		villagers = append(villagers, map[string]any{
			"id": i, "name": fmt.Sprintf("V%d", i), "x": x, "y": y,
		})
	}
	statePath := filepath.Join(t.TempDir(), "state.json")
	b, err := json.Marshal(map[string]any{
		"tick": 3, "rain": rain, "tiles": tiles, "bushes": bushes, "villagers": villagers,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return statePath
}

type m1bSummary struct {
	Sprites map[string]int `json:"sprites"`
	Rects   map[string]int `json:"rects"`
	Pixi    struct {
		Graphics          int `json:"graphics"`
		Texts             int `json:"texts"`
		StageChildren     int `json:"stageChildren"`
		Containers        int `json:"containers"`
		Evented           int `json:"evented"`
		Pointertaps       int `json:"pointertaps"`
		TextsInContainers int `json:"textsInContainers"`
	} `json:"pixi"`
	Texts map[string]string `json:"texts"`
}

// m1bRun drives the real web/app.js through tools/oe-mapshot (node vm +
// recording DOM shim) with driver args, and returns the draw summary.
func m1bRun(t *testing.T, statePath string, args ...string) m1bSummary {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless map drive needs it")
	}
	root := filepath.Join("..", "..")
	cmd := exec.Command(node, filepath.Join(root, "tools", "oe-mapshot"),
		filepath.Join(root, "web", "app.js"), statePath)
	cmd.Args = append(cmd.Args, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("oe-mapshot: %v\n%s", err, out)
	}
	var sum m1bSummary
	if err := json.Unmarshal(out, &sum); err != nil {
		t.Fatalf("bad oe-mapshot output %q: %v", out, err)
	}
	return sum
}

// TestM1bAppJSWiresPointerEvents: GOAL M1b — villagers respond to a mouse
// click and a finger tap through PixiJS v8 pointer events (`eventMode =
// 'static'` + `pointertap`) and the canvas resizes with the page; the item
// check's three greps. Red on the pre-M1b tree. M2 superseded
// `resizeTo: window` (it spanned the full viewport — wiki [[Phone layout]]):
// the canvas now resizes with the page through `renderer.resize` in
// layoutMap, still GOAL's "canvas resizes with the page".
func TestM1bAppJSWiresPointerEvents(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "web", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"pointertap", "eventMode", "renderer.resize"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("/app.js must contain %q (GOAL M1b pointer events + canvas resizes with the page)", want)
		}
	}
}

// TestM1bVillagersAreContainers: GOAL M1b — villagers draw as
// PIXI.Container sprites with their PIXI.Text names inside them (over the
// body), and the interactive objects carry eventMode 'static' + a
// pointertap listener: 10 villager sprites + a full-map empty-ground
// target. Red on the pre-M1b tree: the shim counts 0 containers with
// eventMode/pointertap (names hang off the stage, selection is a canvas
// click).
func TestM1bVillagersAreContainers(t *testing.T) {
	sum := m1bRun(t, m1bFixture(t, false))
	if sum.Pixi.Containers < 11 {
		t.Errorf("villagers must be PIXI.Container sprites: shim counted %d containers, want >= 11 (10 villagers + villager layer)", sum.Pixi.Containers)
	}
	if sum.Pixi.TextsInContainers < 10 {
		t.Errorf("villager names must be PIXI.Text over the villager (inside its container): shim counted %d, want >= 10", sum.Pixi.TextsInContainers)
	}
	if sum.Pixi.Evented < 11 {
		t.Errorf("eventMode 'static' must mark the 10 villager sprites + the empty-ground target: shim counted %d, want >= 11", sum.Pixi.Evented)
	}
	if sum.Pixi.Pointertaps < 11 {
		t.Errorf("pointertap listeners must select villagers and clear on empty ground: shim counted %d, want >= 11", sum.Pixi.Pointertaps)
	}
}

// TestM1bTapSelectsAndClears: GOAL M1b — a pointertap on the villager at
// tile (10,10) (pixel 84,84) selects it (panel shows Mira's name), and a
// tap on empty ground (400,400) clears the selection. Red on the pre-M1b
// tree: the shim has no pointertap hit-testing, so nothing is selected.
func TestM1bTapSelectsAndClears(t *testing.T) {
	sel := m1bRun(t, m1bFixture(t, false), "--tap", "84", "84").Texts["sel"]
	if !strings.Contains(sel, "V0") {
		t.Errorf("tapping the villager must select it (panel shows its name): got %q", sel)
	}
	sel = m1bRun(t, m1bFixture(t, false), "--tap", "84", "84", "--tap", "400", "400").Texts["sel"]
	if strings.TrimSpace(sel) != "" {
		t.Errorf("tapping empty ground must clear the selection: got %q", sel)
	}
}

// TestM1bRainDrawnWhileStateRain: GOAL M1b — rain is drawn while
// state.rain: 96 streaks per pumped frame on the rain colour (#85c1e9),
// 3 frames => 288 rects; no streaks when the state is dry.
func TestM1bRainDrawnWhileStateRain(t *testing.T) {
	if got := m1bRun(t, m1bFixture(t, true)).Rects["#85c1e9"]; got != 288 {
		t.Errorf("rain streaks while state.rain: want 288 (3 frames x 96), got %d", got)
	}
	if got := m1bRun(t, m1bFixture(t, false)).Rects["#85c1e9"]; got != 0 {
		t.Errorf("no rain streaks when dry: want 0, got %d", got)
	}
}

func TestVillageSeedSix(t *testing.T) {
	w := sim.NewWorld(6)
	pinOldWorld(t, w) // the rule `layout` draws the paths people walked instead of these trails
	snapshot := stateOf(w, newAskTracker())
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	sprites := m1bRun(t, path).Sprites
	// Each ford spans two tiles, including the offset northern banks.
	for kind, want := range map[string]int{"pantry": 0, "house": 0, "action": 20, "bridge": 4, "bare": 16, "berries": 20, "villager": 20} {
		if sprites[kind] != want {
			t.Errorf("%s sprites = %d, want %d", kind, sprites[kind], want)
		}
	}
	if sprites["trail"] == 0 || sprites["tree"] == 0 {
		t.Error("missing trail or canopy")
	}
}

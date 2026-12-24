package main

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// m2Summary: the part of oe-mapshot's summary this increment asserts — the
// canvas size the page sized it to, the stage scale (the whole 64x64 map
// must fit the canvas), and #sel's text.
type m2Summary struct {
	Canvas *struct {
		W int `json:"w"`
		H int `json:"h"`
	} `json:"canvas"`
	StageScale float64           `json:"stageScale"`
	Texts      map[string]string `json:"texts"`
}

func m2Run(t *testing.T, statePath string, args ...string) m2Summary {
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
	var sum m2Summary
	if err := json.Unmarshal(out, &sum); err != nil {
		t.Fatalf("bad oe-mapshot output %q: %v", out, err)
	}
	return sum
}

func TestM2PhoneCanvasIsWholeMap(t *testing.T) {
	sum := m2Run(t, m1bFixture(t, false), "--width", "390", "--height", "844", "--click", "fit")
	if sum.Canvas == nil {
		t.Fatal("oe-mapshot reported no canvas size")
	}
	if sum.Canvas.W != 390 || sum.Canvas.H != 708 {
		t.Errorf("phone canvas must be the 390x708 area below the toolbar and the village bar, got %dx%d", sum.Canvas.W, sum.Canvas.H)
	}
	if want := 390.0 / 1024.0; sum.StageScale != want {
		t.Errorf("stage scale must be %v (1024-world-px map fills the 390 canvas), got %v", want, sum.StageScale)
	}
}

func TestM2DesktopCanvasFitsMapArea(t *testing.T) {
	sum := m2Run(t, m1bFixture(t, false), "--width", "1280", "--height", "800")
	if sum.Canvas == nil {
		t.Fatal("oe-mapshot reported no canvas size")
	}
	if sum.Canvas.W != 947 || sum.Canvas.H != 512 {
		t.Errorf("desktop canvas must be the 947x512 area left of the panel and above the chat, got %dx%d", sum.Canvas.W, sum.Canvas.H)
	}
	if sum.StageScale != 2.0 {
		t.Errorf("stage scale must be %v, got %v", 2.0, sum.StageScale)
	}
}

// TestM2TapWithinOneTileSelects: GOAL L8 — "A tap within one tile of a
// villager counts, so a finger can hit a villager on a small map": a tap
// 3.8 world px off Mira's centre (tile (10,10), pixel 84,84) — outside the
// r=3.6 body circle, inside the one-tile hit area — selects her. Red on the
// pre-M2 tree: the tap falls through to the empty-ground target (sel empty).
func TestM2TapWithinOneTileSelects(t *testing.T) {
	sum := m2Run(t, m1bFixture(t, false), "--tap", "87.8", "84")
	if got := sum.Texts["sel"]; !strings.Contains(got, "V0") {
		t.Errorf("tap within one tile of V%d must select her (GOAL L8), #sel: %q", 0, got)
	}
}

// TestM2EmptyGroundTapClears: GOAL L8 — tapping empty ground clears the
// selection: after selecting Mira, a tap on tile (31,31) (pixel 252,252 —
// no villager there in the fixture) empties #sel.
func TestM2EmptyGroundTapClears(t *testing.T) {
	sum := m2Run(t, m1bFixture(t, false), "--tap", "87.8", "84", "--tap", "252", "252")
	if got := sum.Texts["sel"]; strings.Contains(got, "V0") {
		t.Errorf("empty-ground tap must clear the selection (GOAL L8), #sel: %q", got)
	}
}

func TestSpectatorInspectorCamera(t *testing.T) {
	fixture := m1bFixture(t, false)
	for _, tc := range []struct {
		name, w, h   string
		wantW, wantH int
		zoom         float64
		actions      []string
	}{
		{"wide", "1920", "1080", 1570, 774, 2, nil}, // the panel is open from the start
		{"inspector", "1366", "768", 1016, 488, 3, []string{"--click", "zoomIn"}},
		{"toggled", "1366", "768", 1366, 488, 3, []string{"--click", "zoomIn", "--click", "inspect"}},
		{"closed", "1366", "768", 1366, 488, 3, []string{"--click", "zoomIn", "--click", "close"}},
		{"fit", "1366", "768", 1016, 488, 488.0 / 1024, []string{"--click", "fit"}},
		{"drawer", "390", "844", 390, 362, 1, []string{"--tap", "84", "84"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"--width", tc.w, "--height", tc.h}, tc.actions...)
			got := m2Run(t, fixture, args...)
			if got.Canvas == nil || got.Canvas.W != tc.wantW || got.Canvas.H != tc.wantH || got.StageScale != tc.zoom {
				t.Errorf("canvas %+v scale %g, want %dx%d scale %g", got.Canvas, got.StageScale, tc.wantW, tc.wantH, tc.zoom)
			}
		})
	}
}

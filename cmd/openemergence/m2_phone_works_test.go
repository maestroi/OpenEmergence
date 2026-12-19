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

// TestM2PhoneCanvasIsWholeMap: GOAL Success 2 — at 390x844 the whole map is
// visible with no horizontal scroll: the canvas is a square the phone width
// (390 CSS px) and the stage is scaled so the 512-world-px map fills it
// exactly (scale 390/512) — that is what makes the item check's tap math
// (tile = canvas.width/64) land on the right tile. Reference: GOAL.md's
// phone rules. Red on the pre-M2 tree: the canvas spans the viewport /
// keeps its 512 default and the stage scale stays 1.
func TestM2PhoneCanvasIsWholeMap(t *testing.T) {
	sum := m2Run(t, m1bFixture(t, false), "--width", "390", "--height", "844")
	if sum.Canvas == nil {
		t.Fatal("oe-mapshot reported no canvas size")
	}
	if sum.Canvas.W != 390 || sum.Canvas.H != 390 {
		t.Errorf("phone canvas must be a 390x390 square (whole map, no h-scroll), got %dx%d", sum.Canvas.W, sum.Canvas.H)
	}
	if want := 390.0 / 512.0; sum.StageScale != want {
		t.Errorf("stage scale must be %v (512-world-px map fills the 390 canvas), got %v", want, sum.StageScale)
	}
}

// TestM2DesktopCanvasFitsMapArea: GOAL Success 2 — at 1280x800 the desktop
// layout shows: the canvas stays inside the map area left of the panel
// (side = min(innerWidth-200, innerHeight) = 800), so the panel sits right
// of it (the item check's panelRight). Red on the pre-M2 tree: the canvas
// spans the full viewport (resizeTo: window), which is why panelRight failed
// even on the pre-M2 HEAD.
func TestM2DesktopCanvasFitsMapArea(t *testing.T) {
	sum := m2Run(t, m1bFixture(t, false), "--width", "1280", "--height", "800")
	if sum.Canvas == nil {
		t.Fatal("oe-mapshot reported no canvas size")
	}
	if sum.Canvas.W != 800 || sum.Canvas.H != 800 {
		t.Errorf("desktop canvas must be the 800x800 map area (min(1280-200, 800)), got %dx%d", sum.Canvas.W, sum.Canvas.H)
	}
	if sum.StageScale != 800.0/512.0 {
		t.Errorf("stage scale must be %v, got %v", 800.0/512.0, sum.StageScale)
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

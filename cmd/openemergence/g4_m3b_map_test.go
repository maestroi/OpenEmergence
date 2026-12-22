package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestG4M3bMapSpritesHeadless (goal-4 M3b, GOAL "How a person uses it":
// "buildings are drawn with their sprites from the art atlas (house,
// storehouse, fishing_hut, farm_plot) with their name, and a construction
// site uses the matching _site sprite with a progress bar. When a villager
// talks, its line appears over its head for 3 seconds in the atlas bubble.")
// runs the real web/app.js through tools/oe-mapshot against the fixed
// fixture checks/fixtures/g4-m3b.json and asserts the atlas sprite census:
// the finished house draws its `house` sprite with a name text, the open
// house site draws `house_site`, and the talking villager draws the atlas
// `bubble` over its head. Expected labels come from the fixture the test
// feeds the page (GOAL's building kinds), not from the page's own output.
func TestG4M3bMapSpritesHeadless(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless map drive needs it")
	}
	root := filepath.Join("..", "..")
	fixture := filepath.Join(root, "checks", "fixtures", "g4-m3b.json")
	if _, err := os.Stat(fixture); err != nil {
		t.Fatalf("fixture: %v", err)
	}
	cmd := exec.Command(node, filepath.Join(root, "tools", "oe-mapshot"),
		filepath.Join(root, "web", "app.js"), fixture)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("oe-mapshot: %v\n%s", err, out)
	}
	var sum struct {
		Sprites   map[string]int `json:"sprites"`
		FillTexts []string       `json:"fillTexts"`
	}
	if err := json.Unmarshal(out, &sum); err != nil {
		t.Fatalf("bad oe-mapshot output %q: %v", out, err)
	}
	for _, kind := range []string{"house", "house_site", "bubble"} {
		if sum.Sprites[kind] < 1 {
			t.Errorf("atlas sprite %q: want >= 1, got %d", kind, sum.Sprites[kind])
		}
	}
	// The building's name draws as text (GOAL: buildings "with their name").
	if !regexp.MustCompile(`(?i)house`).MatchString(strings.Join(sum.FillTexts, "\n")) {
		t.Errorf("building name text missing: fillTexts = %q", sum.FillTexts)
	}
}

package main

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// mapshotRun runs the real web/app.js through tools/oe-mapshot against the
// fixture state and returns the summary's texts map.
func mapshotRun(t *testing.T, fixture string) map[string]string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless panel drive needs it")
	}
	root := filepath.Join("..", "..")
	cmd := exec.Command(node, filepath.Join(root, "tools", "oe-mapshot"),
		filepath.Join(root, "web", "app.js"),
		filepath.Join(root, "checks", "fixtures", fixture))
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
	return sum.Texts
}

// TestM3aVillagePanelHeadless drives the real web/app.js against the fixed
// /api/state fixture checks/fixtures/g4-m3a.json: the #village-panel must
// read `food 34 · wood 12 · stone 5 · fish 3` (GOAL "How a person uses it"
// example), the population with births and deaths so far, and the open
// construction site with its progress and need; the feed must show the
// proposal line. The fixture's village/feed sections are GOAL.md's own
// example values on a real seed-1 /api/state payload — reference values,
// not this build's output. LESSONS.md: greps cannot see the page working.
func TestM3aVillagePanelHeadless(t *testing.T) {
	texts := mapshotRun(t, "g4-m3a.json")
	panel := texts["village-panel"]
	stock := regexp.MustCompile(`food 34 · wood 12 · stone 5 · fish 3`)
	if !stock.MatchString(panel) {
		t.Errorf("village-panel must read the storehouse stock `food 34 · wood 12 · stone 5 · fish 3`: got %q", panel)
	}
	if !regexp.MustCompile(`(?i)population.*births 2.*deaths 1`).MatchString(panel) {
		t.Errorf("village-panel must show the population with births and deaths so far: got %q", panel)
	}
	if !strings.Contains(panel, "house site") || !strings.Contains(panel, "33%") ||
		!strings.Contains(panel, "wood 6, stone 2") {
		t.Errorf("village-panel must show the open site with its progress and need: got %q", panel)
	}
	if feed := texts["feed"]; !strings.Contains(feed, "proposes") {
		t.Errorf("feed must show the proposal line: got %q", feed)
	}
	if feed := texts["feed"]; !strings.Contains(feed, "have a child: Lio") || !strings.Contains(feed, "died: starved") {
		t.Errorf("feed must show the birth and death lines: got %q", feed)
	}
}

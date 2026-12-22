package main

// TestG4M5ChildListHeadless pins goal-4 M5's visible lifecycle: a child in
// the state (is_child) shows as a child row in #villager-list — the fixture's
// own child name present plus a `child` marker on exactly the child rows and
// no marker on adults. Drives the real web/app.js through tools/oe-mapshot
// against checks/fixtures/g4-m5.json (a real seed-1 /api/state capture with
// villager 4 flagged is_child — test data per PLAN's fixtures ruling, not a
// golden of this build's output). LESSONS: greps can't see rendering.
import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestG4M5ChildListHeadless(t *testing.T) {
	var fx struct {
		Villagers []struct {
			ID      int    `json:"id"`
			Name    string `json:"name"`
			IsChild bool   `json:"is_child"`
		} `json:"villagers"`
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "checks", "fixtures", "g4-m5.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	var children []string
	for _, v := range fx.Villagers {
		if v.IsChild {
			children = append(children, v.Name)
		}
	}
	if len(children) == 0 {
		t.Fatal("the fixture must carry at least one child (is_child)")
	}

	texts := mapshotRun(t, "g4-m5.json")
	list := texts["villager-list"]
	for _, name := range children {
		if !strings.Contains(list, name) {
			t.Errorf("villager-list must show the child %q: got %q", name, list)
		}
	}
	if got, want := strings.Count(list, "child"), len(children); got != want {
		t.Errorf("villager-list must carry a `child` marker on exactly the %d child row(s), got %d markers: %q",
			want, got, list)
	}
}

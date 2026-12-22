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

// mapshotRunArgs runs tools/oe-mapshot with extra driver args (goal-4 M4's
// phone leg needs --width/--height/--click) and returns the summary's texts.
func mapshotRunArgs(t *testing.T, fixture string, args ...string) map[string]string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless panel drive needs it")
	}
	root := filepath.Join("..", "..")
	full := append([]string{
		filepath.Join(root, "tools", "oe-mapshot"),
		filepath.Join(root, "web", "app.js"),
		filepath.Join(root, "checks", "fixtures", fixture),
	}, args...)
	out, err := exec.Command(node, full...).CombinedOutput()
	if err != nil {
		t.Fatalf("oe-mapshot %v: %v\n%s", args, err, out)
	}
	var sum struct {
		Texts map[string]string `json:"texts"`
	}
	if err := json.Unmarshal(out, &sum); err != nil {
		t.Fatalf("bad oe-mapshot output %q: %v", out, err)
	}
	return sum.Texts
}

// TestG4M4VillagerListHeadless drives the real web/app.js against
// checks/fixtures/g4-m4.json (a real seed-1 /api/state capture with the job
// column set — test data, not a golden): every villager one row in
// #villager-list — name, job, current action and small hunger/energy/health
// bars (GOAL "How a person uses it") — and clicking row `vrow-2` selects
// villager 2's name in #sel exactly like a map tap, with the phone 390×844
// #tabs carrying the Villagers tab. The expected names are the fixture's own
// villagers (the GOAL stock world's 20). LESSONS: greps can't see rendering.
func TestG4M4VillagerListHeadless(t *testing.T) {
	var fx struct {
		Villagers []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"villagers"`
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "checks", "fixtures", "g4-m4.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if len(fx.Villagers) != 20 {
		t.Fatalf("the fixture must carry the 20 stock villagers, got %d", len(fx.Villagers))
	}
	var name2 string
	for _, v := range fx.Villagers {
		if v.ID == 2 {
			name2 = v.Name
		}
	}
	if name2 == "" {
		t.Fatal("fixture lacks villager id 2")
	}

	texts := mapshotRun(t, "g4-m4.json")
	list := texts["villager-list"]
	for _, v := range fx.Villagers {
		if !strings.Contains(list, v.Name) {
			t.Errorf("villager-list must show every villager name (%q): got %q", v.Name, list)
		}
	}
	if !regexp.MustCompile(`none|woodcutter|quarrier|fisher|farmer|builder|hauler`).MatchString(list) {
		t.Errorf("villager-list must show jobs: got %q", list)
	}
	if !regexp.MustCompile(`[0-9█░]`).MatchString(list) {
		t.Errorf("villager-list must show hunger/energy/health bars: got %q", list)
	}

	phone := mapshotRunArgs(t, "g4-m4.json", "--width", "390", "--height", "844", "--click", "vrow-2")
	if !strings.Contains(phone["tabs"], "Villagers") {
		t.Errorf("phone #tabs must carry the Villagers tab: got %q", phone["tabs"])
	}
	if !strings.Contains(phone["sel"], name2) {
		t.Errorf("clicking vrow-2 must select villager 2 (%s) like a map tap: got %q", name2, phone["sel"])
	}
}

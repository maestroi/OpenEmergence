package main

// M5a (GOAL.md L9/L12/L25): `run --rain-at TICK`, the `/api/rain` endpoint
// with `rain` in /api/state, the 16 field tiles in state, and rain drawn on
// the page with a Rain button. GOAL.md is the reference data.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"openemergence/internal/sim"
)

// TestM5aRunRainAt: run applies Rain() at the --rain-at tick (GOAL.md L12):
// rain-at 0 makes the world rain from its first ticks; a later tick only
// rains from that tick on.
func TestM5aRunRainAt(t *testing.T) {
	w := sim.NewWorld(1)
	stepRun(w, 100, 0, nil)
	if !w.IsRaining() {
		t.Fatal("--rain-at 0 must make the world rain from its first ticks")
	}
	w2 := sim.NewWorld(1)
	stepRun(w2, 200, 150, nil)
	if !w2.IsRaining() {
		t.Fatal("rain at tick 150 must still be raining at tick 200")
	}
	w3 := sim.NewWorld(1)
	stepRun(w3, 200, 250, nil)
	if w3.IsRaining() {
		t.Fatal("a rain-at of 250 must not have happened by tick 200")
	}
	if out, code := captureRun(t, "--seed", "1", "--ticks", "20", "--rain-at", "0"); code != 0 {
		t.Fatalf("run --rain-at 0 exited %d: %s", code, out)
	}
}

// TestM5aStateRainAndField: /api/state reports rain and the field (GOAL.md
// L9/L25) — the item check reads both straight from the JSON.
func TestM5aStateRainAndField(t *testing.T) {
	w := sim.NewWorld(1)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()
	get := func() map[string]any {
		t.Helper()
		resp, err := http.Get(srv.URL + "/api/state")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var st map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
			t.Fatal(err)
		}
		return st
	}
	st := get()
	if st["rain"] != false {
		t.Errorf("a fresh world must not report rain: %v", st["rain"])
	}
	field, _ := st["field"].([]any)
	if len(field) != 16 {
		t.Fatalf("state must carry the 16 field tiles (GOAL.md L25), got %v", st["field"])
	}
	for i, f := range field {
		m, ok := f.(map[string]any)
		if !ok || m["x"] == nil || m["y"] == nil || m["ripe"] == nil || m["planted"] != false || m["growing"] != false {
			t.Fatalf("field tile %d must carry x, y and start unplanted: %v", i, f)
		}
	}
	resp, err := http.Post(srv.URL+"/api/rain", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/rain: want 200, got %d", resp.StatusCode)
	}
	if st = get(); st["rain"] != true {
		t.Fatalf("state.rain must be true after POST /api/rain: %v", st["rain"])
	}
}

// TestM5aPageRainHeadless: the page draws rain on the map (GOAL.md L9) and
// its Rain button POSTs /api/rain — driven through the real web/app.js with
// oe-mapshot, the headless render proof LESSONS.md demands (greps can't see
// rendering).
func TestM5aPageRainHeadless(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless page drive needs it")
	}
	root := filepath.Join("..", "..")
	field := make([]any, 0, 16)
	for i := 0; i < 16; i++ {
		field = append(field, map[string]any{"x": 30 + i%4, "y": 30 + i/4, "planted": i%4 != 0, "growing": i%4 == 2, "ripe": i%4 == 3})
	}
	writeState := func(t *testing.T, rain bool) string {
		t.Helper()
		p := filepath.Join(t.TempDir(), "state.json")
		b, err := json.Marshal(map[string]any{
			"tick": 500, "day": 3, "time": "14:20",
			"tiles": make([]int, 4096), "bushes": []any{},
			"rain": rain, "field": field,
			"villagers": []any{}, "feed": []any{},
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	shot := func(t *testing.T, statePath string, args ...string) (map[string]int, []map[string]any) {
		t.Helper()
		full := append([]string{
			filepath.Join(root, "tools", "oe-mapshot"),
			filepath.Join(root, "web", "app.js"), statePath,
		}, args...)
		out, err := exec.Command(node, full...).CombinedOutput()
		if err != nil {
			t.Fatalf("oe-mapshot: %v\n%s", err, out)
		}
		var sum struct {
			Rects   map[string]int   `json:"rects"`
			Sprites map[string]int   `json:"sprites"`
			Posts   []map[string]any `json:"posts"`
		}
		if err := json.Unmarshal(out, &sum); err != nil {
			t.Fatalf("bad oe-mapshot output %q: %v", out, err)
		}
		for k, v := range sum.Sprites {
			sum.Rects[k] = v
		}
		return sum.Rects, sum.Posts
	}
	// Raining: droplets on the map, the field drawn, Rain button posts.
	rects, posts := shot(t, writeState(t, true), "--click", "rain")
	if rects["#85c1e9"] < 96 {
		t.Errorf("rain must show on the map (GOAL.md L9): droplet rects %d, want >= 96", rects["#85c1e9"])
	}
	for _, stage := range []string{"bare", "planted", "growing", "ripe"} {
		if rects[stage] != 4 {
			t.Errorf("want four %s plots, got %d", stage, rects[stage])
		}
	}
	rainPost := false
	for _, p := range posts {
		if p["url"] == "/api/rain" && p["method"] == "POST" {
			rainPost = true
		}
	}
	if !rainPost {
		t.Errorf("the Rain button must POST /api/rain; posts: %v", posts)
	}
	// Dry: no droplets.
	if rects, _ := shot(t, writeState(t, false)); rects["#85c1e9"] != 0 {
		t.Errorf("a dry world must draw no rain droplets, got %d", rects["#85c1e9"])
	}
}

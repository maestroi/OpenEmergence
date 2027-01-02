package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

func TestStateJSONShape(t *testing.T) {
	w := sim.NewWorld(42)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var st struct {
		Seed      int64            `json:"seed"`
		Tick      int              `json:"tick"`
		Day       int              `json:"day"`
		Time      string           `json:"time"`
		Rain      bool             `json:"rain"`
		Tiles     []int            `json:"tiles"`
		Villagers []map[string]any `json:"villagers"`
		Feed      []map[string]any `json:"feed"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		t.Fatal(err)
	}
	if st.Seed != 42 {
		t.Errorf("seed: want 42, got %d", st.Seed)
	}
	if len(st.Tiles) != 4096 {
		t.Errorf("tiles: want 4096, got %d", len(st.Tiles))
	}
	if len(st.Villagers) != 20 {
		t.Errorf("villagers: want 20, got %d", len(st.Villagers))
	}
	for _, v := range st.Villagers {
		for _, k := range []string{"id", "name", "x", "y", "hunger", "energy", "health", "carry", "action", "last"} {
			if _, ok := v[k]; !ok {
				t.Errorf("villager missing field %q: %+v", k, v)
			}
		}
	}
	if st.Feed == nil {
		t.Error("feed must be a JSON array, got null")
	}
}

func TestIndexServedAtRoot(t *testing.T) {
	w := sim.NewWorld(42)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/classic")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("GET /: want 200, got %d", resp.StatusCode)
	}
	// Read the whole body: a single Read can return a partial buffer, and
	// the page grew past one chunk when M4a added the feed/selection panel.
	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	// The page draws the village through the vendored PixiJS (M1a rung-1
	// second half): PixiJS creates its own canvas at runtime, so the markup
	// carries the renderer scripts instead of a hand-made <canvas>.
	page := strings.ToLower(string(buf))
	for _, want := range []string{`src="/vendor/pixi.min.js"`, `src="/app.js"`} {
		if !strings.Contains(page, want) {
			t.Fatalf("index page must load the renderer (%s)", want)
		}
	}
}

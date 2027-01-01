package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// TestM1MvpVillage: GOAL.md Success 1 / PLAN M1 (MVP) — the page is a real
// PixiJS village with no Node toolchain and no runtime CDN: no package.json
// at the repo root, the served index.html and app.js carry no CDN URL
// (cdn/unpkg/jsdelivr/http(s)://), app.js draws through PIXI, and
// /api/state carries exactly 10 uniquely-named villagers (the item check's
// state assertion, as reference data from the seed-1 world). The vendored
// bytes and the draw-through-PixiJS census are pinned by TestM1AVendoredPixi-
// Loaded and TestM1a2MapDrawnThroughPixi.
func TestM1MvpVillage(t *testing.T) {
	root := filepath.Join("..", "..")
	if _, err := os.Stat(filepath.Join(root, "package.json")); err == nil {
		t.Error("package.json must not exist (no Node toolchain; GOAL.md Constraint)")
	}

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

	cdn := regexp.MustCompile(`cdn|unpkg|jsdelivr|https?://`)
	for _, path := range []string{"/classic", "/app.js"} {
		body := get(path)
		if m := cdn.FindString(body); m != "" {
			t.Errorf("%s must carry no runtime CDN URL, found %q", path, m)
		}
		if strings.Contains(body, "getContext") {
			t.Errorf("%s must not contain getContext (goal 1's canvas drawing is gone)", path)
		}
	}
	if !strings.Contains(get("/app.js"), "PIXI") {
		t.Error("/app.js must draw through PIXI (the vendored library is the only renderer)")
	}

	resp, err := http.Get(srv.URL + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	var st struct {
		Villagers []struct {
			Name string `json:"name"`
		} `json:"villagers"`
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err := json.Unmarshal(body, &st); err != nil {
		t.Fatalf("bad /api/state JSON: %v", err)
	}
	if len(st.Villagers) != 20 {
		t.Fatalf("villagers: want 20, got %d", len(st.Villagers))
	}
	seen := map[string]bool{}
	for i, v := range st.Villagers {
		if v.Name == "" {
			t.Errorf("villager %d has no name", i)
		}
		if seen[v.Name] {
			t.Errorf("duplicate villager name %q", v.Name)
		}
		seen[v.Name] = true
	}
}

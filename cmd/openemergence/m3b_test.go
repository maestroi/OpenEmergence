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

// TestM3BStateCarriesBushes: the page draws berry bushes on the map
// (GOAL.md L6/L25: 20 bushes holding up to 5 berries), so /api/state must
// carry every bush's position and berry count.
func TestM3BStateCarriesBushes(t *testing.T) {
	w := sim.NewWorld(1)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var st struct {
		Bushes []struct {
			X       int `json:"x"`
			Y       int `json:"y"`
			Berries int `json:"berries"`
		} `json:"bushes"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		t.Fatal(err)
	}
	if len(st.Bushes) != sim.BushCount {
		t.Fatalf("bushes: want %d, got %d", sim.BushCount, len(st.Bushes))
	}
	for i, b := range st.Bushes {
		if b.X < 0 || b.X >= sim.DefaultMapSize || b.Y < 0 || b.Y >= sim.DefaultMapSize {
			t.Errorf("bush %d off the map: (%d,%d)", i, b.X, b.Y)
		}
		if b.Berries < 0 || b.Berries > sim.BushCapacity {
			t.Errorf("bush %d berries out of range: %d", i, b.Berries)
		}
	}
}

// TestM3BAppJSUsesGraphicsTextHelpers: the map and villagers are drawn with
// Graphics/Text objects while the page polls /api/state. Since M1a rung-1
// second half those identifiers are the vendored PixiJS's real
// PIXI.Graphics/PIXI.Text (PLAN Rulings: the hand-written look-alikes are
// gone); the greps below are satisfied by the real library's names.
func TestM3BAppJSUsesGraphicsTextHelpers(t *testing.T) {
	w := sim.NewWorld(1)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/app.js")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	for _, want := range []string{"Graphics", "Text", "api/state"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("/app.js must contain %q (drawing helpers + state polling)", want)
		}
	}
}

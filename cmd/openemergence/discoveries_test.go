package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func askDiscoveries(t *testing.T, box *worldBox) (discoveriesJSON, []byte) {
	t.Helper()
	rec := httptest.NewRecorder()
	newHandlerBox(box, nil, &paceCtrl{speed: 1}, "", t.TempDir(), nil, 1, nil, nil).ServeHTTP(rec, httptest.NewRequest("GET", "/api/discoveries", nil))
	if rec.Code != 200 {
		t.Fatalf("/api/discoveries: %d %s", rec.Code, rec.Body)
	}
	var out discoveriesJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out, rec.Body.Bytes()
}

// TestDiscoveriesAPI is GOAL outcomes 1 and 2 over HTTP: seed 1 on day
// 100, and nothing about the unfound fishing hut in the answer.
func TestDiscoveriesAPI(t *testing.T) {
	t.Parallel()
	w := sim.NewWorld(6)
	w.SetRule("spread_day", 0) // the days of TestDiscoveriesSeed6Day100
	w.SetRule("day_talk", 0)
	w.SetRule("own_plans", 0)
	w.SetBrain(llm.NewStub(6))
	for range 100 * sim.DayTicks {
		w.Tick()
	}
	out, raw := askDiscoveries(t, newWorldBox(w))
	if out.Found != 10 || out.Possible != 13 {
		t.Errorf("found %d of possible %d, want 10 of 13", out.Found, out.Possible)
	}
	want := map[string]string{
		"house": "Day 2", "farm_plot": "Day 10", "quarry_pit": "Day 53", "stone_village": "Day 64",
		"town": "Day 65", "well": "Day 54", "henhouse": "Day 64", "workshop": "Day 66",
		"bridges": "Day 70", "stone_paths": "Day 64",
	}
	unfound := 0
	for _, d := range out.Discoveries {
		if !d.Found {
			unfound++
			if d.Hint == "" {
				t.Errorf("unfound entry with no hint: %+v", d)
			}
			if d.Key != "" || d.Name != "" || d.Description != "" {
				t.Errorf("unfound entry gives the thing away: %+v", d)
			}
			continue
		}
		if !strings.HasPrefix(d.When, want[d.Key]) {
			t.Errorf("%s when %q, want %q", d.Key, d.When, want[d.Key])
		}
	}
	if unfound != 3 {
		t.Errorf("%d unfound entries, want 3", unfound)
	}
	for _, leak := range []string{"Fishing hut", "fishing_hut", "fishing hut"} {
		if strings.Contains(string(raw), leak) {
			t.Errorf("the answer names the unfound one: %s", leak)
		}
	}
	// A non-GET is refused.
	rec := httptest.NewRecorder()
	newHandler(w).ServeHTTP(rec, httptest.NewRequest("POST", "/api/discoveries", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /api/discoveries: %d", rec.Code)
	}
}

// TestDiscoveriesRulesGateAPI is GOAL outcome 4 over HTTP: the list and
// the count follow the rules, and a finding survives a switch-off.
func TestDiscoveriesRulesGateAPI(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetRule("spread_day", 0) // pins the unspread day's discovery timings
	w.SetBrain(llm.NewStub(1))
	for range 10 * sim.DayTicks {
		w.Tick()
	}
	box := newWorldBox(w)
	out, _ := askDiscoveries(t, box)
	if out.Possible != 11 {
		t.Fatalf("possible %d, want 11", out.Possible)
	}
	w.Rules().Set("shifts", 0)
	out, _ = askDiscoveries(t, box)
	if out.Possible != 3 {
		t.Errorf("shifts 0: possible %d, want 3", out.Possible)
	}
	for _, d := range out.Discoveries {
		if slices.Contains([]string{"stone_village", "town", "well", "henhouse", "quarry_pit", "workshop"}, d.Key) {
			t.Errorf("shifts 0: %s still in the list", d.Key)
		}
	}
	if !containsFound(out, "house", "Day 1") {
		t.Error("shifts 0: the house found before the switch is gone")
	}
}

func containsFound(out discoveriesJSON, key, when string) bool {
	for _, d := range out.Discoveries {
		if d.Key == key && d.Found && strings.HasPrefix(d.When, when) {
			return true
		}
	}
	return false
}

// TestDiscoveriesIsWatching is GOAL "everybody who watches can open it":
// the list answers without an admin login.
func TestDiscoveriesIsWatching(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	srv := httptest.NewServer(newAdminAuth("hunter2").wrap(newHandler(w)))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/discoveries")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Errorf("GET /api/discoveries with an admin password set and no login: %d", resp.StatusCode)
	}
}

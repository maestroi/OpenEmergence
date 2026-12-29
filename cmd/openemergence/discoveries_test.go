package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
	w := sim.NewWorld(1)
	w.SetRule("land", 0)       // the days are from before land
	w.SetRule("care", 0)       // and long lives
	w.SetRule("real_names", 0) // and old seed names
	w.SetRule("go_home", 0)    // and from before go_home
	w.SetRule("life_days", 120)
	w.SetRule("child_days", 12)
	w.SetBrain(llm.NewStub(1))
	for range 100 * sim.DayTicks {
		w.Tick()
	}
	out, raw := askDiscoveries(t, newWorldBox(w))
	if out.Found != 8 || out.Possible != 10 {
		t.Errorf("found %d of possible %d, want 8 of 10", out.Found, out.Possible)
	}
	want := map[string]string{
		"house": "Day 3", "farm_plot": "Day 8", "stone_village": "Day 38",
		"town": "Day 39", "henhouse": "Day 39", "quarry_pit": "Day 39",
		"workshop": "Day 40", "well": "Day 75",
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
	if unfound != 2 {
		t.Errorf("%d unfound entries, want 2", unfound)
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
	w.SetBrain(llm.NewStub(1))
	for range 10 * sim.DayTicks {
		w.Tick()
	}
	box := newWorldBox(w)
	out, _ := askDiscoveries(t, box)
	if out.Possible != 10 {
		t.Fatalf("possible %d, want 10", out.Possible)
	}
	w.Rules().Set("town", 0)
	out, _ = askDiscoveries(t, box)
	if out.Possible != 6 {
		t.Errorf("town 0: possible %d, want 6", out.Possible)
	}
	for _, d := range out.Discoveries {
		if d.Key == "quarry_pit" || d.Key == "workshop" || d.Key == "town" {
			t.Errorf("town 0: %s still in the list", d.Key)
		}
	}
	if !containsFound(out, "house", "Day 3") {
		t.Error("town 0: the house found before the switch is gone")
	}
	w.Rules().Set("town", 1)
	w.Rules().Set("nature", 0)
	if out, _ = askDiscoveries(t, box); out.Possible != 9 {
		t.Errorf("nature 0: possible %d, want 9", out.Possible)
	}
	w.Rules().Set("nature", 1)
	w.Rules().Set("evolve", 0)
	out, _ = askDiscoveries(t, box)
	for _, key := range []string{"stone_village", "town", "well", "henhouse", "quarry_pit", "workshop"} {
		for _, d := range out.Discoveries {
			if d.Key == key {
				t.Errorf("evolve 0: %s still in the list", key)
			}
		}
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

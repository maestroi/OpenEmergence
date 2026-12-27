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

func askFamilies(t *testing.T, box *worldBox) familiesJSON {
	t.Helper()
	rec := httptest.NewRecorder()
	newHandlerBox(box, nil, &paceCtrl{speed: 1}, "", t.TempDir(), nil, 1, nil, nil).ServeHTTP(rec, httptest.NewRequest("GET", "/api/families", nil))
	if rec.Code != 200 {
		t.Fatalf("/api/families: %d %s", rec.Code, rec.Body)
	}
	var out familiesJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestFamiliesAPI is outcome 1 over HTTP: day 0 has twenty families of
// one, day 100 has fewer alive than ever, the living come first biggest
// on top, and the dead stand below with the day the last one died.
func TestFamiliesAPI(t *testing.T) {
	t.Parallel()
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	out := askFamilies(t, newWorldBox(w))
	if len(out.Families) != 20 {
		t.Fatalf("day 0: %d families, want 20", len(out.Families))
	}
	for _, f := range out.Families {
		if f.Alive != 1 || f.Ever != 1 || f.DiedOut || f.SinceDay != 0 {
			t.Errorf("day 0: %+v", f)
		}
	}
	for range 100 * sim.DayTicks {
		w.Tick()
	}
	out = askFamilies(t, newWorldBox(w))
	alive, dead := 0, 0
	lastAlive := 1 << 30
	for _, f := range out.Families {
		if f.DiedOut {
			dead++
			if f.LastDay <= 0 || f.LastName == "" {
				t.Errorf("died-out family without its last one: %+v", f)
			}
		} else {
			alive++
			if f.Alive > lastAlive {
				t.Errorf("living families are not biggest first: %d after %d", f.Alive, lastAlive)
			}
			lastAlive = f.Alive
		}
	}
	if alive < 8 || alive > 14 {
		t.Errorf("day 100: %d families alive, want 8-14", alive)
	}
	if dead == 0 {
		t.Error("day 100: no family has died out yet")
	}
	// A non-GET is refused.
	rec := httptest.NewRecorder()
	newHandler(w).ServeHTTP(rec, httptest.NewRequest("POST", "/api/families", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /api/families: %d", rec.Code)
	}
}

// TestFamiliesInState is the panel's full name: /api/state carries each
// villager's family name and number, and the same name is in the list.
func TestFamiliesInState(t *testing.T) {
	t.Parallel()
	w := sim.NewWorld(2)
	w.SetBrain(llm.NewStub(2))
	for range 10 * sim.DayTicks {
		w.Tick()
	}
	rec := httptest.NewRecorder()
	newHandler(w).ServeHTTP(rec, httptest.NewRequest("GET", "/api/state", nil))
	if rec.Code != 200 {
		t.Fatalf("/api/state: %d %s", rec.Code, rec.Body)
	}
	var st stateJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if len(st.Villagers) == 0 {
		t.Fatal("no villagers in the state")
	}
	for _, v := range st.Villagers {
		if v.FamilyName == "" || v.FamilyID == 0 {
			t.Errorf("%s has no family name in the state", v.Name)
		}
	}
	out := askFamilies(t, newWorldBox(w))
	names := map[string]bool{}
	for _, f := range out.Families {
		names[f.Name] = true
	}
	if !names[st.Villagers[0].FamilyName] {
		t.Errorf("%q is not in the families list", st.Villagers[0].FamilyName)
	}
	if !strings.Contains(string(rec.Body.Bytes()), `"family_name":"`+st.Villagers[0].FamilyName+`"`) {
		t.Error("the state does not carry family_name")
	}
}

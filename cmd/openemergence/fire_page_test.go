package main

// goal-9 M2 (PLAN M2): /api/state's buildingJSON carries `burning` ("smoke" or
// "flames", never the tick count — the page would redraw all the time otherwise
// — omitted when nothing burns) and `ruin` (true, omitted otherwise), so the
// page draws fire over a roof and a ruin in the building's place. The world is
// the check's own: seed 1, 30 days, `fire_burn` 30 and `fire_buckets` 200.

import (
	"encoding/json"
	"testing"

	"openemergence/internal/sim"
)

// fireWorld is the check's own world: seed 1, 30 days (ending at midnight),
// `fire_burn` 30 and `fire_buckets` 200 so later items cannot save the house.
func fireWorld(t *testing.T) *sim.World {
	t.Helper()
	w := sim.NewWorld(1)
	if err := w.SetRule("fire_burn", 30); err != nil {
		t.Fatal(err)
	}
	if err := w.SetRule("fire_buckets", 200); err != nil {
		t.Fatal(err)
	}
	brain, err := newBrain("stub", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	w.SetBrain(brain)
	w.SetSafetyNet(true)
	for w.TickCount() < 30*sim.DayTicks {
		w.Tick()
	}
	return w
}

func TestFirePageState(t *testing.T) {
	w := fireWorld(t)
	house := -1
	for i, b := range w.Buildings() {
		if b.Kind == "house" && b.Done {
			house = i
			break
		}
	}
	if house < 0 {
		t.Fatal("seed 1 has no finished house on day 30")
	}
	at := w.Buildings()[house]
	bj := func() map[string]any {
		raw, err := json.Marshal(stateOf(w, nil).Buildings)
		if err != nil {
			t.Fatal(err)
		}
		var list []map[string]any
		if err := json.Unmarshal(raw, &list); err != nil {
			t.Fatal(err)
		}
		for _, m := range list {
			if m["kind"] == at.Kind && m["x"] == float64(at.X) && m["y"] == float64(at.Y) {
				return m
			}
		}
		t.Fatal("the state has no such house")
		return nil
	}
	m := bj()
	if _, ok := m["burning"]; ok {
		t.Error("an unburned building carries burning")
	}
	if _, ok := m["ruin"]; ok {
		t.Error("a standing building carries ruin")
	}
	if err := w.AdminFire(house); err != nil {
		t.Fatal(err)
	}
	if m = bj(); m["burning"] != "smoke" {
		t.Errorf("the struck building burns %v, want smoke", m["burning"])
	}
	for range 10 { // Burn 1+10 > 6: past the smoke
		w.Tick()
	}
	if m = bj(); m["burning"] != "flames" {
		t.Errorf("the building burns %v after the smoke, want flames", m["burning"])
	}
	for i := 0; i < 100; i++ {
		w.Tick()
		if m = bj(); m["ruin"] == true {
			break
		}
	}
	if m["ruin"] != true {
		t.Error("the building never became a ruin in the state")
	}
	if _, ok := m["burning"]; ok {
		t.Error("the ruin still carries burning")
	}
}

package main

import (
	"encoding/json"
	"testing"

	"openemergence/internal/sim"
)

// TestVillageStateSurface pins the M1a /api/state contract (PLAN "Contracts
// the checks rely on"): a top-level `village` block (storehouse stock,
// population, births, deaths, sleeping-outside, open sites), the `buildings`
// list, and per-villager `job`, `is_child`, `home` and `family`. The stock
// world (GOAL.md "How a person uses it") serves 20 villagers and one finished
// storehouse beside the field with 20 food + 10 wood.
func TestVillageStateSurface(t *testing.T) {
	w := sim.NewWorld(1)
	b, err := json.Marshal(stateOf(w, nil))
	if err != nil {
		t.Fatalf("marshal state: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("unmarshal state: %v", err)
	}
	v, ok := m["village"].(map[string]any)
	if !ok {
		t.Fatalf("/api/state lacks the village block: %s", string(b[:min(len(b), 200)]))
	}
	want := map[string]float64{"food": 20, "wood": 10, "stone": 0, "fish": 0, // starting_stock 20 (the GOAL-4 stock world, M1a golden)
		"population": 20, "births": 0, "deaths": 0, "sleeping_outside": 20}
	for k, want := range want {
		if got, ok := v[k].(float64); !ok || got != want {
			t.Errorf("village.%s = %v, want %v", k, v[k], want)
		}
	}
	if sites, ok := v["sites"].([]any); !ok || len(sites) != 0 {
		t.Errorf("village.sites = %v, want an empty list (no sites yet)", v["sites"])
	}
	bs, ok := m["buildings"].([]any)
	if !ok || len(bs) != 1 {
		t.Fatalf("buildings = %v, want exactly the stock storehouse", m["buildings"])
	}
	b0, _ := bs[0].(map[string]any)
	if b0["kind"] != "storehouse" || b0["done"] != true {
		t.Errorf("buildings[0] = %v, want a finished storehouse", b0)
	}
	if _, ok := b0["x"].(float64); !ok {
		t.Errorf("buildings[0] lacks x: %v", b0)
	}
	vs, _ := m["villagers"].([]any)
	if len(vs) != 20 {
		t.Fatalf("villagers: %d, want 20 (GOAL-4 default)", len(vs))
	}
	v0, _ := vs[0].(map[string]any)
	if v0["job"] != "none" {
		t.Errorf("villager job = %v, want none (no jobs yet)", v0["job"])
	}
	if v0["is_child"] != false {
		t.Errorf("villager is_child = %v, want false", v0["is_child"])
	}
	if v0["home"] != nil {
		t.Errorf("villager home = %v, want null (no houses)", v0["home"])
	}
	if fam, ok := v0["family"].([]any); !ok || len(fam) != 0 {
		t.Errorf("villager family = %v, want an empty list", v0["family"])
	}
}

package sim

import "testing"

// The economy knobs (internal/sim/economy.go): the free routing numbers of
// the village economy live in one struct, defaults keep the committed
// behaviour. These tests pin the gate semantics the M1 banking shapes sweep
// (NOTES 2026-12-22, M1 re-filed session); they fail on the pre-knob tree
// (no Economy, no SustainAllows).

func withKnobs(t *testing.T, k EconomyKnobs) {
	t.Helper()
	old := Economy
	Economy = k
	t.Cleanup(func() { Economy = old })
}

func TestEconomyDefaultsKeepCommittedBehaviour(t *testing.T) {
	// Env is unset in tests; the defaults are the committed numbers.
	if Economy.SustainMode != 0 || Economy.FishHold != 2 || Economy.BankHungerAt != 65 {
		t.Errorf("defaults drifted: %+v", Economy)
	}
	if Economy.HutChain != 0 || Economy.Shore != 0 {
		t.Errorf("the chain defaults drifted: %+v", Economy)
	}
	if Economy.SustainFisher || Economy.SuppressEat || Economy.RoomFix || Economy.AdjDeposit || Economy.TakeMatOnly {
		t.Errorf("a default knob is on: %+v", Economy)
	}
}

func TestFirstBuildTileShoreNearWater(t *testing.T) {
	// The shore-side placement (M1 chain): the legal storehouse tile closest
	// to water must beat the storehouse-distance tile on water distance, and
	// must itself be legal (the propose rules hold). Red on the pre-knob tree
	// (no firstBuildTileShore).
	w := NewWorld(1)
	// proposeReason gates on the village's materials too — stock them so the
	// footprint legality is what the scan measures.
	w.village.Wood, w.village.Stone = 20, 10
	sx, sy := w.firstBuildTileShore("storehouse")
	if sx < 0 {
		t.Fatalf("no legal storehouse tile at all")
	}
	if r := w.proposeReason("storehouse", sx, sy); r != "" {
		t.Errorf("the shore tile is illegal: %s", r)
	}
	dx, dy := w.firstBuildTile("storehouse")
	dist := w.waterDistMap()
	shoreD, defD := 1<<30, 1<<30
	for _, p := range [][2]int{{sx, sy}, {dx, dy}} {
		// the footprint's nearest-tile water distance
		d := 1 << 30
		for yy := p[1]; yy < p[1]+2; yy++ {
			for xx := p[0]; xx < p[0]+2; xx++ {
				if v := dist[yy*MapSize+xx]; v >= 0 && v < d {
					d = v
				}
			}
		}
		if p[0] == sx {
			shoreD = d
		} else {
			defD = d
		}
	}
	if shoreD >= defD {
		t.Errorf("shore tile water distance %d not below the default %d", shoreD, defD)
	}
	// The hut tile: legal and by the water (the 4-tick fish scales within 5).
	hx, hy := w.firstBuildTileShore("fishing_hut")
	if hx < 0 {
		t.Fatalf("no legal fishing_hut tile at all")
	}
	if r := w.proposeReason("fishing_hut", hx, hy); r != "" {
		t.Errorf("the shore hut tile is illegal: %s", r)
	}
}

func TestSustainAllowsSurplusBranch(t *testing.T) {
	// The surplus branch reproduces the committed gate exactly: alive >= 15
	// and Food+Fish > 2*alive (GOAL's birth number).
	w := NewWorld(1) // 20 villagers, 20 food
	withKnobs(t, EconomyKnobs{})
	if w.SustainAllows(0) {
		t.Errorf("20 food at pop 20 is below the line (20 < 40): work must stay latent")
	}
	w.village.Food = 40
	if w.SustainAllows(0) {
		t.Errorf("Food+Fish 40 is not > 2*20 = 40: the gate is strict")
	}
	w.village.Food = 41
	if !w.SustainAllows(0) {
		t.Errorf("Food+Fish 41 > 40 at pop 20: the surplus line must open the work")
	}
	// Below 15 hands the surplus never opens (the small mechanics world).
	w2 := NewWorldScaled(1, 14, 1)
	w2.village.Food = 100
	if w2.SustainAllows(0) {
		t.Errorf("14 villagers: the surplus gate needs 15 hands")
	}
}

func TestSustainAllowsModeGates(t *testing.T) {
	// Mode 1: below the surplus line, work runs only while no site is open
	// (the banking shape that preserves the house chain).
	w := NewWorld(1) // no open sites at the start
	withKnobs(t, EconomyKnobs{SustainMode: 1})
	if !w.SustainAllows(0) {
		t.Errorf("mode 1 with no open site must allow the work below the line")
	}
	// Mode 2: the §15 buffer gate — Food >= 12.
	withKnobs(t, EconomyKnobs{SustainMode: 2})
	w.village.Food = 12
	if !w.SustainAllows(0) {
		t.Errorf("mode 2 with Food 12 must allow the work")
	}
	w.village.Food = 11
	if w.SustainAllows(0) {
		t.Errorf("mode 2 with Food 11 must keep the work latent")
	}
	// Mode 3: both.
	withKnobs(t, EconomyKnobs{SustainMode: 3})
	w.village.Food = 12
	if !w.SustainAllows(0) {
		t.Errorf("mode 3 with no site and Food 12 must allow the work")
	}
	w.village.Food = 11
	if w.SustainAllows(0) {
		t.Errorf("mode 3 with Food 11 must keep the work latent")
	}
}

func TestSustainAllowsFisherOnly(t *testing.T) {
	w := NewWorld(1)
	withKnobs(t, EconomyKnobs{SustainMode: 1, SustainFisher: true})
	w.villagers[0].Job = "none"
	if w.SustainAllows(0) {
		t.Errorf("fisher-only sustain must keep a jobless villager's work latent")
	}
	w.villagers[0].Job = "fisher"
	if !w.SustainAllows(0) {
		t.Errorf("fisher-only sustain must allow the fisher's work")
	}
	w.villagers[0].Job = "builder"
	if w.SustainAllows(0) {
		t.Errorf("fisher-only sustain must keep a builder's work latent")
	}
}

func TestSuppressRoutineEatGate(t *testing.T) {
	w := NewWorld(1)
	v := &w.villagers[0]
	v.Carry = 0 // some stock villagers spawn with carried food
	withKnobs(t, EconomyKnobs{})
	if w.SuppressRoutineEat(0) {
		t.Errorf("the default keeps the routine meal")
	}
	withKnobs(t, EconomyKnobs{SuppressEat: true})
	v.CarryFish = 1
	v.Hunger = 80
	if !w.SuppressRoutineEat(0) {
		t.Errorf("a fish-only carrier under the health line banks instead of eating")
	}
	v.Hunger = HealthHungerAt // 90: at the health line the meal stands
	if w.SuppressRoutineEat(0) {
		t.Errorf("hunger 90 is not < 90: the meal stands at the health line")
	}
	v.Hunger = 95
	if w.SuppressRoutineEat(0) {
		t.Errorf("past the health line the meal stands (self-preservation)")
	}
	v.Hunger = 80
	v.Carry = 1 // carrying berries too: not a fish-only carrier
	if w.SuppressRoutineEat(0) {
		t.Errorf("a carrier with carried food eats")
	}
}

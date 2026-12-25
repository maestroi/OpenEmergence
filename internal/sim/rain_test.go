package sim

// M5a (GOAL.md L9/L25 — the reference data): rain lasts one game day, and a
// planted field tile ripens in 288 ticks dry, 144 while it rains ("crops grow
// twice as fast while it lasts"). GOAL.md is the only reference; no external
// spec exists.

import "testing"

// plantOn moves villager 0 onto field tile fi and plants it through the
// engine's action check (GOAL.md L26: plant on the field), reporting refusal.
func plantOn(t *testing.T, w *World, fi int) bool {
	t.Helper()
	v := &w.villagers[0]
	v.X, v.Y = w.field[fi].X, w.field[fi].Y
	v.path = nil
	return w.execute(0, Decision{Action: "plant", Reason: "test"})
}

func TestRainLastsOneGameDay(t *testing.T) {
	w := NewWorld(1)
	if w.IsRaining() {
		t.Fatal("a fresh world must not be raining")
	}
	w.Rain()
	if !w.IsRaining() {
		t.Fatal("Rain() must make it rain")
	}
	for i := 0; i < DayTicks; i++ {
		w.Tick()
	}
	if !w.IsRaining() {
		t.Fatalf("rain must last one game day (%d ticks), ended at tick %d", DayTicks, w.CurrentTick())
	}
	w.Tick()
	if w.IsRaining() {
		t.Fatal("rain must end after one game day")
	}
}

func TestRainCropsRipen144WhileRaining(t *testing.T) {
	w := NewWorld(1)
	if !plantOn(t, w, 0) {
		t.Fatal("planting on a field tile must be possible")
	}
	w.Rain()
	for i := 0; i < DayTicks-1; i++ {
		w.Tick()
	}
	if w.field[0].Ripe() {
		t.Fatal("crop must not be ripe before 144 ticks of rain")
	}
	w.Tick() // tick 144: 144 ticks x 2 (twice as fast, GOAL.md L9) = 288 growth
	if !w.field[0].Ripe() {
		t.Fatalf("crop must ripen in 144 ticks while it rains (growth %d)", w.field[0].Growth)
	}
}

func TestRainCropsRipen288Dry(t *testing.T) {
	w := NewWorld(1)
	if !plantOn(t, w, 0) {
		t.Fatal("planting on a field tile must be possible")
	}
	for i := 0; i < CropRipeTicks-1; i++ {
		w.Tick()
	}
	if w.field[0].Ripe() {
		t.Fatal("crop must not be ripe before 288 dry ticks")
	}
	w.Tick()
	if !w.field[0].Ripe() {
		t.Fatalf("crop must ripen in 288 dry ticks (growth %d)", w.field[0].Growth)
	}
}

func TestRainPlantHarvestOnField(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	if !plantOn(t, w, 0) {
		t.Fatal("planting on a field tile must be possible")
	}
	// Harvesting an unripe crop is impossible (GOAL.md L26: the engine
	// refuses impossible actions).
	if w.execute(0, Decision{Action: "harvest"}) {
		t.Fatal("harvesting an unripe crop must be refused")
	}
	for i := 0; i < CropRipeTicks; i++ {
		w.Tick()
	}
	if !w.field[0].Ripe() {
		t.Fatal("crop must be ripe after 288 dry ticks")
	}
	carry := w.villagers[0].Carry
	if !w.execute(0, Decision{Action: "harvest"}) {
		t.Fatal("harvesting a ripe crop must be possible")
	}
	if w.villagers[0].Carry != carry+3 { // harvest_food 3 (M3-pre rebalance)
		t.Fatalf("harvest must give 3 food, carry %d -> %d", carry, w.villagers[0].Carry)
	}
	if w.field[0].Planted {
		t.Fatal("a harvested tile must be bare again")
	}
	// Planting off the field is impossible.
	found := false
	for i := 0; i < MapSize*MapSize && !found; i++ {
		x, y := i%MapSize, i/MapSize
		if w.tiles[i] == Grass && !w.isField(i) {
			w.villagers[1].X, w.villagers[1].Y = x, y
			found = true
		}
	}
	if !found {
		t.Fatal("no grass tile off the field to test refusal")
	}
	if w.execute(1, Decision{Action: "plant"}) {
		t.Fatal("planting off the field must be refused")
	}
}

func TestRainFieldInStateHash(t *testing.T) {
	w := NewWorld(1)
	before := w.StateHash()
	plantOn(t, w, 0)
	if w.StateHash() == before {
		t.Fatal("the state hash must cover the field (GOAL.md L32: every bush and field)")
	}
}

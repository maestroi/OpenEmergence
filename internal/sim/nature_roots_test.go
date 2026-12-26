package sim

import "testing"

// TestNatureRoots is goal-8 M3: winter roots. With natureOn(), rootsNow() is
// true in winter and in the last days of autumn when a crop planted now would
// not ripen before winter in dry weather (fewer than CropRipeTicks ticks left,
// from Season()); planting sets the tile's Roots to it, at both places a
// square is planted (plant, and the tool farmer's replant in the harvest tick).
// In the growth loop roots grow like grain outside winter; in winter grain
// rests and roots grow 1 every second tick counted from w.tick, rain or not.
// Harvesting a root tile gives root_food instead of harvest_food (also in
// work(), where the farmer asks for room in hand); a bare square has no Roots.
// With years 0 there is no winter and only grain; with nature 0 nothing grows
// in winter.

// rootsWorld is a world with nature on and every villager dead, so the field
// legs see only the growth loop and the execute hooks, no wandering hands.
func rootsWorld(seed int64) *World {
	w := NewWorld(seed)
	if err := w.Rules().Set("nature", 1); err != nil {
		panic(err)
	}
	w.Tick() // the calendar begins: yearsTick sets calendar.Start on the first tick
	for i := range w.villagers {
		w.villagers[i].Dead = true
	}
	return w
}

// winterTick is the first tick of winter (Season: 3 seasons of seasonDays).
func winterTick(w *World) int { return w.calendar.Start + 3*seasonDays*DayTicks }

func TestNatureRoots(t *testing.T) {
	// --- roots planted on the first day of winter are ripe within 5 days
	// while the grain beside them did not grow ---
	{
		w := rootsWorld(41)
		w.tick = 10 * DayTicks // summer: the grain beside plants as grain
		w.villagers[0].X, w.villagers[0].Y = w.field[1].X, w.field[1].Y
		if !w.execute(0, Decision{Action: "plant"}) {
			t.Fatal("plant refused on a bare field tile")
		}
		if w.field[1].Roots {
			t.Fatal("summer planting holds roots")
		}
		w.tick = winterTick(w) // the first day of winter
		w.villagers[0].X, w.villagers[0].Y = w.field[0].X, w.field[0].Y
		if !w.execute(0, Decision{Action: "plant"}) {
			t.Fatal("plant refused on the first day of winter")
		}
		if !w.field[0].Roots {
			t.Fatal("winter planting holds no roots")
		}
		for i := range w.villagers {
			w.villagers[i].Dead = true
		}
		for k := 0; k < 3*DayTicks; k++ {
			w.Tick()
		}
		if w.field[0].Ripe() {
			t.Fatal("the winter roots are ripe after 3 days, too fast")
		}
		if w.field[1].Growth != 0 {
			t.Fatalf("the grain beside the roots grew %d ticks in winter", w.field[1].Growth)
		}
		for k := 0; k < 2*DayTicks; k++ {
			w.Tick()
		}
		if !w.field[0].Ripe() {
			t.Fatalf("the winter roots are not ripe after 5 days (growth %d)", w.field[0].Growth)
		}
		if w.field[1].Growth != 0 {
			t.Fatalf("the grain beside the roots grew %d ticks in winter", w.field[1].Growth)
		}
	}

	// --- harvesting roots gives root_food, harvesting grain harvest_food ---
	{
		w := rootsWorld(42)
		w.field[0].Planted, w.field[0].Growth, w.field[0].Roots = true, CropRipeTicks, true
		w.villagers[0].Dead = false
		w.villagers[0].Carry = 0 // the founders spawn carrying
		w.villagers[0].X, w.villagers[0].Y = w.field[0].X, w.field[0].Y
		if !w.execute(0, Decision{Action: "harvest"}) {
			t.Fatal("harvest refused on a ripe root tile")
		}
		if got, want := w.villagers[0].Carry, w.Rule("root_food"); got != want {
			t.Fatalf("the root harvest carried %d, want root_food %d", got, want)
		}
		if w.field[0].Planted || w.field[0].Roots {
			t.Fatal("the bare square kept a crop")
		}
		w.field[1].Planted, w.field[1].Growth, w.field[1].Roots = true, CropRipeTicks, false
		w.villagers[0].Carry = 0
		w.villagers[0].X, w.villagers[0].Y = w.field[1].X, w.field[1].Y
		if !w.execute(0, Decision{Action: "harvest"}) {
			t.Fatal("harvest refused on a ripe grain tile")
		}
		if got, want := w.villagers[0].Carry, w.Rule("harvest_food"); got != want {
			t.Fatalf("the grain harvest carried %d, want harvest_food %d", got, want)
		}
	}

	// --- the tool's second planting picks the right crop on both sides of
	// the border: grain where rootsNow() is false, roots where it is true ---
	{
		w := rootsWorld(43)
		w.villagers[0].Tool = 5
		replant := func(tick int, roots bool) bool {
			w.tick = tick
			w.field[2].Planted, w.field[2].Growth, w.field[2].Roots = true, CropRipeTicks, roots
			w.villagers[0].Carry = 0 // each harvest starts with empty hands
			w.villagers[0].X, w.villagers[0].Y = w.field[2].X, w.field[2].Y
			if !w.execute(0, Decision{Action: "harvest"}) {
				t.Fatal("harvest refused on a ripe tile")
			}
			if !w.field[2].Planted {
				t.Fatal("the tool farmer did not plant the square again")
			}
			return w.field[2].Roots
		}
		if got := replant(10*DayTicks, false); got { // summer: grain side
			t.Fatal("the tool farmer planted roots in summer")
		}
		lateAutumn := w.calendar.Start + 29*DayTicks // last day of autumn: 1 day to winter
		if got := replant(lateAutumn, true); !got {
			t.Fatal("the tool farmer planted grain on the last day of autumn")
		}
		if got := replant(winterTick(w), true); !got {
			t.Fatal("the tool farmer planted grain in winter")
		}
		if got := replant(20*DayTicks, false); got { // summer again: grain side
			t.Fatal("the tool farmer planted roots in summer")
		}
	}

	// --- saved halfway it goes on the same ---
	{
		w := rootsWorld(44)
		w.tick = winterTick(w)
		w.villagers[0].X, w.villagers[0].Y = w.field[0].X, w.field[0].Y
		if !w.execute(0, Decision{Action: "plant"}) {
			t.Fatal("plant refused")
		}
		for k := 0; k < 100; k++ {
			w.Tick()
		}
		if w.field[0].Growth == 0 {
			t.Fatal("the roots never grew before the save")
		}
		doc := w.Snapshot()
		w2, err := LoadSave(doc)
		if err != nil {
			t.Fatalf("LoadSave: %v", err)
		}
		for k := 0; k < 300; k++ {
			w.Tick()
			w2.Tick()
		}
		if !w2.field[0].Roots {
			t.Fatal("the loaded tile lost its roots")
		}
		if w.field[0].Growth != w2.field[0].Growth {
			t.Fatalf("the loaded roots grew %d, the saved ones %d", w2.field[0].Growth, w.field[0].Growth)
		}
		if w.StateHash() != w2.StateHash() {
			t.Fatal("the loaded world went another way")
		}
	}

	// --- with nature 0 nothing grows in winter; with years 0 there is no
	// winter and only grain ---
	{
		w := NewWorld(45) // nature 0 is the default
		w.Tick()          // the calendar begins
		for i := range w.villagers {
			w.villagers[i].Dead = true
		}
		w.tick = 10 * DayTicks
		w.villagers[0].X, w.villagers[0].Y = w.field[0].X, w.field[0].Y
		if !w.execute(0, Decision{Action: "plant"}) {
			t.Fatal("plant refused")
		}
		w.field[0].Growth = 50
		w.tick = winterTick(w)
		for k := 0; k < 300; k++ {
			w.Tick()
		}
		if w.field[0].Growth != 50 || w.field[0].Roots {
			t.Fatalf("with nature 0 the winter tile grew (%d) or holds roots", w.field[0].Growth)
		}
		w2 := NewWorld(46)
		if err := w2.Rules().Set("years", 0); err != nil {
			t.Fatal(err)
		}
		w2.Tick() // the calendar begins (and yearsTick keeps it empty with years 0)
		for i := range w2.villagers {
			w2.villagers[i].Dead = true
		}
		w2.tick = winterTick(w2) // with years 0 this is no winter at all
		w2.villagers[0].X, w2.villagers[0].Y = w2.field[0].X, w2.field[0].Y
		if !w2.execute(0, Decision{Action: "plant"}) {
			t.Fatal("plant refused")
		}
		if w2.field[0].Roots {
			t.Fatal("with years 0 the planting holds roots")
		}
		for k := 0; k < 300; k++ {
			w2.Tick()
		}
		if w2.field[0].Growth < 250 {
			t.Fatalf("with years 0 the grain only grew %d ticks — there is no winter", w2.field[0].Growth)
		}
	}
}

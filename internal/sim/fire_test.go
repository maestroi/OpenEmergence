package sim

// goal-9 M1: a house burns down. The village starts the fire by hand (the
// button, AdminFire); the house smokes, flames and burns down to a ruin; the
// rules can put it out and a fire begun at level 0 burns on. M5's fires come
// by themselves, M4's water puts them out — this test is what M1 owes.

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

// fireWorld is a hamlet with disasters on, so a fire may burn.
func fireWorld(t *testing.T, n, stage int) *World {
	t.Helper()
	w := hamlet(t, n, stage)
	w.Rules().Set("disasters", 2)
	return w
}

// storeIndex is the hamlet's storehouse.
func storeIndex(w *World) int {
	for i, b := range w.buildings {
		if b.Kind == "storehouse" {
			return i
		}
	}
	return -1
}

func TestFireBurnsDown(t *testing.T) {
	// A wooden house with nobody near always becomes a ruin after fire_burn
	// ticks, and its residents sleep outside from then on.
	w := fireWorld(t, 20, 0)
	const house = 1 // the hamlet's first house, at (20, 24); the meadow's storehouse is 0
	if err := w.AdminFire(house); err != nil {
		t.Fatal(err)
	}
	if w.fire == nil || w.fire.Level != 2 || w.fire.Homes != 4 || w.fire.Kind != "house" {
		t.Fatalf("the fire began as %+v", w.fire)
	}
	if b := w.buildings[house]; b.Burn != 1 || b.Wet != w.Rule("fire_buckets") {
		t.Errorf("the house is alight with Burn %d, Wet %d, want 1 and %d", b.Burn, b.Wet, w.Rule("fire_buckets"))
	}
	if !said(w, "Fire: smoke over the house at (20, 24), an admin set it alight.") {
		t.Error("the feed does not tell of the smoke")
	}
	var residents []int
	for i, v := range w.villagers {
		if v.Home == house {
			residents = append(residents, i)
		}
	}
	if len(residents) == 0 {
		t.Fatal("nobody lives in the house, so the test shows nothing")
	}
	limit := w.Rule("fire_burn")
	for i := 0; i < limit-1; i++ {
		w.Tick()
		if i == limit-3 && !w.buildings[house].Done {
			t.Error("the house burned down before fire_burn ticks")
		}
	}
	b := w.buildings[house]
	if b.Done || b.Task != "ruin" || b.Ruined != w.tick {
		t.Fatalf("after %d ticks the house is %+v, want a ruin of this tick", limit, b)
	}
	if b.WoodNeed != 0 || b.StoneNeed != 0 || b.Work != 0 || b.Hens != 0 || b.Eggs != 0 {
		t.Errorf("the ruin holds %d/%d/%d and %d hens with %d eggs", b.WoodNeed, b.StoneNeed, b.Work, b.Hens, b.Eggs)
	}
	for _, i := range residents {
		if w.villagers[i].Home != -1 {
			t.Errorf("%s still lives in the ruin (Home %d)", w.villagers[i].Name, w.villagers[i].Home)
		}
	}
	if !said(w, "Fire: the house at (20, 24) has burned down.") {
		t.Error("the feed does not tell of the burn-down")
	}
	if w.fire != nil {
		t.Error("the fire went on with nothing burning")
	}
	if len(w.fires) != 1 {
		t.Fatalf("%d fire records, want 1", len(w.fires))
	}
	r := w.fires[0]
	if r.Start != 0 || r.End != limit-1 || r.Building != "house" || r.X != 20 || r.Y != 24 ||
		r.Cause != "an admin" || len(r.Lost) != 1 || r.Lost[0] != "house" || r.Fought != 0 || len(r.Died) != 0 {
		t.Errorf("the record is %+v", r)
	}
	if !said(w, "Fire: the fire at (20, 24) is out.") {
		t.Error("the feed does not tell that the fire is out")
	}
	if w.Name(house) != "ruin" {
		t.Errorf("the ruin is named %q", w.Name(house))
	}
	if why := w.Reason(house); why == "" || !strings.Contains(why, "burned down on day") {
		t.Errorf("the ruin's reason is %q", why)
	}
	if why := w.busyReason(house); why != "it is a ruin" {
		t.Errorf("a ruin is busy because %q", why)
	}

	// A stone house burns half as fast: a ruin after twice fire_burn ticks.
	w = fireWorld(t, 20, 1)
	w.buildings[house].Level = 1
	if err := w.AdminFire(house); err != nil {
		t.Fatal(err)
	}
	limit = 2 * w.Rule("fire_burn")
	for i := 0; i < limit-1; i++ {
		w.Tick()
		if i == w.Rule("fire_burn")-2 && !w.buildings[house].Done {
			t.Error("the stone house burned down as fast as a wooden one")
		}
	}
	if b := w.buildings[house]; b.Done || b.Task != "ruin" {
		t.Errorf("after %d ticks the stone house is %+v", limit, b)
	}

	// Every refusal has its reason.
	refuse := func(what string, w *World, i int) {
		t.Helper()
		if why := w.fireReason(i); why == "" {
			t.Errorf("%s: building %d can catch fire", what, i)
		}
	}
	w = fireWorld(t, 20, 0)
	w.Rules().Set("evolve", 0)
	refuse("evolve off", w, house)
	w = fireWorld(t, 20, 0)
	w.Rules().Set("fire", 0)
	refuse("fire off", w, house)
	w = fireWorld(t, 20, 0)
	if err := w.AdminFire(house); err != nil {
		t.Fatal(err)
	}
	refuse("a fire burns already", w, 1)
	w = fireWorld(t, 20, 0)
	w.Rain()
	refuse("rain", w, house)
	w = fireWorld(t, 20, 0)
	refuse("no such building", w, -1)
	refuse("no such building", w, len(w.buildings))
	w = fireWorld(t, 20, 0)
	w.buildings = append(w.buildings, Building{Kind: "house", X: 2, Y: 2})
	refuse("not finished", w, len(w.buildings)-1)
	w = fireWorld(t, 20, 0)
	w.buildings = append(w.buildings, Building{Kind: "quarry_pit", X: 2, Y: 2, Done: true})
	refuse("a quarry pit does not burn", w, len(w.buildings)-1)
	w.buildings = append(w.buildings, Building{Kind: "farm_plot", X: 4, Y: 2, Done: true})
	refuse("a farm plot does not burn", w, len(w.buildings)-1)
	w = fireWorld(t, 20, 0)
	w.move = &Move{Old: house, New: house + 1}
	refuse("being moved", w, house)
	refuse("being moved", w, house+1)
	w.move = nil
	w = meadow(t) // one storehouse only
	w.Rules().Set("disasters", 2)
	refuse("the last storehouse", w, 0)
	w = fireWorld(t, 20, 0) // two storehouses: neither is the last
	if why := w.fireReason(storeIndex(w)); why != "" {
		t.Errorf("a storehouse that is not the last one: %q", why)
	}
	w = fireWorld(t, 5, 0) // one house only
	refuse("fewer than half of the houses", w, 1)

	// The button with no building named picks one that can catch fire, by the
	// world's own dice, and records the god action with the picked index.
	wa, wb := fireWorld(t, 20, 0), fireWorld(t, 20, 0)
	if err := wa.AdminFire(-1); err != nil {
		t.Fatal(err)
	}
	if err := wb.AdminFire(-1); err != nil {
		t.Fatal(err)
	}
	if wa.fire == nil || wb.fire == nil || wa.fire.X != wb.fire.X || wa.fire.Y != wb.fire.Y {
		t.Errorf("the button's fire: %+v and %+v", wa.fire, wb.fire)
	}
	g := wa.godLog[len(wa.godLog)-1]
	burning := -1
	for i, bb := range wa.buildings {
		if bb.Burn > 0 {
			burning = i
		}
	}
	if g.Action != "fire" || g.ID != burning || burning < 0 {
		t.Errorf("the god action is %+v, the fire burns %d", g, burning)
	}

	// Saved and loaded in smoke, in flames and as a ruin, the world goes on
	// like one that was never saved.
	for _, moment := range []int{4, 30, 72} { // smoke, flames, ruin
		never, saved := fireWorld(t, 20, 0), fireWorld(t, 20, 0)
		if err := never.AdminFire(house); err != nil {
			t.Fatal(err)
		}
		if err := saved.AdminFire(house); err != nil {
			t.Fatal(err)
		}
		ticks(never, moment)
		ticks(saved, moment)
		loaded, err := LoadSave(saved.Snapshot())
		if err != nil {
			t.Fatalf("tick %d: LoadSave: %v", moment, err)
		}
		loaded.SetBrain(always("builder"))
		if never.StateHash() != loaded.StateHash() {
			t.Fatalf("tick %d: the loaded world is not the saved one", moment)
		}
		for j := 0; j < 20; j++ {
			never.Tick()
			loaded.Tick()
			if never.StateHash() != loaded.StateHash() {
				t.Fatalf("tick %d: the world saved at %d went another way", never.CurrentTick(), moment)
			}
		}
	}

	// ReplaySave is OK, windowed as an autosave is, in flames and as a ruin.
	w = fireWorld(t, 20, 0)
	if err := w.AdminFire(house); err != nil {
		t.Fatal(err)
	}
	ticks(w, 30)
	w.TrimLogs(w.CurrentTick()) // the autosave shape: the window opens here
	ticks(w, 10)
	if r := ReplaySave(w.Snapshot()); !r.OK {
		t.Errorf("a world saved in flames does not replay: tick %d %v", r.DifferTick, r.Err)
	}
	w.TrimLogs(w.CurrentTick())
	ticks(w, 40) // past the ruin: the fire is over, the house is a ruin
	if r := ReplaySave(w.Snapshot()); !r.OK {
		t.Errorf("a world saved as a ruin does not replay: tick %d %v", r.DifferTick, r.Err)
	}

	// disasters from 2 to 0 mid-fire puts the fire out at once, whole.
	w = fireWorld(t, 20, 0)
	if err := w.AdminFire(house); err != nil {
		t.Fatal(err)
	}
	ticks(w, 5)
	w.Rules().Set("disasters", 0)
	w.Tick()
	if w.fire != nil {
		t.Error("the fire went on with disasters 0")
	}
	if b := w.buildings[house]; !b.Done || b.Burn != 0 || b.Wet != 0 {
		t.Errorf("the house was not left whole: %+v", b)
	}
	if len(w.fires) != 1 || len(w.fires[0].Lost) != 0 {
		t.Errorf("the record is %+v", w.fires)
	}
	if !said(w, "Fire: the fire at (20, 24) is out.") {
		t.Error("the feed does not tell that the fire is out")
	}

	// A fire begun at level 0 burns on.
	w = fireWorld(t, 20, 0)
	w.Rules().Set("disasters", 0)
	if err := w.AdminFire(house); err != nil {
		t.Fatal(err)
	}
	if w.fire == nil || w.fire.Level != 0 {
		t.Fatalf("the button's fire began as %+v", w.fire)
	}
	ticks(w, w.Rule("fire_burn")-1)
	if b := w.buildings[house]; b.Task != "ruin" {
		t.Errorf("a fire begun at level 0 did not burn on: %+v", b)
	}
	if len(w.fires) != 1 || len(w.fires[0].Lost) != 1 {
		t.Errorf("the record is %+v", w.fires)
	}
}

// TestFireKeepsOut — goal-9 M3 (GOAL "No dead end": nobody walks into flames
// to reach work, food or bed). A house burns at night, then a storehouse a
// villager walks to with food in hand, then a workshop and a henhouse, one
// after the other: from the second tick of each fire on, nobody living stands
// in the footprint or the door of a burning building and no path crosses
// either; food is still eaten from the other store; disasters 0 mid-fire puts
// the first fire out and its people go home again; and the same world saved
// and loaded halfway goes on the same.
func TestFireKeepsOut(t *testing.T) {
	one := func(t *testing.T) *World {
		t.Helper()
		w := townHamlet(t, 30, 1)
		// The appended villagers carry the job every world names from the
		// start, so a save and a load agree (LoadSave reads "" as "none").
		for i := range w.villagers {
			if w.villagers[i].Job == "" {
				w.villagers[i].Job = "none"
			}
		}
		w.Rules().Set("disasters", 2)
		w.buildings = append(w.buildings,
			Building{Kind: "workshop", X: 14, Y: 24, Done: true, Work: 30},
			Building{Kind: "henhouse", X: 14, Y: 28, Done: true, Work: 18, Hens: 2})
		return w
	}
	// keepOut checks one tick: nobody living stands in the footprint or the
	// door of a burning building, and no path crosses either.
	keepOut := func(t *testing.T, w *World) {
		t.Helper()
		for _, b := range w.buildings {
			if b.Burn == 0 {
				continue
			}
			fw, fh, _ := BuildingSpan(b.Kind)
			on := func(x, y int) bool {
				return x >= b.X && x < b.X+fw &&
					((y >= b.Y && y < b.Y+fh) || (w.layoutOn() && y == b.Y+fh))
			}
			for i := range w.villagers {
				v := &w.villagers[i]
				if v.Dead {
					continue
				}
				if w.fire != nil && v.Name == w.fire.Trapped {
					continue // goal-9 M8a: the trapped one stays inside the flames
				}
				if on(v.X, v.Y) {
					t.Fatalf("tick %d: %s stands in the burning %s at (%d, %d)", w.tick, v.Name, b.Kind, b.X, b.Y)
				}
				for _, s := range v.path {
					if on(s[0], s[1]) {
						t.Fatalf("tick %d: %s's path crosses the burning %s at (%d, %d)", w.tick, v.Name, b.Kind, b.X, b.Y)
					}
				}
			}
		}
	}
	// burnOne lights building i and ticks until the fire is out, checking
	// keepOut from the second tick on.
	burnOne := func(t *testing.T, w *World, i int) *World {
		t.Helper()
		if err := w.AdminFire(i); err != nil {
			t.Fatal(err)
		}
		for n := 0; w.fire != nil; n++ {
			w.Tick()
			if n > 0 {
				keepOut(t, w)
			}
			if n > 4*w.Rule("fire_burn") {
				t.Fatalf("the fire on the %s at (%d, %d) never went out", w.Name(i), w.buildings[i].X, w.buildings[i].Y)
			}
		}
		return w
	}
	run := func(t *testing.T, halfway bool) *World {
		t.Helper()
		w := one(t)
		const house, store, workshop, henhouse, walker = 1, 5, 8, 9, 25
		w.tick = 135 // night (22:00-06:00): the evening walk home is on
		// The house that burns: a villager sleeps in it and another walks to
		// the storehouse at (36, 30) with food in hand.
		w.villagers[0].Sleeping = true
		w.villagers[walker].Carry = 5
		w.villagers[walker].workKind = "build"
		if !w.walkTo(walker, 36, 32, "meal") {
			t.Fatal("the walk to the storehouse did not begin")
		}
		if err := w.AdminFire(house); err != nil {
			t.Fatal(err)
		}
		if w.villagers[0].Sleeping {
			t.Error("startFire did not wake the sleeper whose home burns")
		}
		ticks(w, 5)
		keepOut(t, w)
		// Mid-fire the rule goes to 0: the fire goes out, the house stands
		// whole and its people go home again.
		w.Rules().Set("disasters", 0)
		w.Tick()
		if w.fire != nil {
			t.Fatal("the fire went on with disasters 0")
		}
		if b := w.buildings[house]; !b.Done || b.Burn != 0 {
			t.Fatalf("the house is not whole after the fire is out: %+v", b)
		}
		for i := 0; i <= 4; i++ {
			if d := abs(w.villagers[i].X-w.buildings[house].X) + abs(w.villagers[i].Y-w.buildings[house].Y); d > 2 && !w.goHome(i, 2) {
				t.Errorf("%s does not go home again after the fire is out", w.villagers[i].Name)
			}
		}
		// The storehouse burns: the walk to it is cleared at once, the food
		// is still eaten from the other store at (30, 30), and the world
		// saved and loaded halfway goes on the same.
		w.villagers[walker].X, w.villagers[walker].Y, w.villagers[walker].path = 30, 32, nil
		w.villagers[walker].Carry = 5
		w.villagers[walker].workKind = "build"
		if !w.walkTo(walker, 36, 32, "meal") {
			t.Fatal("the walk to the storehouse did not begin")
		}
		w.villagers[0].X, w.villagers[0].Y, w.villagers[0].Hunger = 30, 32, 100
		food0, sawEat := w.village.Food, false
		if err := w.AdminFire(store); err != nil {
			t.Fatal(err)
		}
		if len(w.villagers[walker].path) != 0 || w.villagers[walker].shift.Goal != "" || w.villagers[walker].workKind != "" {
			t.Error("startFire did not clear the walk to the burning storehouse")
		}
		for n := 0; w.fire != nil; n++ {
			w.Tick()
			if n > 0 {
				keepOut(t, w)
			}
			if w.village.Food < food0 {
				sawEat = true
			}
			if halfway && n == 10 {
				h1 := w.StateHash()
				doc := w.Snapshot()
				w2, err := LoadSave(doc)
				if err != nil {
					t.Fatal(err)
				}
				w2.SetBrain(always("builder")) // the brain is not part of a save: hamlet's own
				if h2 := w2.StateHash(); h2 != h1 {
					t.Fatalf("the loaded world differs at once: %x vs %x", h2, h1)
				}
				w = w2
			}
			if n > 4*w.Rule("fire_burn") {
				t.Fatal("the storehouse fire never went out")
			}
		}
		if !sawEat {
			t.Error("food is not eaten from the other store while the storehouse burns")
		}
		w = burnOne(t, w, workshop)
		return burnOne(t, w, henhouse)
	}
	a, b := run(t, false), run(t, true)
	if a.StateHash() != b.StateHash() {
		t.Errorf("the world saved and loaded halfway went another way: %x vs %x", a.StateHash(), b.StateHash())
	}
}

// fightWater lays a strip of water 8 steps west of the hamlet's first house
// at (20, 24): the shore the helpers draw from (goal-9 M4).
func fightWater(w *World) {
	for x := 10; x <= 12; x++ {
		for y := 22; y <= 26; y++ {
			w.tiles[y*MapSize+x] = Water
		}
	}
}

// carriedWater reads the number of water carriers out of the feed line
// `Fire: the fire at (x, y) is out, N people carried water.`.
func carriedWater(reason string) (int, bool) {
	const head, tail = "Fire: the fire at (20, 24) is out, ", " people carried water."
	if !strings.HasPrefix(reason, head) || !strings.HasSuffix(reason, tail) {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(reason, head), tail))
	return n, err == nil
}

// TestFireFought — goal-9 M4 (GOAL "Who helps"): adults within `fire_near`
// squares of a burning building, not starving, carry water from the nearest
// shore and pour until the fire is out by water — by day and by night. With
// nobody near, everybody starving, only children or no water on the map it
// burns down; saved and loaded with a bucket in hand it goes on the same;
// disasters 0 mid-fire frees everybody; a world saved in the fight replays.
func TestFireFought(t *testing.T) {
	// saved: the fire is out by water, the house whole, the line tells.
	saved := func(t *testing.T, night bool) *World {
		t.Helper()
		w := fireWorld(t, 10, 0)
		w.Rules().Set("fire_buckets", 3)
		w.Rules().Set("fire_burn", 300)
		fightWater(w)
		if night {
			w.tick = 135 // 22:00: the helpers are woken to fight
		}
		if err := w.AdminFire(1); err != nil {
			t.Fatal(err)
		}
		sawBucket, sawPour := false, false
		for n := 0; w.fire != nil; n++ {
			w.Tick()
			for i := range w.villagers {
				if w.villagers[i].bucket {
					sawBucket = true
				}
				if w.villagers[i].poured > 0 {
					sawPour = true
				}
			}
			if n > 200 {
				t.Fatal("the fire never went out by water")
			}
		}
		if !sawBucket || !sawPour {
			t.Errorf("the helpers never carried a bucket (bucket %v, poured %v)", sawBucket, sawPour)
		}
		b := w.buildings[1]
		if !b.Done || b.Burn != 0 || b.Wet != 0 {
			t.Errorf("the house was not left whole: %+v", b)
		}
		if len(w.fires) != 1 || w.fires[0].Fought != 3 || len(w.fires[0].Lost) != 0 {
			t.Errorf("the record is %+v", w.fires[0])
		}
		for i := range w.villagers {
			if w.villagers[i].fights || w.villagers[i].bucket || w.villagers[i].poured != 0 {
				t.Errorf("%s still fights a fire that is out", w.villagers[i].Name)
			}
		}
		carried := 0
		for _, e := range w.feed {
			if n, ok := carriedWater(e.Reason); ok && n > carried {
				carried = n
			}
		}
		if carried < 1 {
			t.Errorf("the feed does not tell of the water: %d", carried)
		}
		return w
	}
	day, night := saved(t, false), saved(t, true)
	if day.fire != nil || night.fire != nil {
		t.Error("the fire went on")
	}

	// burnsDown: the fire is not fought and burns the house down.
	burnsDown := func(t *testing.T, what string, water bool, prepare func(w *World)) {
		t.Helper()
		w := fireWorld(t, 10, 0)
		if water {
			fightWater(w)
		}
		if prepare != nil {
			prepare(w)
		}
		if err := w.AdminFire(1); err != nil {
			t.Fatal(err)
		}
		for n := 0; w.fire != nil; n++ {
			w.Tick()
			for i := range w.villagers {
				if w.villagers[i].fights {
					t.Fatalf("%s: %s still fights", what, w.villagers[i].Name)
				}
			}
			if n > 2*w.Rule("fire_burn") {
				t.Fatalf("%s: the fire never ended", what)
			}
		}
		if b := w.buildings[1]; b.Done || b.Task != "ruin" {
			t.Errorf("%s: the house is %+v, want a ruin", what, b)
		}
		if len(w.fires) != 1 || len(w.fires[0].Lost) != 1 || w.fires[0].Fought != 0 {
			t.Errorf("%s: the record is %+v", what, w.fires[0])
		}
		if !said(w, "Fire: the house at (20, 24) has burned down.") || !said(w, "Fire: the fire at (20, 24) is out.") {
			t.Errorf("%s: the feed does not tell of the loss", what)
		}
	}
	burnsDown(t, "nobody near", true, func(w *World) { w.Rules().Set("fire_near", 2) })
	burnsDown(t, "all starving", true, func(w *World) {
		w.village.Food, w.village.Fish = 0, 0 // no bite to recover from
		w.bushes, w.bushAt = nil, map[int]int{}
		for i := range w.villagers {
			w.villagers[i].Hunger = 90
		}
	})
	burnsDown(t, "only children", true, func(w *World) {
		for i := range w.villagers {
			w.villagers[i].IsChild = true
		}
	})
	burnsDown(t, "no water on the map", false, nil)

	// Saved and loaded with a bucket in hand: the same hash, and the same way on.
	w := fireWorld(t, 10, 0)
	w.Rules().Set("fire_buckets", 3)
	w.Rules().Set("fire_burn", 300)
	fightWater(w)
	if err := w.AdminFire(1); err != nil {
		t.Fatal(err)
	}
	ticks(w, 25) // on the way to the water, or drawing
	loaded, err := LoadSave(w.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	loaded.SetBrain(always("builder"))
	if w.StateHash() != loaded.StateHash() {
		t.Fatalf("the loaded world is not the saved one: %x vs %x", loaded.StateHash(), w.StateHash())
	}
	for j := 0; j < 30; j++ {
		w.Tick()
		loaded.Tick()
		if w.StateHash() != loaded.StateHash() {
			t.Fatalf("tick %d: the world saved mid-fight went another way", w.CurrentTick())
		}
	}

	// disasters 0 mid-fight: the fire goes out and everybody works again.
	w = fireWorld(t, 10, 0)
	w.Rules().Set("fire_buckets", 3)
	fightWater(w)
	if err := w.AdminFire(1); err != nil {
		t.Fatal(err)
	}
	for w.tick%DayTicks != 30 {
		w.Tick()
	}
	sawBucket := false
	for i := range w.villagers {
		if w.villagers[i].bucket {
			sawBucket = true
		}
	}
	if !sawBucket {
		t.Fatal("no helper had a bucket by tick 30, so the leg proves nothing")
	}
	w.Rules().Set("disasters", 0)
	w.Tick()
	if w.fire != nil {
		t.Fatal("the fire went on with disasters 0")
	}
	for i := range w.villagers {
		if w.villagers[i].fights || w.villagers[i].bucket {
			t.Errorf("%s was not freed by disasters 0", w.villagers[i].Name)
		}
	}
	ticks(w, 10)
	for i := range w.villagers {
		if w.villagers[i].Action == "carry_water" {
			t.Errorf("%s still carries water after the fire is out", w.villagers[i].Name)
		}
	}

	// A world saved in the fight replays (the autosave's windowed shape: the
	// prepared hamlet is not rebuilt from its seed).
	w = fireWorld(t, 10, 0)
	w.Rules().Set("fire_buckets", 3)
	w.Rules().Set("fire_burn", 300)
	fightWater(w)
	if err := w.AdminFire(1); err != nil {
		t.Fatal(err)
	}
	ticks(w, 25)
	w.TrimLogs(w.CurrentTick()) // the window opens here, mid-fight
	ticks(w, 5)
	if r := ReplaySave(w.Snapshot()); !r.OK {
		t.Errorf("a world saved mid-fight does not replay: tick %d %v", r.DifferTick, r.Err)
	}
}

// clearFire puts out the fire without a record, the way the roll test does
// after every hit: the buildings go whole and the world waits for the next day.
func clearFire(w *World) {
	for i := range w.buildings {
		w.buildings[i].Burn, w.buildings[i].Wet = 0, 0
	}
	w.fire = nil
}

// rollFireDays calls the world's own fire roll for n days without playing the
// village: every day at the hour the dice picks for it, fireDay runs, and a
// fire it finds is cleared at once. It returns the fires per year of 40 days,
// the fires per season (spring, summer, autumn, winter), the fires whose cause
// does not fit its season (or whose hearth fire struck no house), the fires in
// the first fire_safe_days days and the first day a fire came (-1 when none).
func rollFireDays(t *testing.T, w *World, level, n int) (float64, [4]int, int, int, int) {
	t.Helper()
	w.Rules().Set("disasters", level)
	w.Rules().Set("years", 1)
	w.calendar = calendar{Year: 1}
	var season [4]int
	badCause, early, firstDay := 0, 0, -1
	names := []string{"spring", "summer", "autumn", "winter"}
	for day := 0; day < n; day++ {
		w.tick = day*DayTicks + w.dice(144, "hour", day)
		w.calendar.Start = day / 40 * 40 // the year the game's own calendar keeps
		w.fireDay()
		if w.fire == nil {
			continue
		}
		if firstDay < 0 {
			firstDay = day
		}
		s := w.Season()
		for k, name := range names {
			if s.Name == name {
				season[k]++
			}
		}
		want := "a hearth"
		if s.Name == "summer" {
			want = "the summer heat"
		}
		if w.fire.Cause != want || want == "a hearth" && w.fire.Kind != "house" {
			badCause++
		}
		if day < w.Rule("fire_safe_days") {
			early++
		}
		clearFire(w)
	}
	total := season[0] + season[1] + season[2] + season[3]
	return float64(total) * 40 / float64(n), season, badCause, early, firstDay
}

func TestFireComes(t *testing.T) {
	const days = 40000
	// The fires per year of 40 days, at the levels the GOAL fixes (outcome 1);
	// summer and winter the likely seasons; every cause in its season; nothing
	// in the first fire_safe_days days.
	for level, band := range map[int][2]float64{1: {0.2, 0.5}, 2: {0.7, 1.3}, 3: {2, 4}} {
		w := fireWorld(t, 20, 0)
		py, season, badCause, early, firstDay := rollFireDays(t, w, level, days)
		if py < band[0] || py > band[1] {
			t.Errorf("level %d: %.3f fires a year, want %.1f-%.1f", level, py, band[0], band[1])
		}
		if badCause != 0 {
			t.Errorf("level %d: %d fires whose cause does not fit its season", level, badCause)
		}
		if early != 0 || firstDay < w.Rule("fire_safe_days") {
			t.Errorf("level %d: %d fires in the first %d days, the first on day %d", level, early, w.Rule("fire_safe_days"), firstDay)
		}
		if level == 2 && !(season[1] > season[0] && season[3] > season[2]) {
			t.Errorf("the seasons are not the likely ones: spring %d, summer %d, autumn %d, winter %d",
				season[0], season[1], season[2], season[3])
		}
	}
	// At level 0 nothing comes.
	w := fireWorld(t, 20, 0)
	if py, _, badCause, _, firstDay := rollFireDays(t, w, 0, days); py != 0 || badCause != 0 || firstDay >= 0 {
		t.Errorf("level 0: %.3f fires a year, %d miscaused, first on day %d", py, badCause, firstDay)
	}

	// With the chance turned up every roll passes: 100 days bring fires, and
	// none comes while it rains, with `fire` 0 or with `evolve` 0.
	w = fireWorld(t, 20, 0)
	w.Rules().Set("fire_chance", 1000)
	w.Rules().Set("years", 1)
	w.calendar = calendar{Year: 1}
	day := func(d int) {
		w.tick = d*DayTicks + w.dice(144, "hour", d)
		w.calendar.Start = d / 40 * 40
	}
	fires := 0
	for d := 20; d < 120; d++ {
		day(d)
		w.fireDay()
		if w.fire != nil {
			fires++
			clearFire(w)
		}
	}
	if fires == 0 {
		t.Fatal("the upped chance brought no fire, so the legs below show nothing")
	}
	for d := 200; d < 300; d++ {
		day(d)
		w.rainUntil = w.tick + DayTicks
		w.fireDay()
		if w.fire != nil {
			t.Fatalf("a fire came in the rain on day %d", d)
		}
	}
	for _, off := range []struct{ rule string }{{"fire"}, {"evolve"}} {
		w.Rules().Set(off.rule, 0)
		for d := 300; d < 400; d++ {
			day(d)
			w.fireDay()
			if w.fire != nil {
				t.Fatalf("a fire came with %s 0 on day %d", off.rule, d)
			}
		}
		w.Rules().Set(off.rule, 1)
	}

	// Changing disasters counts from the next roll: a day whose roll is over
	// level 1's chance strikes nothing at 1, and the same day strikes once
	// disasters is 2 (fire_chance stays at its default 40: the chances are
	// 1400 and 4000).
	w = fireWorld(t, 20, 0)
	w.Rules().Set("years", 1)
	w.calendar = calendar{Year: 1}
	high := -1
	for d := 20; d < 4000 && high < 0; d++ {
		// A day of full chance (summer or winter) whose roll sits between the
		// two levels' chances.
		s := d % 40
		if r := w.dice(100000, "fire", d); r >= 1400 && r < 4000 && (s >= 10 && s < 20 || s >= 30) {
			high = d
		}
	}
	if high < 0 {
		t.Fatal("no day between the two chances, so the leg shows nothing")
	}
	w.Rules().Set("disasters", 1)
	day(high)
	w.fireDay()
	if w.fire != nil {
		t.Error("a fire came at level 1 above its chance")
	}
	w.Rules().Set("disasters", 2)
	day(high)
	w.fireDay()
	if w.fire == nil {
		t.Error("the same day struck nothing at level 2: disasters does not count from the next roll")
	}

	// An empty village and one with a single house do not panic: the single
	// house is refused (fewer than half of the houses), the empty list
	// strikes nothing.
	for _, one := range []bool{false, true} {
		w := fireWorld(t, 20, 0)
		w.Rules().Set("fire_chance", 1000)
		w.Rules().Set("years", 1)
		w.calendar = calendar{Year: 1}
		shape := "empty"
		if one {
			shape = "single-house"
			w.villagers = w.villagers[:1]
			w.villagers[0].Home = 0
			w.buildings = []Building{{Kind: "house", X: 20, Y: 24, Done: true, Work: 12}}
		} else {
			w.villagers, w.buildings = nil, nil
		}
		for d := 20; d < 120; d++ {
			w.tick = d*DayTicks + w.dice(144, "hour", d)
			w.fireDay()
			if w.fire != nil {
				t.Fatalf("the %s village struck a fire on day %d", shape, d)
			}
		}
	}

	// A world saved on the day of a fire has the same fire after loading.
	w = fireWorld(t, 20, 0)
	w.Rules().Set("years", 1)
	w.calendar = calendar{Year: 1}
	found := false
	for d := 0; d < 200 && !found; d++ {
		w.tick = d*DayTicks + w.dice(144, "hour", d)
		w.fireDay()
		found = w.fire != nil
	}
	if !found {
		t.Fatal("no fire in 200 days, so the save leg shows nothing")
	}
	saved := *w.fire
	loaded, err := LoadSave(w.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	loaded.SetBrain(always("builder"))
	if loaded.fire == nil || loaded.fire.Cause != saved.Cause || loaded.fire.Kind != saved.Kind ||
		loaded.fire.X != saved.X || loaded.fire.Y != saved.Y || loaded.fire.Start != saved.Start ||
		loaded.fire.Level != saved.Level {
		t.Errorf("the loaded fire is %+v, the saved one %+v", loaded.fire, saved)
	}
	if loaded.StateHash() != w.StateHash() {
		t.Error("the world saved on the day of its fire is not the same after loading")
	}
}

// spreadRow adds a row of six houses one square apart (pitch 3) at y 10 and
// one house two squares away from the row's east end; it returns the middle
// row house's index.
func spreadRow(w *World) int {
	base := len(w.buildings)
	for k := 0; k < 6; k++ {
		w.buildings = append(w.buildings, Building{Kind: "house", X: 10 + 3*k, Y: 10, Done: true, Work: 12})
	}
	w.buildings = append(w.buildings, Building{Kind: "house", X: 29, Y: 10, Done: true, Work: 12})
	return base + 2 // the middle of the row, at (16, 10)
}

// burnOut plays until the fire is over, at most cap ticks.
func burnOut(t *testing.T, w *World, cap int) {
	t.Helper()
	for n := 0; w.fire != nil && n < cap; n++ {
		w.Tick()
	}
	if w.fire != nil {
		t.Fatal("the fire never went out")
	}
}

func TestFireSpreads(t *testing.T) {
	// The level caps the losses: a row one square apart, unfought, loses
	// exactly 1, 2 and 5 at levels 1, 2 and 3, and the house two squares
	// away never burns.
	for _, tc := range []struct{ level, want int }{{1, 1}, {2, 2}, {3, 5}} {
		w := fireWorld(t, 20, 0)
		w.Rules().Set("disasters", tc.level)
		w.Rules().Set("fire_spread", 100)
		w.Rules().Set("fire_near", 1) // unfought: nobody is within a square
		mid := spreadRow(w)
		if err := w.AdminFire(mid); err != nil {
			t.Fatal(err)
		}
		burnOut(t, w, 400)
		lost := 0
		for _, b := range w.buildings {
			if b.Task == "ruin" && b.Y == 10 {
				lost++
			}
		}
		if lost != tc.want {
			t.Errorf("level %d: %d lost, want %d", tc.level, lost, tc.want)
		}
		for _, b := range w.buildings {
			if b.X == 29 && b.Y == 10 && (b.Burn > 0 || !b.Done) {
				t.Errorf("level %d: the house two squares away burned", tc.level)
			}
		}
	}

	// Lowering the level mid-fire: what burns goes on, no new one catches.
	w := fireWorld(t, 20, 0)
	w.Rules().Set("disasters", 3)
	w.Rules().Set("fire_spread", 100)
	w.Rules().Set("fire_near", 1)
	if err := w.AdminFire(spreadRow(w)); err != nil {
		t.Fatal(err)
	}
	for n := 0; n < 22; n++ { // the first spread ran at Burn 12, the next at 22
		w.Tick()
	}
	burning := 0
	for _, b := range w.buildings {
		if b.Burn > 0 {
			burning++
		}
	}
	if burning != 5 {
		t.Fatalf("%d buildings alight after the spread, want 5", burning)
	}
	w.Rules().Set("disasters", 1)
	for n := 0; n < 30; n++ {
		w.Tick()
	}
	burning = 0
	for _, b := range w.buildings {
		if b.Burn > 0 {
			burning++
		}
	}
	if burning > 5 {
		t.Errorf("a lower level let new buildings catch: %d alight", burning)
	}

	// A quarry pit, a farm plot and an unfinished site never catch.
	w = fireWorld(t, 20, 0)
	w.SetBrain(always("none")) // nobody builds the site while it waits
	w.Rules().Set("disasters", 3)
	w.Rules().Set("fire_spread", 100)
	w.Rules().Set("fire_near", 1)
	home := len(w.buildings)
	w.buildings = append(w.buildings,
		Building{Kind: "house", X: 10, Y: 10, Done: true, Work: 12},
		Building{Kind: "quarry_pit", X: 13, Y: 10, Done: true},
		Building{Kind: "farm_plot", X: 10, Y: 13, Done: true},
		Building{Kind: "house", X: 13, Y: 13})
	if err := w.AdminFire(home); err != nil {
		t.Fatal(err)
	}
	burnOut(t, w, 400)
	for _, i := range []int{home + 1, home + 2, home + 3} {
		if b := w.buildings[i]; b.Burn > 0 || b.Task == "ruin" {
			t.Errorf("the %s at index %d caught: Burn %d", b.Kind, i, b.Burn)
		}
	}

	// Rain puts the whole fire out at once, buildings whole.
	w = fireWorld(t, 20, 0)
	w.Rules().Set("disasters", 3)
	w.Rules().Set("fire_spread", 100)
	w.Rules().Set("fire_near", 1)
	if err := w.AdminFire(spreadRow(w)); err != nil {
		t.Fatal(err)
	}
	for n := 0; n < 12; n++ {
		w.Tick()
	}
	w.Rain()
	w.Tick()
	if w.fire != nil {
		t.Fatal("the rain did not put the fire out")
	}
	for _, b := range w.buildings {
		if b.Burn > 0 || b.Wet > 0 {
			t.Error("a building still burns after the rain")
		}
		if b.Task == "ruin" {
			t.Error("the rain ruined a building")
		}
	}
	if len(w.fires) != 1 || len(w.fires[0].Lost) != 0 {
		t.Errorf("the rain's fire record is %+v", w.fires[0])
	}
	if !said(w, "Fire: the rain has put out the fire at (16, 10).") {
		t.Error("the feed does not tell of the rain putting the fire out")
	}

	// A burnt storehouse takes its share of the stock, rounded down.
	w = fireWorld(t, 20, 0)
	w.Rules().Set("disasters", 3)
	w.Rules().Set("fire_spread", 0)
	w.Rules().Set("fire_near", 1)
	second := len(w.buildings)
	w.buildings = append(w.buildings, Building{Kind: "storehouse", X: 44, Y: 30, Done: true, Work: 20})
	w.village = Village{Food: 200, Wood: 100, Stone: 100, Fish: 50, Tools: 10}
	if err := w.AdminFire(second); err != nil {
		t.Fatal(err)
	}
	burnOut(t, w, 400)
	// The village holds three storehouses (the meadow's, the hamlet's and
	// this one), so the share is a third of each, rounded down.
	if w.village.Food != 134 || w.village.Wood != 67 || w.village.Stone != 67 ||
		w.village.Fish != 34 || w.village.Tools != 7 {
		t.Errorf("the stock is %+v after the share, want two thirds of each left", w.village)
	}
	if len(w.fires) != 1 || w.fires[0].Goods != 151 {
		t.Errorf("the fire took %+v goods, want 151", w.fires[0])
	}
	if !said(w, "Fire: the storehouse at (44, 30) has burned down with 66 food, 33 wood, 33 stone, 16 fish and 3 tools.") {
		t.Error("the feed does not tell of the goods share")
	}

	// An empty stock stays empty and never goes negative.
	w = fireWorld(t, 20, 0)
	w.Rules().Set("disasters", 3)
	w.Rules().Set("fire_spread", 0)
	w.Rules().Set("fire_near", 1)
	second = len(w.buildings)
	w.buildings = append(w.buildings, Building{Kind: "storehouse", X: 44, Y: 30, Done: true, Work: 20})
	w.village = Village{}
	if err := w.AdminFire(second); err != nil {
		t.Fatal(err)
	}
	burnOut(t, w, 400)
	if w.village.Food < 0 || w.village.Wood < 0 || w.village.Stone < 0 || w.village.Fish < 0 || w.village.Tools < 0 {
		t.Errorf("the empty stock went negative: %+v", w.village)
	}
	if len(w.fires) != 1 || w.fires[0].Goods != 0 {
		t.Errorf("the empty storehouse took %+v", w.fires[0])
	}
	if !said(w, "Fire: the storehouse at (44, 30) has burned down.") {
		t.Error("the feed does not tell of the empty storehouse")
	}

	// Saved and loaded mid-spread: the same world goes on.
	never := func() *World {
		w := fireWorld(t, 20, 0)
		w.Rules().Set("disasters", 3)
		w.Rules().Set("fire_spread", 100)
		w.Rules().Set("fire_near", 1)
		if err := w.AdminFire(spreadRow(w)); err != nil {
			t.Fatal(err)
		}
		return w
	}
	a := never()
	for n := 0; n < 20; n++ {
		a.Tick()
	}
	h1 := a.StateHash()
	w2, err := LoadSave(a.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	w2.SetBrain(always("builder")) // the brain is not part of a save
	if h2 := w2.StateHash(); h2 != h1 {
		t.Fatalf("the loaded world differs at once: %x vs %x", h2, h1)
	}
	for n := 0; (a.fire != nil || w2.fire != nil) && n < 400; n++ {
		a.Tick()
		w2.Tick()
	}
	if a.fire != nil || w2.fire != nil {
		t.Fatal("the mid-spread fire never went out")
	}
	if a.StateHash() != w2.StateHash() {
		t.Errorf("the world saved and loaded mid-spread went another way: %x vs %x", a.StateHash(), w2.StateHash())
	}
}

// TestFireNoDeadEnd — goal-9 M7 (GOAL outcome 7 "No dead end"): a fire never
// takes the last storehouse and never leaves fewer than half of the homes;
// ruins are cleared (workFor 6, finishTask says the line and removes the
// building for nothing) from ruin_days on, outside the SiteCap count, and
// with evolve 0 they just stay.
func TestFireNoDeadEnd(t *testing.T) {
	// --- eight fires on a town of 30, level 3, spread 100, nobody helping ---
	w := townHamlet(t, 30, 1)
	w.Rules().Set("disasters", 3)
	w.Rules().Set("fire_spread", 100)
	w.Rules().Set("fire_near", 1) // nobody is within a square, so nobody helps
	for n := 0; n < 8; n++ {
		// the meadow has no trees: the stock the fires may take stays stocked
		w.village.Food, w.village.Wood, w.village.Stone = 5000, 500, 500
		// let the village get ready when nothing can catch fire yet
		until(t, w, 10, "nothing can catch fire for fire %d", func() bool {
			for i := range w.buildings {
				if w.fireReason(i) == "" {
					return true
				}
			}
			return false
		})
		homes0 := w.housesStanding()
		if err := w.AdminFire(-1); err != nil {
			t.Fatalf("fire %d was refused: %v", n, err)
		}
		for k := 0; w.fire != nil && k < 4000; k++ {
			w.Tick()
			if w.usableStores() < 1 {
				t.Fatalf("fire %d: no usable storehouse at tick %d", n, w.tick)
			}
		}
		if w.fire != nil {
			t.Fatalf("fire %d never went out", n)
		}
		if left := w.housesStanding(); 2*left < homes0 {
			t.Fatalf("fire %d left %d of its %d homes", n, left, homes0)
		}
	}

	// --- the dead end itself: three houses in a row one square apart, all
	// catching fire — only the first may burn down, the rest stay whole ---
	w6 := meadow(t)
	w6.Rules().Set("disasters", 3)
	w6.Rules().Set("fire_spread", 100)
	w6.Rules().Set("fire_near", 1) // nobody is within a square, so nobody helps
	base := len(w6.buildings)
	for k := 0; k < 3; k++ {
		w6.buildings = append(w6.buildings, Building{Kind: "house", X: 10 + 3*k, Y: 10, Done: true, Work: 12})
	}
	if err := w6.AdminFire(base); err != nil {
		t.Fatal(err)
	}
	burnOut(t, w6, 600)
	ruined, whole := 0, 0
	for k := 0; k < 3; k++ {
		b := w6.buildings[base+k]
		if b.Task == "ruin" {
			ruined++
		} else if b.Done && b.Burn == 0 {
			whole++
		}
	}
	if ruined != 1 || whole != 2 {
		t.Errorf("the row of three lost %d and kept %d whole, want 1 and 2", ruined, whole)
	}

	// --- 60 days after the last fire: no ruin, nobody outside, people live,
	// and the indexes stay right (NewGuard through until) ---
	until(t, w, 60, "no ruin is left and nobody sleeps outside 60 days after the last fire", func() bool {
		outside := 0
		for i := range w.villagers {
			v := &w.villagers[i]
			if !v.Dead && (v.workTile < -1 || v.workTile >= len(w.buildings)) {
				t.Errorf("workTile %d of %s is out of range", v.workTile, v.Name)
			}
			if !v.Dead && v.Home < 0 {
				outside++
			}
		}
		for h := range w.birthCooldown {
			if h < 0 || h >= len(w.buildings) {
				t.Errorf("birthCooldown key %d is out of range", h)
			}
		}
		if outside > 0 {
			return false
		}
		for _, b := range w.buildings {
			if b.Task == "ruin" {
				return false
			}
		}
		return true
	})
	if w.Survivors() < 20 {
		t.Errorf("only %d of the 30 live after the fires", w.Survivors())
	}

	// --- the mechanics: the offer, the adjacency, workFor, the clearing ---
	w3 := hamlet(t, 20, 0)
	w3.Rules().Set("fire_near", 1)
	w3.buildings = append(w3.buildings,
		Building{Kind: "house", X: 10, Y: 10, Done: false, Task: "ruin", Ruined: w3.tick - 5*DayTicks},
		Building{Kind: "house", X: 14, Y: 10, Done: false, Task: "ruin", Ruined: w3.tick - DayTicks})
	ruin1, ruin2 := len(w3.buildings)-2, len(w3.buildings)-1
	if got := w3.workFor(w3.buildings[ruin1]); got != 6 {
		t.Errorf("workFor of a ruin is %d, want 6", got)
	}
	sites := w3.openSites()
	if len(sites) != 1 || sites[0] != ruin1 || sites[0] == ruin2 {
		t.Errorf("openSites offers %v, want the oldest ruin %d as its last (only) entry", sites, ruin1)
	}
	if got := w3.siteAdjacentTo(10*w3.size + 9); got != ruin1 {
		t.Errorf("siteAdjacentTo beside the ruin gives %d, want %d", got, ruin1)
	}
	// outside the SiteCap count: one open site and the ruin leave room for a new one
	w3.buildings = append(w3.buildings, Building{Kind: "house", X: 18, Y: 14, Done: false})
	x, y := w3.firstBuildTile("house")
	if x < 0 {
		t.Fatal("the ruin stopped a new site from being proposed")
	}
	if why := w3.proposeReason("house", x, y); why != "" {
		t.Errorf("the new site was refused: %s", why)
	}
	wood0, stone0 := w3.village.Wood, w3.village.Stone
	w3.finishTask(ruin1)
	if !said(w3, "The ruin at (10, 10) is cleared.") {
		t.Error("the feed does not tell of the clearing")
	}
	if w3.village.Wood != wood0 || w3.village.Stone != stone0 {
		t.Errorf("the clearing gave back %d wood and %d stone", w3.village.Wood-wood0, w3.village.Stone-stone0)
	}
	if n := len(w3.buildings); n != 8 {
		t.Errorf("the ruin was not taken out: %d buildings left, want 8", n)
	}
	if w3.buildings[ruin1].Task != "ruin" || w3.buildings[ruin1].X != 14 {
		t.Errorf("the younger ruin did not take its place: %+v", w3.buildings[ruin1])
	}

	// --- with evolve 0 the ruin just stays ---
	w4 := hamlet(t, 20, 0)
	w4.buildings[1].Done, w4.buildings[1].Task, w4.buildings[1].Ruined = false, "ruin", w4.tick-5*DayTicks
	w4.Rules().Set("evolve", 0)
	ticks(w4, 10)
	if w4.buildings[1].Task != "ruin" {
		t.Error("with evolve 0 the ruin was cleared")
	}
	for _, si := range w4.openSites() {
		if si == 1 {
			t.Error("with evolve 0 openSites offers the ruin")
		}
	}

	// --- a village with one house and one store cannot burn at all ---
	w5 := hamlet(t, 5, 0)
	w5.Rules().Set("disasters", 3)
	house, store := -1, storeIndex(w5)
	for i, b := range w5.buildings {
		if b.Kind == "house" {
			house = i
		}
	}
	w5.buildings = []Building{w5.buildings[house], w5.buildings[store]}
	for i := range w5.villagers {
		w5.villagers[i].Home = 0
	}
	for i := range w5.buildings {
		if why := w5.fireReason(i); why == "" {
			t.Errorf("the %s at %d can catch fire", w5.buildings[i].Kind, i)
		}
	}
	if err := w5.AdminFire(-1); err == nil {
		t.Error("the one-house village burned with one house and one store")
	}

	// --- saved halfway through a clearing goes on the same ---
	never, saved := townHamlet(t, 30, 1), townHamlet(t, 30, 1)
	for _, tw := range []*World{never, saved} {
		tw.Rules().Set("fire_near", 1)
		tw.village.Food = 5000 // not short(): the ruin is offered to be cleared
		ticks(tw, 5*DayTicks)
		tw.buildings[1].Done, tw.buildings[1].Task = false, "ruin"
		tw.buildings[1].Ruined = tw.tick - 5*DayTicks // a ruin of five days ago
		tw.buildings[1].Work = 3                      // halfway through the clearing: workFor is 6
		for i := range tw.villagers {
			if tw.villagers[i].Home == 1 {
				tw.villagers[i].Home = -1
			}
		}
	}
	h1 := never.StateHash()
	loaded, err := LoadSave(saved.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	loaded.SetBrain(always("builder"))
	if h2 := loaded.StateHash(); h2 != h1 {
		t.Fatalf("the world saved halfway through a clearing is not the saved one: %x vs %x", h2, h1)
	}
	for n := 0; n < 10*DayTicks; n++ {
		never.Tick()
		loaded.Tick()
		if never.StateHash() != loaded.StateHash() {
			t.Fatalf("the world saved halfway went another way at tick %d", never.CurrentTick())
		}
	}
	for _, b := range never.buildings {
		if b.Task == "ruin" {
			t.Error("the continued world never cleared the ruin it was saved with")
		}
	}
}

// TestFireTrapped — goal-9 M8a (GOAL "People": a fire can kill, but rarely,
// and only somebody who fights it or sleeps inside). With the first value of
// `fire_deaths`, fewer than one of five of 400 deadly rolls at level 2 comes
// true. A deadly fire picks one of the adults asleep inside — asleep, Home
// the building, within 2 squares of its door — as `Trapped`: it does not
// wake, does not help and is not moved out, while the other sleepers are
// woken. Saved while somebody is trapped the world goes on the same, and
// the trapped one wakes when the water saves the building or the fire goes
// out.
func TestFireTrapped(t *testing.T) {
	// --- the deadly roll is rare: with the first value, fewer than one of
	// five of 400 deadly rolls at level 2 comes true ---
	w0 := fireWorld(t, 20, 1)
	roll := 0
	for tick := 0; tick < 400; tick++ {
		if w0.dice(10000, "deadly", tick) < w0.Rule("fire_deaths")*fireDeathsPct[2] {
			roll++
		}
	}
	if roll*5 >= 400 {
		t.Errorf("the deadly roll came true %d of 400 times at level 2, want fewer than one of five", roll)
	}

	// deadlyTick finds the first tick whose deadly roll comes true at
	// fire_deaths 100, and a world around it.
	deadlyTick := func(t *testing.T) (int, *World) {
		t.Helper()
		w := townHamlet(t, 30, 1)
		for i := range w.villagers {
			if w.villagers[i].Job == "" {
				w.villagers[i].Job = "none"
			}
		}
		w.Rules().Set("disasters", 2)
		w.Rules().Set("fire_deaths", 100)
		for tick := 0; tick < 400; tick++ {
			if w.dice(10000, "deadly", tick) < w.Rule("fire_deaths")*fireDeathsPct[2] {
				return tick, w
			}
		}
		t.Fatal("no deadly roll in 400 ticks at fire_deaths 100")
		return 0, nil
	}

	// setup lights the hamlet's first house at (20, 24) (door row y 26) at
	// tick `tick`. Around its door: v0 and v4 are adults of the house who
	// may be trapped, v1 a child of the same house, v2 an adult whose home
	// is another house, v3 awake in the same house. It returns the index of
	// the trapped villager.
	setup := func(t *testing.T, w *World, tick int) int {
		t.Helper()
		const house = 1
		w.tick = tick
		w.villagers[0].Sleeping, w.villagers[0].Home = true, house
		w.villagers[0].X, w.villagers[0].Y = 20, 26
		w.villagers[1].IsChild, w.villagers[1].Sleeping, w.villagers[1].Home = true, true, house
		w.villagers[1].X, w.villagers[1].Y = 21, 26
		w.villagers[2].Sleeping, w.villagers[2].Home = true, 2
		w.villagers[2].X, w.villagers[2].Y = 20, 27
		w.villagers[3].Home, w.villagers[3].X, w.villagers[3].Y = house, 20, 27
		w.villagers[4].Sleeping, w.villagers[4].Home = true, house
		w.villagers[4].X, w.villagers[4].Y = 19, 26
		// The pick the fire's own dice makes: the adults asleep inside, in
		// villager order, within 2 squares of the door's first square.
		var cands []string
		for i := range w.villagers {
			v := &w.villagers[i]
			if v.Dead || v.IsChild || !v.Sleeping || v.Home != house {
				continue
			}
			if max(abs(v.X-20), abs(v.Y-26)) <= 2 {
				cands = append(cands, v.Name)
			}
		}
		if len(cands) != 2 {
			t.Fatalf("the setup has %d adults asleep inside, want 2", len(cands))
		}
		want := cands[w.dice(len(cands), "trapped", tick)]
		if err := w.AdminFire(house); err != nil {
			t.Fatal(err)
		}
		if !w.fire.Deadly {
			t.Fatalf("tick %d: the fire is not deadly, want the deadly roll to come true", tick)
		}
		if w.fire.Trapped != want {
			t.Fatalf("the fire trapped %q, want %q", w.fire.Trapped, want)
		}
		ti := -1
		for i := range w.villagers {
			if w.villagers[i].Name == want {
				ti = i
			}
		}
		if w.villagers[ti].Sleeping == false {
			t.Error("startFire woke the trapped one")
		}
		other := 4
		if ti == 4 {
			other = 0
		}
		if w.villagers[1].Sleeping {
			t.Error("startFire did not wake the child asleep in the burning house")
		}
		if w.villagers[other].Sleeping {
			t.Error("startFire did not wake the other adult asleep in the burning house")
		}
		if !w.villagers[2].Sleeping {
			t.Error("startFire woke the sleeper whose home is another building")
		}
		return ti
	}

	// --- it does not help and is not moved out, and the world goes on the
	// same when saved while somebody is trapped ---
	run := func(t *testing.T, halfway bool) *World {
		t.Helper()
		tick, w := deadlyTick(t)
		ti := setup(t, w, tick)
		x0, y0 := w.villagers[ti].X, w.villagers[ti].Y
		for n := 0; n < 6; n++ {
			w.Tick()
			if halfway && n == 2 {
				h1 := w.StateHash()
				doc := w.Snapshot()
				w2, err := LoadSave(doc)
				if err != nil {
					t.Fatal(err)
				}
				w2.SetBrain(always("builder")) // the brain is not part of a save
				if h2 := w2.StateHash(); h2 != h1 {
					t.Fatalf("the loaded world differs at once: %x vs %x", h2, h1)
				}
				if w2.fire == nil || w2.fire.Trapped != w.fire.Trapped {
					t.Fatalf("the loaded world lost the trapped one")
				}
				w = w2
			}
		}
		if w.villagers[ti].fights {
			t.Error("the trapped one helps")
		}
		if w.villagers[ti].X != x0 || w.villagers[ti].Y != y0 {
			t.Errorf("the trapped one was moved out to (%d, %d)", w.villagers[ti].X, w.villagers[ti].Y)
		}
		if !w.villagers[ti].Sleeping {
			t.Error("the trapped one woke while the house burns")
		}
		return w
	}
	a, b := run(t, false), run(t, true)
	if a.StateHash() != b.StateHash() {
		t.Errorf("the world saved and loaded halfway went another way: %x vs %x", a.StateHash(), b.StateHash())
	}

	// --- the trapped one wakes when the water saves the building ---
	tick, w := deadlyTick(t)
	ti := setup(t, w, tick)
	w.buildings[1].Wet = 1 // one bucket left in the burning house
	w.villagers[10].fights, w.villagers[10].bucket = true, true
	w.villagers[10].X, w.villagers[10].Y = 19, 24 // a square beside the house
	w.Tick()
	if w.villagers[ti].Sleeping {
		t.Error("the trapped one did not wake when the water saved the house")
	}
	if hb := w.buildings[1]; hb.Burn != 0 || !hb.Done {
		t.Errorf("the house is not saved whole: %+v", hb)
	}

	// --- the fire out wakes the trapped one too (endFireLine's wake; a
	// full Tick would let the night's own sleep routine take them back to
	// bed in the same tick, so the wake is watched at the end itself) ---
	tick, w = deadlyTick(t)
	ti = setup(t, w, tick)
	w.endFire(false)
	if w.fire != nil {
		t.Fatal("the fire went on")
	}
	if w.villagers[ti].Sleeping {
		t.Error("the trapped one did not wake when the fire went out")
	}
}

// TestFireDeaths — goal-9 M8b (GOAL "People": a fire can kill, but only
// somebody who fights it or sleeps inside, and never more than the level's
// most): with fire_deaths 100, over 40 fires, nobody dies at level 1 or by
// the button at 0, at most one per fire at 2 and two at 3; every victim was
// a helper or slept inside, is an adult, and has its line with name,
// building and cause; lowering the level mid-fire saves everybody; replay
// is OK.
func TestFireDeaths(t *testing.T) {
	// oneFire lights house 1 (the hamlet's first house at (20, 24), door row
	// y 26) at the given disasters level and plays until the fire is out.
	// helperKill sleeps the trapped one outside the flames (18, 24) and sets
	// a helper beside the house (19, 24) with a bucket, so the collapse can
	// only kill the helper; otherwise the trapped one sleeps on the door row
	// and dies there. v1's buckets never save the house (Wet 1000).
	oneFire := func(t *testing.T, level int, helperKill bool) (FireRecord, *World) {
		t.Helper()
		w := townHamlet(t, 30, 1)
		for i := range w.villagers {
			if w.villagers[i].Job == "" {
				w.villagers[i].Job = "none"
			}
		}
		w.Rules().Set("disasters", level)
		w.Rules().Set("fire_deaths", 100)
		w.Rules().Set("fire_burn", 10)
		w.Rules().Set("fire_near", 1)
		w.Rules().Set("fire_spread", 0)
		const house = 1
		w.villagers[0].Sleeping, w.villagers[0].Home = true, house
		if helperKill {
			w.villagers[0].X, w.villagers[0].Y = 18, 24 // asleep, outside the flames
			w.villagers[1].fights, w.villagers[1].bucket = true, true
			w.villagers[1].X, w.villagers[1].Y = 19, 24 // beside the house
			w.tiles[24*MapSize+19] = Water              // the helper draws here: it stays
		} else {
			w.villagers[0].X, w.villagers[0].Y = 20, 26 // asleep on the door row
		}
		if err := w.AdminFire(house); err != nil {
			t.Fatal(err)
		}
		if level >= 2 && w.fire.Trapped != w.villagers[0].Name {
			t.Fatalf("the fire trapped %q, want %q", w.fire.Trapped, w.villagers[0].Name)
		}
		w.buildings[house].Wet = 1000
		for n := 0; w.fire != nil; n++ {
			w.Tick()
			if n > 100 {
				t.Fatal("the fire never ended")
			}
		}
		if len(w.fires) != 1 {
			t.Fatalf("the world holds %+v records", w.fires)
		}
		return w.fires[0], w
	}

	// victim checks one death: the name in the record, its line in the feed
	// (name, building and cause), and the deaths list's cause. The caller
	// pins the name to the helper or the one who slept inside.
	victim := func(t *testing.T, w *World, r FireRecord) {
		t.Helper()
		if len(r.Died) != 1 {
			t.Fatalf("the fire's record is %+v, want one death", r)
		}
		name := r.Died[0]
		j := -1
		for i := range w.villagers {
			if w.villagers[i].Name == name {
				j = i
			}
		}
		if j < 0 || w.villagers[j].IsChild {
			t.Fatalf("the victim %q is no adult villager", name)
		}
		if !w.villagers[j].Dead {
			t.Errorf("the victim %s is not dead", name)
		}
		line := "killed by the fire in the ruin" // name() after the collapse state is set
		if !slices.ContainsFunc(w.feed, func(e Event) bool {
			return e.Action == "died" && e.Villager == name && e.Reason == line
		}) {
			t.Errorf("the feed holds no %q line for %s", line, name)
		}
		cause := false
		for _, d := range w.deaths {
			if d.Name == name {
				cause = d.Cause == "fire"
			}
		}
		if !cause {
			t.Errorf("the deaths list holds no fire cause for %s", name)
		}
	}

	dead := 0
	// the button at level 0 and level 1: nobody dies (8 fires each)
	for n := 0; n < 16; n++ {
		level := 0
		if n >= 8 {
			level = 1
		}
		r, w := oneFire(t, level, false)
		if len(r.Died) != 0 {
			t.Errorf("level %d: the fire killed %v, want nobody", level, r.Died)
		}
		for _, d := range w.deaths {
			if d.Cause == "fire" {
				t.Errorf("level %d: %s died of the fire", level, d.Name)
			}
		}
	}
	// level 2: at most one per fire, and the one that slept inside dies
	for n := 0; n < 12; n++ {
		r, w := oneFire(t, 2, false)
		if len(r.Died) != 1 {
			t.Fatalf("level 2: the fire killed %v, want the one inside and no more", r.Died)
		}
		dead++
		if r.Died[0] != w.villagers[0].Name {
			t.Errorf("level 2: the fire killed %q, want the one inside", r.Died[0])
		}
		victim(t, w, r)
	}
	if dead == 0 {
		t.Error("no fire at level 2 killed anybody, want the trapped ones to die")
	}
	// level 3: at most two per fire, and the helper beside the house dies
	// (the trapped one is outside the flames and lives)
	for n := 0; n < 12; n++ {
		r, w := oneFire(t, 3, true)
		if len(r.Died) > 2 {
			t.Errorf("level 3: the fire killed %v, want at most two", r.Died)
		}
		if len(r.Died) != 1 {
			t.Fatalf("level 3: the fire killed %v, want the helper beside it", r.Died)
		}
		dead++
		if r.Died[0] != w.villagers[1].Name {
			t.Errorf("level 3: the fire killed %q, want the helper beside it", r.Died[0])
		}
		if w.villagers[0].Dead {
			t.Error("level 3: the one outside the flames died")
		}
		victim(t, w, r)
	}
	if dead < 2 {
		t.Fatalf("only %d fires killed anybody, want some", dead)
	}

	// lowering the level mid-fire saves everybody: the cap is read live
	w := townHamlet(t, 30, 1)
	for i := range w.villagers {
		if w.villagers[i].Job == "" {
			w.villagers[i].Job = "none"
		}
	}
	w.Rules().Set("disasters", 3)
	w.Rules().Set("fire_deaths", 100)
	w.Rules().Set("fire_burn", 10)
	w.Rules().Set("fire_near", 1)
	w.Rules().Set("fire_spread", 0)
	const house = 1
	w.villagers[0].Sleeping, w.villagers[0].Home = true, house
	w.villagers[0].X, w.villagers[0].Y = 18, 24
	w.villagers[1].fights, w.villagers[1].bucket = true, true
	w.villagers[1].X, w.villagers[1].Y = 19, 24
	w.tiles[24*MapSize+19] = Water // the helper draws here: it stays
	if err := w.AdminFire(house); err != nil {
		t.Fatal(err)
	}
	w.buildings[house].Wet = 1000
	for n := 0; n < 3; n++ {
		w.Tick()
	}
	w.Rules().Set("disasters", 1)
	for n := 0; w.fire != nil; n++ {
		w.Tick()
		if n > 100 {
			t.Fatal("the fire never ended")
		}
	}
	if len(w.fires[0].Died) != 0 {
		t.Errorf("the fire lowered mid-way killed %v, want nobody", w.fires[0].Died)
	}
	if w.villagers[1].Dead {
		t.Error("the helper died although the level was lowered")
	}

	// replay is OK on a world with the dead (the autosave's windowed shape)
	_, w = oneFire(t, 3, true)
	w.TrimLogs(w.CurrentTick())
	ticks(w, 5)
	if r := ReplaySave(w.Snapshot()); !r.OK {
		t.Errorf("a world with the fire dead does not replay: tick %d %v", r.DifferTick, r.Err)
	}
}

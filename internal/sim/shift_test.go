package sim

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
)

// chooseFunc is a test brain that answers choices with a function.
type chooseFunc func(ChoiceView) Choice

func (f chooseFunc) Decide(VillagerView) (Decision, error) { return Decision{}, nil }
func (f chooseFunc) Choose(v ChoiceView) (Choice, error)   { return f(v), nil }

// always chooses one job and works on in the evening.
func always(job string) chooseFunc {
	return func(v ChoiceView) Choice {
		if v.Slot == "evening" {
			return Choice{Do: "work on"}
		}
		return Choice{Do: job}
	}
}

// shiftWorld is a stock world with shifts on, n villagers beside the store and
// the clock on tick tod of the first day.
func shiftWorld(t *testing.T, n, tod int, b Brain) *World {
	t.Helper()
	w := NewWorld(1)
	for name, v := range map[string]int{"shifts": 1, "spread_day": 0, "storehouse_cap": 300, "eat_relief": 50, "harvest_food": 3, "years": 0} { // spread_day 0: these tests pin the unspread shift times
		if err := w.SetRule(name, v); err != nil {
			t.Fatal(err)
		}
	}
	w.villagers = w.villagers[:n]
	w.tick = tod
	w.SetBrain(b)
	x, y, ok := w.gatherTileMatching(w.buildings[0].X, w.buildings[0].Y, func(x, y int) bool { return w.nextToStorehouse(y*MapSize + x) })
	if !ok {
		t.Fatal("no tile beside the store")
	}
	for i := range w.villagers {
		v := &w.villagers[i]
		v.X, v.Y, v.Carry, v.Hunger, v.Energy = x, y, 0, 0, 100
	}
	return w
}

func ticks(w *World, n int) {
	for i := 0; i < n; i++ {
		w.Tick()
	}
}

// farAway puts villager i on a reachable tile at least d steps from the store
// and away from any bush.
func farAway(t *testing.T, w *World, i, d int) {
	t.Helper()
	s, v := w.buildings[0], &w.villagers[i]
	x, y, ok := w.gatherTileMatching(v.X, v.Y, func(x, y int) bool {
		return abs(x-s.X)+abs(y-s.Y) >= d && !w.gatherable(x, y)
	})
	if !ok {
		t.Fatal("no far tile")
	}
	v.X, v.Y = x, y
}

func TestShiftRules(t *testing.T) {
	w := NewWorld(1)
	for name, want := range map[string]int{"shifts": 1, "evening_at": 102, "material_share": 40, "harvest_food": 3, "child_days": 80, "birth_gap_days": 10, "birth_reserve": 20} { // T3a: shifts 1 — the default world lives by rules/thriving.json
		if got, ok := w.Rules().Get(name); !ok || got != want {
			t.Errorf("rule %s = %d (known %v), want %d", name, got, ok, want)
		}
	}
}

// A meal goes on until another bite would be wasted, also with full hands.
func TestMealUntilFull(t *testing.T) {
	w := shiftWorld(t, 1, 50, always("farmer"))
	v := &w.villagers[0]
	v.Hunger, v.CarryWood = 99, 10
	w.Tick()
	if v.Hunger != 0 || w.village.Food != StartingStock-2 {
		t.Errorf("from the store: hunger %d, store %d; want 0 and %d", v.Hunger, w.village.Food, StartingStock-2)
	}
	w = shiftWorld(t, 1, 50, always("farmer"))
	farAway(t, w, 0, 10)
	v = &w.villagers[0]
	v.Hunger, v.Carry, v.CarryFish = 99, 2, 1
	w.Tick()
	if v.Hunger != 0 || v.Carry+v.CarryFish != 1 {
		t.Errorf("from the hands: hunger %d, carried %d; want 0 and 1", v.Hunger, v.Carry+v.CarryFish)
	}
}

// Hungry with empty hands: to the store when it holds food, else to a bush.
// The job is still there afterwards.
func TestHungryFindsFood(t *testing.T) {
	for _, stock := range []int{20, 0} {
		w := shiftWorld(t, 1, 50, always("fisher"))
		farAway(t, w, 0, 12)
		w.villagers[0].shift.Do = "fisher"
		w.villagers[0].Hunger, w.village.Food = 65, stock
		ate := 0
		for i := 0; i < 60 && ate == 0; i++ {
			before := w.villagers[0].Hunger
			w.Tick()
			if w.villagers[0].Hunger < before {
				ate = i
			}
		}
		if ate == 0 {
			t.Errorf("store %d: nothing eaten in 60 ticks, hunger %d", stock, w.villagers[0].Hunger)
		}
		if got := w.villagers[0].shift.Do; got != "fisher" {
			t.Errorf("store %d: the meal ended the shift: %q", stock, got)
		}
	}
}

// Supper is from 20:00 at hunger 40; a bite takes 50 off. Between the two a
// villager must keep walking and working.
func TestSupperDoesNotStopTheWalk(t *testing.T) {
	w := shiftWorld(t, 1, 121, always("fisher"))
	farAway(t, w, 0, 10)
	v := &w.villagers[0]
	v.shift.Do, v.Hunger = "fisher", 41
	x, y := v.X, v.Y
	ticks(w, 4)
	if v.X == x && v.Y == y && v.Action != "fish" {
		t.Errorf("stood still at hunger %d", v.Hunger)
	}
}

func TestSleeperWakesToEat(t *testing.T) {
	w := shiftWorld(t, 1, 5, always("farmer"))
	v := &w.villagers[0]
	v.Sleeping, v.Hunger, v.Energy = true, 90, 60
	ticks(w, 3)
	if v.Hunger > 50 {
		t.Errorf("slept beside a full store at hunger %d", v.Hunger)
	}
	// a nap by day lasts until energy 70
	w = shiftWorld(t, 1, 60, always("farmer"))
	v = &w.villagers[0]
	v.shift.Do, v.Energy = "farmer", 14
	w.Tick()
	if !v.Sleeping {
		t.Fatal("no nap at energy 13")
	}
	for i := 0; i < 30 && v.Sleeping; i++ {
		w.Tick()
	}
	if v.Energy < 70 || v.Sleeping {
		t.Errorf("the nap ended at energy %d (sleeping %v), want 70", v.Energy, v.Sleeping)
	}
}

func TestChildFetchesFood(t *testing.T) {
	w := shiftWorld(t, 1, 50, always("farmer"))
	farAway(t, w, 0, 10)
	v := &w.villagers[0]
	v.IsChild, v.Hunger, v.bornTick = true, 70, 1
	for i := 0; i < 40 && v.Hunger > 50; i++ {
		w.Tick()
	}
	if v.Hunger > 50 || w.village.Food == StartingStock {
		t.Errorf("the child has hunger %d, the store %d food", v.Hunger, w.village.Food)
	}
}

// Two villagers never walk to the same tile, and a dead one holds none.
func TestTargetsAreReserved(t *testing.T) {
	w := shiftWorld(t, 12, 43, always("forager"))
	for k := 0; k < 90; k++ {
		w.Tick()
		seen := map[[2]int]string{}
		for i := range w.villagers {
			v := &w.villagers[i]
			if v.Dead || len(v.path) == 0 || !w.gatherable(v.shift.TX, v.shift.TY) {
				continue
			}
			at := [2]int{v.shift.TX, v.shift.TY}
			if o := seen[at]; o != "" {
				t.Fatalf("tick %d: %s and %s both walk to %v", w.tick, o, v.Name, at)
			}
			seen[at] = v.Name
		}
	}
	w = shiftWorld(t, 2, 43, always("forager"))
	w.villagers[0].shift.TX, w.villagers[0].shift.TY, w.villagers[0].path = 7, 7, [][2]int{{7, 7}}
	if !w.claimed(1, 7, 7) || w.claimed(0, 7, 7) {
		t.Error("a walker's target is not reserved for it alone")
	}
	w.villagers[0].Dead = true
	if w.claimed(1, 7, 7) {
		t.Error("a dead villager still reserves its target")
	}
}

// Food goes in first; wood and stone get at most material_share of the store
// and what does not fit is put down.
func TestHaulFoodFirst(t *testing.T) {
	w := shiftWorld(t, 1, 50, always("farmer"))
	w.SetRule("sizes", 0) // a camp of that rule keeps room for materials
	v := &w.villagers[0]
	w.village = Village{Food: 0, Wood: 117}
	v.Carry, v.CarryWood, v.CarryStone = 2, 4, 4
	if act := w.haul(0); act != "deposit" {
		t.Fatalf("haul did %q", act)
	}
	if w.village.Food != 2 || w.village.Wood+w.village.Stone != 120 || v.carryTotal() != 0 {
		t.Errorf("store %+v, still carried %d; want 2 food, 120 materials, empty hands", w.village, v.carryTotal())
	}
	w.village = Village{Food: 299}
	v.Carry, v.CarryWood = 5, 4
	w.haul(0)
	if w.village.Food != 300 || w.village.Wood != 0 || v.Carry != 4 || v.CarryWood != 0 {
		t.Errorf("full store: %+v, carried food %d, wood %d; want 300 food, 4 and 0", w.village, v.Carry, v.CarryWood)
	}
}

// One farmer brings in, replants and delivers most of a ripe 4 by 4 field in a
// day: three tiles fill the hands, so it takes five trips to the store.
func TestShiftFarmer(t *testing.T) {
	asked := 0
	w := shiftWorld(t, 1, 35, chooseFunc(func(v ChoiceView) Choice { asked++; return always("farmer")(v) }))
	for i := range w.field {
		w.field[i].Planted, w.field[i].Growth = true, CropRipeTicks
	}
	ticks(w, 96) // until 21:50
	done, bare := 0, 0
	for _, f := range w.field {
		if !f.Planted {
			bare++
		} else if !f.Ripe() {
			done++
		}
	}
	if done < 12 || bare > 1 {
		t.Errorf("%d tiles replanted, %d left bare; want at least 12 and at most the one in hand", done, bare)
	}
	if w.village.Food < StartingStock+30 {
		t.Errorf("%d food in store, want at least %d", w.village.Food, StartingStock+30)
	}
	if asked != 2 {
		t.Errorf("asked %d times, want morning and evening", asked)
	}
}

func TestShiftForagerFisher(t *testing.T) {
	for _, job := range []string{"forager", "fisher"} {
		w := shiftWorld(t, 1, 35, always(job))
		w.Rules().Set("layout", 0) // to its door it is so far that the fisher eats on the way, and with room in its hands turns back to fish
		w.village.Food = 0
		most := 0
		for i := 0; i < 2*DayTicks; i++ { // the shore is 16 tiles from the store here
			w.Tick()
			most = max(most, w.village.Food+w.village.Fish)
		}
		if most < 8 {
			t.Errorf("%s: at most %d food in store in 2 days, want a full load", job, most)
		}
	}
}

// A new job ends the walk of the old one; only a walk to a meal goes on.
func TestNewJobEndsTheWalk(t *testing.T) {
	w := shiftWorld(t, 1, 50, always("farmer"))
	v := &w.villagers[0]
	for goal, left := range map[string]int{"": 0, "meal": 3} {
		v.shift = ShiftState{Need: true, Slot: "morning", Goal: goal}
		v.path = [][2]int{{1, 1}, {1, 2}, {1, 3}}
		w.applyChoice(0, Choice{Do: "farmer"}, false)
		if len(v.path) != left {
			t.Errorf("goal %q: %d steps left, want %d", goal, len(v.path), left)
		}
	}
}

func TestShiftMaterials(t *testing.T) {
	for _, job := range []string{"woodcutter", "quarrier"} {
		w := shiftWorld(t, 1, 35, always(job))
		w.village = Village{Food: 100}
		for i := 0; i < 3*DayTicks && w.village.Wood+w.village.Stone < 16; i++ {
			w.Tick()
		}
		if got := w.village.Wood + w.village.Stone; got < 16 {
			t.Errorf("%s: %d units in 3 days, want two loads of 8", job, got)
		}
	}
}

func TestShiftBuilderSite(t *testing.T) {
	w := shiftWorld(t, 1, 35, always("builder"))
	w.village = Village{Food: 100, Wood: 20, Stone: 10}
	x, y := w.firstBuildTile("house")
	w.buildings = append(w.buildings, Building{Kind: "house", X: x, Y: y, WoodNeed: 10, StoneNeed: 4})
	ticks(w, DayTicks)
	if b := w.buildings[1]; !b.Done {
		t.Errorf("the house is not finished in a day: %+v", b)
	}
}

func TestShiftBuilderProposes(t *testing.T) {
	w := shiftWorld(t, 2, 35, always("builder"))
	w.village = Village{Food: 100}
	ticks(w, 3*DayTicks)
	if n := len(w.buildings); n < 2 {
		t.Fatal("two builders opened no site in 3 days")
	}
	if !w.buildings[1].Done {
		t.Errorf("the first building is not finished: %+v", w.buildings[1])
	}
}

// Meals, a nap and the night interrupt a shift; they do not end it.
func TestShiftResumes(t *testing.T) {
	w := shiftWorld(t, 1, 35, always("fisher"))
	ticks(w, 10)
	v := &w.villagers[0]
	v.Hunger, v.Energy = 80, 14
	did := map[string]bool{}
	for i := 0; i < 60; i++ {
		w.Tick()
		if did["eat"] && did["sleep"] {
			did["again "+v.Action] = true
		}
		did[v.Action] = true
	}
	if !did["eat"] || !did["sleep"] || !did["again fish"] || v.shift.Do != "fisher" {
		t.Errorf("did %v, shift %q; want eat, sleep and fishing again", did, v.shift.Do)
	}
}

// Everybody chooses once in the morning and once in the evening, spread over 8
// ticks; "again" comes at most every 24 ticks.
func TestChoiceTimes(t *testing.T) {
	got := map[string][]int{}
	w := shiftWorld(t, 20, 0, chooseFunc(func(v ChoiceView) Choice {
		got[v.Slot] = append(got[v.Slot], v.Tick%DayTicks)
		if v.Slot == "evening" {
			return Choice{Do: "rest"}
		}
		return Choice{Do: "fisher"}
	}))
	for i := range w.villagers {
		w.villagers[i].Energy = 100
	}
	ticks(w, DayTicks)
	for slot, from := range map[string]int{"morning": 36, "evening": 102} {
		if len(got[slot]) != 20 {
			t.Errorf("%d %s choices, want 20", len(got[slot]), slot)
			continue
		}
		if lo, hi := slices.Min(got[slot]), slices.Max(got[slot]); lo < from || lo > from+1 || hi != from+7 {
			t.Errorf("%s choices from tick %d to %d, want %d (or one later, after waking) to %d", slot, lo, hi, from, from+7)
		}
	}
	// a farmer with nothing to do on a field that is all growing
	n := 0
	w = shiftWorld(t, 1, 35, chooseFunc(func(v ChoiceView) Choice {
		if v.Slot == "again" {
			n++
			if v.Failed != "farmer" {
				t.Errorf("again after %q, want farmer", v.Failed)
			}
		}
		return always("farmer")(v)
	}))
	for i := range w.field {
		w.field[i].Planted = true
	}
	ticks(w, 66)
	if n < 1 || n > 3 {
		t.Errorf("asked again %d times in 11 hours, want 1 to 3", n)
	}
}

// slowChooser answers after some ticks, like a model behind serve.
type slowChooser struct {
	delay   int
	w       *World
	due     map[string]int
	pending map[string]Choice
}

func (s *slowChooser) Decide(VillagerView) (Decision, error) { return Decision{}, nil }
func (s *slowChooser) Choose(v ChoiceView) (Choice, error) {
	s.due[v.Name] = v.Tick + s.delay
	s.pending[v.Name] = Choice{Do: v.Options[len(v.Name)%len(v.Options)], Source: "model"}
	return Choice{}, ErrChoicePending
}
func (s *slowChooser) Waiting(name string) bool { _, ok := s.due[name]; return ok }
func (s *slowChooser) ChoiceArrivals() []ChoiceArrival {
	var out []ChoiceArrival
	for _, v := range s.w.villagers {
		if at, ok := s.due[v.Name]; ok && s.w.tick >= at {
			out = append(out, ChoiceArrival{v.Name, s.pending[v.Name]})
			delete(s.due, v.Name)
		}
	}
	return out
}

// While the answer is on its way a villager picks berries; a morning's answer
// that lands in the evening is dropped and the evening is asked.
func TestLateAnswers(t *testing.T) {
	s := &slowChooser{delay: 10, due: map[string]int{}, pending: map[string]Choice{}}
	w := shiftWorld(t, 1, 35, s)
	s.w = w
	v := &w.villagers[0]
	v.Name = "Mira"
	ticks(w, 8)
	if v.shift.Do != "" || len(v.path) == 0 && v.Action != "gather" {
		t.Errorf("waiting: shift %q, action %q; want no shift and berries", v.shift.Do, v.Action)
	}
	ticks(w, 8)
	if v.shift.Do != ShiftJobs[4] {
		t.Errorf("after the answer: %q, want %q", v.shift.Do, ShiftJobs[4])
	}

	s.delay = 70
	w = shiftWorld(t, 1, 35, s)
	s.w = w
	ticks(w, 72) // asked at 36, the evening began at 102, the answer lands at 106
	if d := w.Decisions(); len(d) != 0 {
		t.Errorf("a morning's answer was applied in the evening: %+v", d)
	}
	if v := &w.villagers[0]; !v.shift.Need || !s.Waiting(v.Name) {
		t.Error("the evening was not asked after the late answer")
	}
}

// reload saves a world as JSON and loads it again.
func reload(t *testing.T, w *World) *World {
	t.Helper()
	data, err := json.Marshal(w.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	var doc SaveDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	l, err := LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestShiftSaveRoundTrip(t *testing.T) {
	brain := chooseFunc(func(v ChoiceView) Choice { return Choice{Do: v.Options[(v.Tick+len(v.Name))%len(v.Options)]} })
	a := shiftWorld(t, 20, 0, brain)
	ticks(a, 3*DayTicks+60)
	full := ShiftState{"a", "b", "c", "d", "e", true, "f", 1, 2, 3, 4, 5, [2]int{6, 7}, 8}
	keep := a.villagers[0].shift
	a.villagers[0].shift = full
	if got := reload(t, a).villagers[0].shift; got != full {
		t.Errorf("saved %+v, loaded %+v", full, got)
	}
	a.villagers[0].shift = keep
	b := reload(t, a)
	b.SetBrain(brain)
	for i := 0; i < 2*DayTicks; i++ {
		if a.StateHash() != b.StateHash() {
			t.Fatalf("%d ticks after loading the worlds differ", i)
		}
		a.Tick()
		b.Tick()
	}
}

// The hash covers the shift state, and only while shifts are on.
func TestShiftStateIsHashed(t *testing.T) {
	w := shiftWorld(t, 2, 50, always("farmer"))
	h := w.StateHash()
	w.villagers[1].shift.Partner = 1
	if w.StateHash() == h {
		t.Error("a partner does not change the hash")
	}
	w.Rules().Set("shifts", 0)
	h = w.StateHash()
	w.villagers[1].shift.Partner = 0
	if w.StateHash() != h {
		t.Error("shift state changes the hash with shifts off")
	}
}

func TestShiftReplays(t *testing.T) {
	pick := func(v ChoiceView) Choice {
		return Choice{Do: v.Options[(v.Tick+len(v.Name))%len(v.Options)], Why: "test", Source: "stub"}
	}
	slow := &slowChooser{delay: 9, due: map[string]int{}, pending: map[string]Choice{}}
	for name, brain := range map[string]Brain{"at once": chooseFunc(pick), "later": slow} {
		w := NewWorld(2)
		slow.w = w
		w.SetRule("shifts", 1)
		w.SetBrain(brain)
		ticks(w, 200)
		w.AdminSetRule("eat_relief", 50) // a change while it runs
		w.AdminAddVillager()
		ticks(w, 2*DayTicks)
		if len(w.Decisions()) < 60 {
			t.Errorf("%s: only %d choices recorded", name, len(w.Decisions()))
		}
		if res := ReplaySave(w.Snapshot()); !res.OK {
			t.Errorf("%s: replay differs at tick %d (%v)", name, res.DifferTick, res.Err)
		}
		doc := w.Snapshot()
		for k := range doc.Decisions {
			if at := slices.Index(ShiftJobs, doc.Decisions[k].Action); at >= 0 {
				doc.Decisions[k].Action = ShiftJobs[(at+1)%len(ShiftJobs)]
				break
			}
		}
		if res := ReplaySave(doc); res.OK {
			t.Errorf("%s: a changed choice still replays", name)
		}
	}
}

// Rest at home is quiet company: housemates talk at half the pace.
func TestRestAtHomeChats(t *testing.T) {
	talks := func(do string, home int) int {
		w := shiftWorld(t, 2, 110, always("farmer"))
		w.buildings = append(w.buildings, Building{Kind: "house", X: w.villagers[0].X, Y: w.villagers[0].Y, Done: true})
		n := 0
		for i := range w.villagers {
			w.villagers[i].shift = ShiftState{Do: do, Slot: "evening"}
			w.villagers[i].Home = home
		}
		for k := 0; k < 20; k++ {
			before := w.villagers[0].shift.LastTalk
			w.Tick()
			if w.villagers[0].shift.LastTalk != before {
				n++
			}
		}
		return n
	}
	company, home, outside := talks("company", 1), talks("rest", 1), talks("rest", -1)
	if company < 3 || home < 1 || home > company/2+1 || outside != 0 {
		t.Errorf("talks in 20 ticks: company %d, rest at home %d, rest outside %d; want 3 or more, about half, none", company, home, outside)
	}
}

// The day's row counts what was done and who does what.
func TestShiftMetrics(t *testing.T) {
	w := shiftWorld(t, 20, 0, always("fisher"))
	ticks(w, DayTicks)
	row := w.DayStats()[0]
	if row.Actions["fish"] == 0 || row.Actions["eat"] == 0 || row.Jobs["fisher"] != 20 {
		t.Errorf("fish %d, eat %d, fishers %d", row.Actions["fish"], row.Actions["eat"], row.Jobs["fisher"])
	}
	if n := w.AskCounts()["decision"]; n < 40 || n > 45 {
		t.Errorf("%d choices counted, want about 40", n)
	}
	if fmt.Sprint(w.Recent(0)) == "[]" {
		t.Error("the panel's recent choices are empty")
	}
}

func TestCatchFish(t *testing.T) {
	w := shiftWorld(t, 1, 40, always("fisher"))
	w.SetRule("catch_fish", 3)
	v := &w.villagers[0]
	x, y, _ := w.gatherTileMatching(v.X, v.Y, func(x, y int) bool { return w.nextToWater(y*MapSize + x) })
	v.X, v.Y = x, y
	var seen []int
	for i := 0; i < 4*w.Rule("fish_work"); i++ {
		if w.execute(0, Decision{Action: "fish"}); len(seen) == 0 || seen[len(seen)-1] != v.CarryFish {
			seen = append(seen, v.CarryFish)
		}
	}
	if fmt.Sprint(seen) != "[0 3 6 9 10]" {
		t.Errorf("catches %v, want 3 at a time up to the 10 a villager can carry", seen)
	}
}

// Somebody who stands still is shown as idle, not as still eating.
func TestStandingStillIsIdle(t *testing.T) {
	w := shiftWorld(t, 1, 110, always("farmer"))
	v := &w.villagers[0]
	v.shift = ShiftState{Do: "company", Slot: "evening"}
	v.Action = "eat"
	ticks(w, 6)
	if v.Action != "idle" {
		t.Errorf("alone at the store in the evening, action %q", v.Action)
	}
	farAway(t, w, 0, 8)
	v.Action = "eat"
	if ticks(w, 2); v.Action != "move_to" {
		t.Errorf("walking after a meal, action %q", v.Action)
	}
}

// The feed keeps 50 lines. Everyday choices must not push the news out: a birth
// was gone within a day.
func TestFeedKeepsNews(t *testing.T) {
	w := NewWorld(1)
	w.pushFeed(Event{Action: "birth", Reason: "Ana and Tomas have a child: Lio"})
	for i := 0; i < 200; i++ {
		w.pushFeed(Event{Tick: i, Villager: "Mira", Action: "farmer"})
	}
	feed := w.Feed()
	if len(feed) != 50 || feed[0].Action != "birth" || feed[49].Tick != 199 {
		t.Errorf("%d lines, first %+v, last %+v; want 50, the birth, the newest choice", len(feed), feed[0], feed[len(feed)-1])
	}
	for i := 0; i < 200; i++ {
		w.pushFeed(Event{Tick: 200 + i, Villager: "Mira", Action: "build", Reason: "house finished"})
	}
	w.pushFeed(Event{Tick: 400, Villager: "Mira", Action: "farmer"})
	if feed = w.Feed(); len(feed) != 50 || feed[48].Tick != 399 || feed[49].Tick != 400 {
		t.Errorf("after much news: %d lines ending %+v; the newest must stay", len(feed), feed[len(feed)-2:])
	}
}

package sim

import (
	"slices"
	"strings"
	"testing"
)

// settled is the hand-made village of household_test.go under the rule `years`:
// n adults with an age, h finished houses, food for a month, spring of year 1.
func settled(t *testing.T, n, h int) *World {
	t.Helper()
	w := village(t, n, h)
	if err := w.SetRule("years", 1); err != nil {
		t.Fatal(err)
	}
	w.SetRule("life_days", 120) // the ages in these tests are from short lives; care_test.go has the long ones
	w.SetRule("child_days", 12)
	w.Tick()
	return w
}

// aged makes villager i that many days old.
func aged(w *World, i, days int) { w.villagers[i].bornTick = w.tick - days*DayTicks }

// toDay moves the clock to the first tick of a day.
func toDay(w *World, day int) {
	for w.tick < day*DayTicks {
		w.tick++
		w.yearsTick()
	}
}

func TestCalendar(t *testing.T) {
	for winter, want := range map[int]map[int]string{
		10: {0: "spring, day 1 of 10, year 1", 9: "spring, day 10 of 10, year 1", 10: "summer, day 1 of 10, year 1", 29: "autumn, day 10 of 10, year 1",
			30: "winter, day 1 of 10, year 1", 39: "winter, day 10 of 10, year 1", 40: "spring, day 1 of 10, year 2", 73: "winter, day 4 of 10, year 2"},
		20: {49: "winter, day 20 of 20, year 1", 50: "spring, day 1 of 10, year 2"},
		0:  {29: "autumn, day 10 of 10, year 1", 30: "spring, day 1 of 10, year 2"},
	} {
		w := settled(t, 2, 1)
		w.SetRule("winter_days", winter)
		for day := 0; day < 80; day++ {
			toDay(w, day)
			if text, ok := want[day]; ok && w.Season().String() != text {
				t.Errorf("winter_days %d, day %d: %s, want %s", winter, day, w.Season(), text)
			}
		}
	}
	w := settled(t, 2, 1)
	if toDay(w, 25); w.Season().Until != 5 {
		t.Errorf("winter in %d days, want 5", w.Season().Until)
	}
	if !said(w, "Autumn begins: winter comes in 10 days. There is food for") {
		t.Error("the first day of autumn is not in the feed")
	}
	w.SetRule("winter_days", 0)
	if w.Season().Until != -1 {
		t.Error("a year without winter promises one")
	}
	if v := village(t, 2, 1); v.Season().Name != "" {
		t.Error("a season without the rule")
	}
}

// In winter crops and bushes gain nothing and lose nothing, and go on in spring.
func TestWinterStandsStill(t *testing.T) {
	w := settled(t, 1, 0)
	w.villagers[0].Dead = true // nobody picks anything
	grown := func() (n int) {
		for _, b := range w.bushes {
			n += b.Berries
		}
		for _, f := range w.field {
			n += f.Growth
		}
		return n
	}
	for i := range w.bushes {
		w.bushes[i].Berries = 1
	}
	for i := range w.field {
		w.field[i] = FieldTile{X: w.field[i].X, Y: w.field[i].Y, Planted: true, Growth: 5}
	}
	toDay(w, 30)
	before := grown()
	for i := 0; i < 10*DayTicks-1; i++ {
		w.Tick()
	}
	if grown() != before {
		t.Errorf("from %d to %d in winter", before, grown())
	}
	for i := 0; i < DayTicks; i++ {
		w.Tick()
	}
	if w.Season().Name != "spring" || grown() <= before {
		t.Errorf("%s: %d after %d", w.Season(), grown(), before)
	}
}

func TestFishTakesLongerInWinter(t *testing.T) {
	catch := func(day int, hut bool) (n int) {
		w := settled(t, 1, 0)
		toDay(w, day)
		x, y, ok := w.gatherTileMatching(w.villagers[0].X, w.villagers[0].Y, func(x, y int) bool { return w.nextToWater(y*w.size + x) })
		if !ok {
			t.Fatal("no shore")
		}
		w.villagers[0].X, w.villagers[0].Y = x, y
		if hut {
			w.buildings = append(w.buildings, Building{Kind: "fishing_hut", X: x, Y: y, Done: true})
		}
		for w.villagers[0].CarryFish == 0 && n < 100 {
			w.do(0, "fish", "")
			n++
		}
		return n
	}
	summer, winter, hut := catch(12, false), catch(32, false), catch(32, true)
	if !(summer < winter && hut < winter) {
		t.Errorf("a fish takes %d ticks in summer, %d in winter, %d in winter with a hut", summer, winter, hut)
	}
}

// Everybody dies within a sixth of the average life, not all at once, and the
// founders are adults of different ages who can still have children.
func TestAges(t *testing.T) {
	w := settled(t, 20, 4)
	ages := map[int]bool{}
	for i := range w.villagers {
		a := w.Age(i)
		if a < w.Rule("child_days") || a > w.Rule("child_days")+40 || w.villagers[i].IsChild || w.Old(i) {
			t.Errorf("founder %d is %d days old", i, a)
		}
		ages[a] = true
	}
	if len(ages) < 10 {
		t.Errorf("only %d different ages", len(ages))
	}
	young, old := 1000, 0
	for i := range w.villagers {
		for d := 90; d < 150; d++ {
			if aged(w, i, d); w.dueToDie(i) {
				young, old = min(young, d), max(old, d)
				break
			}
		}
	}
	if young < 100 || old > 140 || old-young < 20 {
		t.Errorf("lives last from %d to %d days", young, old)
	}
	w.SetRule("life_days", 0)
	w.Tick()
	aged(w, 0, 500)
	if w.dueToDie(0) || w.Age(0) >= 0 || w.Old(0) {
		t.Error("somebody ages with life_days 0")
	}
}

// Old age ends a life: the partner keeps the home, the household what was
// carried, and the feed says so.
func TestOldAge(t *testing.T) {
	w := settled(t, 3, 2)
	marry(w, 0, 1)
	for i, h := range []int{1, 1, 2} {
		w.villagers[i].Home = h
		aged(w, i, 30)
	}
	w.villagers[1].shift.LastKid = w.tick // no birth now
	w.villagers[1].Carry = 7
	w.villagers[0].Carry, w.villagers[0].CarryStone = 5, 2
	food := w.village.Food
	aged(w, 0, 145)
	a, b := w.villagers[0].Name, w.villagers[1].Name
	w.Tick()
	if !w.villagers[0].Dead || w.villagers[0].Action != "grave" {
		t.Fatal("nobody died of old age")
	}
	if d := w.Deaths(); len(d) != 1 || d[0].Cause != "old age" || d[0].Age != 145 || d[0].Name != a {
		t.Errorf("deaths %+v", d)
	}
	if got := w.villagers[1]; got.Carry != 10 || got.CarryStone != 0 || w.village.Food != food+2 || w.village.Stone != 2 {
		t.Errorf("the partner carries %d food and %d stone, the store holds %d more food and %d stone", got.Carry, got.CarryStone, w.village.Food-food, w.village.Stone)
	}
	if !said(w, "old age, 145 days old; "+b+" keeps the house") {
		t.Errorf("feed: %+v", w.feed[len(w.feed)-1])
	}
	w.households()
	if w.villagers[1].Home != 1 || w.villagers[1].shift.Partner != 0 {
		t.Errorf("the widowed one: %+v", w.villagers[1])
	}
	aged(w, 1, 145)
	w.Tick()
	if !said(w, "; the house stands empty now") {
		t.Error("nobody is told of the empty house")
	}
	if w.households(); w.livesIn(1) != 0 || !w.homesEmpty() {
		t.Error("the house is not free")
	}
	w.villagers[2].Home = -1
	if w.households(); w.villagers[2].Home < 0 {
		t.Error("the free house is not given to somebody without a home")
	}
	if s := w.Seasons(); s[len(s)-1].Old != 2 {
		t.Errorf("the season counts %+v", s[len(s)-1])
	}
}

// A child without parents keeps its home, eats and grows up.
func TestOrphan(t *testing.T) {
	w := settled(t, 3, 1)
	marry(w, 0, 1)
	w.villagers[0].Home, w.villagers[1].Home = 1, 1
	aged(w, 0, 30)
	aged(w, 1, 30)
	w.households()
	kid := len(w.villagers) - 1
	name := w.villagers[kid].Name
	if kid != 3 || !w.villagers[kid].IsChild || w.villagers[kid].Home != 1 {
		t.Fatalf("no child was born: %+v", w.villagers[kid])
	}
	aged(w, 0, 145)
	aged(w, 1, 145)
	ticks(w, 13*DayTicks)
	v := w.villagers[w.villagerByName(name)]
	if v.Dead || v.IsChild || v.Home != 1 || v.Health < 90 {
		t.Errorf("the orphan: %+v", v)
	}
	if got := w.Family(w.villagerByName(name)); !slices.Equal(got, []string{v.from[0] + " (parent, died)", v.from[1] + " (parent, died)"}) {
		t.Errorf("family %v", got)
	}
}

// After a while a grave is gone, and a child takes the place in the lists; what
// others felt for the dead goes with it.
func TestGravesMakeRoom(t *testing.T) {
	w := settled(t, 4, 2)
	w.SetRule("hunger_per_tick", 0)
	marry(w, 0, 1)
	w.villagers[0].shift.LastKid = w.tick // no children before the grave is gone
	w.villagers[2].shift.Parents, w.villagers[2].from = [2]int{4, 0}, [2]string{w.villagers[3].Name, ""}
	like(w, 0, 3, 80, 70)
	father := w.villagers[3].Name
	aged(w, 3, 145)
	aged(w, 0, 30)
	aged(w, 1, 30)
	w.SetRule("birth_gap_days", 60)
	ticks(w, 9*DayTicks)
	if v := w.villagers[3]; !v.Dead || v.Name != father {
		t.Fatalf("no grave: %+v", v)
	}
	ticks(w, 2*DayTicks)
	if !w.Gone(3) || w.Relation(0, 3) != 0 || w.villagers[2].shift.Parents[0] != 0 {
		t.Fatalf("the grave is still there: %+v", w.villagers[3])
	}
	w.SetRule("birth_gap_days", 1)
	n, m := len(w.villagers), len(w.relations)
	ticks(w, DayTicks)
	kid := w.villagers[3]
	if len(w.villagers) != n || kid.Dead || !kid.IsChild || kid.ID != 3 || kid.Name == father || len(w.relations) != m {
		t.Errorf("the child did not take the free place: %d people in the list, %+v", len(w.villagers), kid)
	}
	if len(w.Deaths()) != 1 || w.villagers[2].from[0] != father {
		t.Error("the dead father is forgotten")
	}
}

// Relatives never become a couple, also when their parents are long gone, and
// the young find the young.
func TestWhoSuits(t *testing.T) {
	w := settled(t, 6, 0)
	for i := range w.villagers {
		aged(w, i, 30)
	}
	w.villagers[1].from = [2]string{"Oma", "Opa"}
	w.villagers[2].from = [2]string{"Nana", "Oma"}
	w.villagers[3].from = [2]string{w.villagers[1].Name, "Opa"}
	aged(w, 4, 90)
	aged(w, 5, 95)
	for _, c := range []struct {
		i, j int
		want bool
	}{{0, 1, true}, {1, 2, false}, {1, 3, false}, {2, 3, true}, {0, 4, false}, {4, 5, true}} {
		if got := w.couldPair(c.i, c.j); got != c.want {
			t.Errorf("%d and %d: %v, want %v", c.i, c.j, got, c.want)
		}
	}
}

// Whoever stays alone gets less choosy, but never takes somebody it dislikes.
func TestLessChoosy(t *testing.T) {
	w := settled(t, 2, 0)
	alone := func(days int) int {
		for i := range w.villagers {
			aged(w, i, 50)
			w.villagers[i].since = w.tick - days*DayTicks
		}
		return w.asks(0)
	}
	if a, b, c := alone(5), alone(10), alone(40); a != 50 || b != 25 || c != 1 {
		t.Errorf("after 5, 10 and 40 days it asks %d, %d and %d", a, b, c)
	}
	alone(15)
	like(w, 0, 1, 1, 0)
	if w.households(); w.villagers[0].shift.Partner != 0 {
		t.Error("a couple without any liking")
	}
	like(w, 0, 1, 1, 1)
	if w.households(); w.villagers[0].shift.Partner != 2 {
		t.Error("no couple after 15 days alone")
	}
}

// Couples wait longer when the village fills up, and the old have no children.
func TestCrowdedBirths(t *testing.T) {
	w := settled(t, 2, 1)
	w.SetRule("people", 0) // with it on, the character of a village moves this gap
	if a, b, c := w.birthGap(20), w.birthGap(30), w.birthGap(50); a != 10*DayTicks || b != a || c != 3*a {
		t.Errorf("gaps %d, %d, %d", a, b, c)
	}
	born := func(age int) int {
		w := settled(t, 2, 1)
		marry(w, 0, 1)
		w.villagers[0].Home, w.villagers[1].Home = 1, 1
		aged(w, 0, 30)
		aged(w, 1, age)
		w.households()
		return w.births
	}
	if born(79) != 1 || born(81) != 0 {
		t.Errorf("%d children at 79 days, %d at 81", born(79), born(81))
	}
}

// A village that lost its people builds no houses while some stand empty, and
// upgrades nothing.
func TestShrunkenVillage(t *testing.T) {
	w := hamlet(t, 20, 1)
	w.SetRule("years", 1)
	w.Tick()
	if w.toUpgrade("house") >= 0 {
		t.Error("20 people of 50 upgrade a house")
	}
	w.buildings[1].Task, w.buildings[1].WoodNeed = "upgrade", 5
	w.tick = 2 * DayTicks
	if w.evolve(); w.buildings[1].Task != "" || !w.buildings[1].Done {
		t.Errorf("the upgrade goes on: %+v", w.buildings[1])
	}
	w.SetRule("years", 0)
	if w.toUpgrade("house") < 0 {
		t.Error("without the rule it does not upgrade either")
	}
	w.SetRule("years", 1)
	for i := range w.villagers {
		w.villagers[i].Home = -1 // new ones, before the night
	}
	if w.lacks() == "house" {
		t.Error("another house while all stand empty")
	}
}

// The explanation of a village that died out agrees with what happened.
func TestDecline(t *testing.T) {
	w := settled(t, 6, 2)
	if w.Decline() != "" {
		t.Error("a new village is in decline")
	}
	w.SetRule("birth_reserve", 100)
	w.SetRule("hunger_per_tick", 0)
	w.village.Food = 0
	for i := range w.villagers {
		aged(w, i, 95+i)
	}
	for i := 0; i < 60*DayTicks && w.Survivors() > 0; i++ {
		w.Tick()
	}
	text := w.Decline()
	for _, want := range []string{"died out on day", "In the summer of year 1 it had 6 people", "6 died of old age, 0 of hunger and 0 children were born", "Too few children", "no couple young enough"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q misses %q", text, want)
		}
	}

	w = settled(t, 6, 2)
	w.bushes, w.field, w.village.Food = nil, nil, 0
	w.SetBrain(always("none"))
	for i := 0; i < 20*DayTicks && w.Survivors() > 0; i++ {
		w.Tick()
	}
	if text := w.Decline(); !strings.Contains(text, "6 of hunger") || !strings.Contains(text, "Hunger did it") {
		t.Errorf("starved: %q", text)
	}
}

// A world from before the rule plays on without it. Switched on there, everybody
// gets an age, and few die in the days after.
func TestYearsOldSaves(t *testing.T) {
	w := NewWorld(1)
	w.Rules().setPlain("years", 0)
	w.SetBrain(always("fisher"))
	ticks(w, 200)
	doc := w.Snapshot()
	doc.Rules = slices.DeleteFunc(doc.Rules, func(r SaveRule) bool {
		return slices.Contains([]string{"years", "life_days", "winter_days", "choosy_days", "crowd_places", "care", "child_days"}, r.Name)
	})
	old, err := LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	if old.Rule("years") != 0 || old.Season().Name != "" || old.Age(0) != -1 {
		t.Fatal("a world saved without the rule loads with it on")
	}
	if r := ReplaySave(doc); !r.OK {
		t.Errorf("the old save does not replay: tick %d %v", r.DifferTick, r.Err)
	}
	old.SetBrain(always("fisher"))
	old.villagers[3].bornTick = -500 * DayTicks // old already when people begin to age
	if err := old.AdminSetRule("years", 1); err != nil {
		t.Fatal(err)
	}
	old.Tick()
	if s := old.Season(); s.Name != "spring" || s.Year != 1 {
		t.Errorf("the rule begins with %s", s)
	}
	for i := range old.villagers {
		if a := old.Age(i); a < 12 || a > 100 {
			t.Errorf("villager %d is %d days old", i, a)
		}
	}
}

// Saved and loaded in winter, just before a death and just after one, a village
// goes on as if it had never been saved, and it replays.
func TestYearsSaves(t *testing.T) {
	brain := chooseFunc(func(v ChoiceView) Choice { return Choice{Do: v.Options[(v.Tick+len(v.Name))%len(v.Options)]} })
	a := NewWorld(3)
	a.SetRule("winter_days", 3)
	a.SetRule("life_days", 40)
	a.SetRule("child_days", 3)
	a.SetBrain(brain)
	saved := map[string]*World{}
	keep := func(what string) {
		if saved[what] == nil {
			saved[what] = reload(t, a)
			saved[what].SetBrain(brain)
		}
	}
	for i := 0; i < 45*DayTicks; i++ {
		for j := range a.villagers {
			if v := &a.villagers[j]; !v.Dead {
				a.tick++
				if a.dueToDie(j) {
					a.tick--
					keep("before a death")
					a.tick++
				}
				a.tick--
			}
		}
		n := len(a.deaths)
		a.Tick()
		for what, b := range saved {
			if b.Tick(); a.StateHash() != b.StateHash() {
				t.Fatalf("saved %s: tick %d differs", what, a.tick)
			}
		}
		if len(a.deaths) > n && len(saved) > 0 {
			keep("after a death")
		}
		if a.winter() {
			keep("in winter")
		}
		if slices.ContainsFunc(a.villagers, func(v Villager) bool { return v.Dead && v.Name == "" }) {
			keep("with a free place")
		}
	}
	if len(saved) != 4 {
		t.Fatalf("only %d of 4 moments came", len(saved))
	}
	if r := ReplaySave(a.Snapshot()); !r.OK {
		t.Errorf("no exact replay: tick %d %v", r.DifferTick, r.Err)
	}
}

func TestFocusForWinter(t *testing.T) {
	w := settled(t, 2, 1)
	w.villagers[0].shift.Do, w.villagers[0].Energy, w.villagers[0].Hunger = "farmer", 100, 0
	w.village.Food = 30
	focus := func(day int) string {
		w.tick = day*DayTicks + 60
		return w.Focus(0).Full
	}
	if got := focus(25); !strings.Contains(got, "farmer: harvesting for winter, food for ") {
		t.Errorf("in autumn: %q", got)
	}
	if got := focus(5); strings.Contains(got, "winter") {
		t.Errorf("in spring: %q", got)
	}
}

// In winter a couple waits with a child until the food in store lasts to spring.
func TestNoChildrenWithoutFoodUntilSpring(t *testing.T) {
	born := func(day, days int) int {
		w := settled(t, 2, 1)
		w.SetRule("eat_relief", 48) // 3 food a day
		marry(w, 0, 1)
		w.villagers[0].Home, w.villagers[1].Home = 1, 1
		toDay(w, day)
		aged(w, 0, 30)
		aged(w, 1, 30)
		w.village = Village{Food: 6 * days}
		w.households()
		return w.births
	}
	for _, c := range []struct{ day, food, want int }{{20, 2, 1}, {30, 10, 0}, {30, 11, 1}, {36, 4, 0}, {36, 5, 1}, {39, 2, 1}} {
		if got := born(c.day, c.food); got != c.want {
			t.Errorf("day %d, food for %d days: %d born, want %d", c.day, c.food, got, c.want)
		}
	}
}

// The village wants fields for a year with a winter in it and room for the food
// of that winter.
func TestLacksForWinter(t *testing.T) {
	w := settled(t, 12, 3)
	for i := range w.villagers {
		w.villagers[i].Home = 1 + i%3
	}
	w.bushes = nil
	need := 12 * DayTicks / w.Rule("eat_relief")
	fields := func(n int) string {
		w.field = make([]FieldTile, n)
		return w.lacks()
	}
	enough := 0
	for fields(enough) == "farm_plot" {
		enough++
	}
	if got := w.harvests(enough) * 10; got < need*13*4/3 {
		t.Errorf("fields for %d of %d food a day are enough, with a winter in the year", got/10, need)
	}
	w.field = make([]FieldTile, 200)
	w.buildings = append(w.buildings, Building{Kind: "storehouse", X: 40, Y: 5, Done: true})
	w.SetRule("storehouse_cap", 200) // two hold 240 food, a winter takes 340
	if got := w.lacks(); got != "storehouse" {
		t.Errorf("lacks %q with room for 7 days of food", got)
	}
	w.SetRule("storehouse_cap", 300)
	if got := w.lacks(); got == "storehouse" {
		t.Error("lacks a storehouse with room for the winter")
	}
}

func TestChoiceViewSeason(t *testing.T) {
	w := settled(t, 1, 0)
	toDay(w, 25)
	aged(w, 0, 33)
	if v := w.choiceView(0); v.Season != "autumn" || v.Winter != 5 || v.WinterDays != 10 || v.Age != 33 {
		t.Errorf("in autumn: %s, winter in %d days for %d, age %d", v.Season, v.Winter, v.WinterDays, v.Age)
	}
	toDay(w, 33)
	if v := w.choiceView(0); v.Season != "winter" || v.Winter != 0 || v.WinterDays != 7 {
		t.Errorf("in winter: %s, winter in %d days for %d", v.Season, v.Winter, v.WinterDays)
	}
	w.SetRule("years", 0)
	if v := w.choiceView(0); v.Season != "" || v.Age != -1 || v.WinterDays != 0 {
		t.Errorf("without the rule: %q, age %d", v.Season, v.Age)
	}
}

// The season is right at every tick, also at midnight of the new year and
// before the first tick of the rule in an old world.
func TestSeasonAtEveryTick(t *testing.T) {
	w := NewWorld(1)
	for w.tick < 41*DayTicks {
		if s := w.Season(); s.Day < 1 || s.Day > s.Of || s.Of != 10 || s.Year != 1+w.tick/(40*DayTicks) {
			t.Fatalf("tick %d: %s", w.tick, s)
		}
		w.Tick()
	}
	rows := w.DayStats()
	for day, want := range map[int]string{0: "spring, day 1 of 10, year 1", 39: "winter, day 10 of 10, year 1", 40: "spring, day 1 of 10, year 2"} {
		if got := rows[day].Season.String(); got != want {
			t.Errorf("the row of day %d says %s, want %s", day, got, want)
		}
	}
	old := village(t, 2, 1)
	old.tick = 200 * DayTicks
	old.SetRule("years", 1)
	if s := old.Season().String(); s != "spring, day 1 of 10, year 1" {
		t.Errorf("an old world begins with %s", s)
	}
}

// A day's row counts children, old people and couples.
func TestYearsDayRow(t *testing.T) {
	w := settled(t, 5, 1)
	for i := range w.villagers {
		aged(w, i, 30)
	}
	w.villagers[0].shift.Partner, w.villagers[1].shift.Partner = 2, 1
	aged(w, 2, 90)
	w.villagers[3].IsChild = true
	w.villagers[4].Dead = true
	if d := w.daySnapshot(0); d.Children != 1 || d.Old != 1 || d.Couples != 1 {
		t.Errorf("%d children, %d old, %d couples", d.Children, d.Old, d.Couples)
	}
}

// The village tells when a child begins to work, but only under the rule.
func TestGrownUpNews(t *testing.T) {
	for years, want := range map[int]bool{0: false, 1: true} {
		w := village(t, 2, 1)
		w.SetRule("years", years)
		w.SetRule("child_days", 12)
		w.Tick()
		w.villagers[1].IsChild = true
		w.villagers[1].bornTick = w.tick - 12*DayTicks
		w.households()
		if got := said(w, w.villagers[1].Name+" is grown up and starts to work."); got != want || w.villagers[1].IsChild {
			t.Errorf("years %d: told %t, still a child %t", years, got, w.villagers[1].IsChild)
		}
	}
}

// In a village that stood long before its people began to age, the ages are
// spread over a whole life, or a full village has no births until everybody is
// too old for them, and then all die in the same weeks. Parents stay older than
// their children.
func TestAgesInAStandingVillage(t *testing.T) {
	for _, day := range []int{60, 80, 100, 300} { // it was full by day 60, so by their birthdays 40 of 60 have nearly the same age
		w := NewWorldSized(1, 60, 1, 64)
		w.SetRule("years", 0)
		w.SetRule("life_days", 120)
		w.SetRule("child_days", 12)
		w.tick = day * DayTicks
		for i := range w.villagers {
			if v := &w.villagers[i]; i >= 20 {
				v.bornTick = (i - 18) * DayTicks
				v.shift.Parents = [2]int{i%20 + 1, (i+1)%20 + 1}
			}
		}
		w.SetRule("years", 1)
		w.Tick()
		decades := map[int]int{}
		for i := range w.villagers {
			age := w.Age(i)
			if decades[age/20]++; age < 12 || age > 130 {
				t.Errorf("day %d: villager %d is %d days old", day, i, age)
			}
			for _, p := range w.villagers[i].shift.Parents {
				if p > 0 && w.Age(p-1) < age+12 {
					t.Errorf("day %d: a parent is %d days old, the child %d", day, w.Age(p-1), age)
				}
			}
		}
		for k, n := range decades {
			if n > 25 {
				t.Errorf("day %d: %d of 60 are from %d to %d days old", day, n, 20*k, 20*k+19)
			}
		}
		if n := decades[4] + decades[5]; n < 5 {
			t.Errorf("day %d: only %d are 80 or older, so nobody dies soon", day, n)
		}
	}
}

// A village in which years is switched on replays exactly, whether everybody
// grown got an age then or, in a save from before that, only the oldest did.
func TestAgesReplay(t *testing.T) {
	brain := chooseFunc(func(v ChoiceView) Choice { return Choice{Do: v.Options[(v.Tick+len(v.Name))%len(v.Options)]} })
	for old, want := range map[bool]uint64{true: 0x6c7ef385bfdee00b, false: 0xc5bdcf2e087ba2f2} {
		w := NewWorld(3)
		for name, value := range map[string]int{"years": 0, "town": 0, "nature": 0, "people": 0, "tidy": 0, "writing": 0, "land": 0, "care": 0, "real_names": 0, "go_home": 0, "life_days": 120, "child_days": 2, "birth_gap_days": 2} {
			w.SetRule(name, value)
		}
		w.SetBrain(brain)
		ticks(w, 25*DayTicks)
		born := 0
		for _, v := range w.villagers {
			if v.bornTick > 0 && !v.IsChild && !v.Dead {
				born++
			}
		}
		if born < 3 {
			t.Fatalf("only %d were born here and are grown up", born)
		}
		w.oldAges = old
		w.AdminSetRule("years", 1)
		ticks(w, 2*DayTicks)
		if got := w.StateHash(); got != want {
			t.Errorf("old %v: state %#x, want %#x", old, got, want)
		}
		w = reload(t, w)
		if r := ReplaySave(w.Snapshot()); !r.OK {
			t.Errorf("old %v: no exact replay: tick %d %v", old, r.DifferTick, r.Err)
		}
	}
}

package sim

import (
	"slices"
	"testing"
)

// village is a shift world with n adults and h finished houses, everybody
// strangers and without a bed, and food for a month.
func village(t *testing.T, n, h int) *World {
	t.Helper()
	w := shiftWorld(t, n, 0, always("farmer"))
	for i := 0; i < h; i++ {
		w.buildings = append(w.buildings, Building{Kind: "house", X: 5 + 4*i, Y: 5, Done: true})
	}
	w.village.Food = 5000
	return w
}

func like(w *World, i, j, a, b int) { w.relations[i][j], w.relations[j][i] = a, b }

func marry(w *World, i, j int) {
	w.villagers[i].shift.Partner, w.villagers[j].shift.Partner = j+1, i+1
}

func partners(w *World) []int {
	var out []int
	for i := range w.villagers {
		out = append(out, w.villagers[i].shift.Partner-1)
	}
	return out
}

// Two adults who both score the other 50 become a couple, the warmest pair
// first; never a child, a relative or somebody who is taken.
func TestCouplesForm(t *testing.T) {
	w := village(t, 8, 0)
	like(w, 0, 1, 60, 55)
	like(w, 1, 2, 90, 80) // 1 likes 2 better than 0
	like(w, 0, 3, 90, 49) // one-sided
	like(w, 4, 5, 99, 99) // parent and child
	w.villagers[5].shift.Parents = [2]int{5, 1}
	like(w, 5, 6, 99, 99) // the same father
	w.villagers[6].shift.Parents = [2]int{8, 1}
	like(w, 3, 7, 99, 99)
	w.villagers[7].IsChild = true
	w.households()
	if got, want := partners(w), []int{-1, 2, 1, -1, -1, -1, -1, -1}; !slices.Equal(got, want) {
		t.Errorf("partners %v, want %v", got, want)
	}
	// a widowed villager is free again
	w.villagers[2].Dead = true
	w.households()
	if got := partners(w)[:2]; !slices.Equal(got, []int{1, 0}) {
		t.Errorf("after a death: partners %v, want 0 and 1 together", got)
	}
}

// Every pair has a fixed warmth from the seed: most grow warmer, a few never.
func TestPairWarmth(t *testing.T) {
	w, seen := NewWorld(1), map[int]int{}
	for i, a := range names {
		for _, b := range names[i+1:] {
			d := w.pairWarmth(a, b)
			if d != w.pairWarmth(b, a) {
				t.Fatalf("%s and %s differ", a, b)
			}
			seen[d]++
		}
	}
	if len(seen) != 4 || seen[-2] == 0 || seen[2] == 0 || seen[4] == 0 || seen[7] == 0 || seen[-2] > 60 {
		t.Errorf("190 pairs have the warmths %v; want -2 (about 28), 2, 4 and 7", seen)
	}
	if NewWorld(2).pairWarmth("Mira", "Ana") == w.pairWarmth("Mira", "Ana") && NewWorld(2).pairWarmth("Tomas", "Bea") == w.pairWarmth("Tomas", "Bea") && NewWorld(2).pairWarmth("Oskar", "Nila") == w.pairWarmth("Oskar", "Nila") {
		t.Error("another seed gives the same warmths")
	}
}

// Singles meet at the store and talk first to somebody they could live with;
// couples are at home on two evenings of three.
func TestCourtship(t *testing.T) {
	w := village(t, 4, 1)
	for i := range w.villagers {
		w.villagers[i].shift.Do = "company"
	}
	like(w, 0, 1, 80, 80) // best friend, but taken
	marry(w, 1, 2)
	like(w, 0, 3, 5, 5) // single
	w.tick = 110
	if w.chat(0); w.Relation(0, 3) == 5 {
		t.Error("a single talked to a taken friend instead of another single")
	}
	atHome := 0
	for day := 0; day < 3; day++ {
		v := &w.villagers[1]
		v.Home, v.path, w.tick = 1, nil, day*DayTicks+110
		v.X, v.Y = w.buildings[0].X-1, w.buildings[0].Y
		w.company(1)
		if len(v.path) > 0 {
			atHome++
		}
	}
	if atHome != 2 {
		t.Errorf("a couple walks home on %d evenings of 3, want 2", atHome)
	}
}

// A couple gets a house without another couple, children live with their
// parents, lodgers go elsewhere and a dead villager's bed is free.
func TestHomesByHousehold(t *testing.T) {
	w := village(t, 9, 3)
	marry(w, 0, 1)
	marry(w, 2, 3)
	w.villagers[4].IsChild, w.villagers[4].bornTick = true, 1
	w.villagers[4].shift.Parents = [2]int{1, 2}
	for i := 0; i < 5; i++ {
		w.villagers[i].Home = 1 // both couples and the child in one house
	}
	w.villagers[8].Dead, w.villagers[8].Home = true, 1
	w.households()
	h := func(i int) int { return w.villagers[i].Home }
	if h(0) != h(1) || h(2) != h(3) || h(0) == h(2) || h(0) < 0 || h(2) < 0 {
		t.Errorf("couples live in %d+%d and %d+%d, want a house each", h(0), h(1), h(2), h(3))
	}
	if h(4) != h(0) {
		t.Errorf("the child lives in %d, its parents in %d", h(4), h(0))
	}
	if h(8) != -1 {
		t.Error("a dead villager keeps its bed")
	}
	for i := 5; i < 8; i++ {
		if h(i) < 0 || w.couplesIn(h(i)) > 0 && w.livesIn(3) < 3 {
			t.Errorf("lodger %d lives in %d while house 3 is empty", i, h(i))
		}
	}
}

func TestHousingNeed(t *testing.T) {
	w := village(t, 2, 1)
	w.rules.Set("harvest_food", 10) // food is no reason to build now
	w.villagers[0].Home, w.villagers[1].Home = 1, 1
	if got := w.lacks(); got != "" {
		t.Errorf("two people in one house: the village lacks %q", got)
	}
	w = village(t, 5, 1)
	w.rules.Set("harvest_food", 10)
	marry(w, 0, 1)
	marry(w, 2, 3)
	for i := range w.villagers {
		w.villagers[i].Home = 1
	}
	if got := w.lacks(); got != "house" {
		t.Errorf("two couples in one house: the village lacks %q, want a house", got)
	}
}

// A birth needs a couple with room at home, food for birth_reserve and
// birth_gap_days since their last child.
func TestBirthsByCouple(t *testing.T) {
	couple := func() *World {
		w := village(t, 2, 1)
		marry(w, 0, 1)
		w.villagers[0].Home, w.villagers[1].Home = 1, 1
		w.tick = 20 * DayTicks
		return w
	}
	for name, c := range map[string]struct {
		change func(w *World)
		births int
	}{
		"room, food, no child yet": {func(w *World) {}, 1},
		"no couple":                {func(w *World) { w.villagers[0].shift.Partner, w.villagers[1].shift.Partner = 0, 0 }, 0},
		"no home":                  {func(w *World) { w.buildings = w.buildings[:1]; w.villagers[0].Home, w.villagers[1].Home = -1, -1 }, 0},
		"food for 1.9 days":        {func(w *World) { w.village = Village{Food: 11} }, 0},
		"food for 2 days":          {func(w *World) { w.village = Village{Food: 6, Fish: 6} }, 1},
		"a child 9 days ago":       {func(w *World) { w.villagers[1].shift.LastKid = 11 * DayTicks }, 0},
		"a child 10 days ago":      {func(w *World) { w.villagers[1].shift.LastKid = 10 * DayTicks }, 1},
		"the old limit of people":  {func(w *World) { w.crowd(PopulationCap) }, 0},
	} {
		w := couple()
		c.change(w)
		w.households()
		if w.Births() != c.births {
			t.Errorf("%s: %d births, want %d", name, w.Births(), c.births)
		}
	}
	w := couple()
	w.SetRule("child_days", 12)
	w.households()
	kid := w.villagers[2]
	if !kid.IsChild || kid.Home != 1 || kid.shift.Parents != [2]int{1, 2} {
		t.Errorf("the child: %+v", kid)
	}
	for d := 1; d <= 12; d++ {
		if w.villagers[2].IsChild != true {
			t.Fatalf("grown up after %d days, want 12", d-1)
		}
		w.tick += DayTicks
		w.households()
	}
	if w.villagers[2].IsChild {
		t.Error("still a child after 12 days")
	}
}

// crowd fills the village with strangers up to n people.
func (w *World) crowd(n int) {
	for len(w.villagers) < n {
		w.AdminAddVillager()
	}
}

// The stone-house rules hold: 10 of one family, 6 who are not, and a
// wooden house holds 5 whoever lives there.
func TestStoneHouseCapacities(t *testing.T) {
	w := village(t, 6, 1)
	w.buildings[1].Level = 1 // a stone house
	if got := w.room(1); got != 10 {
		t.Errorf("a stone house holds %d of one family, want 10", got)
	}
	if got := w.houseCapacity(1); got != 10 {
		t.Errorf("an empty stone house holds %d, want 10", got)
	}
	marry(w, 0, 1)
	w.villagers[2].IsChild, w.villagers[2].shift.Parents = true, [2]int{1, 2}
	for i := 0; i < 3; i++ {
		w.villagers[i].Home = 1
	}
	if got := w.houseCapacity(1); got != 10 {
		t.Errorf("one family in a stone house holds %d, want 10", got)
	}
	w.villagers[3].Home = 1 // a stranger joins them
	if got := w.houseCapacity(1); got != 6 {
		t.Errorf("a family and a stranger in a stone house holds %d, want 6", got)
	}
	if err := w.SetRule("stone_house_family", 9); err != nil {
		t.Fatal(err)
	}
	if err := w.SetRule("stone_house_shared", 4); err != nil {
		t.Fatal(err)
	}
	if got := w.room(1); got != 9 {
		t.Errorf("stone_house_family set to 9: room %d", got)
	}
	if err := w.SetRule("stone_house_shared", 99); err == nil {
		t.Error("stone_house_shared 99 was accepted")
	}
	wood := village(t, 2, 1)
	if got := wood.room(1); got != 5 {
		t.Errorf("a wooden house holds %d, want 5", got)
	}
}

// Families live together, a grown single child with a living parent, a
// lone parent with their child, and people without family together.
func TestHomesByFamily(t *testing.T) {
	w := village(t, 10, 4)
	w.SetRule("birth_reserve", 10000) // no births in this test
	marry(w, 0, 1)
	marry(w, 2, 3)
	w.villagers[4].IsChild, w.villagers[4].shift.Parents = true, [2]int{1, 2}
	w.villagers[5].shift.Parents = [2]int{1, 0}                               // grown, single, parent 0 lives
	w.villagers[7].IsChild, w.villagers[7].shift.Parents = true, [2]int{7, 0} // parent 6
	for i := range w.villagers {
		w.villagers[i].Home = 1
	}
	w.households()
	h := func(i int) int { return w.villagers[i].Home }
	if h(0) != h(1) || h(0) != h(4) || h(0) != h(5) {
		t.Errorf("couple, child and grown child live in %d, %d, %d, %d", h(0), h(1), h(4), h(5))
	}
	if h(2) != h(3) || h(2) == h(0) {
		t.Errorf("second couple lives in %d, %d (first family in %d)", h(2), h(3), h(0))
	}
	if h(6) != h(7) || h(6) == h(0) || h(6) == h(2) {
		t.Errorf("lone parent and child live in %d, %d", h(6), h(7))
	}
	if h(8) < 0 || h(8) != h(9) || h(8) == h(0) || h(8) == h(2) || h(8) == h(6) {
		t.Errorf("people without family live in %d and %d, want one house of their own", h(8), h(9))
	}
}

// A house is wanted only when a household has no fitting house: an
// empty house that fits is no reason to build.
func TestHomesShortOnlyWhenNoFittingHouse(t *testing.T) {
	w := village(t, 2, 1)
	marry(w, 0, 1)
	if w.homesShort() {
		t.Error("an empty house that fits the couple wants another house")
	}
	w = village(t, 4, 1)
	marry(w, 0, 1)
	marry(w, 2, 3)
	for i := range w.villagers {
		w.villagers[i].Home = 1
	}
	if !w.homesShort() {
		t.Error("two couples in one house: no house is wanted")
	}
	w = village(t, 1, 0)
	if !w.homesShort() {
		t.Error("a person with no house at all: no house is wanted")
	}
}

// A house that fits everybody in it wants no house, however few
// free places it has left: two families filling nine of ten
// places, and a family of five in its house of five, are both
// housed well enough. Ordering a house on free places alone
// builds houses in the first days instead of the village's
// other lacks.
func TestCampWantsNoHouseWhileFittingHouseStands(t *testing.T) {
	// Two families, each in a house of its own, fill nine of the
	// ten places: one free place in all, but every household has
	// a fitting house.
	w := village(t, 9, 2)
	marry(w, 0, 1)
	marry(w, 5, 6)
	for i := 2; i < 5; i++ {
		w.villagers[i].IsChild = true
		w.villagers[i].shift.Parents = [2]int{1, 2}
	}
	for i := 7; i < 9; i++ {
		w.villagers[i].IsChild = true
		w.villagers[i].shift.Parents = [2]int{6, 7}
	}
	for i := range w.villagers {
		if i < 5 {
			w.villagers[i].Home = 1
		} else {
			w.villagers[i].Home = 2
		}
	}
	if w.homesShort() {
		t.Error("two families with fitting houses and one free place: a house is wanted")
	}
	w = village(t, 5, 1)
	w.tick = 31 * DayTicks
	marry(w, 0, 1)
	for i := 2; i < 5; i++ {
		w.villagers[i].IsChild = true
		w.villagers[i].shift.Parents = [2]int{1, 2}
	}
	for i := range w.villagers {
		w.villagers[i].Home = 1
	}
	if w.homesShort() {
		t.Error("a family that fits its house: a house is wanted on free places alone")
	}
}

// A couple split across present homes (one housed, one outside) with
// no house that fits them beside the present residents is housed
// together in a present home: the people without family who were
// there give way, so restoring each member's own present home would
// split the couple and the house stays within its room.
func TestHomesSplitPresentCoupleHousedTogether(t *testing.T) {
	w := village(t, 6, 1)    // one house of five
	for i := 0; i < 5; i++ { // the house is full of singles
		w.villagers[i].Home = 1
	}
	marry(w, 4, 5)     // 4 is housed, 5 sleeps outside
	w.village.Food = 0 // no births in this test
	w.households()
	if w.villagers[4].Home != 1 || w.villagers[5].Home != 1 {
		t.Errorf("the couple is not housed together in house 1: %d and %d", w.villagers[4].Home, w.villagers[5].Home)
	}
	if got := w.livesIn(1); got != w.room(1) {
		t.Errorf("house 1 holds %d people, want its room (%d): the couple plus as many singles as fit", got, w.room(1))
	}
	if w.villagers[3].Home != -1 {
		t.Errorf("the last single (3) still has home %d, want it displaced outside", w.villagers[3].Home)
	}
}

// A household split across present homes takes the home most of it
// already lives in, not an empty house elsewhere: moving a settled
// family to a new, far house pushes its grown-ups beyond the
// school's reach and splits children from the walk they know.
func TestHomesSplitHouseholdStaysInPresentHome(t *testing.T) {
	w := village(t, 4, 3) // houses 1, 2 and 3
	marry(w, 0, 1)
	w.villagers[2].IsChild, w.villagers[2].bornTick = true, 1
	w.villagers[2].shift.Parents = [2]int{1, 2}
	w.villagers[0].Home, w.villagers[1].Home = 3, 3
	w.villagers[2].Home = 2 // the child lives apart from its parents
	w.assignHomes()
	for _, i := range []int{0, 1, 2} {
		if w.villagers[i].Home != 3 {
			t.Errorf("villager %d lives in %d, want the present home 3 of the rest of the household", i, w.villagers[i].Home)
		}
	}
}

// A couple split across a present stone house and outside is housed
// together there once the singles give way, as in a wooden house: a
// stone house holds six people who are not one family, so two
// singles must give way for the couple.
func TestHomesSplitPresentCoupleInStoneHouse(t *testing.T) {
	w := village(t, 7, 1) // one house, made stone
	w.buildings[1].Level = 1
	for i := 0; i < 6; i++ { // the house is full of singles
		w.villagers[i].Home = 1
	}
	marry(w, 5, 6)     // 5 is housed, 6 sleeps outside
	w.village.Food = 0 // no births in this test
	w.households()
	if w.villagers[5].Home != 1 || w.villagers[6].Home != 1 {
		t.Errorf("the couple is not housed together in house 1: %d and %d", w.villagers[5].Home, w.villagers[6].Home)
	}
	if got := w.livesIn(1); got != 6 {
		t.Errorf("house 1 holds %d people, want 6 (the couple plus as many singles as fit)", got)
	}
}

// A house that finishes while four people already live in it hands its
// beds only to people who fit beside them, whole households at a time:
// never past the house's room, and never squeezed in with a family.
func TestAssignBedsFitsBesideResidents(t *testing.T) {
	w := village(t, 12, 1)   // house at index 1, room 5, nobody housed
	for i := 0; i < 4; i++ { // four singles already live in it
		w.villagers[i].Home = 1
	}
	marry(w, 4, 5) // a couple sleeps outside
	w.assignBeds(1)
	if got := w.livesIn(1); got > w.room(1) {
		t.Errorf("house 1 holds %d people, over its room of %d", got, w.room(1))
	}
	if w.villagers[4].Home != w.villagers[5].Home {
		t.Errorf("assignBeds split the couple: %d and %d", w.villagers[4].Home, w.villagers[5].Home)
	}
	// A house holding a family takes no outsider while another place
	// could hold them; the family itself is untouched.
	w2 := village(t, 6, 1)
	marry(w2, 0, 1)
	w2.villagers[0].Home, w2.villagers[1].Home = 1, 1
	w2.assignBeds(1)
	if got := w2.livesIn(1); got != 2 {
		t.Errorf("house 1 holding a family holds %d people, want 2", got)
	}
}

// Seven people without family in one stone house: six fit, one waits.
func TestStoneHouseSharedCap(t *testing.T) {
	w := village(t, 7, 1)
	w.buildings[1].Level = 1
	w.SetRule("birth_reserve", 10000)
	w.households()
	if got := w.livesIn(1); got != 6 {
		t.Errorf("a stone house with only singles holds %d, want 6", got)
	}
	if !w.homesShort() {
		t.Error("a seventh person without family: no house is wanted")
	}
}

func TestFamily(t *testing.T) {
	w := village(t, 4, 0)
	marry(w, 0, 1)
	w.villagers[2].shift.Parents, w.villagers[2].from = [2]int{1, 2}, [2]string{"Mira", "Tomas"}
	if got := w.Family(0); !slices.Equal(got, []string{"Tomas (partner)", "Ana (child)"}) {
		t.Errorf("family of Mira: %v", got)
	}
	if got := w.Family(2); !slices.Equal(got, []string{"Mira (parent)", "Tomas (parent)"}) {
		t.Errorf("family of Ana: %v", got)
	}
}

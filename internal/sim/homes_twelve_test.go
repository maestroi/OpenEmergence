package sim_test

import (
	"sync"
	"testing"

	"openemergence/internal/sim"
)

// homes12 is one seed's housing record at day 200.
type homes12 struct {
	seed                          int64
	couplesApart, childrenAway    int
	singlesWithParent, singlesAll int
	houses, twoFamilyHouses       int
	overCap                       int
	maxOutsideWood                int // days outside while the store held what a house takes
	pop                           int
}

// runHomes12 plays one village for 200 days with the default rules and
// the built-in brain, and measures outcomes 1 to 4 at the end.
func runHomes12(t *testing.T, seed int64) homes12 {
	t.Helper()
	w := peopled(t, seed, 64, nil)
	w.SetSafetyNet(true)
	r := homes12{seed: seed}
	outsideWood := map[string]int{}
	for day := 0; day < 200; day++ {
		ticks(w, sim.DayTicks)
		_, wood, stone, _ := w.Stock()
		for _, v := range w.Villagers() {
			if v.Dead {
				delete(outsideWood, v.Name)
				continue
			}
			// The streak counts only while the store holds what a
			// house takes: 10 wood and 4 stone.
			if v.Home < 0 && wood >= 10 && stone >= 4 {
				outsideWood[v.Name]++
				if outsideWood[v.Name] > r.maxOutsideWood {
					r.maxOutsideWood = outsideWood[v.Name]
				}
			} else if v.Home >= 0 {
				delete(outsideWood, v.Name)
			}
		}
	}
	vs, kin := w.Villagers(), w.ProbeKin()
	alive := func(i int) bool { return i >= 0 && i < len(vs) && !vs[i].Dead }
	livingParents := func(i int) []int {
		var out []int
		for _, p := range kin[i].Parents {
			if alive(p) {
				out = append(out, p)
			}
		}
		return out
	}
	for i, v := range vs {
		if v.Dead {
			continue
		}
		if p := kin[i].Partner; p > i && alive(p) && (v.Home < 0 || v.Home != vs[p].Home) {
			r.couplesApart++
		}
		if v.IsChild {
			for _, p := range livingParents(i) {
				if v.Home < 0 || vs[p].Home != v.Home {
					r.childrenAway++
					break
				}
			}
		}
		if !v.IsChild && kin[i].Partner < 0 && len(livingParents(i)) > 0 {
			r.singlesAll++
			for _, p := range livingParents(i) {
				if v.Home >= 0 && vs[p].Home == v.Home {
					r.singlesWithParent++
					break
				}
			}
		}
	}
	// Families in a house: groups joined by a partner or a parent link.
	components := func(members []int) [][]int {
		set := map[int]bool{}
		for _, m := range members {
			set[m] = true
		}
		seen := map[int]bool{}
		var groups [][]int
		for _, m := range members {
			if seen[m] {
				continue
			}
			seen[m] = true
			group := []int{m}
			for k := 0; k < len(group); k++ {
				for _, o := range members {
					if !seen[o] && (kin[group[k]].Partner == o || kin[o].Partner == group[k] ||
						contains(kin[group[k]].Parents, o) || contains(kin[o].Parents, group[k])) {
						seen[o] = true
						group = append(group, o)
					}
				}
			}
			groups = append(groups, group)
		}
		return groups
	}
	capOf := func(b sim.Building, residents []int) int {
		if b.Kind != "house" || b.Level == 0 {
			return w.Rule("house_beds") + 1
		}
		groups := components(residents)
		if len(groups) == 1 && len(groups[0]) >= 2 {
			return w.Rule("stone_house_family")
		}
		return w.Rule("stone_house_shared")
	}
	for h, b := range w.Buildings() {
		if b.Kind != "house" || !b.Done {
			continue
		}
		var residents []int
		for i, v := range vs {
			if !v.Dead && v.Home == h {
				residents = append(residents, i)
			}
		}
		if len(residents) == 0 {
			continue
		}
		r.houses++
		families := 0
		for _, g := range components(residents) {
			if len(g) >= 2 {
				families++
			}
		}
		if families >= 2 {
			r.twoFamilyHouses++
		}
		if len(residents) > capOf(b, residents) {
			r.overCap++
		}
	}
	r.pop = w.Survivors()
	return r
}

func contains(xs []int, x int) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

// TestHomesSaveOnAMoveDay: a village saved on the day a family moves
// goes on exactly like one that was never saved, and replays.
func TestHomesSaveOnAMoveDay(t *testing.T) {
	w := peopled(t, 1, 64, nil)
	w.SetSafetyNet(true)
	homes := func() []int {
		out := make([]int, 0, len(w.Villagers()))
		for _, v := range w.Villagers() {
			out = append(out, v.Home)
		}
		return out
	}
	saved := false
	for day := 0; day < 60 && !saved; day++ {
		before := homes()
		ticks(w, sim.DayTicks)
		if len(before) != len(homes()) {
			continue
		}
		moved := false
		for i := range before {
			if before[i] != homes()[i] {
				moved = true
				break
			}
		}
		if !moved {
			continue
		}
		loaded := load(t, w.Snapshot())
		for k := 0; k < 300; k++ {
			w.Tick()
			loaded.Tick()
			if w.StateHash() != loaded.StateHash() {
				t.Fatalf("day %d: the loaded village differs at tick %d", day, w.CurrentTick())
			}
		}
		if r := sim.ReplaySave(roundTrip(t, w.Snapshot())); !r.OK {
			t.Errorf("replay differs at tick %d (%v)", r.DifferTick, r.Err)
		}
		saved = true
	}
	if !saved {
		t.Fatal("no family moved in the first 60 days")
	}
}

// TestHomesStayFast guards outcome 10 for the new housing: the
// assignment runs once a day over the households, so a 300-day
// run of a village that reaches 60 people must stay well inside
// a minute of processor time. (The twelve-village proof above
// plays 12 villages of 200 days in under 20 seconds wall.)
func TestHomesStayFast(t *testing.T) {
	w := peopled(t, 1, 64, nil)
	w.SetSafetyNet(true)
	start := cpuTime(t)
	for day := 0; day < 300; day++ {
		ticks(w, sim.DayTicks)
	}
	d := cpuTime(t) - start
	t.Logf("seed 1, 300 days: %v of processor time", d)
	if d > 60_000_000_000 { // 60 seconds
		t.Errorf("300 days took %v of processor time, want under a minute", d)
	}
}

// TestHomesOutcomes12 plays seeds 1 to 12 for 200 days, side by side,
// and checks outcomes 1, 2 and 3 at day 200, with outcome 4's demand
// in the unit tests.
func TestHomesOutcomes12(t *testing.T) {
	results := make([]homes12, 12)
	var wg sync.WaitGroup
	for s := int64(1); s <= 12; s++ {
		wg.Add(1)
		go func(s int64) {
			defer wg.Done()
			results[s-1] = runHomes12(t, s)
		}(s)
	}
	wg.Wait()
	totCouples, totChildren, totSingles, totWithParent, totHouses, totTwo, totOver, worst := 0, 0, 0, 0, 0, 0, 0, 0
	for _, r := range results {
		t.Logf("seed %d: couples apart %d, children away %d, grown singles with parent %d/%d, houses %d with two families %d, over cap %d, longest outside with wood %d days, pop %d",
			r.seed, r.couplesApart, r.childrenAway, r.singlesWithParent, r.singlesAll, r.houses, r.twoFamilyHouses, r.overCap, r.maxOutsideWood, r.pop)
		totCouples, totChildren = totCouples+r.couplesApart, totChildren+r.childrenAway
		totSingles, totWithParent = totSingles+r.singlesAll, totWithParent+r.singlesWithParent
		totHouses, totTwo, totOver = totHouses+r.houses, totTwo+r.twoFamilyHouses, totOver+r.overCap
		if r.maxOutsideWood > worst {
			worst = r.maxOutsideWood
		}
	}
	if totCouples != 0 {
		t.Errorf("couples live apart in %d cases over the twelve villages", totCouples)
	}
	if totChildren != 0 {
		t.Errorf("small children live away from a living parent in %d cases", totChildren)
	}
	if totSingles > 0 && float64(totWithParent) < 2.0*float64(totSingles)/3 {
		t.Errorf("grown children without a partner live with a parent in %d of %d cases, want at least two in three", totWithParent, totSingles)
	}
	if totHouses > 0 && 10*totTwo > totHouses {
		t.Errorf("%d of %d houses hold two families, want at most one in ten", totTwo, totHouses)
	}
	if totOver != 0 {
		t.Errorf("%d houses hold more people than their capacity", totOver)
	}
	if worst > 10 {
		t.Errorf("somebody lived outside %d days while the store held what a house takes", worst)
	}
}

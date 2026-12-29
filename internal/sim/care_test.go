package sim

import (
	"slices"
	"testing"
)

// family is a world with a grandparent (0), its daughter (1), her partner (2) and
// their small child, the last in the list.
func family(t *testing.T) (w *World, kid int) {
	t.Helper()
	w = NewWorld(1)
	w.Tick() // gives everybody an age and stats
	w.tick = 500 * DayTicks
	for i := range w.villagers {
		w.villagers[i].bornTick = w.tick - 100*DayTicks
	}
	w.villagers[0].bornTick = w.tick - 250*DayTicks
	w.villagers[1].shift.Parents = [2]int{1, 0}
	w.villagers[1].shift.Partner, w.villagers[2].shift.Partner = 3, 2
	kid = w.settle(Villager{Name: "Kid", IsChild: true, bornTick: w.tick - 10*DayTicks, Home: -1, workTile: -1, planIdx: -1})
	w.villagers[kid].shift.Parents = [2]int{2, 3}
	w.village.Food = 5000
	return w, kid
}

// Who looks after a small child, and what that costs.
func TestCareWho(t *testing.T) {
	w, kid := family(t)
	if by := w.carers(kid); !slices.Equal(by, []int{0}) {
		t.Fatalf("carers %v, want the grandparent", by)
	}
	if got := w.missing(0); got != 90 { // 40 for the child, 50 for its age
		t.Errorf("the grandparent misses %d%%, want 90", got)
	}
	if got := w.missing(1); got != 0 {
		t.Errorf("the mother misses %d%% with a grandparent, want 0", got)
	}
	w.villagers[0].Dead = true
	if by := w.carers(kid); !slices.Equal(by, []int{1, 2}) || w.missing(1) != 20 || w.missing(2) != 20 {
		t.Errorf("carers %v miss %d and %d, want both parents and 20 each", by, w.missing(1), w.missing(2))
	}
	w.villagers[1].Dead, w.villagers[2].Dead = true, true
	if by := w.carers(kid); len(by) != w.Survivors()-1 {
		t.Errorf("an orphan has %d carers, want every adult", len(by))
	}
	w.villagers[1].Dead, w.villagers[2].Dead = false, false
	w.villagers[kid].bornTick = w.tick - 45*DayTicks
	if w.Small(kid) || w.missing(1) != 0 {
		t.Error("an older child still has to be looked after")
	}
	w.villagers[kid].bornTick = w.tick - 10*DayTicks
	w.village.Food, w.village.Fish = 0, 0
	if w.missing(1) != 0 {
		t.Error("in need the parents hold back")
	}
	w.village.Food = 5000
	w.SetRule("care", 0)
	w.SetRule("real_names", 0) // and old seed names
	w.SetRule("go_home", 0)    // and from before go_home
	if w.Small(kid) || w.missing(1) != 0 || w.careReserve() != 0 {
		t.Error("the rule is off and still counts")
	}
}

// pause takes the share that is missing: at 50% every second tick of work.
func TestCarePause(t *testing.T) {
	w, _ := family(t)
	w.villagers[0].shift.Parents = [2]int{}
	w.villagers[1].shift.Parents = [2]int{} // no grandparent: old, and nothing else
	p, worked := &w.villagers[0].person, 0
	for range 100 {
		if w.pause(0) != "" {
			continue
		}
		worked++
		miss := w.missing(0)
		p.Spare -= 100 * miss / (100 - miss)
	}
	if worked < 49 || worked > 51 {
		t.Errorf("an old one worked %d ticks of 100, want 50", worked)
	}
}

// A couple with two small children waits, unless there is a grandparent.
func TestCareHandsFull(t *testing.T) {
	w, kid := family(t)
	two := w.settle(Villager{Name: "Two", IsChild: true, bornTick: w.tick - 5*DayTicks, Home: -1, workTile: -1, planIdx: -1})
	w.villagers[two].shift.Parents = w.villagers[kid].shift.Parents
	if w.busyHome(1, 2) {
		t.Error("the grandparent looks after both, and the couple still waits")
	}
	w.villagers[0].Dead = true
	if !w.busyHome(1, 2) {
		t.Error("a couple with two small children does not wait")
	}
	base := w.Rule("birth_reserve")
	if s := w.Season(); s.Name != "winter" && w.birthReserve() <= base {
		t.Error("small children do not raise the food a birth takes")
	}
}

// A save from before the rule keeps its short lives, also after a replay's reset.
func TestCareOldSave(t *testing.T) {
	doc := NewWorld(1).Snapshot()
	doc.Rules = slices.DeleteFunc(doc.Rules, func(r SaveRule) bool { return r.Name == "care" || r.Name == "life_days" || r.Name == "child_days" })
	doc.Rules = append(doc.Rules, SaveRule{Name: "life_days", Value: 120}, SaveRule{Name: "child_days", Value: 12})
	doc.God = append(doc.God, SaveGod{Tick: 0, Action: "reset_rules"})
	w, err := LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	if w.Rule("care") != 0 || w.Rule("life_days") != 120 || w.Rule("child_days") != 12 {
		t.Errorf("care %d, life_days %d, child_days %d in an old save", w.Rule("care"), w.Rule("life_days"), w.Rule("child_days"))
	}
	last := map[string]int{}
	for _, g := range beforeRules(doc).God {
		if g.Action == "reset_rules" {
			last = map[string]int{"care": 1, "life_days": 320, "child_days": 80}
		} else if g.Action == "set_rule" {
			last[g.Rule] = g.Value
		}
	}
	if last["care"] != 0 || last["life_days"] != 120 || last["child_days"] != 12 {
		t.Errorf("the replay of an old save ends with %v", last)
	}
	if doc.God = nil; true {
		if w, _ := LoadSave(doc); w.adminTouched {
			t.Error("an old save counts as changed by an admin")
		}
	}
}

// An old grandparent teaches more than a parent.
func TestCareTeaching(t *testing.T) {
	w, kid := family(t)
	w.villagers[0].person.Work[0], w.villagers[1].person.Work[1] = 5000, 5000
	w.villagers[kid].person.Stats = [4]int{5, 5, 5, 5}
	by := func() int {
		w.villagers[kid].person.Work = [8]int{}
		w.learnFrom(kid, w.teacher(kid))
		return slices.Max(w.villagers[kid].person.Work[:])
	}
	old := by()
	w.villagers[0].Dead = true
	if parent := by(); parent < 1 || old <= 2*parent {
		t.Errorf("a day with the old one teaches %d, with a parent %d", old, parent)
	}
}

// Short lives have short childhoods, or nobody ever grows up.
func TestCareShortLives(t *testing.T) {
	w := NewWorld(1)
	if w.childDays() != 80 {
		t.Errorf("a childhood is %d days, want 80", w.childDays())
	}
	if w.SetRule("life_days", 48); w.childDays() != 12 {
		t.Errorf("a childhood in a life of 48 days is %d days, want 12", w.childDays())
	}
}

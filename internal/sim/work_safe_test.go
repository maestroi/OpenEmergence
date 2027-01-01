package sim

import "testing"

// quarrierFar is a village of one quarrier by day beside a full store, with no
// stone nearer to it than d steps.
func quarrierFar(t *testing.T, d, energy int) (*World, *Villager) {
	t.Helper()
	w := shiftWorld(t, 1, 60, always("quarrier"))
	w.village.Food = 200
	v := &w.villagers[0]
	v.Energy = energy
	at := w.stepsFrom(v.Y*w.size + v.X)
	for r := range w.rockAt {
		for _, n := range dirs {
			if t := (r/w.size+n[1])*w.size + r%w.size + n[0]; t >= 0 && t < len(at) && at[t] >= 0 && at[t] < d {
				w.rockAt[r] = 0
			}
		}
	}
	return w, v
}

// stepsFrom is how many steps every square is away from one, -1 without a way.
func (w *World) stepsFrom(from int) []int {
	at := make([]int, len(w.tiles))
	for t := range at {
		at[t] = -1
	}
	at[from] = 0
	for todo := []int{from}; len(todo) > 0; todo = todo[1:] {
		t := todo[0]
		for _, d := range dirs {
			x, y := t%w.size+d[0], t/w.size+d[1]
			if w.passable(x, y) && at[y*w.size+x] < 0 {
				at[y*w.size+x] = at[t] + 1
				todo = append(todo, y*w.size+x)
			}
		}
	}
	return at
}

// Nobody takes work that it can't reach and come back from in a day.
func TestWorkTooFar(t *testing.T) {
	w, v := quarrierFar(t, 50, 100)
	for w.tick < 3*DayTicks {
		if w.Tick(); v.shift.Do == "quarrier" && v.shift.Goal == "" && len(v.path) > 45 {
			t.Fatalf("tick %d: energy %d, set out for a rock %d steps away", w.tick, v.Energy, len(v.path))
		}
	}
}

// Somebody tired sleeps first, then walks to the work and does it.
func TestWorkTiredSleepsFirst(t *testing.T) {
	w, v := quarrierFar(t, 22, 28)
	toRock := func() bool {
		if len(v.path) == 0 || v.Sleeping {
			return false
		}
		to := v.path[len(v.path)-1]
		return w.adjacentRock(to[1]*w.size+to[0]) >= 0
	}
	for w.tick < 4*DayTicks {
		if w.Tick(); v.CarryStone > 0 {
			return
		}
		if toRock() && (v.Energy < HealthEnergyAt || v.Hunger > HealthHungerAt) {
			t.Fatalf("tick %d: on the way to the rock with hunger %d and energy %d", w.tick, v.Hunger, v.Energy)
		}
	}
	t.Error("never came to the rock")
}

// Whoever is at the end of its strength far from home sleeps where it is, also
// on the way to a meal, and then goes on.
func TestWorkSleepsOnTheWay(t *testing.T) {
	w := shiftWorld(t, 1, 60, always("quarrier"))
	w.village.Food = 200
	v := &w.villagers[0]
	farAway(t, w, 0, 25)
	v.Hunger, v.Energy = 62, 1
	for w.tick < DayTicks {
		if w.Tick(); len(v.path) > 0 && !v.Sleeping && v.Energy == 0 {
			if w.Tick(); len(v.path) > 0 && !v.Sleeping {
				t.Fatalf("tick %d: walks on at energy 0, %d steps to go", w.tick, len(v.path))
			}
		}
		if v.Hunger < 50 {
			return // came to the meal
		}
	}
	t.Error("never came to the meal")
}

// Somebody hungry at night walks to the store and then to bed. It doesn't turn
// back for bed at every other step until it starves.
func TestWorkMealBeforeBed(t *testing.T) {
	w := shiftWorld(t, 1, 2, always("quarrier"))
	w.village.Food = 200
	v := &w.villagers[0]
	farAway(t, w, 0, 10)
	w.buildings = append(w.buildings, Building{Kind: "house", X: v.X, Y: v.Y - 2, Done: true})
	v.Home, v.Hunger, v.Energy = len(w.buildings)-1, 86, 60
	for w.tick < 30 {
		if w.Tick(); v.Hunger < 50 {
			return
		}
	}
	t.Errorf("hunger %d and %d steps from the store after %d ticks", v.Hunger, w.stepsToStore(v.Y*w.size+v.X), w.tick)
}

// A village whose only stone is further away than a day's work doesn't wait for
// it: it opens a quarry pit, which takes only wood.
func TestWorkPitForFarStone(t *testing.T) {
	w := NewWorldSized(528, 20, 1, 64) // the nearest rock is 49 steps away
	if n := w.pitStone(); n != 0 || !w.wantsPit() {
		t.Errorf("%d stone counts as within reach, a pit is wanted: %v", n, w.wantsPit())
	}
}

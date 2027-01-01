package sim

import "testing"

// visitor is a village of five by day in which 0 has died d steps or more away
// from 1, who is close to it and always wants to go there.
func visitor(t *testing.T, d, hunger, energy int) (*World, *Villager) {
	t.Helper()
	w := shiftWorld(t, 5, 60, reactGo("farmer"))
	w.village.Food = 200
	w.adjustRelation(1, 0, 50)
	w.adjustRelation(0, 1, 50)
	farAway(t, w, 0, d)
	w.noteDeath(0)
	w.villagers[0].Dead = true
	v := &w.villagers[1]
	v.Hunger, v.Energy = hunger, energy
	return w, v
}

// watchVisit plays until the end of the next day and says whether 1 arrived.
// Nobody may come to harm on the way.
func watchVisit(t *testing.T, w *World, v *Villager) (arrived bool) {
	t.Helper()
	for w.tick < 2*DayTicks {
		w.Tick()
		arrived = arrived || v.reactArrived
		if v.reactActive && (v.Hunger > HealthHungerAt || v.Energy < HealthEnergyAt) {
			t.Fatalf("tick %d: on the way with hunger %d and energy %d, %d food in store", w.tick, v.Hunger, v.Energy, w.village.Food)
		}
	}
	return arrived
}

// Somebody hungry eats before the visit, somebody tired sleeps, and then they go.
func TestReactHungryEatsFirst(t *testing.T) {
	w, v := visitor(t, 25, 75, 100)
	farAway(t, w, 1, 10) // no meal at hand
	if !watchVisit(t, w, v) {
		t.Error("the hungry visitor never came to the grave")
	}
}

func TestReactTiredSleepsFirst(t *testing.T) {
	w, v := visitor(t, 25, 0, 20)
	if !watchVisit(t, w, v) {
		t.Error("the tired visitor never came to the grave")
	}
}

// What comes up on the way goes first too, and then the walk goes on.
func TestReactEatsOnTheWay(t *testing.T) {
	w, v := visitor(t, 25, 0, 100)
	for !v.reactActive {
		if w.Tick(); w.tick > DayTicks {
			t.Fatal("never set out")
		}
	}
	ticks(w, 5)
	v.Hunger = 75
	if !watchVisit(t, w, v) {
		t.Error("the visitor never came to the grave after the meal")
	}
}

// Nobody sets out on a walk that takes more than a day's strength.
func TestReactTooFar(t *testing.T) {
	w, v := visitor(t, 50, 0, 100)
	for w.tick < 2*DayTicks {
		if w.Tick(); v.reactActive {
			t.Fatalf("set out for a grave %d steps away", len(v.path))
		}
	}
}

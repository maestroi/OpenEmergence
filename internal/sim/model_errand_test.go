package sim

import (
	"fmt"
	"testing"
)

// A model names places the way the prompt offers them. Chosen from a distance,
// the villager must walk there, not stand still (the village of 2026-12-23
// starved asking for "bush 61,37" thirteen steps away).
func TestModelActionsWalkToTheirPlace(t *testing.T) {
	world := func() (*World, *Villager) {
		w := NewWorld(1)
		v := &w.villagers[0]
		v.Sleeping, v.Carry = false, 0
		w.village.Food = 20
		return w, v
	}
	w, v := world()
	fx, fy, best := -1, -1, 0
	for _, b := range w.bushes { // the farthest bush that can be reached
		if d := abs(b.X-v.X) + abs(b.Y-v.Y); d > best {
			x, y, ok := w.errandTile(0, Decision{Action: "gather", Target: fmt.Sprintf("%d,%d", b.X, b.Y)})
			if ok && abs(x-b.X)+abs(y-b.Y) == 1 {
				fx, fy, best = b.X, b.Y, d
			}
		}
	}
	if best < 5 {
		t.Fatalf("no far bush found (best %d)", best)
	}
	at := fmt.Sprintf("%d,%d", fx, fy)
	for _, target := range []string{at, "bush " + at, "berry bush at " + at} {
		w, v := world()
		if !w.execute(0, Decision{Action: "gather", Target: target, Source: "model"}) || len(v.path) == 0 {
			t.Fatalf("gather %q from a distance: the villager stands still", target)
		}
		if end := v.path[len(v.path)-1]; abs(end[0]-fx)+abs(end[1]-fy) != 1 {
			t.Errorf("gather %q walks to %v, not beside that bush", target, end)
		}
	}
	for _, d := range []Decision{
		{Action: "move_to", Target: "field"}, {Action: "move_to", Target: "the storehouse"}, {Action: "move_to", Target: "bush " + at},
		{Action: "plant", Target: "field"}, {Action: "take", Target: "storehouse"}, {Action: "take"},
	} {
		w, v := world()
		d.Source = "model"
		if !w.execute(0, d) || len(v.path) == 0 {
			t.Errorf("%s %q from a distance: the villager stands still", d.Action, d.Target)
			continue
		}
		end := v.path[len(v.path)-1]
		v.X, v.Y, v.path = end[0], end[1], nil
		if d.Action != "move_to" && (!w.execute(0, d) || len(v.path) > 0) {
			t.Errorf("%s at its place is refused", d.Action)
		}
		if d.Action == "take" && (v.Carry == 0 || w.village.Food == 20) {
			t.Errorf("take at the storehouse: carry %d, stock %d", v.Carry, w.village.Food)
		}
	}
	// One answer picks 3 berries and leaves the rest to the next villager.
	w, v = world()
	v.X, v.Y, _ = w.errandTile(0, Decision{Action: "gather", Target: at})
	if bi := w.adjacentBush(0); !w.execute(0, Decision{Action: "gather", Source: "model"}) || v.Carry != 3 || w.bushes[bi].Berries != BushCapacity-3 {
		t.Errorf("a model's gather picked %d berries", v.Carry)
	}
	// An answer that never came must not leave a starving villager standing.
	w, v = world()
	w.SetSafetyNet(true)
	v.Hunger = 95
	if _, ok := w.applyDecision(0, Decision{Action: "idle", Source: "fallback"}, "decision"); !ok || len(v.path) == 0 && v.Carry == 0 {
		t.Error("the model failed and the starving villager stands still")
	}
	// Nothing ripe: harvest stays refused, and the stub's refusals stand.
	w, v = world()
	if w.execute(0, Decision{Action: "harvest", Source: "model"}) || w.execute(0, Decision{Action: "gather", Target: at, Source: "stub"}) || len(v.path) > 0 {
		t.Error("harvest with nothing ripe, or a stub's gather from a distance, was accepted")
	}
}

package sim

import "testing"

// What a village seldom or never does to the ground is done by hand here, each
// time after a search that keeps something the change makes wrong.
func TestWaysSeeWhatSeldomChanges(t *testing.T) {
	// A store on an open meadow, a door of one square and somebody six south of it.
	meadow := func() (w *World, door, from int) {
		w = NewWorld(1)
		for i := range w.tiles {
			w.tiles[i] = Grass
		}
		w.buildings, w.field, w.wear = w.buildings[:1], nil, map[int]int{}
		w.fieldGen++
		b := &w.buildings[0]
		_, fh := b.Span()
		door = (b.Y+fh)*w.size + b.X
		w.tiles[door+1] = Water
		w.SetRule("path_speed", 150)
		w.SetRule("crop_cost", 400)
		w.ticking = true
		return w, door, door + 6*w.size
	}
	steps := func(w *World, from, want int) {
		t.Helper()
		if got := w.stepsToStore(from); got != want {
			t.Errorf("the store is %d steps, want %d", got, want)
		}
	}
	same := func(w *World) {
		t.Helper()
		if bad := w.StaleWays(); bad != "" {
			t.Error(bad)
		}
		w.ticking = true
	}

	t.Run("a rule in the middle of a tick", func(t *testing.T) {
		w, _, _ := meadow()
		w.footing()
		w.SetRule("path_speed", 200)
		same(w)
	})
	t.Run("a worn square between two ticks", func(t *testing.T) {
		w, _, from := meadow()
		w.footing()
		w.wear[from] = 1000
		w.tick++
		same(w)
	})
	t.Run("land that becomes water", func(t *testing.T) {
		w, _, from := meadow()
		w.footing()
		w.tiles[from] = Water
		w.tick++
		same(w)
	})
	t.Run("a destination that opens", func(t *testing.T) {
		w, _, from := meadow()
		to := from + 5
		w.tiles[to] = Water
		if end, _, _ := w.searchTo(from, to); end >= 0 {
			t.Fatal("a way into the water")
		}
		w.tiles[to] = Grass
		w.tick++
		if end, _, _ := w.searchTo(from, to); end != to {
			t.Error("no way to a square that is open now")
		}
	})
	t.Run("a shorter way that opens", func(t *testing.T) {
		w, door, from := meadow()
		gap := door + 3*w.size
		for x := -4; x <= 4; x++ {
			w.tiles[gap+x] = Water
		}
		steps(w, from, 16) // round the water
		w.tiles[gap] = Grass
		w.tick++
		steps(w, from, 6)
	})
	t.Run("a store door that opens", func(t *testing.T) {
		w, door, from := meadow()
		w.tiles[door] = Water
		steps(w, from, 0)
		w.tiles[door] = Grass
		w.tick++
		steps(w, from, 6)
	})
	t.Run("a field at the store door", func(t *testing.T) {
		w, door, from := meadow()
		at := func(t int, planted bool) {
			w.field = append(w.field, FieldTile{X: t % w.size, Y: t / w.size, Planted: planted})
			w.fieldGen++
		}
		at(door+2*w.size, true)
		at(door+3*w.size, true)
		steps(w, from, 8) // round the crops
		at(door, false)
		w.groundChanged()
		steps(w, from, 6) // a walk to a field may cross them
	})
}

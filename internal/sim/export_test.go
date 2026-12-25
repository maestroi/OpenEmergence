package sim

import (
	"fmt"
	"math/rand"
)

// MapSize is the map most tests play on.
const MapSize = DefaultMapSize

// What the proof (layout_proof_test.go, outside the package because the stub
// brain imports it) needs from the inside.

// RandomSpots puts new buildings on any allowed spot instead of the best one.
func (w *World) RandomSpots(seed int64) { w.anySpot = rand.New(rand.NewSource(seed)).Intn }

// SquaresWalked is all the walking since the world began.
func (w *World) SquaresWalked() (n int) {
	for _, d := range w.dayStats {
		n += d.Walked
	}
	return n + w.dayWalked
}

// CutOff names something a building keeps people from, "" when there is
// nothing. It looks for itself and shares no code with the engine's search.
func (w *World) CutOff() string {
	inside := make([]bool, len(w.tiles))
	for _, b := range w.buildings {
		for x := b.X; b.Kind != "farm_plot" && x < b.X+2; x++ {
			inside[b.Y*w.size+x], inside[(b.Y+1)*w.size+x] = true, true
		}
	}
	reach := func(walls bool) []bool {
		start := (w.buildings[0].Y+2)*w.size + w.buildings[0].X // the first store's door
		seen, todo := make([]bool, len(w.tiles)), []int{start}
		seen[start] = true
		for len(todo) > 0 {
			t := todo[0]
			todo = todo[1:]
			for _, d := range dirs {
				x, y := t%w.size+d[0], t/w.size+d[1]
				if q := y*w.size + x; w.passable(x, y) && !seen[q] && !(walls && inside[q]) {
					seen[q] = true
					todo = append(todo, q)
				}
			}
		}
		return seen
	}
	now := reach(true)
	for _, v := range w.villagers {
		if t := v.Y*w.size + v.X; !v.Dead && inside[t] {
			return v.Name + " stands in a building"
		} else if !v.Dead && !now[t] {
			return v.Name + " is shut in"
		}
	}
	for _, b := range w.buildings {
		if t := (b.Y+2)*w.size + b.X; !now[t] || !now[t+1] {
			return fmt.Sprintf("nobody can reach the door of the %s at %d,%d", b.Kind, b.X, b.Y)
		}
	}
	for t, open := range reach(false) {
		if open && !inside[t] && !now[t] {
			return fmt.Sprintf("square %d,%d is cut off", t%w.size, t/w.size)
		}
	}
	return ""
}

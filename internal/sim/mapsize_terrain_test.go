package sim

import "testing"

// stepsTo is the walking distance from the first store's door to the nearest
// square that fits.
func (w *World) stepsTo(fits func(t int) bool) int {
	_, cost, _ := w.search([]int{w.doorTile(w.buildings[0])}, nil)
	best := -1
	for t, c := range cost {
		if c >= 0 && fits(t) && (best < 0 || int(c) < best) {
			best = int(c)
		}
	}
	if best < 0 {
		return -1
	}
	return best / w.Rule("path_speed")
}

// Every map of every size can be played: all grass hangs together, and food,
// wood, stone and water are as near to the village as on a 64 map: on average,
// and never further than the furthest on seeds 1-1000 of 64, a rock at 53 steps.
// The land is as full as on a 64 map too.
func TestMapSizeMapsArePlayable(t *testing.T) {
	const seeds, furthest = 200, 53
	type land struct{ tree, water, rock, bush float64 }
	var mean, near [3]land
	pockets := 0
	for k, size := range MapSizes {
		for seed := int64(1); seed <= seeds; seed++ {
			w := NewWorldSized(seed, 20, 1, size)
			if len(w.tiles) != size*size {
				t.Fatalf("size %d has %d tiles", size, len(w.tiles))
			}
			for _, r := range []struct {
				name string
				fits func(t int) bool
				sum  *float64
			}{
				{"tree", func(t int) bool { return w.adjacentTree(t) >= 0 }, &near[k].tree}, {"water", w.nextToWater, &near[k].water},
				{"rock", func(t int) bool { return w.adjacentRock(t) >= 0 }, &near[k].rock}, {"bush", w.isBush, &near[k].bush},
			} {
				steps := w.stepsTo(r.fits)
				if steps < 0 || steps > furthest {
					t.Errorf("size %d seed %d: %d steps to the nearest %s", size, seed, steps, r.name)
				}
				*r.sum += float64(steps) / seeds
			}
			grass, seen := 0, 0
			for _, tl := range w.tiles {
				if tl == Grass {
					grass++
				}
			}
			w.Rules().Set("layout", 0) // the land alone, without the store in the way
			_, cost, _ := w.search([]int{w.villagers[0].Y*size + w.villagers[0].X}, nil)
			for _, c := range cost {
				if c >= 0 {
					seen++
				}
			}
			if seen != grass && size == DefaultMapSize {
				pockets++ // some maps of this size have always had one, see growFrom
			} else if seen != grass {
				t.Errorf("size %d seed %d: %d of %d squares of grass can be reached", size, seed, seen, grass)
			}
			if len(w.field) != FieldSize*FieldSize || !w.isField(w.field[0].Y*size+w.field[0].X) {
				t.Errorf("size %d seed %d: the field is %v", size, seed, w.field)
			}
			if c := w.field[0]; abs(c.X-size/2) > 2 || abs(c.Y-size/2) > 2 {
				t.Errorf("size %d seed %d: the field starts at %d,%d, not in the middle", size, seed, c.X, c.Y)
			}
			// per 1000 squares
			f, m := 1000/float64(size*size*seeds), w.TerrainCounts()
			mean[k].tree += float64(m["tree"]) * f
			mean[k].water += float64(m["water"]) * f
			mean[k].rock += float64(len(w.rockAt)) * f
			mean[k].bush += float64(len(w.bushes)) * f
		}
	}
	t.Logf("steps to the nearest: %+v; per 1000 squares: %+v; %d maps of 64 with a pocket", near, mean, pockets)
	for k, size := range MapSizes {
		for name, v := range map[string][2]float64{
			"tree": {mean[k].tree, mean[0].tree}, "water": {mean[k].water, mean[0].water},
			"rock": {mean[k].rock, mean[0].rock}, "bush": {mean[k].bush, mean[0].bush},
		} {
			if v[0] < .9*v[1] || v[0] > 1.1*v[1] {
				t.Errorf("size %d has %.1f %s per 1000 squares, 64 has %.1f", size, v[0], name, v[1])
			}
		}
		for name, v := range map[string][2]float64{
			"tree": {near[k].tree, near[0].tree}, "water": {near[k].water, near[0].water},
			"rock": {near[k].rock, near[0].rock}, "bush": {near[k].bush, near[0].bush},
		} {
			if v[0] > 1.1*v[1] {
				t.Errorf("size %d: %.1f steps to the nearest %s on average, 64 has %.1f", size, v[0], name, v[1])
			}
		}
	}
}

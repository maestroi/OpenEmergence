package sim

import (
	"fmt"
	"math"
	"math/rand"
)

// The rule `land`: some ground is better than other ground. Crops grow faster on
// good soil, a quarry pit on stony ground gives more, and the farmland is one
// piece: a new farm goes on good soil within reach of a store and joins the
// farms that stand. Both kinds of ground come from the seed alone, so a save
// does not hold them. The village does not count on the extra harvest: when it did,
// it built fewer farms and some villages went hungry in their first winter.
// With the rule off nothing changes.

const (
	soilPatches  = 3  // in the middle of the map, a square of the default size
	soilRadius   = 7  // squares, with an uneven edge
	soilNear     = 9  // the first patch: this far from the middle at least,
	soilFar      = 13 // and at most, so that a store reaches it and the first houses don't cover it
	soilApart    = 18 // between the middles of two patches
	stonyAround  = 3  // squares around a rock of the first day
	stonySquares = 2  // of a pit's four that have to be stony
	// Steps on foot from a store to a new building. BuildStorehouseRange goes
	// straight across a river: a site 90 steps away by the only bridge stayed open
	// for good, because the builders turned back hungry, and nothing else was built.
	footRange = 3 * BuildStorehouseRange
)

func (w *World) landOn() bool { return w.Rule("land") > 0 && w.layoutOn() && w.tidyOn() }

// Soil lists the squares of good soil and Stony those of stony ground, in order;
// none without the rule.
func (w *World) Soil() []int  { return w.groundList(0) }
func (w *World) Stony() []int { return w.groundList(1) }

func (w *World) groundList(kind int) (out []int) {
	if !w.landOn() {
		return nil
	}
	w.knowLand()
	for t, is := range w.grounds[kind] {
		if is {
			out = append(out, t)
		}
	}
	return out
}

func (w *World) goodSoil(t int) bool { w.knowLand(); return w.grounds[0][t] }

// knowLand makes the ground of a world from a save, from a new one of the same seed.
func (w *World) knowLand() {
	if w.grounds[0] == nil {
		w.grounds = NewWorldSized(w.seed, 1, w.resScale, w.size).grounds
	}
}

// makeLand finds the ground on the untouched map. It draws from a stream of its
// own: the map of a seed stays as it was.
func (w *World) makeLand() {
	rng := rand.New(rand.NewSource(w.seed ^ 0x536F696C)) // "Soil"
	w.grounds = [2][]bool{make([]bool, len(w.tiles)), make([]bool, len(w.tiles))}
	for t := range w.rockAt {
		for y := max(0, t/w.size-stonyAround); y <= min(w.size-1, t/w.size+stonyAround); y++ {
			for x := max(0, t%w.size-stonyAround); x <= min(w.size-1, t%w.size+stonyAround); x++ {
				if abs(x-t%w.size)+abs(y-t/w.size) <= stonyAround && w.tiles[y*w.size+x] == Grass {
					w.grounds[1][y*w.size+x] = true
				}
			}
		}
	}
	open := func(t int) bool {
		_, rock := w.rockAt[t]
		return w.tiles[t] == Grass && !rock && !w.isBush(t) && !w.isField(t)
	}
	var middles [][2]int
	for n := range soilPatches + w.around(soilPatches) {
		best, most := [2]int{-1, -1}, 0
		for range 300 { // the openest of so many places
			x, y := w.somewhere(rng, n < soilPatches)
			if far := math.Hypot(float64(x-w.size/2), float64(y-w.size/2)); n == 0 && (far < soilNear || far > soilFar) {
				continue
			}
			crowded := false
			for _, m := range middles {
				crowded = crowded || math.Hypot(float64(x-m[0]), float64(y-m[1])) < soilApart
			}
			if crowded {
				continue
			}
			count := 0
			w.disc(x, y, func(t int, far, _ float64) {
				if far <= soilRadius && open(t) {
					count++
				}
			})
			if count > most {
				best, most = [2]int{x, y}, count
			}
		}
		if most == 0 {
			continue
		}
		middles = append(middles, best)
		a, b := rng.Float64()*2*math.Pi, rng.Float64()*2*math.Pi
		w.disc(best[0], best[1], func(t int, far, angle float64) {
			if far <= soilRadius+math.Sin(2*angle+a)+.7*math.Sin(3*angle+b) && open(t) {
				w.grounds[0][t] = true
			}
		})
	}
}

// disc visits the squares around (cx,cy), with how far and in what direction they lie.
func (w *World) disc(cx, cy int, visit func(t int, far, angle float64)) {
	const r = soilRadius + 2
	for y := max(0, cy-r); y <= min(w.size-1, cy+r); y++ {
		for x := max(0, cx-r); x <= min(w.size-1, cx+r); x++ {
			dx, dy := float64(x-cx), float64(y-cy)
			visit(y*w.size+x, math.Hypot(dx, dy), math.Atan2(dy, dx))
		}
	}
}

// extra spreads so many percent evenly over the ticks: true on the ticks that count twice.
func (w *World) extra(percent int) bool {
	return w.tick*percent/100 > (w.tick-1)*percent/100
}

// pitWork is the work for a stone at a pit: less on stony ground.
func (w *World) pitWork(b *Building) int {
	if work := w.Rule("pit_work"); !w.stonyPit(b.X, b.Y) {
		return work
	} else {
		return max(1, work*100/(100+w.Rule("stony_gain")))
	}
}

func (w *World) stonyPit(x, y int) bool {
	if !w.landOn() {
		return false
	}
	w.knowLand()
	n := 0
	for _, t := range []int{y*w.size + x, y*w.size + x + 1, (y+1)*w.size + x, (y+1)*w.size + x + 1} {
		if w.grounds[1][t] {
			n++
		}
	}
	return n >= stonySquares
}

// farm is where a farm plot at (x,y) gets its eight squares: straight above or
// below it, so that plot and field are one square of 4×4 and farms fit together
// without gaps. It takes the side with more good soil, then the one with more
// farmland beside it. good counts the squares on good soil, touch the farmland
// around the whole farm.
func (w *World) farm(x, y int, farmland []bool) (by, good, touch int, ok bool) {
	const fw, fh = 4, 2
	for _, at := range []int{y - fh, y + fh} {
		if !w.blockFits(x, at, fw, fh) {
			continue
		}
		g, n := 0, 0
		for t := range fw * fh {
			if w.goodSoil((at+t/fw)*w.size + x + t%fw) {
				g++
			}
		}
		top := min(y, at)
		for i := range 4 {
			for _, s := range [][2]int{{x + i, top - 1}, {x + i, top + 4}, {x - 1, top + i}, {x + 4, top + i}} {
				if s[0] >= 0 && s[1] >= 0 && s[0] < w.size && s[1] < w.size && farmland[s[1]*w.size+s[0]] {
					n++
				}
			}
		}
		if !ok || g > good || g == good && n > touch {
			by, good, touch, ok = at, g, n, true
		}
	}
	return by, good, touch, ok
}

// farmland marks the farm plots and the squares they brought: the field from the
// first day lies in the middle of the village and does not count.
func (w *World) farmland() []bool {
	out := make([]bool, len(w.tiles))
	for _, f := range w.field[min(len(w.field), w.fieldSize*w.fieldSize):] {
		out[f.Y*w.size+f.X] = true
	}
	for i := range w.buildings {
		if b := &w.buildings[i]; b.Kind == "farm_plot" {
			fw, fh := b.Span()
			for t := range fw * fh {
				out[(b.Y+t/fw)*w.size+b.X+t%fw] = true
			}
		}
	}
	return out
}

// rateFarm judges a spot for a farm, near steps from a store: joining the
// farmland is worth 12 steps, and eight squares of good soil are too.
func (w *World) rateFarm(x, y, near int, farmland []bool) spot {
	_, good, touch, ok := w.farm(x, y, farmland)
	if w.sizesOn() {
		squares, _, g, n := w.farmhouse(x, y, farmland)
		if len(squares) < farmSquares {
			return spot{score: -1}
		}
		good, touch, ok = g*PlotFieldTiles/farmSquares, n, true
	}
	if !ok {
		return spot{score: 1000 + near, near: near, why: fmt.Sprintf("Near a store (%d steps).", near)}
	}
	s := spot{score: 2*near + 3*(PlotFieldTiles-good) - min(touch, 8), near: near}
	if touch == 0 {
		s.score += 24
	}
	switch {
	case good >= PlotFieldTiles/2 && touch > 0:
		s.why = fmt.Sprintf("On good soil, joined to the farmland, %d steps from a store.", near)
	case good >= PlotFieldTiles/2:
		s.why = fmt.Sprintf("On good soil, %d steps from a store.", near)
	case touch > 0:
		s.why = fmt.Sprintf("Joined to the farmland, %d steps from a store.", near)
	default:
		s.why = fmt.Sprintf("Near a store (%d steps).", near)
	}
	return s
}

// onSoil counts the good soil a building would cover.
func (w *World) onSoil(x, y, fw, fh int) (n int) {
	if !w.landOn() {
		return 0
	}
	for i := range fw * fh {
		if w.goodSoil((y+i/fw)*w.size + x + i%fw) {
			n++
		}
	}
	return n
}

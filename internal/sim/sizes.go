package sim

import (
	"math"
	"slices"
)

// The rule `sizes`: a building is as big as what it is, and a job has as many
// places as what stands gives work to. A well is one square, a store three by
// three, and a farm a small farmhouse in the corner of twelve field squares. Each
// building remembers the rule it was built under, so nothing that stands changes
// when the rule does; the first store of a village is always a small one. With
// the rule off nothing changes.

// sizedSpecs are the buildings under the rule. Here the kinds that differ from
// buildingSpecs; init adds the others.
var sizedSpecs = map[string]buildingSpec{
	"well":       {4, 10, 24, 1, 1},
	"storehouse": {15, 6, 20, 3, 3},
	"workshop":   {20, 10, 30, 3, 2},
	"archive":    {20, 6, 30, 3, 2},  // its cost follows the rules archive_*
	"school":     {24, 10, 40, 4, 3}, // its cost follows the rules school_*
	"farm_plot":  {6, 0, 9, 2, 2},    // half as much again: it brings 12 squares, not 8
}

const (
	farmSide     = 4 // a farm with its field, on a side
	farmSquares  = farmSide*farmSide - 4
	farmPlaces   = 2 // farmers a farm has work for, and the field from the first day too
	pitPlaces    = 4 // quarriers at a pit; a loose rock has one place
	toolmakersAt = 1 // toolmakers in a workshop

	// Builders and haulers, and one more of each for every 12 adults. A real model sent 8 to 12 of 20 adults hauling,
	// day after day, and the first winter took half the village (seed 3, 2026-12-29).
	builderPlaces = 3
	haulerPlaces  = 2
)

// sizesOn needs land: that rule knows farms of four by four.
func (w *World) sizesOn() bool { return w.Rule("sizes") > 0 && w.landOn() }

// newSpan is the footprint a new building of kind gets now.
func (w *World) newSpan(kind string) (fw, fh int, ok bool) {
	s, ok := buildingSpecs[kind]
	if !w.sizesOn() {
		return s.fw, s.fh, ok
	}
	return spanOf(kind, true)
}

func spanOf(kind string, sized bool) (fw, fh int, ok bool) {
	specs := buildingSpecs
	if sized {
		specs = sizedSpecs
	}
	s, ok := specs[kind]
	return s.fw, s.fh, ok
}

// One look in one table: the search for a way asks for sizes all the time.
func init() {
	for kind, s := range buildingSpecs {
		if _, own := sizedSpecs[kind]; !own {
			sizedSpecs[kind] = s
		}
	}
}

// Span is the footprint of a building that stands.
func (b *Building) Span() (fw, fh int) {
	fw, fh, _ = spanOf(b.Kind, b.Sized)
	return fw, fh
}

// SizeOf is the footprint of building i when it was built under the rule, else 0, 0.
func (w *World) SizeOf(i int) (fw, fh int) {
	if b := &w.buildings[i]; b.Sized {
		return b.Span()
	}
	return 0, 0
}

// farmBlock lists the free squares the field of a farmhouse at (x,y) gets in
// corner c of its block: 0 has the house at the top left, 1 at the top right, 2
// and 3 at the bottom.
func (w *World) farmBlock(x, y, c int) (out []int) {
	x0, y0 := x-c%2*2, y-c/2*2
	for t := range farmSide * farmSide {
		tx, ty := x0+t%farmSide, y0+t/farmSide
		if tx >= x && tx < x+2 && ty >= y && ty < y+2 {
			continue
		}
		if w.fieldFits(tx, ty, 1, 1) {
			out = append(out, ty*w.size+tx)
		}
	}
	return out
}

// farmhouse is where a farmhouse at (x,y) gets its field: in the corner with the
// most free squares, then the most good soil, then the most farmland beside it.
func (w *World) farmhouse(x, y int, farmland []bool) (squares []int, corner, good, touch int) {
	for c := range 4 {
		free := w.farmBlock(x, y, c)
		g, n := 0, 0
		for _, t := range free {
			if w.goodSoil(t) {
				g++
			}
		}
		x0, y0 := x-c%2*2, y-c/2*2
		for i := range farmSide {
			for _, s := range [][2]int{{x0 + i, y0 - 1}, {x0 + i, y0 + farmSide}, {x0 - 1, y0 + i}, {x0 + farmSide, y0 + i}} {
				if s[0] >= 0 && s[1] >= 0 && s[0] < w.size && s[1] < w.size && farmland[s[1]*w.size+s[0]] {
					n++
				}
			}
		}
		if d := len(free) - len(squares); c == 0 || d > 0 || d == 0 && (g > good || g == good && n > touch) {
			squares, corner, good, touch = free, c, g, n
		}
	}
	return squares, corner, good, touch
}

// farmFields lists the places in w.field of the squares farm i brought.
func (w *World) farmFields(i int) (out []int) {
	b := &w.buildings[i]
	if b.Corner == 0 {
		return nil
	}
	x0, y0 := b.X-(b.Corner-1)%2*2, b.Y-(b.Corner-1)/2*2
	side := int(math.Ceil(math.Sqrt(FieldSize * FieldSize * w.resScale)))
	for k := side * side; k < len(w.field); k++ {
		if f := w.field[k]; f.X >= x0 && f.X < x0+farmSide && f.Y >= y0 && f.Y < y0+farmSide {
			out = append(out, k)
		}
	}
	return out
}

// fields is how many field squares a farm brings.
func (b *Building) fields() int {
	if b.Sized {
		return farmSquares
	}
	return PlotFieldTiles
}

// hashSizes adds what the rule knows to the state hash.
func (w *World) hashSizes(h *quickHash) {
	for i := range w.buildings {
		if b := &w.buildings[i]; b.Sized {
			putInt(h, int64(i))
			putInt(h, int64(b.Corner))
		}
	}
}

// JobPlace is a job, how many work in it, and how many places it has: 0 is as
// many as want to.
type JobPlace struct {
	Job string `json:"job"`
	At  int    `json:"at"`
	Of  int    `json:"of,omitempty"`
}

// places is how many people have work in a job, limited false when all who want:
// the lake, the bushes and the woods are everybody's.
func (w *World) places(job string) (n int, limited bool) {
	if job == "teacher" { // school.go: one teacher while a school stands
		if w.teacherOn() {
			return 1, true
		}
		return 0, false
	}
	if !w.sizesOn() {
		return 0, false
	}
	count := func(kind string) (n int) {
		for i := range w.buildings {
			if b := &w.buildings[i]; b.Kind == kind && usable(*b) {
				n++
			}
		}
		return n
	}
	switch job {
	case "farmer":
		return farmPlaces * (1 + count("farm_plot")), true
	case "toolmaker":
		return toolmakersAt * count("workshop"), true
	case "quarrier":
		rocks := (w.pitStone() + RockStonePerTile - 1) / RockStonePerTile
		return rocks + pitPlaces*count("quarry_pit"), true
	case "builder", "hauler": // one site at a time gives no more of them work
		_, adults, _ := w.people()
		if job == "builder" {
			return builderPlaces + adults/12, true
		}
		return haulerPlaces + adults/12, true
	}
	return 0, false
}

// placesOf are the places of the jobs with a limit, nil without the rule.
func (w *World) placesOf() (out map[string]int) {
	jobs := slices.Clone(ShiftJobs)
	if w.teacherOn() {
		jobs = append(jobs, "teacher")
	}
	for _, job := range jobs {
		if n, limited := w.places(job); limited {
			if out == nil {
				out = map[string]int{}
			}
			out[job] = n
		}
	}
	return out
}

// workersIn counts who works in a job today, without villager i.
func (w *World) workersIn(job string, i int) (n int) {
	for j := range w.villagers {
		if v := &w.villagers[j]; j != i && !v.Dead && !v.IsChild && v.shift.Do == job {
			n++
		}
	}
	return n
}

// openJobs leaves out of the options the jobs without a free place for villager i.
func (w *World) openJobs(i int, options []string) []string {
	if !w.sizesOn() {
		return options
	}
	return slices.DeleteFunc(slices.Clone(options), func(job string) bool {
		n, limited := w.places(job)
		return limited && w.workersIn(job, i) >= n
	})
}

// JobPlaces lists the jobs with who is in them and how many places there are;
// none without the rule.
func (w *World) JobPlaces() (out []JobPlace) {
	if !w.sizesOn() || !w.shiftsOn() {
		return nil
	}
	for _, job := range w.slotOptions("morning") {
		n, _ := w.places(job)
		out = append(out, JobPlace{Job: job, At: w.workersIn(job, -1), Of: n})
	}
	return out
}

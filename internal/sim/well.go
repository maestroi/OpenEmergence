package sim

import "slices"

// goal-9 M10 (GOAL "What an idea is"): knowledge lives in people, and the
// first idea comes out of a fire. ideas() runs when a fire ends for whatever
// reason, before the helpers are reset: every living adult carrier who does
// not know yet may think of the well, and the third fought fire that nobody
// knows after brings the idea for certain.

// knowsWell reports whether living villager i knows how to build a well.
func (w *World) knowsWell(i int) bool {
	v := &w.villagers[i]
	return !v.Dead && slices.Contains(v.Knows, "well")
}

// learn adds "well" to villager i's knowledge, once.
func (w *World) learn(i int) {
	v := &w.villagers[i]
	if !slices.Contains(v.Knows, "well") {
		v.Knows = append(v.Knows, "well")
	}
}

// ideaPoints is what villager i's mind is worth to the idea: its
// intelligence with the people rule on, 5 for all without (GOAL "What an
// idea is": with `people` 0 everybody has the same chance).
func (w *World) ideaPoints(i int) int {
	if w.peopleOn() {
		return w.villagers[i].person.Stats[Intelligence]
	}
	return 5
}

// ideas is called when a fire ends, before the helpers are reset, so `poured`
// still tells who carried water. Each living adult carrier who does not know
// yet rolls the idea; if then nobody living knows and this is at least the
// third record with `Fought` > 0 (counting this fire), the cleverest carrier
// learns for certain — no carrier, no idea.
func (w *World) ideas() {
	chance := w.Rule("idea_chance")
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead || v.IsChild || v.poured <= 0 || w.knowsWell(i) {
			continue
		}
		if w.dice(1000, "idea", w.tick, i) < chance*w.ideaPoints(i) {
			w.learn(i)
		}
	}
	for i := range w.villagers {
		if w.knowsWell(i) {
			return // somebody living knows: no new idea
		}
	}
	fought := 0
	for _, r := range w.fires {
		if r.Fought > 0 {
			fought++
		}
	}
	if fought < 3 {
		return
	}
	best := -1
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead || v.IsChild || v.poured <= 0 {
			continue
		}
		if best < 0 || w.ideaPoints(i) > w.ideaPoints(best) {
			best = i // ties to the lowest index
		}
	}
	if best < 0 {
		return
	}
	w.learn(best)
	w.say("%s fought the fire and thought of a well.", w.villagers[best].Name)
}

// goal-9 M11 (GOAL "The well"): the village builds wells. A village that
// knows how wants one for every `well_people` people, close to buildings that
// are far from the shore; its water puts out fires and helps the fields near
// it outside winter.

// WellRange is how many squares a field square counts as beside a well
// (Manhattan, to the footprint — GOAL "The well").
const WellRange = 5

// anyKnowsWell reports whether somebody living knows how to build a well.
func (w *World) anyKnowsWell() bool {
	for i := range w.villagers {
		if w.knowsWell(i) {
			return true
		}
	}
	return false
}

// wantsWell reports whether the village wants a well now: the rule on,
// somebody living knows, and the wells that stand or are begun are fewer than
// max(1, people / well_people).
func (w *World) wantsWell() bool {
	if !w.evolveOn() || !w.anyKnowsWell() {
		return false
	}
	people := 0
	for i := range w.villagers {
		if !w.villagers[i].Dead {
			people++
		}
	}
	want := max(1, people/w.Rule("well_people"))
	have := 0
	for _, b := range w.buildings {
		if b.Kind == "well" && b.Task != "ruin" {
			have++
		}
	}
	return have < want
}

// wellNear reports whether (x, y) lies within d squares (Manhattan, to the
// footprint) of a finished well.
func (w *World) wellNear(x, y, d int) bool {
	for _, b := range w.buildings {
		if b.Kind != "well" || !b.Done {
			continue
		}
		fw, fh, _ := BuildingSpan(b.Kind)
		for oy := b.Y; oy < b.Y+fh; oy++ {
			for ox := b.X; ox < b.X+fw; ox++ {
				if abs(x-ox)+abs(y-oy) <= d {
					return true
				}
			}
		}
	}
	return false
}

// nextToWell reports whether villager i stands on a walkable square beside a
// finished well — the water a helper draws from when the shore is far (the
// well's own water, GOAL "The well").
func (w *World) nextToWell(i int) bool {
	x, y := i%w.size, i/w.size
	if w.tiles[i] == Water {
		return false
	}
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
			continue
		}
		for _, b := range w.buildings {
			if b.Kind != "well" || !b.Done {
				continue
			}
			fw, fh, _ := BuildingSpan(b.Kind)
			if nx >= b.X && nx < b.X+fw && ny >= b.Y && ny < b.Y+fh {
				return true
			}
		}
	}
	return false
}

// rateWell judges spots for a well (GOAL "The well": close to buildings that
// are far from the shore): the best spot has the least sum, over all buildings
// that burn, of the smaller of its distance to water or a well now and its
// distance to the spot.
func (w *World) rateWell() func(x, y int) spot {
	wd := w.waterDistMap()
	fw, fh, _ := BuildingSpan("well")
	const unreachable = 1 << 20
	return func(x, y int) spot {
		total := 0
		for _, b := range w.buildings {
			if !burns(b) {
				continue // a quarry pit, a farm plot or a well asks nothing
			}
			bf, bh, _ := BuildingSpan(b.Kind)
			best := unreachable
			for by := b.Y; by < b.Y+bh; by++ {
				for bx := b.X; bx < b.X+bf; bx++ {
					d := wd[by*w.size+bx]
					if d < 0 {
						d = unreachable
					}
					for _, o := range w.buildings { // a well now
						if o.Kind != "well" || !o.Done {
							continue
						}
						of, oh, _ := BuildingSpan(o.Kind)
						for oy := o.Y; oy < o.Y+oh; oy++ {
							for ox := o.X; ox < o.X+of; ox++ {
								if dd := abs(bx-ox) + abs(by-oy); dd < d {
									d = dd
								}
							}
						}
					}
					for sy := y; sy < y+fh; sy++ { // the spot itself
						for sx := x; sx < x+fw; sx++ {
							if ds := abs(bx-sx) + abs(by-sy); ds < d {
								d = ds
							}
						}
					}
					if d < best {
						best = d
					}
				}
			}
			total += best
		}
		return spot{score: total, why: "Close to buildings that are far from the shore."}
	}
}

// goal-9 M12 (GOAL "Knowledge"): knowledge lives in people. A builder who
// works on a well site learns from an adult who knows who is beside the site
// and built there in the same or the last 6 ticks; a child with a living
// parent who knows learns at midnight; when the last who knows dies the feed
// says it once, and from then on no new well is begun.

// wellBuildTick is called from the build case of execute on every tick of
// work on a well site, before the well can be finished: the builder's last
// build tick is kept, and a builder who does not know yet learns from an
// adult who knows who is within 1 square of the site and built there in the
// same or the last 6 ticks.
func (w *World) wellBuildTick(i, si int) {
	v := &w.villagers[i]
	v.WellBuilt = w.tick
	if w.knowsWell(i) {
		return
	}
	b := &w.buildings[si]
	fw, fh, _ := BuildingSpan(b.Kind)
	for j := range w.villagers {
		o := &w.villagers[j]
		if j == i || o.Dead || o.IsChild || !w.knowsWell(j) || o.WellBuilt <= 0 {
			continue
		}
		if o.WellBuilt < w.tick-6 || o.WellBuilt > w.tick {
			continue
		}
		dx, dy := 0, 0
		if o.X < b.X {
			dx = b.X - o.X
		} else if o.X >= b.X+fw {
			dx = o.X - (b.X + fw - 1)
		}
		if o.Y < b.Y {
			dy = b.Y - o.Y
		} else if o.Y >= b.Y+fh {
			dy = o.Y - (b.Y + fh - 1)
		}
		if dx+dy <= 1 {
			w.learn(i)
			w.say("%s learned how to build a well from %s.", v.Name, o.Name)
			return
		}
	}
}

// childKnowledge is the midnight turn of goal-9 M12: a child with a living
// parent who knows learns it, without a line.
func (w *World) childKnowledge() {
	for j := range w.villagers {
		c := &w.villagers[j]
		if c.Dead || !c.IsChild || w.knowsWell(j) {
			continue
		}
		for _, p := range c.shift.Parents {
			if p > 0 && !w.villagers[p-1].Dead && w.knowsWell(p-1) {
				w.learn(j)
				break
			}
		}
	}
}

// lastWellKnower is called beside w.lost(i) in the death block, whatever the
// cause and whatever the `people` rule: when the dead one knew and nobody
// living knows any more, the feed says it once.
func (w *World) lastWellKnower(i int) {
	if !slices.Contains(w.villagers[i].Knows, "well") || w.anyKnowsWell() {
		return
	}
	w.say("%s was the last who knew how to build a well.", w.villagers[i].Name)
}

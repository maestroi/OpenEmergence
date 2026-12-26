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

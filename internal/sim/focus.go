package sim

import (
	"fmt"
	"strings"
)

// Focus is what comes first for a villager now (goal-6 M2a, GOAL "How a
// person uses it"): the stub's current priority and its reason in GOAL's own
// words — `hungry (82): walking to the storehouse, 23 food there`,
// `building the house: fed, food for 3 days in store`. Full is the line the
// selected panel shows; Short is the priority alone, the form the villager
// list shows.
type Focus struct {
	Full  string
	Short string
}

// Focus computes villager i's focus line from the world state: the body
// first (eat, sleep), then the chosen work, the jobs system's way (T3c) — in
// the shifts world the job names the line (`farmer: harvesting the field,
// food for 3 days in store`); in the ask-driven world the GOAL stub order
// applies — stay alive, keep the village fed, homes, family, more. A lower
// rung never holds up a higher one: a hungry villager's line is its food
// errand whatever the village stock says, and the very tired sleep below the
// hunger errand (GOAL "What comes first for the stub").
func (w *World) Focus(i int) Focus {
	v := &w.villagers[i]
	if v.Dead {
		// A name can be reused after its grave is cleared, so take the
		// death that happened after this person was born, not the first
		// death carrying the name.
		day := 0
		for _, d := range w.deaths {
			if d.Name == v.Name && d.Tick >= v.bornTick {
				day = d.Tick / DayTicks
			}
		}
		return Focus{Full: fmt.Sprintf("gone: died on day %d", day), Short: "gone"}
	}
	if v.fights && w.fire != nil { // goal-9 M4: the fire comes first
		if v.bucket {
			if bi := w.nearestBurning(i); bi >= 0 {
				return Focus{Full: "fighting the fire: carrying water to the " + w.buildings[bi].name(), Short: "fighting the fire"}
			}
		}
		return Focus{Full: "fighting the fire: fetching water", Short: "fighting the fire"}
	}
	living := 0
	for j := range w.villagers {
		if !w.villagers[j].Dead {
			living++
		}
	}
	days := stockDays(w, living)
	store := fmt.Sprintf("food for %d %s in store", days, pluralDay(days))

	// school: a pupil or the teacher at the school's door, or on the
	// walk to it, is at school — not on a food errand, however hungry
	// (shiftStep keeps a school-morning participant at the school even
	// hungry; the hunger rung below used to name every hungry pupil
	// "walking to the storehouse"). School mornings are daytime, so
	// this sits above both hunger and the night rung.
	if w.schoolOpen() && w.schoolAtOrWalking(i) {
		if v.IsChild {
			if w.atSchoolNow(i) || v.Action == "school" {
				return Focus{Full: "school: at school, " + store, Short: "school"}
			}
			return Focus{Full: "school: walking to the school, " + store, Short: "school"}
		}
		return Focus{Full: "teacher: teaching at the school, " + store, Short: "teacher"}
	}
	// 1. Stay alive: the hungry villager's food errand — the source it can
	//    reach soonest (carry, storehouse, bush, ripe field, fish).
	//    Above the night rung: a starving villager wakes at night too,
	//    and its line is the food errand, not sleep.
	if v.Hunger >= HungerRoutineAt || w.schoolBreakfast(i) && v.Hunger >= w.Rule("eat_relief") {
		priority := fmt.Sprintf("hungry (%d)", v.Hunger)
		return Focus{Full: priority + ": " + w.hungryErrand(v), Short: priority}
	}
	// Very tired villagers sleep.
	if w.IsNight() || v.Energy < 20 {
		return Focus{Full: fmt.Sprintf("sleeping: tired (energy %d)", v.Energy), Short: "sleeping"}
	}
	if v.IsChild {
		// goal-4 M1d: a child eats, sleeps and plays, never works.
		return Focus{Full: "playing: a child plays, " + store, Short: "playing"}
	}
	// T3c: then the chosen work, the jobs system's way (shift.go: the body
	// first, the job afterwards) — the line names the job in GOAL's words:
	// `farmer: harvesting the field, food for 3 days in store`. The GOAL
	// rungs below are the ask-driven world's order and stay for it.
	if w.shiftsOn() {
		if v.shift.Do == "teacher" && w.tick%DayTicks >= schoolMorningEnd {
			// After noon nobody teaches: the teacher helps with the
			// harvest for the rest of the day.
			return Focus{Full: "teacher: helping with the harvest, " + store, Short: "teacher"}
		}
		if reason, ok := jobReason(v.shift.Do); ok {
			if w.saving() && bringsFood(v.shift.Do) {
				reason = strings.NewReplacer(" the field", "", " for food", "").Replace(reason) + " for winter"
			}
			return Focus{Full: v.shift.Do + ": " + reason + ", " + store, Short: v.shift.Do}
		}
	}
	// 2. Keep the village fed: the store under 2 days of food.
	if days < 2 {
		priority := "keeping the village fed"
		return Focus{Full: priority + ": store under 2 days, " + store, Short: priority}
	}
	// 3. Homes: the site already open, finished before another opens.
	if sites := w.openSites(); len(sites) > 0 {
		priority := "building the " + w.buildings[sites[0]].Kind
		return Focus{Full: priority + ": fed, " + store, Short: priority}
	}
	// 4. Family and friends: a fed villager with a home.
	if v.Home >= 0 {
		priority := "spending time with family"
		return Focus{Full: priority + ": fed, " + store, Short: priority}
	}
	// 5. More: extra storage, fishing huts and fields.
	return Focus{Full: "stocking the store: fed, " + store, Short: "stocking the store"}
}

// jobReason is the GOAL's-words reason for a chosen job's work (T3c): the
// same words the hungry errand and the panel already use, named with the job.
func jobReason(job string) (string, bool) {
	switch job {
	case "farmer":
		return "harvesting the field", true
	case "forager":
		return "gathering berries", true
	case "fisher":
		return "fishing for food", true
	case "woodcutter":
		return "cutting wood", true
	case "quarrier":
		return "quarrying stone", true
	case "builder":
		return "building the house", true
	case "hauler":
		return "hauling materials", true
	case "toolmaker":
		return "making tools", true
	case "teacher":
		return "teaching at the school", true
	}
	return "", false
}

// bringsFood reports whether a job's work itself brings food in, so
// on a saving day its focus line may say "for winter". Teaching and
// making tools do not: a teacher's line is "teaching at the school"
// and a toolmaker's is "making tools", with or without winter
// coming. (gathersFood in evolve.go is looser — it also covers the
// teacher's afternoon harvest for the haul rule — and stays as it is.)
func bringsFood(job string) bool {
	switch job {
	case "farmer", "forager", "fisher":
		return true
	}
	return false
}

// hungryErrand is the reason half of a hungry villager's focus line: what it
// is doing now in the GOAL's words, and the food it heads for with its count.
func (w *World) hungryErrand(v *Villager) string {
	switch v.Action {
	case "eat":
		return "eating what it carries"
	case "gather":
		return "gathering berries"
	case "harvest":
		return "harvesting the field"
	case "fish":
		return "fishing for food"
	case "take":
		return fmt.Sprintf("taking food from the storehouse, %d food there", w.edibleStock())
	case "deposit":
		return fmt.Sprintf("banking the catch at the storehouse, %d food there", w.edibleStock())
	case "move_to":
		if len(v.path) > 0 {
			step := v.path[len(v.path)-1]
			return w.walkErrand(step[0], step[1])
		}
	}
	// Not mid-errand: name the source the GOAL order reaches soonest.
	if v.Carry+v.CarryFish > 0 {
		return "eating what it carries"
	}
	if stock := w.edibleStock(); stock > 0 {
		if w.nextToStorehouse(v.Y*w.size + v.X) {
			return fmt.Sprintf("at the storehouse, %d food there", stock)
		}
		return fmt.Sprintf("walking to the storehouse, %d food there", stock)
	}
	if bi, berries := w.nearestBerryBush(v); bi >= 0 {
		b := &w.bushes[bi]
		if d := abs(b.X-v.X) + abs(b.Y-v.Y); d <= 1 {
			return fmt.Sprintf("gathering berries at the bush, %d berries there", berries)
		}
		return fmt.Sprintf("walking to the berry bush, %d berries there", berries)
	}
	if w.onRipeField(v) {
		return "harvesting the ripe field"
	}
	for _, d := range dirs {
		x, y := v.X+d[0], v.Y+d[1]
		if x >= 0 && y >= 0 && x < w.size && y < w.size && w.tiles[y*w.size+x] == Water {
			return "fishing by the water"
		}
	}
	return "seeking food"
}

// walkErrand names where a walking villager's path ends, for the hungry
// errand's reason (GOAL's words: "walking to the storehouse, 23 food there").
func (w *World) walkErrand(x, y int) string {
	dest := y*w.size + x
	dx, dy := x, y
	for _, si := range w.openSites() {
		b := w.buildings[si]
		fw, fh := b.Span()
		if dx >= b.X && dx < b.X+fw && dy >= b.Y && dy < b.Y+fh {
			return "walking to the site"
		}
	}
	for _, b := range w.buildings {
		if !usable(b) || b.Kind != "storehouse" {
			continue
		}
		fw, fh := b.Span()
		if dx >= b.X && dx < b.X+fw && dy >= b.Y && dy <= b.Y+fh { // footprint or door row: the meal walk ends at the door
			return fmt.Sprintf("walking to the storehouse, %d food there", w.edibleStock())
		}
	}
	if bi, ok := w.bushAt[dest]; ok && w.bushes[bi].Berries > 0 {
		return fmt.Sprintf("walking to the berry bush, %d berries there", w.bushes[bi].Berries)
	}
	if w.isField(dest) {
		return "walking to the field"
	}
	if w.tiles[dest] == Water {
		return "walking to the water to fish"
	}
	return "walking to fetch food"
}

// nearestBerryBush returns the index of the nearest bush holding berries and
// its berry count (-1 when every bush is empty).
func (w *World) nearestBerryBush(v *Villager) (int, int) {
	best, bestD := -1, 0
	for bi := range w.bushes {
		b := &w.bushes[bi]
		if b.Berries <= 0 {
			continue
		}
		d := abs(b.X-v.X) + abs(b.Y-v.Y)
		if best < 0 || d < bestD {
			best, bestD = bi, d
		}
	}
	if best < 0 {
		return -1, 0
	}
	return best, w.bushes[best].Berries
}

// onRipeField reports whether the villager stands on a ripe crop tile.
func (w *World) onRipeField(v *Villager) bool {
	for j := range w.field {
		f := &w.field[j]
		if f.X == v.X && f.Y == v.Y && f.Ripe() {
			return true
		}
	}
	return false
}

// edibleStock is the storehouse's edible stock — food plus fish, which eases
// hunger like a berry (GOAL "Fish").
func (w *World) edibleStock() int { return w.village.Food + w.village.Fish }

func pluralDay(days int) string {
	if days == 1 {
		return "day"
	}
	return "days"
}

package sim

import (
	"fmt"
	"math/rand"
	"slices"
)

// MapSize is the map most tests play on.
const MapSize = DefaultMapSize

// What nature_saves_test.go (outside the package, because the stub brain
// imports it) needs from the inside: the nature state a save must carry.

// ProbeSaplings counts the saplings set.
func (w *World) ProbeSaplings() int { return len(w.saplings) }

// ProbePlanting reports planting work in flight on a stump without a sapling.
func (w *World) ProbePlanting() bool {
	for i := range w.treeWork {
		if w.isStump(i) && !w.saplings[i] && w.treeWork[i] > 0 {
			return true
		}
	}
	return false
}

// ProbeRoots counts the field tiles holding roots.
func (w *World) ProbeRoots() int {
	n := 0
	for i := range w.field {
		if w.field[i].Roots {
			n++
		}
	}
	return n
}

// ProbeEggs sums the eggs lying in the finished henhouses.
func (w *World) ProbeEggs() int {
	n := 0
	for i := range w.buildings {
		if w.buildings[i].Kind == "henhouse" && w.buildings[i].Done {
			n += w.buildings[i].Eggs
		}
	}
	return n
}

// ProbeThin reports the forest below plant_below% standing.
func (w *World) ProbeThin() bool { return w.forestThin() }

// ProbeWinter reports the winter of the years rule.
func (w *World) ProbeWinter() bool { return w.winter() }

// ProbeChopTree puts the first living villager below tile i and chops until a
// stump stands at i (its hands are emptied first); neighbouring trees may be
// chopped first, so it chops on until i itself falls.
func (w *World) ProbeChopTree(i int) bool {
	vi := -1
	for k := range w.villagers {
		if !w.villagers[k].Dead {
			vi = k
			break
		}
	}
	if vi < 0 {
		return false
	}
	x, y := i%w.size, i/w.size
	w.villagers[vi].X, w.villagers[vi].Y = x, y+1
	w.villagers[vi].CarryWood = 0
	w.villagers[vi].Carry = 0
	w.villagers[vi].CarryFish = 0
	w.villagers[vi].CarryStone = 0
	for k := 0; k < 20*w.Rule("chop_work"); k++ {
		if w.isStump(i) {
			return true
		}
		w.villagers[vi].CarryWood = 0 // the wood of felled neighbours must not fill the hands
		if !w.execute(vi, Decision{Action: "chop"}) {
			return false
		}
	}
	return w.isStump(i)
}

// ProbeStump reports whether tile i is a stump.
func (w *World) ProbeStump(i int) bool { return w.isStump(i) }

// ProbeStumpDue returns the tick the stump at i is due and whether it is one.
func (w *World) ProbeStumpDue(i int) (int, bool) {
	t, ok := w.stumpAt[i]
	return t, ok
}

// ProbeTreeNear reports a standing tree within 2 squares of tile i.
func (w *World) ProbeTreeNear(i int) bool { return w.treeNear(i) }

// ProbeKin is villager i's partner and parents by villager place, for
// the housing proof: Partner is -1 when single, Parents hold 0 for
// none. It rides no save and no hash; it only reads.
type ProbeKin struct {
	Partner int
	Parents []int
}

// ProbeKin lists every villager's partner and parents, in villager
// order, parallel to Villagers().
func (w *World) ProbeKin() []ProbeKin {
	out := make([]ProbeKin, len(w.villagers))
	for i := range w.villagers {
		v := &w.villagers[i]
		out[i] = ProbeKin{Partner: -1, Parents: make([]int, 0, 2)}
		if v.shift.Partner > 0 {
			out[i].Partner = v.shift.Partner - 1
		}
		for _, p := range v.shift.Parents {
			if p > 0 {
				out[i].Parents = append(out[i].Parents, p-1)
			}
		}
	}
	return out
}

// ProbeHomesShort reports whether the village wants another house.
func (w *World) ProbeHomesShort() bool { return w.homesShort() }

// ProbeStands reports whether tile i is a standing tree.
func (w *World) ProbeStands(i int) bool { return w.tiles[i] == Tree && !w.isStump(i) }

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
func (w *World) CutOff() string { return w.shutIn(w.ground()) }

// ground lists the squares inside a building and those one can walk to from
// the first store, and names a place that is cut off.
func (w *World) ground() (inside, now []bool, cut string) {
	inside = make([]bool, len(w.tiles))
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
	now = reach(true)
	for _, b := range w.buildings {
		if t := (b.Y+2)*w.size + b.X; !now[t] || !now[t+1] {
			return inside, now, fmt.Sprintf("nobody can reach the door of the %s at %d,%d", b.Kind, b.X, b.Y)
		}
	}
	for t, open := range reach(false) {
		if open && !inside[t] && !now[t] {
			return inside, now, fmt.Sprintf("square %d,%d is cut off", t%w.size, t/w.size)
		}
	}
	return inside, now, ""
}

// shutIn names somebody who stands where ground says nobody can.
func (w *World) shutIn(inside, now []bool, cut string) string {
	for _, v := range w.villagers {
		if t := v.Y*w.size + v.X; !v.Dead && inside[t] {
			return v.Name + " stands in a building"
		} else if !v.Dead && !now[t] {
			return v.Name + " is shut in"
		}
	}
	return cut
}

// Guard looks after every tick for what evolving must never do.
type Guard struct {
	w      *World
	homes  []int // per person, whether there was one
	hunger []int
	wood   []int
	stone  []int
	stock  Village
	moved  map[[2]int]int // where a moved building stands and since when
	move   *Move

	// the ground only changes with the buildings, the land itself never does
	built       string
	inside, now []bool
	cut         string
}

func NewGuard(w *World) *Guard { g := &Guard{w: w, moved: map[[2]int]int{}}; g.look(); return g }

func (g *Guard) look() {
	w := g.w
	g.homes, g.hunger, g.wood, g.stone, g.stock, g.move = nil, nil, nil, nil, w.village, nil
	if w.move != nil {
		m := *w.move
		g.move = &m
	}
	for i := range w.villagers {
		v := &w.villagers[i]
		g.homes, g.hunger = append(g.homes, v.Home), append(g.hunger, v.Hunger)
		g.wood, g.stone = append(g.wood, v.CarryWood), append(g.stone, v.CarryStone)
	}
}

// Check says what went wrong in the last tick, "" when nothing did.
func (g *Guard) Check() string {
	w := g.w
	defer g.look()
	built := ""
	for _, b := range w.buildings {
		built += fmt.Sprint(b.Kind, b.X, " ", b.Y, ";")
	}
	if built != g.built {
		g.built = built
		g.inside, g.now, g.cut = w.ground()
	}
	if cut := w.shutIn(g.inside, g.now, g.cut); cut != "" {
		return cut
	}
	ate, wood, stone := 0, 0, 0
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead || i >= len(g.homes) {
			continue
		}
		if g.homes[i] >= 0 {
			if v.Home < 0 {
				return v.Name + " lost the home"
			}
			if b := w.buildings[v.Home]; b.Kind != "house" || !b.Done {
				return fmt.Sprintf("%s lives in a %s that is not a finished house", v.Name, b.Kind)
			}
		}
		if hungry := min(100, g.hunger[i]+w.Rule("hunger_per_tick")); hungry > v.Hunger {
			ate += (hungry - v.Hunger + w.Rule("eat_relief") - 1) / w.Rule("eat_relief")
		}
		wood += max(0, v.CarryWood-g.wood[i])
		stone += max(0, v.CarryStone-g.stone[i])
	}
	if w.tick%DayTicks == 0 { // the hens are fed at the turn of the day
		for _, b := range w.buildings {
			ate += (b.Hens*w.Rule("hen_feed") + 9) / 10
		}
	}
	if lost := g.stock.Food + g.stock.Fish - w.village.Food - w.village.Fish; lost > ate {
		return fmt.Sprintf("%d food left the store, %d were eaten", lost, ate)
	}
	if lost := g.stock.Wood - w.village.Wood; lost > wood {
		return fmt.Sprintf("%d wood left the store, %d were taken", lost, wood)
	}
	if lost := g.stock.Stone - w.village.Stone; lost > stone {
		return fmt.Sprintf("%d stone left the store, %d were taken", lost, stone)
	}
	if m := w.move; m != nil && g.move == nil { // a move began
		b := w.buildings[m.Old]
		if t, ok := g.moved[[2]int{b.X, b.Y}]; ok && w.tick-t < 30*DayTicks {
			return fmt.Sprintf("the %s at %d,%d moves again after %d days", b.Kind, b.X, b.Y, (w.tick-t)/DayTicks)
		}
	}
	for _, b := range w.buildings {
		if b.Moved == w.tick {
			g.moved[[2]int{b.X, b.Y}] = w.tick
		}
	}
	return ""
}

// WithoutInvention keeps everybody from ever thinking of one invention.
func (w *World) WithoutInvention(key string) { w.noInvention = key }

// LeaveOneKnower makes everybody but one grown-up forget an invention, lets that
// one die, and says who it was, "" when nobody knew it.
func (w *World) LeaveOneKnower(key string) string {
	last := -1
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead || !slices.Contains(v.Knows, key) {
			continue
		}
		if last < 0 && !v.IsChild {
			last = i
			continue
		}
		v.Knows = slices.DeleteFunc(slices.Clone(v.Knows), func(k string) bool { return k == key })
	}
	if last < 0 {
		return ""
	}
	w.villagers[last].Health, w.villagers[last].Hunger = 1, 100
	return w.villagers[last].Name
}

// PutMade puts something an invention makes on the map, as if since long ago.
func (w *World) PutMade(m Made) { w.inventions.Made = append(w.inventions.Made, m) }

// FoodRoom is how much more food the store takes.
func (w *World) FoodRoom() int { return w.foodRoom(w.villageFree()) }

// KnowsNow reports whether somebody living knows an invention.
func (w *World) KnowsNow(key string) bool { return w.somebodyKnows(key) }

// Free reports whether nothing stands or grows on a square.
func (w *World) Free(x, y int) bool { return w.groundFree(x, y) }

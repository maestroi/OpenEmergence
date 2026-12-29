package sim

import (
	"container/heap"
	"fmt"
	"strings"
	"testing"
	"time"
)

func tidyMeadow(t *testing.T) *World {
	t.Helper()
	w := meadow(t)
	if err := w.SetRule("tidy", 1); err != nil {
		t.Fatal(err)
	}
	return w
}

func kill(w *World, i int) {
	w.villagers[i].Hunger, w.villagers[i].Health = 100, 1
	w.Tick()
}

func graves(w *World) []Villager {
	var out []Villager
	for _, v := range w.villagers {
		if v.Dead && v.Name != "" && v.Action == "grave" {
			out = append(out, v)
		}
	}
	return out
}

func TestTidyRules(t *testing.T) {
	w := NewWorld(1)
	for name, want := range map[string]int{"tidy": 1, "crop_cost": 250} {
		if got, ok := w.Rules().Get(name); !ok || got != want {
			t.Errorf("rule %s = %d (known %v), want %d", name, got, ok, want)
		}
	}
	for _, bad := range []struct {
		name string
		v    int
	}{{"tidy", 2}, {"tidy", -1}, {"crop_cost", 99}, {"crop_cost", 401}} {
		if err := w.SetRule(bad.name, bad.v); err == nil || !strings.Contains(err.Error(), "outside") {
			t.Errorf("%s = %d: %v, want it refused as out of range", bad.name, bad.v, err)
		}
	}
}

func TestTidyGraveyardRows(t *testing.T) {
	w := tidyMeadow(t)
	w.villagers = append(w.villagers, w.villagers[0])
	w.villagers[1].ID, w.villagers[1].Name = 1, "Bea"
	w.villagers[1].X, w.villagers[1].Y = 22, 20
	w.initRelations()
	w.lastAsk = append(w.lastAsk, -1)
	w.metToday = append(w.metToday, make([]bool, len(w.villagers)))
	for i := range w.metToday {
		w.metToday[i] = append(w.metToday[i], false)
	}
	dieX, dieY := w.villagers[0].X, w.villagers[0].Y
	kill(w, 0)
	g := graves(w)
	if len(g) != 1 {
		t.Fatalf("graves %d, want 1", len(g))
	}
	if g[0].X == dieX && g[0].Y == dieY {
		t.Fatalf("the grave stayed where they died at %d,%d", dieX, dieY)
	}
	yard, ok := w.Graveyard()
	if !ok {
		t.Fatal("no graveyard after the first death")
	}
	if !inYard(yard, g[0].X, g[0].Y) {
		t.Errorf("grave at %d,%d is outside the yard %+v", g[0].X, g[0].Y, yard)
	}
	if w.fieldAt(g[0].X, g[0].Y) >= 0 {
		t.Error("a grave stands on a field")
	}
	if w.layoutOn() && w.isPath(g[0].Y*w.size+g[0].X) {
		t.Error("a grave stands on a path")
	}
	for i := range w.buildings {
		for _, d := range w.Doors(i) {
			if d == g[0].Y*w.size+g[0].X {
				t.Error("a grave stands on a door")
			}
		}
	}
	kill(w, 1)
	g = graves(w)
	if len(g) != 2 {
		t.Fatalf("graves %d, want 2", len(g))
	}
	if abs(g[0].X-g[1].X)+abs(g[0].Y-g[1].Y) != 1 && g[0].Y != g[1].Y && g[0].X != g[1].X {
		t.Errorf("graves %d,%d and %d,%d are not in a row", g[0].X, g[0].Y, g[1].X, g[1].Y)
	}
	if why := w.proposeReason("house", yard.X, yard.Y); why == "" {
		t.Error("a house may stand on the graveyard")
	}
}

func TestTidyGraveyardNearVillage(t *testing.T) {
	for _, size := range []int{64, 128} {
		for seed := int64(1); seed <= 8; seed++ {
			w := NewWorldSized(seed, 20, 1, size)
			if err := w.SetRule("tidy", 1); err != nil {
				t.Fatal(err)
			}
			kill(w, 0)
			yard, ok := w.Graveyard()
			if !ok {
				t.Errorf("map %d seed %d: no graveyard", size, seed)
				continue
			}
			d := w.yardBuildingDist(yard)
			if d < yardNear || d > yardFar {
				t.Errorf("map %d seed %d: yard %+v is %d squares from the nearest building, want %d..%d", size, seed, yard, d, yardNear, yardFar)
			}
		}
	}
}

func TestTidyYearsOffGravesStayBounded(t *testing.T) {
	w := tidyMeadow(t)
	w.SetRule("years", 0)
	base := w.villagers[0]
	for i := 1; i < 20; i++ {
		v := base
		v.ID, v.Name, v.Dead, v.Action = i, fmt.Sprintf("P%d", i), false, "idle"
		w.villagers = append(w.villagers, v)
	}
	w.initRelations()
	for len(w.lastAsk) < len(w.villagers) {
		w.lastAsk = append(w.lastAsk, -1)
	}
	w.metToday = make([][]bool, len(w.villagers))
	for i := range w.metToday {
		w.metToday[i] = make([]bool, len(w.villagers))
	}
	for i := range w.villagers {
		if !w.villagers[i].Dead {
			kill(w, i)
		}
	}
	n := len(graves(w))
	yard, ok := w.Graveyard()
	if !ok {
		t.Fatal("no graveyard")
	}
	if n > yard.W*yard.H {
		t.Errorf("%d graves in a yard of %d places", n, yard.W*yard.H)
	}
	if n == 0 {
		t.Error("every grave is gone")
	}
}

func TestTidyNoRoomKeepsTheOldGrave(t *testing.T) {
	w := tidyMeadow(t)
	for i := range w.tiles {
		w.tiles[i] = Water
	}
	for y := 18; y <= 22; y++ {
		for x := 18; x <= 22; x++ {
			w.tiles[y*w.size+x] = Grass
		}
	}
	w.buildings[0].X, w.buildings[0].Y = 19, 19
	w.villagers[0].X, w.villagers[0].Y = 18, 18
	dieX, dieY := 18, 18
	kill(w, 0)
	if _, ok := w.Graveyard(); ok {
		t.Fatal("a graveyard fitted where there is no room")
	}
	v := w.villagers[0]
	if !v.Dead || v.X != dieX || v.Y != dieY {
		t.Errorf("grave at %d,%d, want the death square %d,%d", v.X, v.Y, dieX, dieY)
	}
}

func TestTidyNeatPlot(t *testing.T) {
	w := tidyMeadow(t)
	w.SetRule("land", 0)
	w.SetRule("care", 0)       // and long lives
	w.SetRule("real_names", 0) // and old seed names
	w.SetRule("go_home", 0)    // and from before go_home
	w.SetRule("life_days", 120)
	w.SetRule("child_days", 12)
	x, y := w.firstBuildTile("farm_plot")
	if x < 0 {
		t.Fatal("no spot for a farm plot")
	}
	if !propose(w, fmt.Sprintf("farm_plot,%d,%d", x, y)) {
		t.Fatalf("propose: %s", w.proposeRefusal)
	}
	bi := len(w.buildings) - 1
	w.buildings[bi].Done = true
	before := len(w.field)
	w.addPlotTiles(bi)
	added := w.field[before:]
	if len(added) != PlotFieldTiles {
		t.Fatalf("added %d field squares, want %d", len(added), PlotFieldTiles)
	}
	if !neatBlock(added) {
		t.Errorf("the new field is not one block: %+v", added)
	}

	w.village.Wood = 500
	x2, y2 := w.firstBuildTile("farm_plot")
	if x2 < 0 {
		t.Fatal("no spot for a second farm plot")
	}
	if !besidePlot(w, x2, y2) {
		t.Errorf("the second plot at %d,%d is not beside the first", x2, y2)
	}
}

func TestTidyOldFieldsStay(t *testing.T) {
	w := meadow(t)
	w.SetRule("tidy", 0)
	w.buildings = append(w.buildings, Building{Kind: "farm_plot", X: 40, Y: 40, Done: true})
	w.addPlotTiles(len(w.buildings) - 1)
	old := append([]FieldTile(nil), w.field...)
	w.SetRule("tidy", 1)
	w.buildings = append(w.buildings, Building{Kind: "farm_plot", X: 20, Y: 40, Done: true})
	w.addPlotTiles(len(w.buildings) - 1)
	if len(w.field) < len(old) {
		t.Fatal("old field squares disappeared")
	}
	for i, f := range old {
		if w.field[i] != f {
			t.Errorf("old field square %d moved from %+v to %+v", i, f, w.field[i])
		}
	}
}

func TestTidyPlantedCostsMore(t *testing.T) {
	w := tidyMeadow(t)
	for y := 10; y <= 13; y++ {
		for x := 20; x <= 23; x++ {
			w.field = append(w.field, FieldTile{X: x, Y: y, Planted: true})
		}
	}
	p := w.pathTo(18, 12, 25, 12)
	if len(p) == 0 {
		t.Fatal("nobody can cross the planted squares")
	}
	over := 0
	for _, s := range p {
		if s[0] >= 20 && s[0] <= 23 && s[1] >= 10 && s[1] <= 13 {
			over++
		}
	}
	if over > 0 {
		t.Errorf("the walk still goes over %d planted squares: %v", over, p)
	}
	if p := w.pathTo(18, 12, 20, 12); len(p) == 0 {
		t.Error("a planted square is blocked")
	}

	w.SetRule("tidy", 0)
	if p := w.pathTo(18, 12, 25, 12); len(p) != 7 {
		t.Errorf("tidy 0: %d steps across, want 7", len(p))
	}

	w.SetRule("tidy", 1)
	if p := w.pathTo(20, 12, 25, 12); len(p) != 5 {
		t.Errorf("leaving a planted square: %d steps, want 5: %v", len(p), p)
	}
}

func TestTidySearchMatchesDijkstra(t *testing.T) {
	w := tidyMeadow(t)
	for y := 10; y <= 20; y++ {
		w.field = append(w.field, FieldTile{X: 25, Y: y, Planted: y%2 == 0})
		if w.wear == nil {
			w.wear = map[int]int{}
		}
		w.wear[y*w.size+22] = w.Rule("path_steps")
	}
	from := 15*w.size + 18
	_, cost, _ := w.search([]int{from}, nil)
	w.fieldDest = false
	want := dijkstra(w, from)
	for t0 := range cost {
		if cost[t0] != want[t0] {
			t.Fatalf("square %d,%d cost %d, Dijkstra %d", t0%w.size, t0/w.size, cost[t0], want[t0])
		}
	}
}

func TestTidySearchSpeed(t *testing.T) {
	w := tidyMeadow(t)
	for i := 0; i < 40; i++ {
		w.field = append(w.field, FieldTile{X: 10 + i%8, Y: 10 + i/8, Planted: true})
	}
	start := time.Now()
	for i := 0; i < 400; i++ {
		w.nearest(5, 5, func(x, y int) bool { return x == 50 && y == 50 })
	}
	took := time.Since(start)
	if took > 2*time.Second {
		t.Errorf("400 searches took %v, want under 2s", took)
	}
	t.Logf("400 searches took %v", took)
}

func inYard(y Graveyard, x, yv int) bool {
	return x >= y.X && x < y.X+y.W && yv >= y.Y && yv < y.Y+y.H
}

func neatBlock(tiles []FieldTile) bool {
	if len(tiles) != 8 {
		return false
	}
	minX, minY, maxX, maxY := tiles[0].X, tiles[0].Y, tiles[0].X, tiles[0].Y
	seen := map[[2]int]bool{}
	for _, f := range tiles {
		minX, minY = min(minX, f.X), min(minY, f.Y)
		maxX, maxY = max(maxX, f.X), max(maxY, f.Y)
		seen[[2]int{f.X, f.Y}] = true
	}
	w, h := maxX-minX+1, maxY-minY+1
	if w*h != 8 {
		return false
	}
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			if !seen[[2]int{x, y}] {
				return false
			}
		}
	}
	return true
}

func besidePlot(w *World, x, y int) bool {
	for _, b := range w.buildings {
		if b.Kind != "farm_plot" {
			continue
		}
		if abs(b.X-x) <= 5 && abs(b.Y-y) <= 3 {
			return true
		}
	}
	for _, f := range w.field {
		if abs(f.X-x) <= 5 && abs(f.Y-y) <= 3 {
			return true
		}
	}
	return false
}

type dijNode struct {
	t, cost int
}
type dijHeap []dijNode

func (h dijHeap) Len() int           { return len(h) }
func (h dijHeap) Less(i, j int) bool { return h[i].cost < h[j].cost }
func (h dijHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *dijHeap) Push(x any)        { *h = append(*h, x.(dijNode)) }
func (h *dijHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func dijkstra(w *World, from int) []int32 {
	n := len(w.tiles)
	cost := make([]int32, n)
	for i := range cost {
		cost[i] = -1
	}
	enter := func(t int) int32 {
		if fi := w.fieldAt(t%w.size, t/w.size); fi >= 0 && w.field[fi].Planted && w.tidyOn() {
			return int32(w.Rule("crop_cost"))
		}
		if w.layoutOn() && w.isPath(t) {
			return 100
		}
		return int32(w.Rule("path_speed"))
	}
	walls := w.blocked()
	h := &dijHeap{{from, 0}}
	cost[from] = 0
	for h.Len() > 0 {
		cur := heap.Pop(h).(dijNode)
		if int32(cur.cost) != cost[cur.t] {
			continue
		}
		tx, ty := cur.t%w.size, cur.t/w.size
		for _, d := range dirs {
			x, y := tx+d[0], ty+d[1]
			if x < 0 || y < 0 || x >= w.size || y >= w.size {
				continue
			}
			u := y*w.size + x
			if w.tiles[u] != Grass || walls[u] && !walls[cur.t] {
				continue
			}
			next := cost[cur.t] + enter(u)
			if cost[u] < 0 || next < cost[u] {
				cost[u] = next
				heap.Push(h, dijNode{u, int(next)})
			}
		}
	}
	return cost
}

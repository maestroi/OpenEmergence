package sim

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// meadow is plain grass with a storehouse at 30,30, one person at 20,20,
// material for many buildings, and the rule `layout` on.
func meadow(t *testing.T) *World {
	t.Helper()
	w := NewWorld(1)
	for i := range w.tiles {
		w.tiles[i] = Grass
	}
	w.bushes, w.bushAt, w.rockAt, w.field, w.fieldSize = nil, map[int]int{}, map[int]int{}, nil, 0
	w.buildings[0].X, w.buildings[0].Y = 30, 30
	w.villagers = w.villagers[:1]
	w.villagers[0].X, w.villagers[0].Y, w.villagers[0].Hunger = 20, 20, 0
	w.village = Village{Food: 200, Wood: 500, Stone: 500}
	w.SetBrain(always("none"))
	if err := w.SetRule("layout", 1); err != nil {
		t.Fatal(err)
	}
	w.SetRule("years", 0)
	w.SetRule("town", 0)   // the meadow pins the world before the town rule (M5)
	w.SetRule("nature", 0) // and before the nature rule (goal-8 M5)
	w.SetRule("tidy", 0)
	return w
}

func addBush(w *World, x, y int) {
	w.bushAt[y*MapSize+x] = len(w.bushes)
	w.bushes = append(w.bushes, Bush{X: x, Y: y, Berries: 3})
}

func propose(w *World, target string) bool {
	return w.execute(0, Decision{Action: "propose", Target: target})
}

func TestLayoutRules(t *testing.T) {
	w := NewWorld(1)
	for name, want := range map[string]int{"layout": 1, "path_speed": 120, "path_steps": 30, "path_fade": 5} {
		if got, ok := w.Rules().Get(name); !ok || got != want {
			t.Errorf("rule %s = %d (known %v), want %d", name, got, ok, want)
		}
	}
	for _, bad := range []struct {
		name string
		v    int
	}{{"layout", 2}, {"layout", -1}, {"path_speed", 99}, {"path_steps", 0}} {
		if err := w.SetRule(bad.name, bad.v); err == nil || !strings.Contains(err.Error(), "outside") {
			t.Errorf("%s = %d: %v, want it refused as out of range", bad.name, bad.v, err)
		}
	}
}

func TestLayoutBuildingsBlock(t *testing.T) {
	w := meadow(t)
	for _, b := range []Building{{Kind: "house"}, {Kind: "storehouse", Done: true}, {Kind: "fishing_hut", Done: true}} {
		b.X, b.Y = 40, 40
		w.buildings = append(w.buildings[:1], b)
		p := w.pathTo(39, 40, 42, 40)
		if len(p) != 5 {
			t.Errorf("%s: %d steps past it, want 5 around it", b.Kind, len(p))
		}
		for _, s := range p {
			if s[0] >= 40 && s[0] <= 41 && s[1] >= 40 && s[1] <= 41 {
				t.Errorf("%s: a walk goes through it at %v", b.Kind, s)
			}
		}
		if p := w.pathTo(39, 40, 41, 41); len(p) > 0 {
			t.Errorf("%s: a walk ends inside it", b.Kind)
		}
	}
	w.buildings = append(w.buildings[:1], Building{Kind: "farm_plot", X: 40, Y: 40, Done: true})
	if p := w.pathTo(39, 40, 44, 40); len(p) != 5 {
		t.Errorf("%d steps over a farm plot, want 5: it stays walkable", len(p))
	}
	w.buildings[1].Kind = "house" // any change to the buildings counts at once
	w.buildings = w.buildings[:1]
	if p := w.pathTo(39, 40, 42, 40); len(p) != 3 {
		t.Errorf("%d steps where a house was taken away, want 3", len(p))
	}
}

func TestLayoutDoors(t *testing.T) {
	w := meadow(t)
	atStore := func(x, y int) bool { return w.nextToStorehouse(y*MapSize + x) }
	for _, d := range [][2]int{{30, 32}, {31, 32}} {
		if !atStore(d[0], d[1]) {
			t.Errorf("the store cannot be used from its door at %v", d)
		}
	}
	for _, d := range [][2]int{{30, 29}, {29, 30}, {32, 31}} {
		if atStore(d[0], d[1]) {
			t.Errorf("the store is used through its wall from %v", d)
		}
	}
	if x, y, ok := w.gatherTileMatching(30, 28, atStore); !ok || y != 32 {
		t.Errorf("the way to the store ends at %d,%d (%v), want its door", x, y, ok)
	}
	w.buildings = append(w.buildings, Building{Kind: "house", X: 36, Y: 30, Done: true})
	w.villagers[0].Home = 1
	if !w.goHome(0, 2) {
		t.Fatal("nobody walks home")
	}
	if end := w.villagers[0].path[len(w.villagers[0].path)-1]; end != [2]int{36, 32} {
		t.Errorf("the walk home ends at %v, want the door at 36,32", end)
	}
	w.villagers = w.villagers[:2]
	w.villagers[1].Home, w.villagers[1].X, w.villagers[1].Y = 1, 20, 20
	if !w.goHome(1, 2) || !w.isHomeWalk(1) {
		t.Error("the walk to the other half of the door does not count as the walk home")
	}
	if err := w.SetRule("layout", 0); err != nil {
		t.Fatal(err)
	}
	if !atStore(30, 29) || len(w.pathTo(29, 30, 32, 30)) != 3 {
		t.Error("layout 0: the store must be open on every side and walkable, as before")
	}
}

func TestLayoutMakesRoomForASite(t *testing.T) {
	w := meadow(t)
	w.villagers = w.villagers[:2] // the second one is on the spot, on the way north through it
	v := &w.villagers[1]
	v.X, v.Y = 38, 31
	v.path = w.pathTo(38, 31, 38, 25)
	if !propose(w, "house,38,30") {
		t.Fatalf("refused: %s", w.proposeRefusal)
	}
	if cut := w.CutOff(); cut != "" {
		t.Fatal(cut)
	}
	if abs(v.X-38)+abs(v.Y-31) > 3 {
		t.Errorf("stepped aside to %d,%d, want a square right beside the spot", v.X, v.Y)
	}
	for n := 0; len(v.path) > 0; n++ {
		if w.walk(1); w.CutOff() != "" || n > 20 { // a walk that never ends fails too
			t.Fatalf("on the way after %d ticks: %d,%d %s", n, v.X, v.Y, w.CutOff())
		}
	}
	if v.X != 38 || v.Y != 25 {
		t.Errorf("arrived at %d,%d, want 38,25 as planned", v.X, v.Y)
	}
}

func TestLayoutRuleSwitchedOnWhileSomeoneIsInside(t *testing.T) {
	w := meadow(t)
	w.villagers[0].X, w.villagers[0].Y = 31, 31
	if w.Tick(); w.CutOff() != "" {
		t.Error(w.CutOff())
	}
}

func TestLayoutRefusesToCutOff(t *testing.T) {
	w := meadow(t)
	for y := 0; y < MapSize; y++ { // water from top to bottom with a gap of two squares
		if y != 30 && y != 31 {
			w.tiles[y*MapSize+40], w.tiles[y*MapSize+41] = Water, Water
		}
	}
	if !w.cutsOff("house", 40, 30) {
		t.Error("a house may fill the only gap")
	}
	if !w.cutsOff("house", 30, 32) {
		t.Error("a house may stand on the store's door")
	}
	if w.cutsOff("house", 36, 30) {
		t.Error("a house on open grass is refused")
	}
	for _, y := range []int{30, 31} { // now nobody gets to the other side
		w.tiles[y*MapSize+40] = Water
	}
	w.buildings[0].X = 36
	if propose(w, "house,44,30") {
		t.Error("a house may open where nobody can walk")
	}
	if !strings.Contains(w.proposeRefusal, "cut") {
		t.Errorf("refused with %q", w.proposeRefusal)
	}
	if x, _ := w.firstBuildTile("house"); x < 0 || x > 40 {
		t.Errorf("the chosen spot has x %d, want one on this side of the water", x)
	}
	if err := w.SetRule("layout", 0); err != nil {
		t.Fatal(err)
	}
	if !propose(w, "house,44,30") {
		t.Errorf("layout 0 refuses a spot it took before: %s", w.proposeRefusal)
	}
}

func TestLayoutPathsFormAndFade(t *testing.T) {
	w := meadow(t)
	v := &w.villagers[0]
	there := func(x0, x1 int) (took int) {
		v.X, v.Y, v.stride = x0, 10, 0
		for v.path = w.pathTo(x0, 10, x1, 10); len(v.path) > 0; took++ {
			if w.walk(0); took > 100 {
				t.Fatal("the walk never ends")
			}
		}
		return took
	}
	if n := there(10, 34); n != 24 {
		t.Fatalf("24 squares of grass took %d ticks, want 24", n)
	}
	steps, speed := w.Rule("path_steps"), w.Rule("path_speed")
	for i := 2; i < steps; i++ {
		there(10, 34)
	}
	if w.isPath(10*MapSize + 20) {
		t.Errorf("a path after %d steps, want %d", steps-1, steps)
	}
	if there(10, 34); !w.isPath(10*MapSize + 20) {
		t.Fatalf("no path after %d steps", steps)
	}
	if n, want := there(10, 34), (24*100+speed-1)/speed; n != want {
		t.Errorf("24 squares of path took %d ticks, want %d", n, want)
	}
	// one row off the path it is worth two squares more to walk on it
	if p := w.pathTo(10, 11, 34, 11); len(p) != 26 {
		t.Errorf("%d steps beside a path, want 26 over it", len(p))
	}
	for i := 0; i < 10*steps; i++ {
		there(10, 34)
	}
	days := 0
	for ; w.isPath(10*MapSize + 20); days++ {
		w.fadePaths()
	}
	if days < 3 || days > 20 {
		t.Errorf("a busy path is gone %d days after its last step, want it to fade slowly", days)
	}
	for ; len(w.wear) > 0 && days < 50; days++ {
		w.fadePaths()
	}
	if len(w.wear) > 0 {
		t.Errorf("%d squares still worn after %d days", len(w.wear), days)
	}
	w.wear = map[int]int{5: steps}
	w.tick = DayTicks - 1
	if w.Tick(); w.wear[5] >= steps {
		t.Error("the day's turn does not fade the paths")
	}
}

func TestLayoutChoosesTheSpot(t *testing.T) {
	w := meadow(t)
	for y := 26; y < 36; y += 2 {
		addBush(w, 48, y)
	}
	x, y := w.firstBuildTile("house")
	if x < 32 || x > 46 || y < 24 || y > 36 {
		t.Errorf("the house goes to %d,%d, want it between the store at 30,30 and the bushes at 48", x, y)
	}
	if !propose(w, fmt.Sprintf("house,%d,%d", x, y)) || !strings.Contains(w.buildings[1].Why, "store") || !strings.Contains(w.buildings[1].Why, "work") {
		t.Errorf("reason %q (refusal %q), want the way to the store and to work", w.buildings[1].Why, w.proposeRefusal)
	}
	w.buildings = w.buildings[:1]

	// a path right where the house would go stays free
	w.wear = map[int]int{}
	for ty := 0; ty < MapSize; ty++ {
		w.wear[ty*MapSize+x] = w.Rule("path_steps")
	}
	if px, py := w.firstBuildTile("house"); px <= x && px+1 >= x {
		t.Errorf("the house goes to %d,%d on the path at x %d", px, py, x)
	}
	w.wear = map[int]int{}

	x, y = w.firstBuildTile("storehouse")
	if x < 36 {
		t.Errorf("the second store goes to %d,%d, want it near the bushes at 48", x, y)
	}
	if !propose(w, fmt.Sprintf("storehouse,%d,%d", x, y)) || w.buildings[1].Why == "" {
		t.Errorf("no reason for the store (refusal %q)", w.proposeRefusal)
	}
	w.buildings = w.buildings[:1]

	w.tiles[30*MapSize+20] = Water
	if x, y := w.firstBuildTile("fishing_hut"); x > 24 {
		t.Errorf("the hut goes to %d,%d, want it by the water at 20,30", x, y)
	}
	w.village.Wood = 0
	if x, _ := w.firstBuildTile("house"); x >= 0 {
		t.Error("a spot without the material for it")
	}
}

// oldDoc is doc as a build without the layout rules wrote it.
func oldDoc(doc SaveDoc) SaveDoc {
	doc.Rules = slices.DeleteFunc(slices.Clone(doc.Rules), func(r SaveRule) bool {
		return r.Name == "layout" || strings.HasPrefix(r.Name, "path_")
	})
	return doc
}

func TestLayoutOldSavesUnchanged(t *testing.T) {
	w := NewWorld(1)
	if err := w.Rules().setPlain("layout", 0); err != nil { // as if the rule had never been there
		t.Fatal(err)
	}
	w.SetBrain(always("builder"))
	ticks(w, 200)
	w.godLog = append(w.godLog, SaveGod{Tick: w.tick, Action: "reset_rules"}) // an old build's reset knew no layout
	ticks(w, 200)
	doc := oldDoc(w.Snapshot())
	if b, _ := json.Marshal(doc); strings.Contains(string(b), "wear") || strings.Contains(string(b), "stride") {
		t.Error("a world without the layout saves something new")
	}
	old, err := LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	if old.Rule("layout") != 0 {
		t.Fatal("a world saved without the rule loads with it on")
	}
	if r := ReplaySave(doc); !r.OK {
		t.Errorf("the old save does not replay: tick %d %v", r.DifferTick, r.Err)
	}
	old.SetBrain(always("builder"))
	ticks(old, 200)
	ticks(w, 200)
	if old.StateHash() != w.StateHash() {
		t.Error("the loaded world went another way")
	}
	if r := ReplaySave(old.Snapshot()); !r.OK {
		t.Errorf("saved again it does not replay: tick %d %v", r.DifferTick, r.Err)
	}

	quiet := NewWorld(1)
	quiet.Rules().setPlain("layout", 0)
	quiet.SetBrain(always("builder"))
	ticks(quiet, 5)
	for i, doc := 0, oldDoc(quiet.Snapshot()); i < 2; i++ {
		l, err := LoadSave(doc)
		if err != nil || l.AdminTouched() {
			t.Fatalf("load %d marks an old world as touched by an admin (%v)", i+1, err)
		}
		doc = l.Snapshot()
	}
}

func TestLayoutInTheStateHash(t *testing.T) {
	w := meadow(t)
	seen := map[uint64]string{}
	check := func(what string) {
		if h := w.StateHash(); seen[h] != "" {
			t.Errorf("%s: same state hash as %s", what, seen[h])
		} else {
			seen[h] = what
		}
	}
	check("the start")
	w.wear = map[int]int{7: 1}
	check("a worn square")
	w.villagers[0].stride = 20
	check("a part of a step")
	w.buildings[0].Why = "because"
	check("a reason")
	for _, r := range []string{"path_speed", "path_steps", "path_fade"} {
		if err := w.SetRule(r, w.Rule(r)+1); err != nil {
			t.Fatal(err)
		}
		check(r)
	}
	if err := w.SetRule("layout", 0); err != nil {
		t.Fatal(err)
	}
	check("layout 0")
}

// Under the rule a second store goes up at once, because it saves the most
// walking; the later ones wait until everybody has a home.
func TestLayoutStoresAndHomes(t *testing.T) {
	w := NewWorld(1)
	w.rules.Set("years", 0)         // no winter to store food for
	w.rules.Set("harvest_food", 10) // food is no reason to build now
	want := func(what, when string) {
		t.Helper()
		if got := w.lacks(); got != what {
			t.Errorf("%s the village lacks %q, want %q", when, got, what)
		}
	}
	want("storehouse", "with one store and no homes")
	w.buildings = append(w.buildings, Building{Kind: "storehouse", Done: true})
	want("house", "with two stores and no homes")
	w.villagers = append(w.villagers, w.villagers[:4]...) // 24 people
	want("house", "with two stores for 24 people and no homes")
	for i := range w.villagers {
		if i%4 == 0 {
			w.buildings = append(w.buildings, Building{Kind: "house", Done: true})
		}
		w.villagers[i].Home = len(w.buildings) - 1
	}
	w.buildings = append(w.buildings, Building{Kind: "house", Done: true}) // and a free one
	want("storehouse", "with two stores and homes for 24 people")
	w.villagers = w.villagers[:20]
	want("", "with two stores and homes for 20 people")
}

// A village without room for a building finds that out before it plans the ways
// to every field and bush, or each builder does that on every tick.
func TestNoRoomIsFoundOutFirst(t *testing.T) {
	w := NewWorld(1)
	w.village.Wood, w.village.Stone = 100, 100
	if x, _ := w.firstBuildTile("storehouse"); x < 0 {
		t.Fatal("a new village has no room")
	}
	for i, tile := range w.tiles { // a stump on every free square
		if tile == Grass && !w.isBush(i) && !w.isField(i) {
			w.stumpAt[i] = 1 << 30
		}
	}
	if n := testing.AllocsPerRun(3, func() {
		if x, _ := w.firstBuildTile("storehouse"); x >= 0 {
			t.Fatal("there is room among the stumps")
		}
	}); n > 5 {
		t.Errorf("no room, and yet %.0f pieces of memory for searches", n)
	}
}

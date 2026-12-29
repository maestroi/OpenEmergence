package sim

// town_test.go — goal-7 M1 (GOAL.md "Quarry pit", PLAN M1): the quarry pit
// costs wood alone ({12 wood, 0 stone, 16 work, 2x2}) and the wooden camp
// allows it; lacks() names it when the town rule is on, no pit stands or
// opens, and the stone in the reachable loose rocks is below pit_at (a map
// without any rock counts as 0); a quarrier works at a rock as before and at
// the pit's door only when findRock finds none; every pit_work ticks at the
// door give 1 stone (Building.Dug, saved); rate() judges a pit like a farm
// plot; and with town 0 nobody wants a pit.

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// pitIndex returns the index of the world's finished quarry pit, -1 when none.
func pitIndex(w *World) int {
	for i, b := range w.buildings {
		if b.Kind == "quarry_pit" && b.Done {
			return i
		}
	}
	return -1
}

// feedFields gives the world enough field that lacks() gets past its first
// farm_plot case — the pit case stands right after it.
func feedFields(w *World) {
	for n := 0; n < 80; n++ {
		w.field = append(w.field, FieldTile{X: 1 + n%60, Y: 1 + n/60})
	}
}

// buildPitFromWood opens a quarry_pit site with wood 12 and stone 0 in store
// and builds it from that wood alone; it returns the finished pit's index.
func buildPitFromWood(t *testing.T, w *World) int {
	t.Helper()
	w.village.Wood, w.village.Stone = 12, 0
	x, y := w.firstBuildTile("quarry_pit")
	if x < 0 {
		t.Fatal("no quarry_pit tile offered with wood alone")
	}
	if !w.execute(0, Decision{Action: "propose", Target: fmt.Sprintf("quarry_pit,%d,%d", x, y), Source: "test"}) {
		t.Fatalf("propose quarry_pit at %d,%d refused: %s", x, y, w.proposeRefusal)
	}
	sites := w.openSites()
	if len(sites) != 1 {
		t.Fatalf("want 1 open site, got %d", len(sites))
	}
	if b := &w.buildings[sites[0]]; b.WoodNeed != 12 || b.StoneNeed != 0 {
		t.Fatalf("site needs wood %d stone %d, want 12 and 0 (GOAL: costs only wood)", b.WoodNeed, b.StoneNeed)
	}
	if a := adjTile(w, w.buildings[sites[0]].Y*w.size+w.buildings[sites[0]].X); a >= 0 {
		stand(w, a)
	} else {
		t.Fatal("no passable tile beside the pit site")
	}
	v := &w.villagers[0]
	v.CarryWood = 12
	if !decide(w, "deliver") {
		t.Fatal("deliver to the pit site was refused")
	}
	for k := 0; k < 16; k++ {
		if !decide(w, "build") {
			t.Fatalf("build %d: refused", k+1)
		}
	}
	pi := pitIndex(w)
	if pi < 0 {
		t.Fatal("the pit site did not finish")
	}
	return pi
}

func TestTownPit(t *testing.T) {
	// --- the spec (GOAL "Quarry pit": 2x2, wood only) and the camp's wish ---
	wood, stone, work, ok := BuildingSpec("quarry_pit")
	if !ok || wood != 12 || stone != 0 || work != 16 {
		t.Fatalf("quarry_pit spec %d/%d/%d (ok %v), want 12/0/16", wood, stone, work, ok)
	}
	if fw, fh, ok := BuildingSpan("quarry_pit"); !ok || fw != 2 || fh != 2 {
		t.Fatalf("quarry_pit footprint %dx%d (ok %v), want 2x2", fw, fh, ok)
	}

	// --- a world without rocks: the village wants a pit and builds it from wood alone ---
	w := NewWorld(1)
	w.Rules().Set("town", 1)
	w.Rules().Set("land", 0)       // a pit on plain ground
	w.Rules().Set("care", 0)       // and long lives
	w.Rules().Set("real_names", 0) // and old seed names
	w.Rules().Set("go_home", 0)    // and from before go_home
	w.Rules().Set("life_days", 120)
	w.Rules().Set("child_days", 12)
	w.rockAt = map[int]int{} // a map without any rock counts as 0 stone
	feedFields(w)
	if !w.wantsPit() {
		t.Fatal("a rockless world with town 1 wants no pit — 0 stone in reach is below pit_at")
	}
	if got := w.lacks(); got != "quarry_pit" {
		t.Fatalf("lacks() %q, want quarry_pit", got)
	}
	if !w.allowed("quarry_pit") {
		t.Fatal("the wooden camp does not allow a quarry_pit")
	}
	pi := buildPitFromWood(t, w)
	if w.Name(pi) != "quarry pit" {
		t.Fatalf("Name %q, want \"quarry pit\"", w.Name(pi))
	}
	if got := w.Gives(pi); got != "Stone, every 10 ticks." {
		t.Fatalf("Gives %q, want \"Stone, every 10 ticks.\"", got)
	}

	// --- the quarrier works at the pit's door: every pit_work ticks 1 stone ---
	b := &w.buildings[pi]
	v := stand(w, (b.Y+2)*w.size+b.X) // the door tile
	v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 0, 0, 0, 0
	for k := 0; k < 9; k++ {
		if !decide(w, "quarry") {
			t.Fatalf("pit quarry %d: refused", k+1)
		}
	}
	if v.CarryStone != 0 || b.Dug != 9 {
		t.Fatalf("after 9 pit ticks carry %d dug %d, want 0 and 9", v.CarryStone, b.Dug)
	}
	if !decide(w, "quarry") {
		t.Fatal("the 10th pit tick was refused")
	}
	if v.CarryStone != 1 || b.Dug != 0 {
		t.Fatalf("10 pit ticks: carry %d dug %d, want 1 and 0 (pit_work 10)", v.CarryStone, b.Dug)
	}
	for k := 0; k < 3; k++ {
		if !decide(w, "quarry") {
			t.Fatalf("pit quarry %d: refused", k+1)
		}
	}
	if b.Dug != 3 {
		t.Fatalf("dug %d after 3 more ticks, want 3", b.Dug)
	}

	// --- Dug rides the save, omitempty leaves it out at 0 ---
	doc := w.Snapshot()
	found := false
	for _, sb := range doc.Buildings {
		if sb.Kind == "quarry_pit" {
			found = sb.Dug == 3
			if !found {
				t.Fatalf("save carries dug %d, want 3", sb.Dug)
			}
		}
	}
	if !found {
		t.Fatal("the save has no quarry_pit")
	}
	out, _ := json.Marshal(SaveBuilding{Kind: "house", X: 1, Y: 1, Done: true})
	if strings.Contains(string(out), "dug") {
		t.Fatalf("dug is not omitempty: %s", out)
	}

	// --- the stone reaches the store ---
	v.CarryStone = 1
	stand(w, (w.buildings[0].Y+2)*w.size+w.buildings[0].X) // the storehouse's door
	if !decide(w, "deposit") {
		t.Fatal("deposit beside the storehouse was refused")
	}
	if got := w.VillageStock().Stone; got != 1 {
		t.Fatalf("stock stone %d after the deposit, want 1", got)
	}

	// --- a world with 5 stone left: loose rocks go first ---
	w2 := NewWorld(1)
	w2.Rules().Set("town", 1)
	land := w2.lands()
	anchor := land[w2.buildings[0].Y*w2.size+w2.buildings[0].X]
	rock := -1
	for t, n := range w2.rockAt {
		if n > 0 && land[t] == anchor {
			rock = t
			break
		}
	}
	if rock < 0 {
		t.Fatal("seed 1 has no rock on the storehouse's land")
	}
	w2.rockAt = map[int]int{rock: 5}
	if !w2.wantsPit() {
		t.Fatal("5 stone in reach is below pit_at 20 — the village wants a pit")
	}
	pi2 := buildPitFromWood(t, w2)
	// a quarrier with a rock to reach walks to the rock, not the pit's door
	far := -1
	for i := range w2.tiles {
		x, y := i%w2.size, i/w2.size
		if i != rock && w2.passable(x, y) && w2.adjacentRock(i) < 0 &&
			abs(x-rock%w2.size)+abs(y-rock/w2.size) > 3 {
			far = i
			break
		}
	}
	if far < 0 {
		t.Fatal("no standing tile away from the rock")
	}
	v2 := stand(w2, far)
	v2.Carry, v2.CarryWood, v2.CarryStone, v2.CarryFish = 0, 0, 0, 0
	if act := w2.cut(0, false, 5); act != "" {
		t.Fatalf("cut acted %q before walking to the rock", act)
	}
	if len(v2.path) == 0 {
		t.Fatal("cut with a rock to reach started no walk")
	}
	last := v2.path[len(v2.path)-1]
	if w2.adjacentRock(last[1]*w2.size+last[0]) != rock {
		t.Fatalf("cut walked to %d,%d, not beside the rock at %d,%d", last[0], last[1], rock%w2.size, rock/w2.size)
	}
	// beside the rock: quarry drains the rock, the pit stays undug
	rs := -1
	for _, d := range dirs {
		x, y := rock%w2.size+d[0], rock/w2.size+d[1]
		if x >= 0 && y >= 0 && x < w2.size && y < w2.size && w2.passable(x, y) {
			rs = y*w2.size + x
			break
		}
	}
	if rs < 0 {
		t.Fatal("the rock has no passable tile beside it")
	}
	stand(w2, rs)
	for k := 0; k < 6; k++ {
		if !decide(w2, "quarry") {
			t.Fatalf("rock quarry %d: refused", k+1)
		}
	}
	if v := &w2.villagers[0]; v.CarryStone != 1 || w2.rockAt[rock] != 4 {
		t.Fatalf("6 rock ticks: carry %d rock holds %d, want 1 and 4 (loose rocks first)", v.CarryStone, w2.rockAt[rock])
	}
	if w2.buildings[pi2].Dug != 0 {
		t.Fatalf("the pit banked %d digs while a rock stood, want 0", w2.buildings[pi2].Dug)
	}

	// --- no rock at all: the quarrier walks to the pit's door ---
	w3 := NewWorld(1)
	w3.Rules().Set("town", 1)
	w3.rockAt = map[int]int{}
	pi3 := buildPitFromWood(t, w3)
	b3 := w3.buildings[pi3]
	door := (b3.Y+2)*w3.size + b3.X
	far3 := -1
	for i := range w3.tiles {
		x, y := i%w3.size, i/w3.size
		if i != door && w3.passable(x, y) && abs(x-door%w3.size)+abs(y-door/w3.size) > 5 {
			far3 = i
			break
		}
	}
	if far3 < 0 {
		t.Fatal("no standing tile away from the door")
	}
	v3 := stand(w3, far3)
	v3.Carry, v3.CarryWood, v3.CarryStone, v3.CarryFish = 0, 0, 0, 0
	if act := w3.cut(0, false, 5); act != "" {
		t.Fatalf("cut acted %q before walking to the door", act)
	}
	if len(v3.path) == 0 {
		t.Fatal("cut with no rock to reach started no walk to the pit's door")
	}
	last3 := v3.path[len(v3.path)-1]
	if !b3.atDoor(last3[0], last3[1]) {
		t.Fatalf("cut walked to %d,%d, not the pit's door", last3[0], last3[1])
	}

	// --- with town 0 nobody wants a pit ---
	w4 := NewWorld(1)
	w4.Rules().Set("town", 0)
	w4.rockAt = map[int]int{}
	feedFields(w4)
	if w4.wantsPit() {
		t.Fatal("town 0: the village wants a pit")
	}
	if got := w4.lacks(); got == "quarry_pit" {
		t.Fatal("town 0: lacks() names a quarry_pit")
	}
	w4.Rules().Set("town", 1)
	w4.village.Wood = 12
	x4, y4 := w4.firstBuildTile("quarry_pit")
	if x4 < 0 {
		t.Fatal("no quarry_pit tile offered with town 1")
	}
	w4.Rules().Set("town", 0)
	if r := w4.proposeReason("quarry_pit", x4, y4); r == "" {
		t.Fatal("town 0: a quarry_pit proposal was accepted")
	}
}

// townHamlet is hamlet with n people — more than the 20 a new world holds, so
// the rest are appended with a house for every five of them, as hamlet does.
func townHamlet(t *testing.T, n, stage int) *World {
	t.Helper()
	w := hamlet(t, 20, stage)
	for len(w.villagers) < n {
		i := len(w.villagers)
		if i%5 == 0 {
			w.buildings = append(w.buildings, Building{Kind: "house", X: 20 + 4*(i/5), Y: 24, Done: true, Work: 12})
		}
		w.villagers = append(w.villagers, Villager{ID: i, Name: fmt.Sprintf("v%d", i), Health: 100, X: 30, Y: 32, Home: len(w.buildings) - 1, Hunger: 0, Energy: 100})
	}
	// the appended villagers ride the relations square too (M3: a tick over
	// this world hashes it, StateHash walks every pair)
	if len(w.relations) < n {
		sq := make([][]int, n)
		for i := range sq {
			sq[i] = make([]int, n)
			if i < len(w.relations) {
				copy(sq[i], w.relations[i])
			}
		}
		w.relations = sq
	}
	return w
}

// TestTownStage — goal-7 M2 (GOAL.md "Town"/"Workshop", PLAN M2): the third
// stage entry (town: 45 people, food 40 tenths, 100 wood, 60 stone, one
// workshop wanted), the workshop spec {20 wood, 10 stone, 30 work, 2x2}, the
// last stage a village can reach (2 without townOn(), so Stage() shows nothing
// missing there and nobody moves on), and wished() never naming a workshop
// without townOn(). A prepared stone village names what is missing, becomes a
// town when it has everything, then wants and builds exactly one workshop; a
// wooden camp that has everything becomes a stone village first.
func TestTownStage(t *testing.T) {
	// --- the spec (GOAL "Workshop": 2x2 with a door) and the cost ---
	wood, stone, work, ok := BuildingSpec("workshop")
	if !ok || wood != 20 || stone != 10 || work != 30 {
		t.Fatalf("workshop spec %d/%d/%d (ok %v), want 20/10/30", wood, stone, work, ok)
	}
	if fw, fh, ok := BuildingSpan("workshop"); !ok || fw != 2 || fh != 2 {
		t.Fatalf("workshop footprint %dx%d (ok %v), want 2x2", fw, fh, ok)
	}

	// --- a prepared stone village names what is missing for the town ---
	w := townHamlet(t, 45, 1)
	w.Rules().Set("town", 1)
	name, next, missing := w.Stage()
	if name != "stone village" || next != "town" || len(missing) != 1 || !strings.Contains(missing[0], "food") {
		t.Fatalf("stage %q on its way to %q, missing %q, want the food line only", name, next, missing)
	}
	w.village.Food = 600 // 4.6 days for 45 people at eat_relief 50
	if _, _, missing := w.Stage(); len(missing) != 0 {
		t.Fatalf("everything is there, but it still misses %q", missing)
	}

	// --- it becomes a town, and the feed tells of it by itself ---
	w.grow()
	if w.stage != 2 {
		t.Fatalf("stage %d after everything is there, want 2 (town)", w.stage)
	}
	if !said(w, "town") {
		t.Fatal("the feed does not tell of the town")
	}
	if name, next, _ := w.Stage(); name != "town" || next != "" {
		t.Fatalf("the town %q is on its way to %q — the town is the last stage a village can reach", name, next)
	}

	// --- it wants and builds exactly one workshop ---
	if got := w.wished(); got != "workshop" {
		t.Fatalf("wished() %q, want workshop", got)
	}
	if !w.allowed("workshop") {
		t.Fatal("a town does not allow a workshop")
	}
	x, y := w.firstBuildTile("workshop")
	if x < 0 {
		t.Fatal("no workshop tile offered in the meadow")
	}
	if !w.execute(0, Decision{Action: "propose", Target: fmt.Sprintf("workshop,%d,%d", x, y), Source: "test"}) {
		t.Fatalf("propose workshop at %d,%d refused: %s", x, y, w.proposeRefusal)
	}
	sites := w.openSites()
	if len(sites) != 1 {
		t.Fatalf("want 1 open site, got %d", len(sites))
	}
	if b := &w.buildings[sites[0]]; b.WoodNeed != 20 || b.StoneNeed != 10 {
		t.Fatalf("site needs wood %d stone %d, want 20 and 10", b.WoodNeed, b.StoneNeed)
	}
	if a := adjTile(w, w.buildings[sites[0]].Y*w.size+w.buildings[sites[0]].X); a >= 0 {
		stand(w, a)
	} else {
		t.Fatal("no passable tile beside the workshop site")
	}
	v := &w.villagers[0]
	v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 0, 20, 10, 0
	if !decide(w, "deliver") {
		t.Fatal("deliver to the workshop site was refused")
	}
	for k := 0; k < 30; k++ {
		if !decide(w, "build") {
			t.Fatalf("build %d: refused", k+1)
		}
	}
	n := 0
	for _, b := range w.buildings {
		if b.Kind == "workshop" && b.Done {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d workshops stand, want exactly 1", n)
	}
	if got := w.wished(); got != "" {
		t.Fatalf("wished() %q after the one workshop, want \"\"", got)
	}

	// --- with town 0 it stays a stone village, and wished() never names
	// a workshop without townOn() ---
	w2 := townHamlet(t, 45, 1) // town defaults to 0
	if name, next, missing := w2.Stage(); name != "stone village" || next != "" || len(missing) != 0 {
		t.Fatalf("town 0: stage %q shows %q missing %q, want no next and nothing missing", name, next, missing)
	}
	w2.grow()
	if w2.stage != 1 {
		t.Fatalf("town 0: stage %d, want the stone village to stay", w2.stage)
	}
	w2.stage = 2 // an artificial state the guard must cover
	if got := w2.wished(); got == "workshop" {
		t.Fatal("town 0: wished() names a workshop")
	}

	// --- a wooden camp that has everything becomes a stone village first ---
	w3 := townHamlet(t, 50, 0)
	w3.Rules().Set("town", 1)
	w3.village.Food = 600
	if _, next, missing := w3.Stage(); next != "stone village" || len(missing) != 0 {
		t.Fatalf("the camp is on its way to %q, missing %q, want the stone village with nothing missing", next, missing)
	}
	w3.grow()
	if w3.stage != 1 {
		t.Fatalf("stage %d after the camp has everything, want 1 (a stone village first)", w3.stage)
	}
}

// --- goal-7 M3 (GOAL "Tools"/"The new job", PLAN M3): the store's tools, the
// toolmaker job and toolsWanted() ---

// toolTown is a town (stage 2, the town rule on) of 45 people with one
// finished workshop, food for days and fields enough for lacks() to get past
// its farm_plot case.
func toolTown(t *testing.T) *World {
	t.Helper()
	w := townHamlet(t, 45, 2)
	w.Rules().Set("town", 1)
	w.village.Food = 600
	feedFields(w)
	x, y := w.firstBuildTile("workshop")
	if x < 0 {
		t.Fatal("no workshop tile offered")
	}
	if !w.execute(0, Decision{Action: "propose", Target: fmt.Sprintf("workshop,%d,%d", x, y), Source: "test"}) {
		t.Fatalf("propose workshop refused: %s", w.proposeRefusal)
	}
	sites := w.openSites()
	if len(sites) != 1 {
		t.Fatalf("want 1 open site, got %d", len(sites))
	}
	if a := adjTile(w, w.buildings[sites[0]].Y*w.size+w.buildings[sites[0]].X); a >= 0 {
		stand(w, a)
	} else {
		t.Fatal("no passable tile beside the workshop site")
	}
	v := &w.villagers[0]
	v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 0, 20, 10, 0
	if !decide(w, "deliver") {
		t.Fatal("deliver to the workshop site was refused")
	}
	for k := 0; k < 30; k++ {
		if !decide(w, "build") {
			t.Fatalf("build %d: refused", k+1)
		}
	}
	bi, ok := w.workshop()
	if !ok {
		t.Fatal("the workshop did not finish")
	}
	b := &w.buildings[bi]
	if !b.atDoor(b.X, b.Y+2) {
		t.Fatal("the workshop's door is not in front of it")
	}
	return w
}

func TestTownToolmaker(t *testing.T) {
	// --- the rules carry the first values (PLAN "Where things go") ---
	w := toolTown(t)
	if w.Rule("tool_wood") != 2 || w.Rule("tool_stone") != 1 || w.Rule("tool_work") != 12 {
		t.Fatalf("tool rules %d/%d/%d, want 2/1/12", w.Rule("tool_wood"), w.Rule("tool_stone"), w.Rule("tool_work"))
	}
	if !slices.Contains(ShiftJobs, "toolmaker") || !slices.Contains(JobNames, "toolmaker") {
		t.Fatal("toolmaker is not in ShiftJobs and JobNames")
	}

	// --- tools are wanted in the town: none in store, no shortness, the
	// materials left after what lacks() names cover one tool ---
	if !w.toolsWanted() {
		t.Fatal("the town with 45 adults, food and materials wants no tools")
	}
	if got := w.lacks(); got != "quarry_pit" {
		t.Fatalf("lacks() %q, want quarry_pit (the meadow holds no rock)", got)
	}

	// --- the job is on offer: in the morning's options and an answer lands ---
	if !slices.Contains(w.slotOptions("morning"), "toolmaker") {
		t.Fatal("toolmaker is not among the morning options in the town")
	}
	if got := w.slotOptions("evening"); !slices.Contains(got, "company") || slices.Contains(got, "toolmaker") {
		t.Fatalf("the evening options changed: %q", got)
	}
	v := &w.villagers[0]
	v.shift.Slot, v.shift.Need, v.shift.Do = "morning", true, ""
	if ev := w.applyChoice(0, Choice{Do: "toolmaker", Why: "test", Source: "stub"}); len(ev) != 1 {
		t.Fatal("the toolmaker answer was dropped")
	}
	if v.Job != "toolmaker" || v.shift.Do != "toolmaker" {
		t.Fatalf("job %q do %q, want toolmaker", v.Job, v.shift.Do)
	}
	if !w.choiceView(0).ToolsWanted {
		t.Fatal("the view does not tell tools are wanted")
	}

	// --- the toolmaker takes the materials at a store, as haulWork does ---
	sh := w.buildings[0] // the storehouse
	stand(w, (sh.Y+2)*w.size+sh.X)
	v.CarryWood, v.CarryStone = 0, 0
	if act := w.toolWork(0); act != "take" {
		t.Fatalf("toolWork at the store acted %q, want take", act)
	}
	if v.CarryWood != 2 || v.CarryStone != 1 || w.village.Wood != 98 || w.village.Stone != 99 {
		t.Fatalf("take: carry %d/%d, store %d/%d, want 2/1 and 98/99", v.CarryWood, v.CarryStone, w.village.Wood, w.village.Stone)
	}

	// --- walks to the workshop's door and works tool_work ticks: the tool
	// is in the store (Building.Dug again) ---
	bi, _ := w.workshop()
	b := &w.buildings[bi]
	stand(w, (b.Y+2)*w.size+b.X) // the door tile
	for k := 0; k < 11; k++ {
		if act := w.toolWork(0); act != "toolmake" {
			t.Fatalf("toolWork %d at the door acted %q, want toolmake", k+1, act)
		}
		if b.Dug != k+1 {
			t.Fatalf("dug %d after %d ticks, want %d", b.Dug, k+1, k+1)
		}
	}
	if act := w.toolWork(0); act != "toolmake" {
		t.Fatalf("the 12th tick acted %q, want toolmake", act)
	}
	if w.village.Tools != 1 || b.Dug != 0 || v.CarryWood != 0 || v.CarryStone != 0 {
		t.Fatalf("12 ticks: tools %d dug %d carry %d/%d, want 1/0/0/0", w.village.Tools, b.Dug, v.CarryWood, v.CarryStone)
	}
	// the work() dispatch carries the job
	w.villagers[0].shift.Do = "toolmaker"
	v.CarryWood, v.CarryStone = 0, 0
	stand(w, (sh.Y+2)*w.size+sh.X) // back at the storehouse's door
	if act, _ := w.work(0); act != "take" {
		t.Fatalf("work as toolmaker at the store acted %q, want take", act)
	}

	// --- the save carries the tools, omitempty leaves them out at 0 ---
	doc := w.Snapshot()
	if doc.Village.Tools != 1 {
		t.Fatalf("save carries %d tools, want 1", doc.Village.Tools)
	}
	out, _ := json.Marshal(Village{Food: 1})
	if strings.Contains(string(out), "tools") {
		t.Fatalf("tools is not omitempty: %s", out)
	}
	out, _ = json.Marshal(Village{Tools: 2})
	if !strings.Contains(string(out), `"tools":2`) {
		t.Fatalf("the save does not carry tools: %s", out)
	}
	// the metrics have them per day (one whole day, so DayStats has a row)
	for k := 0; k < DayTicks; k++ {
		w.Tick()
	}
	if rows := w.DayStats(); rows[len(rows)-1].Tools != 1 {
		t.Fatalf("the day row carries %d tools, want 1", rows[len(rows)-1].Tools)
	}

	// --- none while a site waits for wood or stone ---
	w2 := toolTown(t)
	x2, y2 := w2.firstBuildTile("house")
	if x2 < 0 {
		t.Fatal("no house tile offered")
	}
	if !w2.execute(0, Decision{Action: "propose", Target: fmt.Sprintf("house,%d,%d", x2, y2), Source: "test"}) {
		t.Fatalf("propose house refused: %s", w2.proposeRefusal)
	}
	w2.village.Wood, w2.village.Stone = 10, 4 // the site waits for exactly these
	if got := w2.lacks(); got != "" {
		t.Fatalf("lacks() %q with an open site, want \"\"", got)
	}
	if w2.toolsWanted() {
		t.Fatal("tools are wanted while a site waits for the store's wood and stone")
	}

	// --- none while a house is missing: lacks() names the house and its
	// cost eats the materials ---
	w3 := toolTown(t)
	w3.Rules().Set("years", 0)
	buildPitFromWood(t, w3) // the rocks are gone: no pit is wanted any more
	w3.buildings = slices.DeleteFunc(w3.buildings, func(b Building) bool { return b.Kind == "house" })
	for i := range w3.villagers {
		w3.villagers[i].Home = -1
	}
	w3.buildings = append(w3.buildings, Building{Kind: "storehouse", X: 44, Y: 30, Done: true, Work: 20})
	w3.village.Wood, w3.village.Stone = 11, 1
	if got := w3.lacks(); got != "house" {
		t.Fatalf("lacks() %q without a house, want house", got)
	}
	if w3.toolsWanted() {
		t.Fatal("tools are wanted while a house is missing")
	}

	// --- none with food for less than 2 days ---
	w4 := toolTown(t)
	w4.village.Food = 100 // 0.7 days for 45 people at eat_relief 50
	if !w4.short() {
		t.Fatal("food for 0.7 days is not short")
	}
	if w4.toolsWanted() {
		t.Fatal("tools are wanted with food for less than 2 days")
	}

	// --- with town 0 nothing is offered and nothing is wanted; with the
	// rule on but no workshop standing the job stays off too ---
	w5 := townHamlet(t, 45, 2)
	if w5.toolsWanted() || slices.Contains(w5.slotOptions("morning"), "toolmaker") {
		t.Fatal("town 0: tools are wanted or offered")
	}
	w5.villagers[0].shift.Need, w5.villagers[0].shift.Slot = true, "morning"
	if ev := w5.applyChoice(0, Choice{Do: "toolmaker", Source: "stub"}); len(ev) != 0 {
		t.Fatal("town 0: a toolmaker answer was accepted")
	}
	w6 := townHamlet(t, 45, 2)
	w6.Rules().Set("town", 1)
	w6.village.Food = 600
	if !w6.toolsWanted() {
		t.Fatal("the town without a workshop wants no tools (the materials are there)")
	}
	if slices.Contains(w6.slotOptions("morning"), "toolmaker") {
		t.Fatal("the toolmaker is on offer without a workshop")
	}
}

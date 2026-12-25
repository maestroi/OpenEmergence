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

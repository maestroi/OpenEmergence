package sim

import (
	"fmt"
	"testing"
)

// M4a (GOAL.md "Memory"): each villager remembers up to 20 events, the
// oldest dropped first — meals, meetings and speech, a bush found empty
// (with the tile), rain starting, food received, the last berries taken
// from a bush it walked to, a death it saw. The model gets the 8 newest
// memories plus every memory about the villagers next to it.

// memScript answers the scripted decisions in order, idle once spent.
type memScript struct {
	ds  []Decision
	idx int
}

func (s *memScript) Decide(v VillagerView) (Decision, error) {
	if s.idx >= len(s.ds) {
		return Decision{Action: "idle", Reason: "script done"}, nil
	}
	d := s.ds[s.idx]
	s.idx++
	return d, nil
}

// memTalkBrain talks (with a fixed line) whenever a villager is adjacent to
// another, else idles.
type memTalkBrain struct{}

func (memTalkBrain) Decide(v VillagerView) (Decision, error) {
	if v.AdjacentVillager >= 0 {
		return Decision{Action: "talk", Say: "hello there", Reason: "company"}, nil
	}
	return Decision{Action: "idle", Reason: "wait"}, nil
}

// memMiraGatherBrain gathers when Mira stands next to a bush with berries.
type memMiraGatherBrain struct{}

func (memMiraGatherBrain) Decide(v VillagerView) (Decision, error) {
	if v.Name == "Mira" && v.AdjacentBush {
		return Decision{Action: "gather", Reason: "picking"}, nil
	}
	return Decision{Action: "idle", Reason: "wait"}, nil
}

// loneBushTile finds a bush and a passable tile orthogonally adjacent to it
// with no other bush adjacent to the tile, so a gather from the tile can
// only take from that bush (-1 when the map has none — 20 bushes on 4096
// tiles always leave one).
func loneBushTile(w *World) (int, int, int) {
	for bi := range w.bushes {
		b := &w.bushes[bi]
		for _, d := range dirs {
			x, y := b.X+d[0], b.Y+d[1]
			if x < 0 || y < 0 || x >= MapSize || y >= MapSize || !w.passable(x, y) {
				continue
			}
			n := 0
			for _, d2 := range dirs {
				nx, ny := x+d2[0], y+d2[1]
				if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
					continue
				}
				if _, ok := w.bushAt[ny*MapSize+nx]; ok {
					n++
				}
			}
			if n == 1 {
				return bi, x, y
			}
		}
	}
	return -1, -1, -1
}

func hasMemory(ms []Memory, kind string) (Memory, bool) {
	for _, m := range ms {
		if m.Kind == kind {
			return m, true
		}
	}
	return Memory{}, false
}

// TestMemoryCap20OldestDroppedFirst: up to 20 events, the oldest dropped
// first (GOAL.md "Memory").
func TestMemoryCap20OldestDroppedFirst(t *testing.T) {
	w := NewWorld(1)
	for k := 1; k <= 25; k++ {
		w.remember(0, Memory{Tick: k, Kind: MemAte, Text: fmt.Sprintf("meal %d", k), BushX: -1, BushY: -1})
	}
	ms := w.Memories(0)
	if len(ms) != MemoryCap {
		t.Fatalf("memories must cap at %d: got %d", MemoryCap, len(ms))
	}
	if ms[0].Text != "meal 25" || ms[0].Tick != 25 {
		t.Errorf("newest memory must be first: got %+v", ms[0])
	}
	if ms[MemoryCap-1].Text != "meal 6" || ms[MemoryCap-1].Tick != 6 {
		t.Errorf("oldest kept must be meal 6 (meals 1-5 dropped): got %+v", ms[MemoryCap-1])
	}
}

// TestMemoryMeal: an applied eat is remembered (GOAL.md: "what it ate").
func TestMemoryMeal(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(&memScript{ds: []Decision{{Action: "eat", Reason: "hungry"}}})
	w.Tick()
	m, ok := hasMemory(w.Memories(0), MemAte)
	if !ok {
		t.Fatalf("eating must be remembered: %+v", w.Memories(0))
	}
	if m.Tick != 1 {
		t.Errorf("meal tick: want 1, got %d", m.Tick)
	}
}

// TestMemoryMeetingAndSpeech: a villager coming adjacent is a meeting for
// both, and talk remembers what they said (GOAL.md: "which villager it met
// and what they said").
func TestMemoryMeetingAndSpeech(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(memTalkBrain{})
	moveOthersFar(w, 0, 1) // strangers spawned next to v0 would meet and talk too
	v0, v1 := &w.villagers[0], &w.villagers[1]
	// v0 keeps its start; find a passable tile next to it for v1 to walk to.
	tx, ty := -1, -1
	for _, d := range dirs {
		x, y := v0.X+d[0], v0.Y+d[1]
		if x >= 0 && y >= 0 && x < MapSize && y < MapSize && w.passable(x, y) {
			tx, ty = x, y
			break
		}
	}
	if tx < 0 {
		t.Fatal("v0 start has no passable neighbour")
	}
	// v1 starts far away and walks one step onto (tx,ty): the adjacency is
	// new this tick, so both meet and both are asked.
	v1.X, v1.Y = 2, 2
	v1.path = [][2]int{{tx, ty}}
	w.Tick()
	met0, ok0 := hasMemory(w.Memories(0), MemMet)
	met1, ok1 := hasMemory(w.Memories(1), MemMet)
	if !ok0 || !ok1 {
		t.Fatalf("both must remember the meeting: v0 %+v / v1 %+v", w.Memories(0), w.Memories(1))
	}
	if met0.Other != v1.Name || met1.Other != v0.Name {
		t.Errorf("meeting must name the other villager: %+v / %+v", met0, met1)
	}
	talk0, ok2 := hasMemory(w.Memories(0), MemTalked)
	talk1, ok3 := hasMemory(w.Memories(1), MemTalked)
	if !ok2 || !ok3 {
		t.Fatalf("both must remember the speech: v0 %+v / v1 %+v", w.Memories(0), w.Memories(1))
	}
	for _, m := range []Memory{talk0, talk1} {
		if m.Other == "" || !contains(m.Text, "hello there") {
			t.Errorf("speech memory must carry the words and the speaker: %+v", m)
		}
	}
	if talk0.Other != v1.Name || talk1.Other != v0.Name {
		t.Errorf("speech memory must name the other villager: %+v / %+v", talk0, talk1)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// moveOthersFar places every villager except the kept IDs on tiles far from
// the central spawn window (and ≥2 tiles apart from each other), so the
// test's own adjacency is the only one — the 20-villager stock spawns
// strangers next to the test villagers otherwise.
func moveOthersFar(w *World, keep ...int) {
	far := [][2]int{{1, 1}, {1, 3}, {3, 1}, {1, 5}, {5, 1}, {3, 3}, {5, 3}, {3, 5}}
	kept := map[int]bool{}
	for _, i := range keep {
		kept[i] = true
	}
	k := 0
	for i := range w.villagers {
		if kept[i] {
			continue
		}
		w.villagers[i].X, w.villagers[i].Y = far[k%len(far)][0], far[k%len(far)][1]
		w.villagers[i].path = nil
		k++
	}
}

// TestMemoryEmptyBushWithTile: a bush found empty is remembered with its
// tile (GOAL.md: "a bush it found empty (with the tile)") — a gather that
// finds the adjacent bush empty records it.
func TestMemoryEmptyBushWithTile(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	bi, x, y := loneBushTile(w)
	if bi < 0 {
		t.Fatal("no lone bush tile on the map")
	}
	w.bushes[bi].Berries = 0
	w.villagers[0].X, w.villagers[0].Y = x, y
	w.SetBrain(&memScript{ds: []Decision{{Action: "gather", Reason: "picking"}}})
	w.Tick()
	m, ok := hasMemory(w.Memories(0), MemEmptyBush)
	if !ok {
		t.Fatalf("an empty bush must be remembered: %+v", w.Memories(0))
	}
	if m.BushX != w.bushes[bi].X || m.BushY != w.bushes[bi].Y {
		t.Errorf("empty-bush memory must carry the tile (%d,%d): got (%d,%d)",
			w.bushes[bi].X, w.bushes[bi].Y, m.BushX, m.BushY)
	}
}

// TestMemoryEmptyBushNotedOnArrival: walking onto a tile next to an empty
// bush also records it (the stub's "found empty" errand ends in a look).
func TestMemoryEmptyBushNotedOnArrival(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	bi, x, y := loneBushTile(w)
	if bi < 0 {
		t.Fatal("no lone bush tile on the map")
	}
	w.bushes[bi].Berries = 0
	// v0 keeps its spawn and walks one step (manual path) onto the lone
	// tile: arriving next to the empty bush records it.
	w.villagers[0].path = [][2]int{{x, y}}
	w.SetBrain(memTalkBrain{}) // idle-only decisions keep the walk going
	w.Tick()
	m, ok := hasMemory(w.Memories(0), MemEmptyBush)
	if !ok {
		t.Fatalf("arriving next to an empty bush must be remembered: %+v", w.Memories(0))
	}
	if m.BushX != w.bushes[bi].X || m.BushY != w.bushes[bi].Y {
		t.Errorf("empty-bush memory must carry the tile: got (%d,%d)", m.BushX, m.BushY)
	}
}

// TestMemoryRainStarting: rain starting is remembered by every living
// villager (GOAL.md: "rain starting").
func TestMemoryRainStarting(t *testing.T) {
	w := NewWorld(1)
	w.Rain()
	for i := range w.villagers {
		m, ok := hasMemory(w.Memories(i), MemRain)
		if !ok {
			t.Fatalf("villager %d must remember the rain: %+v", i, w.Memories(i))
		}
		if m.Kind != MemRain {
			t.Errorf("rain memory kind: %q", m.Kind)
		}
	}
}

// TestMemoryFoodReceivedHook: food received is remembered with its giver
// (GOAL.md: "someone giving it food"); the give action wires this in M4c.
func TestMemoryFoodReceivedHook(t *testing.T) {
	w := NewWorld(1)
	w.noteFoodReceived(0, "Tomas")
	m, ok := hasMemory(w.Memories(0), MemReceived)
	if !ok {
		t.Fatalf("received food must be remembered: %+v", w.Memories(0))
	}
	if m.Other != "Tomas" || !contains(m.Text, "Tomas") {
		t.Errorf("received memory must name the giver: %+v", m)
	}
}

// TestMemoryBerriesTakenFromWalkedBush: someone taking the last berries of
// a bush a villager was walking to is remembered with the tile (GOAL.md:
// "someone taking the last berries of a bush it was walking to").
func TestMemoryBerriesTakenFromWalkedBush(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	bi, x, y := loneBushTile(w)
	if bi < 0 {
		t.Fatal("no lone bush tile on the map")
	}
	w.bushes[bi].Berries = 1
	// Mira stands on the lone tile; Remy (v7) keeps his spawn and walks a
	// two-step path whose last step lands next to the bush — walking to
	// gather. This tick he takes only the first step, so his path is still
	// out when Mira takes the bush's last berry.
	w.villagers[0].X, w.villagers[0].Y = x, y
	stepA := [2]int{w.villagers[7].X, w.villagers[7].Y + 1}
	if stepA[1] >= MapSize {
		stepA[1]--
	}
	w.villagers[7].path = [][2]int{stepA, {x, y}}
	w.SetBrain(memMiraGatherBrain{})
	w.Tick() // Remy steps (path not spent); Mira gathers the last berry
	m, ok := hasMemory(w.Memories(7), MemBerriesTaken)
	if !ok {
		t.Fatalf("the walker must remember the taken berries: %+v", w.Memories(7))
	}
	if m.BushX != w.bushes[bi].X || m.BushY != w.bushes[bi].Y {
		t.Errorf("berries-taken memory must carry the bush tile: got (%d,%d)", m.BushX, m.BushY)
	}
}

// TestMemoryDeathSeen: a death seen up close is remembered (GOAL.md: "a
// death it saw").
func TestMemoryDeathSeen(t *testing.T) {
	w := NewWorld(1)
	d, s := &w.villagers[1], &w.villagers[0]
	d.X, d.Y = 10, 10
	d.Health, d.Hunger = 1, 95 // hunger above 90 drops health to 0: death this tick
	s.X, s.Y = 11, 10          // adjacent: it saw the death
	w.Tick()
	if !d.Dead {
		t.Fatal("setup: villager must die this tick")
	}
	m, ok := hasMemory(w.Memories(0), MemDeath)
	if !ok {
		t.Fatalf("the neighbour must remember the death: %+v", w.Memories(0))
	}
	if m.Other != d.Name {
		t.Errorf("death memory must name the dead: %+v", m)
	}
}

// TestMemoryModelViewEightNewestPlusAdjacent: the model gets the 8 newest
// memories plus every memory about the villagers next to it (GOAL.md
// "Memory").
func TestMemoryModelViewEightNewestPlusAdjacent(t *testing.T) {
	w := NewWorld(1)
	// An older memory about Tomas (added first), who stands next to Mira;
	// then 10 newer meals.
	w.remember(0, Memory{Tick: 1, Kind: MemMet, Text: "met Tomas", Other: "Tomas", BushX: -1, BushY: -1})
	for k := 2; k <= 11; k++ {
		w.remember(0, Memory{Tick: k, Kind: MemAte, Text: fmt.Sprintf("meal %d", k), BushX: -1, BushY: -1})
	}
	w.villagers[1].X = w.villagers[0].X + 1
	w.villagers[1].Y = w.villagers[0].Y
	got := w.view(0).Memories
	if len(got) != 9 {
		t.Fatalf("want 8 newest + 1 about the neighbour, got %d: %+v", len(got), got)
	}
	if got[0].Text != "meal 11" {
		t.Errorf("newest first: got %+v", got[0])
	}
	found := false
	for _, m := range got {
		if m.Text == "met Tomas" {
			found = true
		}
		if m.Text == "meal 3" || m.Text == "meal 2" {
			t.Errorf("memories outside the 8 newest and not about a neighbour must not be sent: %+v", got)
		}
	}
	if !found {
		t.Errorf("the memory about the adjacent villager must be sent: %+v", got)
	}
}

// Package sim holds the world: map, villagers, needs and the tick loop.
// Pure and deterministic; no network or file I/O.
package sim

import "math/rand"

const (
	MapSize  = 64
	DayTicks = 144 // 10 game minutes per tick (GOAL.md L23)
)

// Tile kinds.
const (
	Grass = iota
	Tree
	Water
)

// VillagerView is what a Brain sees of one villager.
type VillagerView struct {
	Name   string
	Hunger int
	Energy int
	Health int
	Carry  int
	Night  bool
}

// Decision is what a Brain answers.
type Decision struct{ Action, Target, Say, Reason string }

// Brain decides at events only; sim never calls it every tick.
type Brain interface {
	Decide(v VillagerView) (Decision, error)
}

type Villager struct {
	ID     int
	Name   string
	X, Y   int
	Hunger int
	Energy int
	Health int
	Carry  int
	Action string
}

// Event is one feed line: a villager's decision at a tick.
type Event struct {
	Tick     int
	Villager string
	Action   string
	Reason   string
}

type World struct {
	seed      int64
	tick      int
	tiles     []int
	villagers []Villager
	rng       *rand.Rand
	brain     Brain
	feed      []Event
}

var names = []string{"Mira", "Tomas", "Ana", "Kiran", "Bea", "Oskar", "Nila", "Remy", "Juno", "Pia"}

// NewWorld builds a seeded 64x64 map with 10 named villagers (GOAL.md L25:
// hunger 20, energy 80, health 100, 3 berries).
func NewWorld(seed int64) *World {
	rng := rand.New(rand.NewSource(seed))
	w := &World{seed: seed, rng: rng, tiles: make([]int, MapSize*MapSize)}
	for i := range w.tiles {
		switch r := rng.Intn(100); {
		case r < 8:
			w.tiles[i] = Tree
		case r < 12:
			w.tiles[i] = Water
		default:
			w.tiles[i] = Grass
		}
	}
	for i, name := range names {
		x, y := rng.Intn(MapSize), rng.Intn(MapSize)
		for w.tiles[y*MapSize+x] != Grass {
			x, y = rng.Intn(MapSize), rng.Intn(MapSize)
		}
		w.villagers = append(w.villagers, Villager{
			ID: i, Name: name, X: x, Y: y,
			Hunger: 20, Energy: 80, Health: 100, Carry: 3, Action: "idle",
		})
	}
	return w
}

// SetBrain wires the decision maker (cmd does this at startup).
func (w *World) SetBrain(b Brain) { w.brain = b }

func (w *World) Seed() int64      { return w.seed }
func (w *World) CurrentTick() int { return w.tick }

func (w *World) Tiles() []int {
	out := make([]int, len(w.tiles))
	copy(out, w.tiles)
	return out
}

func (w *World) Villagers() []Villager {
	out := make([]Villager, len(w.villagers))
	copy(out, w.villagers)
	return out
}

func (w *World) Feed() []Event {
	out := make([]Event, len(w.feed))
	copy(out, w.feed)
	return out
}

// Tick advances one tick: hunger rises, energy falls while awake, and a
// villager whose hunger passes 70 asks its Brain once (GOAL.md L27).
func (w *World) Tick() []Event {
	w.tick++
	var events []Event
	for i := range w.villagers {
		v := &w.villagers[i]
		was := v.Hunger
		v.Hunger++
		if v.Energy > 0 {
			v.Energy--
		}
		if was < 70 && v.Hunger >= 70 {
			events = append(events, w.ask(i))
		}
	}
	return events
}

func (w *World) ask(i int) Event {
	v := &w.villagers[i]
	d := Decision{Action: "idle", Reason: "no brain"}
	if w.brain != nil {
		if got, err := w.brain.Decide(VillagerView{
			Name: v.Name, Hunger: v.Hunger, Energy: v.Energy,
			Health: v.Health, Carry: v.Carry, Night: false,
		}); err == nil && got.Action != "" {
			d = got
		}
	}
	v.Action = d.Action
	ev := Event{Tick: w.tick, Villager: v.Name, Action: d.Action, Reason: d.Reason}
	w.feed = append(w.feed, ev)
	if len(w.feed) > 50 {
		w.feed = w.feed[len(w.feed)-50:]
	}
	return ev
}

// IsNight reports game time 22:00-06:00 (GOAL.md L23).
func (w *World) IsNight() bool {
	min := (w.tick % DayTicks) * 10
	return min >= 1320 || min < 360
}

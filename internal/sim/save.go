package sim

import (
	"fmt"
	"math/rand"
)

// The save document (PLAN contract): {seed, tick, rng, tiles, bushes, field,
// villagers, decisions[{tick, villager, ...}], god[{tick, action}]} — GOAL.md
// L32: a save holds the seed, every decision with its tick and every god
// action with its tick, so a replay never needs the model. sim stays pure:
// cmd/openemergence does the file I/O around Snapshot/LoadSave.

// SaveDecision is one recorded decision: the action a villager took, with
// its tick and the reason it gave (GOAL.md L32).
type SaveDecision struct {
	Tick     int    `json:"tick"`
	Villager string `json:"villager"`
	Action   string `json:"action"`
	Target   string `json:"target"`
	Say      string `json:"say"`
	Reason   string `json:"reason"`
}

// SaveGod is one recorded god action with its tick (GOAL.md L32).
type SaveGod struct {
	Tick   int    `json:"tick"`
	Action string `json:"action"`
}

// SaveBush is one berry bush as saved (GOAL.md L25).
type SaveBush struct {
	X       int `json:"x"`
	Y       int `json:"y"`
	Berries int `json:"berries"`
}

// SaveField is one farm field tile as saved (GOAL.md L25).
type SaveField struct {
	X       int  `json:"x"`
	Y       int  `json:"y"`
	Planted bool `json:"planted"`
	Growth  int  `json:"growth"`
}

// SaveVillager is one villager's full state, so a loaded world continues
// exactly where the saved one stopped.
type SaveVillager struct {
	ID       int            `json:"id"`
	Name     string         `json:"name"`
	X        int            `json:"x"`
	Y        int            `json:"y"`
	Hunger   int            `json:"hunger"`
	Energy   int            `json:"energy"`
	Health   int            `json:"health"`
	Carry    int            `json:"carry"`
	Action   string         `json:"action"`
	Dead     bool           `json:"dead"`
	Sleeping bool           `json:"sleeping"`
	Path     [][2]int       `json:"path"`
	Recent   []SaveDecision `json:"recent"`
}

// SaveDoc is the whole save file's shape. RNG records the seed the world's
// RNG was built from — math/rand is deterministic from its seed, so the
// seed is the state (the engine never draws from it after world creation).
// Hashes carries the StateHash after each tick (M6): a replay compares the
// world it rebuilds against them tick by tick and reports the first tick
// where the state differs (GOAL.md L12/L18).
type SaveDoc struct {
	Seed      int64          `json:"seed"`
	Tick      int            `json:"tick"`
	RNG       int64          `json:"rng"`
	RainUntil int            `json:"rainUntil"`
	Tiles     []int          `json:"tiles"`
	Bushes    []SaveBush     `json:"bushes"`
	Field     []SaveField    `json:"field"`
	Villagers []SaveVillager `json:"villagers"`
	Decisions []SaveDecision `json:"decisions"`
	God       []SaveGod      `json:"god"`
	Hashes    []uint64       `json:"hashes,omitempty"`
}

// Snapshot freezes the world into the save document.
func (w *World) Snapshot() SaveDoc {
	doc := SaveDoc{
		Seed:      w.seed,
		Tick:      w.tick,
		RNG:       w.seed,
		RainUntil: w.rainUntil,
		Tiles:     append([]int(nil), w.tiles...),
	}
	for _, b := range w.bushes {
		doc.Bushes = append(doc.Bushes, SaveBush{X: b.X, Y: b.Y, Berries: b.Berries})
	}
	for _, f := range w.field {
		doc.Field = append(doc.Field, SaveField{X: f.X, Y: f.Y, Planted: f.Planted, Growth: f.Growth})
	}
	for _, v := range w.villagers {
		sv := SaveVillager{
			ID: v.ID, Name: v.Name, X: v.X, Y: v.Y,
			Hunger: v.Hunger, Energy: v.Energy, Health: v.Health, Carry: v.Carry,
			Action: v.Action, Dead: v.Dead, Sleeping: v.Sleeping,
			Path: append([][2]int(nil), v.path...),
		}
		for _, r := range v.recent {
			sv.Recent = append(sv.Recent, SaveDecision{
				Tick: r.Tick, Villager: v.Name, Action: r.Action,
				Target: r.Target, Say: r.Say, Reason: r.Reason,
			})
		}
		doc.Villagers = append(doc.Villagers, sv)
	}
	doc.Decisions = append([]SaveDecision(nil), w.decisions...)
	doc.God = append([]SaveGod(nil), w.godLog...)
	doc.Hashes = append([]uint64(nil), w.hashes...)
	return doc
}

// LoadSave rebuilds a world from a save document; a document that cannot
// describe a world is an error, never a half-loaded world.
func LoadSave(doc SaveDoc) (*World, error) {
	if len(doc.Tiles) != MapSize*MapSize {
		return nil, fmt.Errorf("save: tiles must be %d entries, got %d", MapSize*MapSize, len(doc.Tiles))
	}
	if len(doc.Villagers) == 0 {
		return nil, fmt.Errorf("save: no villagers")
	}
	w := &World{
		seed:      doc.Seed,
		tick:      doc.Tick,
		rng:       rand.New(rand.NewSource(doc.Seed)),
		tiles:     append([]int(nil), doc.Tiles...),
		bushAt:    map[int]int{},
		rainUntil: doc.RainUntil,
	}
	for _, b := range doc.Bushes {
		i := b.Y*MapSize + b.X
		w.bushAt[i] = len(w.bushes)
		w.bushes = append(w.bushes, Bush{X: b.X, Y: b.Y, Berries: b.Berries})
	}
	for _, f := range doc.Field {
		w.field = append(w.field, FieldTile{X: f.X, Y: f.Y, Planted: f.Planted, Growth: f.Growth})
	}
	for _, sv := range doc.Villagers {
		v := Villager{
			ID: sv.ID, Name: sv.Name, X: sv.X, Y: sv.Y,
			Hunger: sv.Hunger, Energy: sv.Energy, Health: sv.Health, Carry: sv.Carry,
			Action: sv.Action, Dead: sv.Dead, Sleeping: sv.Sleeping,
			path: append([][2]int(nil), sv.Path...),
		}
		for _, r := range sv.Recent {
			v.recent = append(v.recent, RecentDecision{
				Tick: r.Tick, Action: r.Action, Target: r.Target, Say: r.Say, Reason: r.Reason,
			})
		}
		w.villagers = append(w.villagers, v)
	}
	w.initRelations() // M4b: a loaded world's pairs start at 0 until M6 saves cover scores
	w.decisions = append([]SaveDecision(nil), doc.Decisions...)
	w.godLog = append([]SaveGod(nil), doc.God...)
	w.hashes = append([]uint64(nil), doc.Hashes...)
	w.dayActions = map[string]int{}
	return w, nil
}

// Decisions returns every decision recorded so far, in order (GOAL.md L32).
func (w *World) Decisions() []SaveDecision {
	return append([]SaveDecision(nil), w.decisions...)
}

// GodActions returns every god action recorded so far, in order.
func (w *World) GodActions() []SaveGod {
	return append([]SaveGod(nil), w.godLog...)
}

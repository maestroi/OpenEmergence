// Package llm holds Brain implementations: the seeded stub and the fallback
// rule. It imports sim only for the view/decision types.
package llm

import (
	"fmt"
	"math/rand"

	"openemergence/internal/sim"
)

// Fallback is GOAL.md L29's safe rule: eat if hungry and carrying food, else
// sleep if night or energy below 20, else idle. It is also the stub's core.
func Fallback(v sim.VillagerView) sim.Decision {
	if v.Hunger >= 70 && v.Carry > 0 {
		return sim.Decision{Action: "eat", Reason: "hungry"}
	}
	if v.Night || v.Energy < 20 {
		return sim.Decision{Action: "sleep", Reason: "sleepy"}
	}
	return sim.Decision{Action: "idle", Reason: "nothing urgent"}
}

// Stub is the built-in stand-in: deterministic from its seed, no network.
type Stub struct {
	rng *rand.Rand
}

func NewStub(seed int64) *Stub {
	return &Stub{rng: rand.New(rand.NewSource(seed))}
}

var greetings = []string{"hello", "good day", "how goes it?", "fine weather for berries"}

// Decide is the stub core (GOAL.md L30): eat when hungry and carrying food,
// else go gather when hungry, sleep at night, work the field (harvest ripe,
// plant bare, walk to the nearest actionable tile), talk to villagers it
// meets, and otherwise walk the field's rows with the seeded random
// generator. It gives a short reason like a model would.
func (s *Stub) Decide(v sim.VillagerView) (sim.Decision, error) {
	hungry := v.Hunger >= 70
	if hungry && v.Carry > 0 {
		return sim.Decision{Action: "eat", Reason: "hungry"}, nil
	}
	if hungry && v.AdjacentBush {
		return sim.Decision{Action: "gather", Reason: "hungry, picking berries"}, nil
	}
	if hungry && v.NearestBushX >= 0 {
		return sim.Decision{
			Action: "move_to",
			Target: fmt.Sprintf("%d,%d", v.NearestBushX, v.NearestBushY),
			Reason: "seeking food",
		}, nil
	}
	if v.Night || v.Energy < 20 {
		return sim.Decision{Action: "sleep", Reason: "sleepy"}, nil
	}
	// Field work (GOAL.md L25/L30: harvest is one of the hungry villager's
	// errands, and outcome 3's rain-vs-dry comparison needs the field sown):
	// on a ripe tile harvest, on a bare tile plant, otherwise walk to the
	// nearest tile that can be acted on.
	if v.OnField && v.FieldRipe {
		return sim.Decision{Action: "harvest", Reason: "field ripe"}, nil
	}
	if v.OnField && !v.FieldPlanted {
		return sim.Decision{Action: "plant", Reason: "sowing the field"}, nil
	}
	if v.NearestFieldX >= 0 {
		return sim.Decision{
			Action: "move_to",
			Target: fmt.Sprintf("%d,%d", v.NearestFieldX, v.NearestFieldY),
			Reason: "tending the field",
		}, nil
	}
	if v.AdjacentVillager >= 0 {
		return sim.Decision{
			Action: "talk",
			Say:    greetings[s.rng.Intn(len(greetings))],
			Reason: "good company",
		}, nil
	}
	// The whole field is growing (nothing to act on): walk its rows. Arriving
	// ends a move and asks again (GOAL.md L27), so patrolling keeps the ask
	// chain going and a tile ripening under a walker is caught within a few
	// ticks instead of waiting for the next hunger/time event.
	x := sim.FieldX0 + s.rng.Intn(sim.FieldSize)
	y := sim.FieldY0 + s.rng.Intn(sim.FieldSize)
	return sim.Decision{
		Action: "move_to",
		Target: fmt.Sprintf("%d,%d", x, y),
		Reason: "walking the field",
	}, nil
}

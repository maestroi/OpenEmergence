// Package llm holds Brain implementations: the seeded stub and the fallback
// rule. It imports sim only for the view/decision types.
package llm

import (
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

// Decide applies the fallback rule; later milestones let the seeded rng pick
// among valid actions when nothing is urgent.
func (s *Stub) Decide(v sim.VillagerView) (sim.Decision, error) {
	return Fallback(v), nil
}

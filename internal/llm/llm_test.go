package llm

import (
	"testing"

	"openemergence/internal/sim"
)

// Expected values come from GOAL.md L29: eat if hungry and carrying food,
// else sleep if night or energy below 20, else idle.
func TestFallbackRules(t *testing.T) {
	cases := []struct {
		name string
		v    sim.VillagerView
		want string
	}{
		{"hungry with food eats", sim.VillagerView{Hunger: 80, Energy: 50, Carry: 3}, "eat"},
		{"hungry without food does not eat", sim.VillagerView{Hunger: 80, Energy: 50, Carry: 0}, "idle"},
		{"night sleeps", sim.VillagerView{Hunger: 20, Energy: 50, Night: true}, "sleep"},
		{"low energy sleeps", sim.VillagerView{Hunger: 20, Energy: 19}, "sleep"},
		{"calm idle", sim.VillagerView{Hunger: 20, Energy: 80}, "idle"},
	}
	for _, c := range cases {
		if got := Fallback(c.v).Action; got != c.want {
			t.Errorf("%s: want %q, got %q", c.name, c.want, got)
		}
	}
}

func TestStubIsDeterministicFromSeed(t *testing.T) {
	v := sim.VillagerView{Name: "Mira", Hunger: 20, Energy: 80, Carry: 3}
	for i := 0; i < 5; i++ {
		a, _ := NewStub(7).Decide(v)
		b, _ := NewStub(7).Decide(v)
		if a != b {
			t.Fatalf("same seed gave different decisions: %+v vs %+v", a, b)
		}
	}
}

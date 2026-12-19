package llm

// M4c (GOAL.md "Relationships" + "Memory"): the stub gives when an adjacent
// friend has hunger above 70 and it carries 3 or more items, and it tries an
// adjacent empty bush only while it does not remember it empty (the view
// hides remembered-empty bushes from it).

import (
	"testing"

	"openemergence/internal/sim"
)

// TestStubGivesWhenFriendHungry pins the stub's give rule (GOAL.md: "the
// stub gives when a friend next to it has hunger above 70 and it carries 3
// or more items"): the three conditions are each necessary, and the hunger
// bar is strictly above 70.
func TestStubGivesWhenFriendHungry(t *testing.T) {
	give := sim.VillagerView{Hunger: 20, Energy: 80, Carry: 3, AdjacentFriendHunger: 75}
	d, err := NewStub(1).Decide(give)
	if err != nil {
		t.Fatalf("Decide errored: %v", err)
	}
	if d.Action != "give" {
		t.Errorf("hungry friend + carry 3: want give, got %q (%s)", d.Action, d.Reason)
	}
	cases := []struct {
		name string
		v    sim.VillagerView
	}{
		{"carry 2 is too few", sim.VillagerView{Hunger: 20, Energy: 80, Carry: 2, AdjacentFriendHunger: 75}},
		{"friend hunger 70 is not above 70", sim.VillagerView{Hunger: 20, Energy: 80, Carry: 3, AdjacentFriendHunger: 70}},
		{"no friend adjacent", sim.VillagerView{Hunger: 20, Energy: 80, Carry: 3, AdjacentFriendHunger: -1}},
	}
	for _, c := range cases {
		d, err := NewStub(1).Decide(c.v)
		if err != nil {
			t.Errorf("%s: Decide errored: %v", c.name, err)
			continue
		}
		if d.Action == "give" {
			t.Errorf("%s: must not give, got %q", c.name, d.Reason)
		}
	}
	// A hungry villager eats first: self-preservation before sharing.
	d, _ = NewStub(1).Decide(sim.VillagerView{Hunger: 75, Energy: 80, Carry: 3, AdjacentFriendHunger: 75})
	if d.Action != "eat" {
		t.Errorf("hungry self with food: want eat, got %q", d.Action)
	}
}

// TestStubTriesAdjacentEmptyBush: a hungry villager with nothing carried
// gathers at an adjacent empty bush the view still offers (the stub does not
// remember it empty) — the engine refuses it and the feed says so (GOAL.md
// outcome 4's comparison).
func TestStubTriesAdjacentEmptyBush(t *testing.T) {
	d, err := NewStub(1).Decide(sim.VillagerView{Hunger: 75, Energy: 80, Carry: 0, AdjacentEmptyBush: true})
	if err != nil {
		t.Fatalf("Decide errored: %v", err)
	}
	if d.Action != "gather" {
		t.Errorf("hungry at an offered empty bush: want gather, got %q (%s)", d.Action, d.Reason)
	}
	// With no bush offered at all it seeks food elsewhere, not gathers.
	d, _ = NewStub(1).Decide(sim.VillagerView{Hunger: 75, Energy: 80, Carry: 0, NearestBushX: 5, NearestBushY: 6})
	if d.Action != "move_to" {
		t.Errorf("hungry with no adjacent bush: want move_to, got %q", d.Action)
	}
}

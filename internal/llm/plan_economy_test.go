package llm

// M1d-pre Economy (GOAL "Fish"): a hungry villager eats its own catch — a fish
// eases hunger like a berry. The fisher-commute and farmer-field-walk variants
// were measured dead ends (the fisher commute starved fishers mid-walk and
// broke the M4b relations golden; the field walk pulled farmers off the feeding
// bushes) and are reverted; this rule — eat what you carry — is the part that
// stands. The view is hand-built (no world), so it pins the rule, not a run.

import (
	"testing"

	"openemergence/internal/sim"
)

// TestStubEatsOwnCatch: a villager hungry above 70 carrying fish eats — the
// fisher's catch is its own food (the old rule walked a fish-full villager to
// the bushes instead of eating).
func TestStubEatsOwnCatch(t *testing.T) {
	s := NewStub(1)
	v := sim.VillagerView{
		Hunger: 75, CarryFish: 3, AdjacentBush: true,
		NearestBushX: 5, NearestBushY: 5,
		Energy: 60, VillageFood: 0, Villagers: 20,
	}
	d, err := s.Decide(v)
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if d.Action != "eat" {
		t.Errorf("a hungry villager carrying fish must eat its catch, got %q (%s)", d.Action, d.Reason)
	}
}

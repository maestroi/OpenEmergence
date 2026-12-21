package llm

// M2 (GOAL "Jobs" + outcome 2, PLAN §Rulings 2026-12-21): the stub names jobs
// by need. The scarce band (food+fish under 2 per villager) puts hands on the
// food roles (fisher, farmer) and keeps foraging the majority — and, on the
// village's material needs, on the material roles (woodcutter, quarrier,
// hauler, builder) so every job is held by someone on some day in the run
// (the all-jobs leg outcome 2's verifiable substance keeps). These tests pin
// the rule at the unit level; checks/G4M2.sh measures the run.

import (
	"testing"

	"openemergence/internal/sim"
)

// stockNames returns the seed-1 stock world's 20 villager names — the run the
// M2 yardstick measures.
func stockNames(t *testing.T) []string {
	t.Helper()
	w := sim.NewWorld(1)
	vs := w.Villagers()
	out := make([]string, 0, len(vs))
	for _, v := range vs {
		out = append(out, v.Name)
	}
	return out
}

// scarceView is the all-scarce stock world's state with the given material
// needs: food+fish under 2 per villager, a settled day, fed hands.
func scarceView(name string) sim.VillagerView {
	return sim.VillagerView{
		Name: name, Villagers: 20, Day: 5,
		VillageFood: 10, VillageFish: 0, // < 2*20: scarce
		VillageWood: 0, VillageStone: 0, // under the house's 10 wood / 4 stone
		AdjacentTree: true, AdjacentRock: true, // the stock roles work at hand
		SiteAdjacent: true, // the site's work at hand too
		Hunger:       40,
	}
}

func TestJobsByNeedMaterialJobs(t *testing.T) {
	s := NewStub(1)
	names := stockNames(t)
	// The site-open state: the stock days' hands raise the site — builders
	// beside a ready site, haulers while it still needs materials
	// (GOAL outcome 2's all-jobs leg, reduced to the rule).
	haul := map[string]int{}
	build := map[string]int{}
	for _, n := range names {
		v := scarceView(n)
		v.OpenSites = 1
		haul[s.jobForNeed(v)]++
		v.SiteReady = true
		build[s.jobForNeed(v)]++
	}
	if haul["hauler"] == 0 {
		t.Errorf("the scarce village with a site in work names nobody hauler (jobs: %v)", haul)
	}
	if build["builder"] == 0 {
		t.Errorf("the scarce village with a ready site at hand names nobody builder (jobs: %v)", build)
	}
	// The at-hand stock naming: the job rides the work the hand is doing
	// anyway — the errand's own quarry ticks beside the rock name the
	// quarrier (the errand's stone work, zero-delta). The site's stone
	// window names the joiner: a fed hand beside the stock joins the stone
	// work while a site stands (its role runs the errand's own round trip,
	// so the naming never pulls a hand off work it already does).
	quarry := map[string]int{}
	for _, n := range names {
		v := scarceView(n)
		v.VillageWood = 10 // wood covered; the stone need stands
		v.Recent = []sim.RecentDecision{{Action: "quarry"}}
		quarry[s.jobForNeed(v)]++
	}
	if quarry["quarrier"] == 0 {
		t.Errorf("a hand quarrying for a stone-short village names nobody quarrier (jobs: %v)", quarry)
	}
	wood := map[string]int{}
	for _, n := range names {
		v := scarceView(n)
		v.VillageStone = 4 // stone covered; the wood need stands
		v.Recent = []sim.RecentDecision{{Action: "chop"}}
		wood[s.jobForNeed(v)]++
	}
	if wood["woodcutter"] == 0 {
		t.Errorf("a hand chopping for a wood-short village names nobody woodcutter (jobs: %v)", wood)
	}
	join := map[string]int{}
	for _, n := range names {
		v := scarceView(n)
		v.OpenSites = 1
		v.SleepingOutside = 20
		v.NearestBushX, v.NearestBushY = 2, 0 // the errand's bush safety at hand
		join[s.jobForNeed(v)]++
	}
	if join["quarrier"] == 0 {
		t.Errorf("the site's stone window names nobody quarrier (jobs: %v)", join)
	}
	// Fisher+farmer is the largest job group (outcome 2's need clause) on the
	// scarce village's own needs. The site's hands concentrate while a site
	// is open (the build's own window); the run's average-day leg in
	// checks/G4M2.sh pins the largest group there. Foraging stays the
	// village's food engine through the hunger gate
	// (TestJobsByNeedMaterialGates): a hand at hunger 70+ is never named to
	// material work, and the hungry forage first in decide/planSteps.
	stone := map[string]int{}
	for _, n := range names {
		v := scarceView(n)
		v.VillageWood = 10
		v.VillageStone = 4
		stone[s.jobForNeed(v)]++
	}
	food := stone["fisher"] + stone["farmer"]
	if food == 0 {
		t.Errorf("the scarce village names no food role (jobs: %v)", stone)
	}
}

// TestJobsByNeedMaterialGates pins the material naming's gates: the food
// panic comes first (no material naming before day 3, the errand gate), and a
// village with its material needs covered keeps the hands foraging and the
// food roles only.
func TestJobsByNeedMaterialGates(t *testing.T) {
	s := NewStub(1)
	covered := scarceView("Mira")
	covered.Day = 1 // the first game days are the food panic
	if got := s.jobForNeed(covered); got == "woodcutter" || got == "quarrier" || got == "hauler" || got == "builder" {
		t.Errorf("day 1 must not name a material job (food panic first), got %q", got)
	}
	covered.Day = 5
	covered.VillageWood = 10 // wood covered: no woodcutter
	covered.VillageStone = 4 // stone covered: no quarrier
	covered.OpenSites = 0    // no site: no hauler/builder
	for _, n := range stockNames(t) {
		v := covered
		v.Name = n
		if got := s.jobForNeed(v); got == "woodcutter" || got == "quarrier" || got == "hauler" || got == "builder" {
			t.Errorf("a village with covered material needs names %q for %s: %v", got, n, s.jobForNeed(v))
		}
	}
	// A hungry hand stays foraging: material work is for the fed (the village
	// eats before it builds).
	hungry := scarceView("Mira")
	hungry.Hunger = 90
	if got := s.jobForNeed(hungry); got == "woodcutter" || got == "quarrier" || got == "hauler" || got == "builder" {
		t.Errorf("a hungry hand must not be named to material work, got %q", got)
	}
}

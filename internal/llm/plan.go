package llm

// M1a (GOAL "Stub"): the stub's day plans — the same rules the stub already
// follows (llm.go's decide), as a goal and 3-6 steps: self-preservation
// first (eat when hungry, sleep at night), gather when food is low, farm
// when the field is ready, visit a friend. The engine runs the steps in
// order and skips a refused one (sim askMany).
//
// A plan is decide's next decision plus two local follow-ups, never a long
// random walk: plans stay 3 steps where they can, and the pads stock the
// adjacent bush, keep an adjacent friend company, seek food when the carry
// is low or tend the field — the patrol (a random field row) is the last
// resort only, so a plan never strands a villager walking away from food.

import (
	"fmt"

	"openemergence/internal/sim"
)

// Plan is the stub's day plan for v: a goal and 3-6 steps, each an allowed
// action, marked Source "stub" (PLAN save contract). Every plan is valid by
// construction (GOAL "Day plan reply": 3-6 steps); the engine validates too.
func (s *Stub) Plan(v sim.VillagerView) (sim.Plan, error) {
	steps, goal := s.planSteps(v)
	for len(steps) < sim.PlanStepsMin { // pad with local follow-ups
		if v.IsChild { // a child's plan stays idle — never work
			steps = append(steps, sim.PlanStep{Action: "idle", Why: "a child plays"})
			continue
		}
		steps = append(steps, s.nextPad(v, steps))
	}
	if len(steps) > sim.PlanStepsMax {
		steps = steps[:sim.PlanStepsMax]
	}
	return sim.Plan{Goal: goal, Steps: steps, Source: "stub"}, nil
}

// planSteps mirrors decide()'s priority order as plan steps: the hungry
// self-preservation rules, the night rule, the give rule, the stocking rule,
// food-low gathering (GOAL: "gather when food is low"), field work (GOAL:
// "farm when the field is ready"), a visit (GOAL: "visit a friend") and the
// patrol.
func (s *Stub) planSteps(v sim.VillagerView) ([]sim.PlanStep, string) {
	hungry := v.Hunger >= 70
	rSteps, rGoal := s.roleSteps(v) // the job's day work (empty when no job or none reachable)
	// Goal-4 M1d (GOAL "Families and births"): a child's plan stays eat, sleep
	// or idle — it never works.
	if v.IsChild {
		if hungry && v.Carry > 0 {
			return []sim.PlanStep{{Action: "eat", Why: "hungry"}}, "eat and stock up food"
		}
		if v.Night || v.Energy < 20 {
			return []sim.PlanStep{
				{Action: "sleep", Why: "sleepy"},
				{Action: "sleep", Why: "sleepy"},
				{Action: "sleep", Why: "sleepy"},
			}, "rest"
		}
		return []sim.PlanStep{{Action: "idle", Why: "a child plays"}}, "a child plays"
	}
	bush := sim.PlanStep{Action: "move_to", Target: point(v.NearestBushX, v.NearestBushY), Why: "seeking food"}
	field := sim.PlanStep{Action: "move_to", Target: point(v.NearestFieldX, v.NearestFieldY), Why: "tending the field"}
	switch {
	case hungry && v.Carry == 0 && v.CarryFish > 0 && sim.Economy.SuppressEat && v.Hunger < sim.HealthHungerAt && v.NearestStorehouseX >= 0:
		// M1 (NOTES 2026-12-22, twelfth session): GOAL never mandates eating
		// the catch in place — a fish-only carrier under the health line banks
		// it at the storehouse and eats from there (Economy.SuppressEat).
		if v.AdjacentStorehouse {
			return []sim.PlanStep{{Action: "deposit", Why: "banking the catch"}}, "bank the catch"
		}
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.NearestStorehouseX, v.NearestStorehouseY), Why: "banking the catch"},
			{Action: "deposit", Why: "banking the catch"},
		}, "bank the catch"
	case hungry && (v.Carry > 0 || v.CarryFish > 0):
		// Goal-4 M1d-pre (GOAL "Fish"): a fish eases hunger like a berry —
		// the meal takes the fish first, so a fish-full villager eats its own
		// catch instead of walking to the bushes.
		return []sim.PlanStep{{Action: "eat", Why: "hungry"}}, "eat and stock up food"
	// M1c: a villager already carrying materials an open site still needs
	// finishes the haul before foraging — self-preservation eats the food in
	// hand first (the case above), but carried village materials are not
	// abandoned for berries mid-build. This is the one haul that outranks
	// hunger, and it is what lets a house rise in a village that is always
	// short of food (GOAL "Buildings").
	// M1 economy rework (GOAL "Buildings"): a ready site within a short walk
	// draws the hungry errand in — adjacency alone banked 5 work ticks in the
	// run's last two days (measured), because a standing villager is asked
	// only at meetings and wakes, and the need ask fires past the health line.
	// The walk arrives under the health line (hunger + distance < 90), chains
	// the build steps on arrival, and never pulls a villager onto a long walk
	// (the errand that collapsed the run walked 16 tiles to the field). It
	// waits for a settled village (day 6, the errand gate): ungated, it pulled
	// hungry hands off the crunch foraging while the day-0 farm-plot site was
	// ready (measured: pop 17→16, the house site slipped a day).
	case v.OpenSites > 0 && v.Day >= 6 && v.Hunger < sim.HealthHungerAt && v.SiteReady && !v.SiteAdjacent && v.SiteX >= 0 &&
		v.X >= 0 && manhattan(v.X, v.Y, v.SiteX, v.SiteY) <= 8 && v.Hunger+manhattan(v.X, v.Y, v.SiteX, v.SiteY) < sim.HealthHungerAt:
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.SiteX, v.SiteY), Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
		}, "raise the site"
	case v.Job == "farmer" && v.Hunger < 90 && len(rSteps) > 0:
		// M1 economy rework (GOAL "Fish"/"Storehouse"): the farmer's field
		// cycle outranks the hungry forage — a farmer eats the harvest in hand
		// (the eat case above takes carried food first) and tends the field
		// instead of pulling off it: the banked crop is storehouse Food, the
		// village's scalable food. A farmer at hunger 90+ still forages
		// (self-preservation).
		return rSteps, rGoal
	case v.OpenSites > 0 && ((v.SiteNeedWood > 0 && v.CarryWood > 0) || (v.SiteNeedStone > 0 && v.CarryStone > 0)):
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.SiteX, v.SiteY), Why: "hauling materials to the site"},
			{Action: "deliver", Why: "delivering materials to the site"},
		}, "deliver to the site"
	// M1c: a site whose materials are all there is raised by whoever stands
	// beside it and is fed enough to work — self-preservation eats first (the
	// eat case above), and the house's beds (+4 energy, GOAL "Buildings")
	// reward the village that raises its houses even while the pantry runs
	// low. M1 economy rework: the gate is the health line (HealthHungerAt),
	// not HungerRoutineAt — the engine's build rule has no hunger condition,
	// and the food-bound stock village sits above 70 by the site's turn, so
	// the old gate left the house site unbuilt (measured: 1 work tick in 30
	// days); past the health line the hungry cases own the plan.
	case v.OpenSites > 0 && v.Hunger < sim.HealthHungerAt && v.SiteAdjacent && v.SiteReady:
		return []sim.PlanStep{
			{Action: "build", Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
		}, "raise the site"
	// M1c: materials in hand go to the storehouse before the hunger forage —
	// the stock is what the next site is built from, and a carrier unloads
	// what it carries (GOAL "Buildings"). Self-preservation still eats first
	// (the case above); this is the unload, not the work, so it never strands
	// a carrier's stone in their hands while the village waits for it.
	case (v.CarryWood > 0 || v.CarryStone > 0) && v.NearestStorehouseX >= 0 && !v.AdjacentStorehouse && v.OpenSites == 0:
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.NearestStorehouseX, v.NearestStorehouseY), Why: "stocking the storehouse"},
			{Action: "deposit", Why: "stocking the storehouse"},
		}, "stock the storehouse"
	case hungry && v.AdjacentBush:
		return []sim.PlanStep{
			{Action: "gather", Why: "hungry, picking berries"},
			{Action: "gather", Why: "hungry, picking berries"},
		}, "stock up food"
	case hungry && !v.Night && v.Energy >= 20 && v.AdjacentEmptyBush:
		// The empty-bush probe (GOAL "Memory"): tried, refused, noted.
		return []sim.PlanStep{{Action: "gather", Why: "hungry, picking berries"}}, "stock up food"
	case hungry && v.OnField && v.FieldRipe:
		return []sim.PlanStep{{Action: "harvest", Why: "hungry, field ripe"}}, "stock up food"
	case hungry && v.NearestBushX >= 0:
		return []sim.PlanStep{bush, {Action: "gather", Why: "picking berries"}, {Action: "gather", Why: "picking berries"}}, "stock up food"
	case v.Night || v.Energy < 20:
		// Sleep — and sleep again on every ask until the clock replans
		// (GOAL.md L34: sleep from 22:00 until 06:00). The steps are sleeps,
		// so an evening meeting leaves the village asleep; the 06:00 re-plan
		// wakes it with work.
		return []sim.PlanStep{
			{Action: "sleep", Why: "sleepy"},
			{Action: "sleep", Why: "sleepy"},
			{Action: "sleep", Why: "sleepy"},
		}, "rest"
	case v.Carry >= 3 && v.AdjacentFriendHunger > 70:
		return []sim.PlanStep{{Action: "give", Why: "sharing food with a hungry friend"}}, "share food with a friend"
	// Goal-4 M1d-pre (GOAL "Jobs"): role routing on the plan side — a villager
	// that holds a job plans its role's day. The role is worked conservatively
	// (only where its food/material is at hand), after the hungry and forage
	// cases (a hungry villager eats and picks berries first), so the foragers
	// are not pulled off the bushes that feed the village.
	case v.Job != "" && v.Job != "none" && len(rSteps) > 0:
		return rSteps, rGoal
	// Goal-4 M1c (GOAL "Buildings"): the village's construction work first —
	// a site's materials and build before the pantry and the field, so the
	// village actually raises its houses.
	case v.OpenSites > 0 && v.SiteAdjacent && v.SiteReady:
		return []sim.PlanStep{
			{Action: "build", Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
			{Action: "build", Why: "raising the site"},
		}, "raise the site"
	case v.OpenSites > 0 && v.SiteAdjacent && ((v.SiteNeedWood > 0 && v.CarryWood > 0) || (v.SiteNeedStone > 0 && v.CarryStone > 0)):
		return []sim.PlanStep{{Action: "deliver", Why: "delivering materials to the site"}}, "deliver to the site"
	// M1e (GOAL outcome 1): the village's material errands — the stock the
	// errands work toward is errandTarget (the house chain's cost), decoupled
	// from the open site: a zero-material farm_plot site must not starve the
	// house's stone errand (NOTES 2026-12-22, the fourth measured variant —
	// the errand's gate keyed to BuildKind, which stayed farm_plot while the
	// plot site stood, so the house's 4-stone errand never ran). The errand
	// also runs AHEAD of site needs (siteIdleForErrand): while the open
	// site's materials are delivered — the build phase — the hands stock for
	// the NEXT site, and only a site that still wants materials stands the
	// errand down (the site-need errands below own those hands). Stocking
	// waits out the food panic — the first game days, when every hand picks
	// berries (the village eats before it builds, GOAL: self-preservation;
	// the M1e measurement: the errands run on a food buffer (food+fish ≥ 12)
	// and the hunger line — ungated, the late-run errands pulled foragers off
	// the bushes and the run fell 16→15 survivors) — and then a fed villager
	// walks to the rocks, quarries a trip's worth and carries the stone to
	// the storehouse. Only a village with hands to spare stocks at all: the
	// errand pulls a forager away, so a small village (M4's 10) keeps every
	// hand picking and eats first, while the stock world (20) and larger can
	// spare one. The six steps are the whole round trip (walk, three quarry
	// ticks — the work banks per rock tile across visits, QuarryWork ticks a
	// stone — walk home, deposit): the measured shape that finishes the house
	// inside the 20-game-day M1c leg. The hand stays within ten tiles of a
	// berry bush: the errand's quarry ticks and walks outrun a hand far from
	// food — on the scaled map an errand hand quarried hunger 47→95, then
	// could not cross the sixteen tiles to the nearest bush before its energy
	// ran out (measured: Mira starved day 8, 24/25 survivors; the ≤10 gate
	// keeps her out and the stock world's errands keep flowing).
	case siteIdleForErrand(v) && (v.BuildKind != "" || v.OpenSites > 0) && v.Day >= 3 && v.Villagers >= 15 && v.VillageFood+v.VillageFish >= stockFoodAt && v.Hunger < 70 && v.Carry == 0 && v.SleepingOutside > 0 && v.VillageStone < errandStone(v) && v.NearestRockX >= 0 && v.CarryStone == 0 && v.CarryWood == 0 && v.Carry+v.CarryWood+v.CarryStone+v.CarryFish < sim.CarryCap && v.NearestBushX >= 0 && manhattan(v.X, v.Y, v.NearestBushX, v.NearestBushY) <= 10:
		// M1e: the errand STAYS on its rock tile — the walk-home-between-
		// visits errand re-targeted NearestRock from the storehouse each
		// replan and spread the tile's banked work across tiles (measured:
		// 154 quarry events gave 7 stones, 22 ticks a stone against the
		// 6-tick rule), so the house's 4 stone took six days. Five quarry
		// ticks a plan (the work persists across visits — two plans give the
		// stone); the deposit case carries it home once a tile gives one.
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.NearestRockX, v.NearestRockY), Why: "stocking stone for the village"},
			{Action: "quarry", Why: "stocking stone for the village"},
			{Action: "quarry", Why: "stocking stone for the village"},
			{Action: "quarry", Why: "stocking stone for the village"},
			{Action: "quarry", Why: "stocking stone for the village"},
			{Action: "quarry", Why: "stocking stone for the village"},
		}, "stock the storehouse"
	// M1 economy rework (GOAL "Buildings"): the wood errand mirrors the stone
	// one for the village's wood need — the errandTarget's house chain stocks
	// the whole chain's wood (the plots' 4 wood ride the same top-up; chop
	// work banks per tree, 4 ticks the 2 wood; the same round trip gives the
	// walk and three chop ticks).
	case siteIdleForErrand(v) && (v.BuildKind != "" || v.OpenSites > 0) && v.Day >= 3 && v.Villagers >= 15 && v.VillageFood+v.VillageFish >= stockFoodAt && v.Hunger < 70 && v.Carry == 0 && v.SleepingOutside > 0 && v.VillageWood < errandWood(v) && v.NearestTreeX >= 0 && v.CarryStone == 0 && v.CarryWood == 0 && v.Carry+v.CarryWood+v.CarryStone+v.CarryFish < sim.CarryCap && v.NearestBushX >= 0 && manhattan(v.X, v.Y, v.NearestBushX, v.NearestBushY) <= 10:
		// M1e: the wood errand mirrors the stay (chop work banks per tree,
		// 4 ticks the 2 wood; five ticks a plan, the deposit case carries
		// the wood home).
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.NearestTreeX, v.NearestTreeY), Why: "stocking wood for the village"},
			{Action: "chop", Why: "stocking wood for the village"},
			{Action: "chop", Why: "stocking wood for the village"},
			{Action: "chop", Why: "stocking wood for the village"},
			{Action: "chop", Why: "stocking wood for the village"},
			{Action: "chop", Why: "stocking wood for the village"},
		}, "stock the storehouse"
	// M1c: hauls only from a fed villager — a carrier who starts a walk at
	// hunger 70+ abandons it to the first need-ask past 90, so the plan's
	// own hunger rule eats first and the well-fed haul (GOAL: self-preservation
	// above the village work).
	case v.OpenSites > 0 && v.Hunger < 70 && v.SiteX >= 0 && (v.SiteReady || (v.SiteNeedWood > 0 && v.CarryWood > 0) || (v.SiteNeedStone > 0 && v.CarryStone > 0)):
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.SiteX, v.SiteY), Why: "hauling materials to the site"},
			{Action: "deliver", Why: "delivering materials to the site"},
		}, "deliver to the site"
	// M1c: the site's materials are in the storehouse — take them (the
	// engine's take is haul-first: site materials before food) and haul.
	// M1e: only when the site's need fills the hold (siteNeedFillsHold) —
	// the engine's take fills the free hold with food after the materials,
	// so a take for the plot's 4 wood carried the pantry out (measured: the
	// stock world's 20 food hit 0 on day 1), and the ungated take walked
	// every fed villager to the storehouse for materials the stock lacked.
	case v.OpenSites > 0 && v.Hunger < 70 && (siteNeedFillsHold(v) || v.SiteKind == "house") && v.NearestStorehouseX >= 0 && !v.AdjacentStorehouse && v.Carry+v.CarryWood+v.CarryStone+v.CarryFish < sim.CarryCap:
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.NearestStorehouseX, v.NearestStorehouseY), Why: "taking materials for the site"},
			{Action: "take", Why: "taking materials for the site"},
		}, "deliver to the site"
	// M1 economy rework (GOAL "Fish"): the old low-food shore walk sent hungry
	// villagers 16 tiles from every bush to fish — they died on the walk (the
	// commute the conservative rule refused). Fishing is the fisher's job now
	// (the role case above routes it); a hungry villager forages.
	case v.BuildKind != "" && v.BuildX >= 0 && v.Day >= 1 && buildReady(v):
		return []sim.PlanStep{{Action: "propose", Target: fmt.Sprintf("%s,%d,%d", v.BuildKind, v.BuildX, v.BuildY), Why: "the family sleeps outside"}}, "propose a house"
	// M1c: the materials the village is short of — stocked before the field
	// (the village raises its houses first; the decision-time rules finish
	// the work on the next ask). Stocking the storehouse comes first: a
	// carrier deposits what a site does not want before quarrying more.
	case (v.CarryWood > 0 || v.CarryStone > 0) && v.NearestStorehouseX >= 0 && !v.AdjacentStorehouse &&
		(v.OpenSites == 0 || v.SiteNeedWood == 0 || v.CarryWood == 0) && (v.OpenSites == 0 || v.SiteNeedStone == 0 || v.CarryStone == 0):
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.NearestStorehouseX, v.NearestStorehouseY), Why: "stocking the storehouse"},
			{Action: "deposit", Why: "stocking the storehouse"},
		}, "stock the storehouse"
	case v.OpenSites > 0 && v.SiteNeedStone > 0 && v.CarryStone < v.SiteNeedStone && v.NearestRockX >= 0 && v.Carry+v.CarryWood+v.CarryStone+v.CarryFish < sim.CarryCap:
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.NearestRockX, v.NearestRockY), Why: "the site needs stone"},
			{Action: "quarry", Why: "the site needs stone"},
		}, "deliver to the site"
	case v.OpenSites > 0 && v.SiteNeedWood > 0 && v.CarryWood < v.SiteNeedWood && v.NearestTreeX >= 0 && v.Carry+v.CarryWood+v.CarryStone+v.CarryFish < sim.CarryCap:
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.NearestTreeX, v.NearestTreeY), Why: "the site needs wood"},
			{Action: "chop", Why: "the site needs wood"},
		}, "deliver to the site"
	// M1 economy rework: the second shore walk (the one without the hunger
	// gate) sent every villager — hungry ones included — to the far water while
	// the storehouse stayed under 8, and they died on the walk. The fisher role
	// owns the shore now; the rest of the village stays with the bushes.
	case v.AdjacentBush && v.Carry < sim.CarryCap:
		return []sim.PlanStep{{Action: "gather", Why: "stocking the pantry"}}, "stock up the pantry"
	case v.Carry <= 2 && v.NearestBushX >= 0:
		return []sim.PlanStep{bush, {Action: "gather", Why: "picking berries"}, {Action: "gather", Why: "picking berries"}}, "stock up food"
	case v.OnField && v.FieldRipe:
		return []sim.PlanStep{
			{Action: "harvest", Why: "field ripe"},
			{Action: "plant", Why: "sowing the tile"},
		}, "tend the field"
	case v.OnField && !v.FieldPlanted:
		return []sim.PlanStep{{Action: "plant", Why: "sowing the field"}}, "tend the field"
	case v.NearestFieldX >= 0:
		return []sim.PlanStep{field, {Action: "plant", Why: "sowing the tile"}}, "tend the field"
	case v.AdjacentStorehouse && v.Carry+v.CarryWood+v.CarryStone+v.CarryFish > 0:
		return []sim.PlanStep{{Action: "deposit", Why: "delivering to the storehouse"}}, "deliver to the storehouse"
	case v.Carry+v.CarryWood+v.CarryStone+v.CarryFish >= 2 && v.NearestStorehouseX >= 0:
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.NearestStorehouseX, v.NearestStorehouseY), Why: "delivering to the storehouse"},
			{Action: "deposit", Why: "delivering to the storehouse"},
		}, "deliver to the storehouse"
	case v.AdjacentVillager >= 0:
		return []sim.PlanStep{{Action: "talk", Why: "good company"}}, "visit a friend"
	}
	return []sim.PlanStep{s.patrolStep(v)}, "walk the field"
}

// stoneNeed is the stone cost of a building kind the stub would stock for.
func stoneNeed(kind string) int {
	_, stone, _, ok := sim.BuildingSpec(kind)
	if !ok {
		return 1 << 30
	}
	return stone
}

// woodNeed is the wood cost of a building kind the stub would stock for.
func woodNeed(kind string) int {
	wood, _, _, ok := sim.BuildingSpec(kind)
	if !ok {
		return 1 << 30
	}
	return wood
}

// buildReady reports whether the village stock covers the cost of the
// building the stub would propose next. The engine's propose refuses a site
// the stock cannot pay for (GOAL "Buildings": "the village lacks the
// materials"), so the stub proposes only when the materials are there — and
// stocks the rest (the cases above) before that, instead of burning asks on
// a refusal.
func buildReady(v sim.VillagerView) bool {
	wood, stone, _, ok := sim.BuildingSpec(v.BuildKind)
	return ok && v.VillageWood >= wood && v.VillageStone >= stone
}

// nextPad is the follow-up decide would apply after the steps so far: stock
// the adjacent bush, keep the adjacent friend company, seek food when the
// carry is low, tend the field — and the patrol last. A pad already in the
// plan is not repeated, except talk and gather, which repeat freely (company
// and berries at the same bush).
func (s *Stub) nextPad(v sim.VillagerView, have []sim.PlanStep) sim.PlanStep {
	repeat := map[string]bool{"talk": true, "gather": true}
	dup := func(st sim.PlanStep) bool {
		if repeat[st.Action] {
			return false
		}
		for _, p := range have {
			if p.Action == st.Action && p.Target == st.Target {
				return true
			}
		}
		return false
	}
	var candidates []sim.PlanStep
	if v.AdjacentBush && v.Carry < sim.CarryCap {
		candidates = append(candidates, sim.PlanStep{Action: "gather", Why: "stocking the pantry"})
	}
	if v.AdjacentVillager >= 0 {
		candidates = append(candidates, sim.PlanStep{Action: "talk", Why: "good company"})
	}
	if v.Carry <= 2 && v.NearestBushX >= 0 {
		candidates = append(candidates, sim.PlanStep{Action: "move_to", Target: point(v.NearestBushX, v.NearestBushY), Why: "food is low"})
	}
	if v.NearestFieldX >= 0 {
		candidates = append(candidates, sim.PlanStep{Action: "move_to", Target: point(v.NearestFieldX, v.NearestFieldY), Why: "tending the field"})
	}
	for _, c := range candidates {
		if !dup(c) {
			return c
		}
	}
	return s.patrolStep(v)
}

// patrolStep walks one row of the field (the stub's patrol, decide's tail) —
// the last resort pad, when nothing local is reachable.
func (s *Stub) patrolStep(v sim.VillagerView) sim.PlanStep {
	x := sim.FieldX0 + v.FieldShift + s.rng.Intn(sim.FieldSize)
	y := sim.FieldY0 + v.FieldShift + s.rng.Intn(sim.FieldSize)
	return sim.PlanStep{
		Action: "move_to",
		Target: point(x, y),
		Why:    "walking the field",
	}
}

// manhattan is the walking distance the site-walk gate reads (the stub's own;
// the engine's abs stays unexported).
func manhattan(x1, y1, x2, y2 int) int {
	d := x1 - x2
	if d < 0 {
		d = -d
	}
	e := y1 - y2
	if e < 0 {
		e = -e
	}
	return d + e
}

func point(x, y int) string { return fmt.Sprintf("%d,%d", x, y) }

// roleSteps is the plan-side of routeJob (llm.go): the day plan a villager
// holding a job runs — its role's work as steps. Empty when the villager holds
// no job or the role's work is not reachable, so planSteps falls through to
// its generic cases (which name a job at decision time).
func (s *Stub) roleSteps(v sim.VillagerView) ([]sim.PlanStep, string) {
	if v.Job == "" || v.Job == "none" {
		return nil, ""
	}
	room := v.Carry+v.CarryWood+v.CarryStone+v.CarryFish+1 <= sim.CarryCap
	switch v.Job {
	case "fisher":
		// M1 economy rework (GOAL "Fish"/"Storehouse"): the fisher's day —
		// bank a hold of fish at the storehouse, fish by the water, and walk
		// to the shore when inland. The ledger counts the banked fish as
		// storehouse food, so the catch feeds the village and the birth gate
		// instead of the fisher's own hunger; the hungry still eat what they
		// carry (the eat-own-catch rule stands).
		if v.Night || v.Energy < 40 {
			break
		}
		if v.CarryFish >= fishHold(v) && v.Hunger < sim.Economy.BankHungerAt {
			if v.AdjacentStorehouse {
				return []sim.PlanStep{{Action: "deposit", Why: "banking the catch"}}, "bank the catch"
			}
			if v.NearestStorehouseX >= 0 {
				return []sim.PlanStep{
					{Action: "move_to", Target: point(v.NearestStorehouseX, v.NearestStorehouseY), Why: "banking the catch"},
					{Action: "deposit", Why: "banking the catch"},
				}, "bank the catch"
			}
		}
		if !v.NearWater && v.NearestWaterX >= 0 {
			return []sim.PlanStep{
				{Action: "move_to", Target: point(v.NearestWaterX, v.NearestWaterY), Why: "the shore"},
			}, "fish for the village"
		}
		if v.NearWater && room {
			// Six fish steps: six ticks of work give one fish (GOAL "Fish");
			// the engine chains the instant steps and the plan re-asks at the
			// nap wake, so the shore hold banks a fish per trigger.
			fish6 := []sim.PlanStep{
				{Action: "fish", Why: "fishing by the river"},
				{Action: "fish", Why: "fishing by the river"},
				{Action: "fish", Why: "fishing by the river"},
				{Action: "fish", Why: "fishing by the river"},
				{Action: "fish", Why: "fishing by the river"},
				{Action: "fish", Why: "fishing by the river"},
			}
			return fish6, "fish for the village"
		}
	case "farmer":
		// M1 economy rework (GOAL "Fish"/"Storehouse"): the farmer's day —
		// tend the field (plant bare tiles, harvest ripe ones) and bank the
		// harvest at the storehouse beside it. The ledger counts a deposited
		// crop as storehouse Food, so the field is the village's scalable
		// food and the harvest banks for the birth gate. A hungry farmer
		// forages first (the self-preservation cases above outrank the role).
		if v.Hunger >= 85 || v.Night || v.Energy < 20 {
			break
		}
		if v.OnField && v.FieldRipe {
			// The bank-on-harvest chain: cut, sow, walk the two tiles to the
			// storehouse, bank, walk back. The engine chains the instant steps
			// and the arrival continues the walk, so the harvest is in the
			// storehouse before the farmer's hunger can eat it (measured:
			// farmers ate their own harvest — the Food column never rose).
			steps := []sim.PlanStep{
				{Action: "harvest", Why: "field ripe"},
				{Action: "plant", Why: "sowing the tile"},
			}
			if v.AdjacentStorehouse {
				steps = append(steps, sim.PlanStep{Action: "deposit", Why: "banking the harvest"})
			} else if v.NearestStorehouseX >= 0 {
				steps = append(
					steps,
					sim.PlanStep{Action: "move_to", Target: point(v.NearestStorehouseX, v.NearestStorehouseY), Why: "banking the harvest"},
					sim.PlanStep{Action: "deposit", Why: "banking the harvest"},
				)
				if v.NearestFieldX >= 0 {
					steps = append(steps, sim.PlanStep{Action: "move_to", Target: point(v.NearestFieldX, v.NearestFieldY), Why: "back to the field"})
				}
			}
			return steps, "bank the harvest"
		}
		if v.OnField && !v.FieldPlanted {
			// Three steps: a valid plan is 3-6 (GOAL "Day plan reply"); the
			// first sows, the rest are refused on the sown tile and answered
			// by a decision.
			return []sim.PlanStep{
				{Action: "plant", Why: "sowing the tile"},
				{Action: "plant", Why: "sowing the tile"},
				{Action: "plant", Why: "sowing the tile"},
			}, "tend the field"
		}
		if v.Carry >= 2 {
			if v.AdjacentStorehouse {
				return []sim.PlanStep{
					{Action: "deposit", Why: "banking the harvest"},
					{Action: "deposit", Why: "banking the harvest"},
					{Action: "deposit", Why: "banking the harvest"},
				}, "bank the harvest"
			}
			if v.NearestStorehouseX >= 0 {
				return []sim.PlanStep{
					{Action: "move_to", Target: point(v.NearestStorehouseX, v.NearestStorehouseY), Why: "banking the harvest"},
					{Action: "deposit", Why: "banking the harvest"},
					{Action: "deposit", Why: "banking the harvest"},
				}, "bank the harvest"
			}
		}
		if v.NearestFieldX >= 0 {
			// A six-step day: the walk, then harvest/plant pairs — the engine
			// chains the instant steps three per trigger, so a farmer arriving
			// at the field cuts and sows as fast as the triggers allow (the
			// field is the village's surplus; one step per trigger left it
			// bare — measured: 3 planted tiles in 700 ticks).
			return []sim.PlanStep{
				{Action: "move_to", Target: point(v.NearestFieldX, v.NearestFieldY), Why: "tending the field"},
				{Action: "harvest", Why: "field ripe"},
				{Action: "plant", Why: "sowing the tile"},
				{Action: "harvest", Why: "field ripe"},
				{Action: "plant", Why: "sowing the tile"},
				{Action: "harvest", Why: "field ripe"},
			}, "tend the field"
		}
	case "woodcutter":
		// Materials do not fill bellies — the hungry forage first (the
		// self-preservation cases above eat; a hungry woodcutter that chopped
		// instead would starve with an axe-full of wood).
		if v.Hunger >= 70 {
			break
		}
		if room && v.AdjacentTree {
			return []sim.PlanStep{{Action: "chop", Why: "cutting wood for the village"}}, "cut wood for the village"
		}
		if room && v.NearestTreeX >= 0 {
			return []sim.PlanStep{
				{Action: "move_to", Target: point(v.NearestTreeX, v.NearestTreeY), Why: "cutting wood for the village"},
				{Action: "chop", Why: "cutting wood for the village"},
			}, "cut wood for the village"
		}
	case "quarrier":
		if v.Hunger >= 70 {
			break
		}
		// The errand's own round trip (M2, GOAL "Storehouse"): the named
		// quarrier runs the village's stone work as the errand does — walk
		// to the rock, three quarry ticks (the work banks per tile), walk
		// home, deposit — so naming the job never pulls a hand off work it
		// already does (measured: the two-step role plan pulled the errand's
		// hands and the house slipped day 17→22).
		if v.NearestRockX >= 0 && v.NearestStorehouseX >= 0 {
			return []sim.PlanStep{
				{Action: "move_to", Target: point(v.NearestRockX, v.NearestRockY), Why: "stocking stone for the village"},
				{Action: "quarry", Why: "stocking stone for the village"},
				{Action: "quarry", Why: "stocking stone for the village"},
				{Action: "quarry", Why: "stocking stone for the village"},
				{Action: "move_to", Target: point(v.NearestStorehouseX, v.NearestStorehouseY), Why: "stocking stone for the village"},
				{Action: "deposit", Why: "stocking stone for the village"},
			}, "stock the storehouse"
		}
		if room && v.AdjacentRock {
			return []sim.PlanStep{{Action: "quarry", Why: "quarrying stone for the village"}}, "quarry stone for the village"
		}
		if room && v.NearestRockX >= 0 {
			return []sim.PlanStep{
				{Action: "move_to", Target: point(v.NearestRockX, v.NearestRockY), Why: "quarrying stone for the village"},
				{Action: "quarry", Why: "quarrying stone for the village"},
			}, "quarry stone for the village"
		}
	case "hauler", "builder":
		if v.Hunger >= 70 {
			break
		}
		if v.Job == "builder" && v.OpenSites > 0 && v.SiteAdjacent && v.SiteReady {
			return []sim.PlanStep{
				{Action: "build", Why: "raising the site"},
				{Action: "build", Why: "raising the site"},
				{Action: "build", Why: "raising the site"},
				{Action: "build", Why: "raising the site"},
			}, "raise the site"
		}
		if v.OpenSites > 0 && v.AdjacentStorehouse && (siteNeedFillsHold(v) || v.SiteKind == "house") {
			return []sim.PlanStep{
				{Action: "take", Why: "taking materials for the site"},
			}, "deliver to the site"
		}
		if v.OpenSites > 0 && v.SiteAdjacent && ((v.SiteNeedWood > 0 && v.CarryWood > 0) || (v.SiteNeedStone > 0 && v.CarryStone > 0)) {
			return []sim.PlanStep{
				{Action: "deliver", Why: "delivering materials to the site"},
			}, "deliver to the site"
		}
		if v.OpenSites > 0 && v.SiteX >= 0 && ((v.SiteNeedWood > 0 && v.CarryWood < v.SiteNeedWood) || (v.SiteNeedStone > 0 && v.CarryStone < v.SiteNeedStone)) {
			return []sim.PlanStep{
				{Action: "move_to", Target: point(v.SiteX, v.SiteY), Why: "hauling materials to the site"},
				{Action: "deliver", Why: "delivering materials to the site"},
			}, "deliver to the site"
		}
		if v.CarryWood > 0 || v.CarryStone > 0 {
			if v.AdjacentStorehouse {
				return []sim.PlanStep{{Action: "deposit", Why: "delivering to the storehouse"}}, "stock the storehouse"
			}
			if v.NearestStorehouseX >= 0 {
				return []sim.PlanStep{
					{Action: "move_to", Target: point(v.NearestStorehouseX, v.NearestStorehouseY), Why: "delivering to the storehouse"},
					{Action: "deposit", Why: "delivering to the storehouse"},
				}, "stock the storehouse"
			}
		}
	}
	return nil, ""
}

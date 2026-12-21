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
	case hungry && (v.Carry > 0 || v.CarryFish > 0):
		// Goal-4 M1d-pre (GOAL "Fish"): a fish eases hunger like a berry —
		// the fisher's catch is its own food (the meal takes the fish first).
		return []sim.PlanStep{{Action: "eat", Why: "hungry"}}, "eat and stock up food"
	// M1c: a villager already carrying materials an open site still needs
	// finishes the haul before foraging — self-preservation eats the food in
	// hand first (the case above), but carried village materials are not
	// abandoned for berries mid-build. This is the one haul that outranks
	// hunger, and it is what lets a house rise in a village that is always
	// short of food (GOAL "Buildings").
	case v.OpenSites > 0 && ((v.SiteNeedWood > 0 && v.CarryWood > 0) || (v.SiteNeedStone > 0 && v.CarryStone > 0)):
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.SiteX, v.SiteY), Why: "hauling materials to the site"},
			{Action: "deliver", Why: "delivering materials to the site"},
		}, "deliver to the site"
	// M1c: a site whose materials are all there is raised by whoever stands
	// beside it and is fed enough to work — self-preservation eats first (the
	// Hunger gate), and the house's beds (+4 energy, GOAL "Buildings") reward
	// the village that raises its houses even while the pantry runs low.
	case v.OpenSites > 0 && v.Hunger < 70 && v.SiteAdjacent && v.SiteReady:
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
	case v.OpenSites > 0 && v.Hunger < 70 && ((v.SiteNeedWood > 0 && v.CarryWood < v.SiteNeedWood) || (v.SiteNeedStone > 0 && v.CarryStone < v.SiteNeedStone)) && v.NearestStorehouseX >= 0 && !v.AdjacentStorehouse && v.Carry+v.CarryWood+v.CarryStone+v.CarryFish < sim.CarryCap:
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.NearestStorehouseX, v.NearestStorehouseY), Why: "taking materials for the site"},
			{Action: "take", Why: "taking materials for the site"},
		}, "deliver to the site"
	// GOAL outcome 2's rule at work: when the storehouse holds less than 2
	// game days of food for the village (< 8 here), the hungry walk to the
	// shore — the village eats before it builds (fish are food, GOAL
	// "Fish"); the well-fed keep stocking the houses' materials.
	case v.VillageFood < 8 && v.Hunger >= 70 && v.NearestWaterX >= 0 && !v.OnField && v.Energy >= 20 && v.Carry+v.CarryWood+v.CarryStone+v.CarryFish < sim.CarryCap:
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.NearestWaterX, v.NearestWaterY), Why: "the village is low on food"},
			{Action: "fish", Why: "the village is low on food"},
		}, "fish for the village"
	case v.BuildKind != "" && v.BuildX >= 0 && buildReady(v):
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
	// M1c: the village is short of stone for its first house. Stocking waits
	// out the first game days — the food panic, when every hand picks berries
	// (the village eats before it builds, GOAL: self-preservation) — and then
	// a fed villager walks to the rocks and quarries a full stone's worth
	// (6 ticks of work) before carrying it to the storehouse. Only a village
	// with hands to spare stocks at all: the errand pulls a forager away, so
	// a small village (M4's 10) keeps every hand picking and eats first, while
	// the stock world (20) and larger can spare one. The site's own needs take
	// over once one is open.
	case v.OpenSites == 0 && v.Day >= 3 && v.Villagers >= 15 && v.VillageFood >= 12 && v.Hunger < 70 && v.Carry == 0 && v.SleepingOutside > 0 && v.VillageStone < 4 && v.NearestRockX >= 0 && v.CarryStone == 0 && v.CarryWood == 0 && v.Carry+v.CarryWood+v.CarryStone+v.CarryFish < sim.CarryCap:
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.NearestRockX, v.NearestRockY), Why: "stocking stone for the village"},
			{Action: "quarry", Why: "stocking stone for the village"},
			{Action: "quarry", Why: "stocking stone for the village"},
			{Action: "quarry", Why: "stocking stone for the village"},
			{Action: "quarry", Why: "stocking stone for the village"},
			{Action: "quarry", Why: "stocking stone for the village"},
			{Action: "quarry", Why: "stocking stone for the village"},
			{Action: "move_to", Target: point(v.NearestStorehouseX, v.NearestStorehouseY), Why: "stocking stone for the village"},
			{Action: "deposit", Why: "stocking stone for the village"},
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
	// GOAL outcome 2's rule at work: when the storehouse holds less than 2
	// game days of food for the village (< 8 here), the walk to the shore
	// comes before the field — the village eats before it tends (fish are
	// food, GOAL "Fish"); the materials above stock the houses first.
	case v.VillageFood < 8 && v.NearestWaterX >= 0 && !v.OnField && v.Energy >= 20 && v.Carry+v.CarryWood+v.CarryStone+v.CarryFish < sim.CarryCap:
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.NearestWaterX, v.NearestWaterY), Why: "the village is low on food"},
			{Action: "fish", Why: "the village is low on food"},
		}, "fish for the village"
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
	case v.Carry+v.CarryWood+v.CarryStone+v.CarryFish >= 5 && v.NearestStorehouseX >= 0:
		return []sim.PlanStep{
			{Action: "move_to", Target: point(v.NearestStorehouseX, v.NearestStorehouseY), Why: "delivering to the storehouse"},
			{Action: "deposit", Why: "delivering to the storehouse"},
		}, "deliver to the storehouse"
	case v.AdjacentVillager >= 0:
		return []sim.PlanStep{{Action: "talk", Why: "good company"}}, "visit a friend"
	}
	return []sim.PlanStep{s.patrolStep()}, "walk the field"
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
	return s.patrolStep()
}

// patrolStep walks one row of the field (the stub's patrol, decide's tail) —
// the last resort pad, when nothing local is reachable.
func (s *Stub) patrolStep() sim.PlanStep {
	x := sim.FieldX0 + s.rng.Intn(sim.FieldSize)
	y := sim.FieldY0 + s.rng.Intn(sim.FieldSize)
	return sim.PlanStep{
		Action: "move_to",
		Target: point(x, y),
		Why:    "walking the field",
	}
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
	fieldStep := sim.PlanStep{Action: "plant", Why: "sowing the tile"}
	switch v.Job {
	case "fisher":
		// Goal-4 M1d-pre (GOAL "Fish"/"Jobs"): the fisher's station is the
		// water. At the shore it banks six fish steps (six ticks of work give
		// one fish) and eats its own catch — the hungry-eat rule and the
		// routine meal take carried fish first, so the station feeds itself
		// without the bushes. A well-fed fisher off the shore walks to the
		// nearest fishable tile and stays; the commute is the well-fed only
		// (hunger < 70, energy >= 40) — a drained fisher that walks dies on
		// the way (the measured dead end: fishers at hunger 100 mid-commute).
		// A fisher that cannot reach the shore forages (the cases below).
		if v.OnField || v.Night || v.Energy < 40 {
			break
		}
		if v.NearWater {
			// Six fish steps: six ticks of work give one fish (GOAL "Fish").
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
		if v.Hunger < 70 && room && v.NearestWaterX >= 0 {
			return []sim.PlanStep{
				{Action: "move_to", Target: point(v.NearestWaterX, v.NearestWaterY), Why: "walking to the fishing ground"},
			}, "fish for the village"
		}
	case "farmer":
		// Goal-4 M1d-pre (GOAL "Jobs"): the farmer's station is the field —
		// the one food source beyond the berry bushes, and the bushes alone
		// cap at 80 food/day against ≈96/day demand. The farmer tends the
		// field: harvest a ripe tile underfoot (2 food), sow a bare one, or
		// walk to the nearest tile that can be acted on. The hungry cases
		// above eat first (self-preservation), so a farmer never starves at
		// the field; when the field holds nothing to do the role returns empty
		// and the farmer forages the bushes.
		if v.Night || v.Energy < 40 {
			break
		}
		if v.OnField && v.FieldRipe {
			return []sim.PlanStep{
				{Action: "harvest", Why: "field ripe"},
				fieldStep,
			}, "tend the field"
		}
		if v.OnField && !v.FieldPlanted {
			return []sim.PlanStep{fieldStep}, "tend the field"
		}
		if v.Hunger < 70 && v.NearestFieldX >= 0 {
			return []sim.PlanStep{
				{Action: "move_to", Target: point(v.NearestFieldX, v.NearestFieldY), Why: "walking to the field"},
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
		if v.OpenSites > 0 && v.AdjacentStorehouse && ((v.SiteNeedWood > 0 && v.CarryWood < v.SiteNeedWood) || (v.SiteNeedStone > 0 && v.CarryStone < v.SiteNeedStone)) {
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

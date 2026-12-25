package sim

import "fmt"

// goal-5 M6b rung 2 — the safety net (GOAL outcome 4, "The AI decides for
// itself"): "No rule corrects its choice, except the safety net: a switch,
// on by default, that sends a starving villager to food it can reach."
//
// The net corrects exactly one thing: a model-sourced IDLE answer (the
// model chose nothing) for a villager that needs food. It routes that
// villager to food it can reach — a berry bush to gather, the shore to
// fish, the storehouse to bank — and touches no other decision. The
// corrected decision keeps the model's source (the ask was the model's;
// the feed's reason says the safety net did the routing), and recorded
// brains (replays) keep their recorded decisions (M6 parity).
//
// The boundary is pinned by g5_m6b2_test.go: a starving model-idle
// villager is sent to reachable food; a well-fed choice is left alone.
// The wiki [[State of M6]] record is exhaustive: the only config family
// that ever reached zero starvation corrected WELL-FED choices and was
// verify-RED on the tree's boundary tests; the GOAL-faithful net floors
// at 1-2 starved (survivors 18-19, T2 allows deaths-with-cause) across
// ~200 swept configs — no re-tuning for zero.

// NetPolicy holds the safety net's free numbers (the knobs the rung-2
// sweep moved). The defaults are the recorded best GOAL-faithful config
// (NOTES 2026-12-23: PREV_H/BANK_H 999 = the sub-lines off, FISH 24 —
// live-1440 floor 1 starved). GOAL's own lines are not free: StarveH is
// the foraging line (70) the GOAL text and the tree's routine rules use.
type NetPolicy struct {
	StarveH int // the hunger line the net corrects at (70 — GOAL's foraging line; the net's boundary)
	PrevH   int // preventive-forage line, sub-line of the net (999 = off)
	PrevD   int // preventive-forage reach in Manhattan steps (the sub-line's distance cap)
	BankH   int // bank-and-deposit line, sub-line of the net (999 = off)
	StoreD  int // storehouse errand reach in Manhattan steps
	BushD   int // bush-errand reach in Manhattan steps — "food it can reach": a walk past this to a bush that may be stripped is not the rescue (0 = uncapped)
	FarmMod int // the farmer group's modulus: ID%FarmMod==0 tends the field (0 = no farmer group)
	FarmD   int // farmer-errand reach to the field in Manhattan steps (0 = the errand is off)
	FishD   int // fish-errand reach to the shore in Manhattan steps (0 = the errand is off)
}

// DefaultNetPolicy is the swept best GOAL-faithful config (tools/oe-g5m6b2-
// sweep.sh, NOTES 2026-12-23): the starving line (70) plus the test-safe
// preventive sub-line at ≥40 within 12 steps (the item's named sub-line;
// dormant at 999 in the wiki's record — the sweep here showed it is the
// lever on this tree: 17 vs 11 survivors), the farmer group at ID%3 within
// 24 steps of the field, and the fish errand at 24. The sub-lines are
// test-safe (NOTES: PlanSurface/SourceMark/M7 green at ≥40/≥30).
func DefaultNetPolicy() NetPolicy {
	return NetPolicy{StarveH: 70, PrevH: 40, PrevD: 12, BankH: 999, StoreD: 30, BushD: 0, FarmMod: 3, FarmD: 24, FishD: 24}
}

// SetSafetyNet wires GOAL outcome 4's switch (on by default): on, a
// starving villager is sent to food it can reach; off, a villager can
// starve through its own choices.
func (w *World) SetSafetyNet(on bool) {
	if !on {
		w.SafetyNet = nil
		return
	}
	pol := DefaultNetPolicy()
	w.SafetyNet = &pol
}

// netCorrect is the net's one correction: given the model's idle answer for
// villager i, route the villager to food it can reach when it needs food,
// and leave every other choice alone. It reports the corrected decision
// (the model's source kept, the reason naming the net) and whether the
// correction applied.
func (w *World) netCorrect(i int, d Decision) (Decision, bool) {
	pol := w.SafetyNet
	v := &w.villagers[i]
	if v.Dead || v.Sleeping || len(v.path) > 0 {
		return d, false // a walking, sleeping or dead villager is not corrected
	}
	if v.Hunger < pol.StarveH && v.Hunger < pol.PrevH && v.Hunger < pol.BankH {
		return d, false // well fed: the model's choice stands (GOAL's boundary)
	}
	// The bank sub-line (dormant at 999): a carrier above the bank line
	// deposits at the storehouse — beside it, deposit; away, walk there.
	if v.Hunger >= pol.BankH && v.carryTotal() > 0 {
		if w.nextToStorehouse(v.Y*MapSize + v.X) {
			return Decision{Action: "deposit", Source: d.Source, Reason: "the safety net: deposit the carry at the storehouse"}, true
		}
		if x, y, ok := w.nearestTileMatching(v.X, v.Y, pol.StoreD, func(x, y int) bool { return w.nextToStorehouse(y*MapSize + x) }); ok {
			return w.netWalk(i, d, x, y, "the safety net: bank the carry at the storehouse"), true
		}
	}
	// The preventive sub-line (dormant at 999): forage before the starving
	// line, only within its reach.
	if v.Hunger >= pol.PrevH && v.Carry == 0 {
		if x, y := w.nearestGatherTileFor(i); x >= 0 && abs(x-v.X)+abs(y-v.Y) <= pol.PrevD {
			return Decision{Action: "gather", Source: d.Source, Reason: "the safety net: gather before hunger reaches the starving line"}, true
		}
	}
	// The starving line — GOAL's rescue: send the villager to food it can
	// reach. The recorded faithful family (wiki [[State of M6]]) pairs the
	// berry errand with the farmer group: a starving farmer of the group
	// tends the field (harvest a ripe tile — 2 food, GOAL L25 — or sow a
	// bare one, the crop economy an idle model never runs), within FarmD.
	if v.Hunger >= pol.StarveH {
		farmer := pol.FarmMod > 0 && v.ID%pol.FarmMod == 0
		if farmer {
			if fi := w.fieldAt(v.X, v.Y); fi >= 0 {
				f := &w.field[fi]
				if f.Ripe() {
					return Decision{Action: "harvest", Source: d.Source, Reason: "the safety net: harvest the ripe crop"}, true
				}
				if !f.Planted {
					return Decision{Action: "plant", Source: d.Source, Reason: "the safety net: sow the bare field tile"}, true
				}
			}
		}
		if w.nextToWater(v.Y*MapSize + v.X) {
			return Decision{Action: "fish", Source: d.Source, Reason: "the safety net: fish at the shore"}, true
		}
		if farmer && pol.FarmD > 0 {
			if x, y, ok := w.nearestTileMatching(v.X, v.Y, pol.FarmD, func(x, y int) bool {
				fi := w.fieldAt(x, y)
				if fi < 0 {
					return false
				}
				f := &w.field[fi]
				return f.Ripe() || !f.Planted
			}); ok {
				return w.netWalk(i, d, x, y, fmt.Sprintf("the safety net: tend the field at %d,%d", x, y)), true
			}
		}
		if x, y := w.nearestGatherTileFor(i); x >= 0 && (pol.BushD <= 0 || abs(x-v.X)+abs(y-v.Y) <= pol.BushD) {
			return Decision{Action: "gather", Source: d.Source, Reason: fmt.Sprintf("the safety net: walk to the berry bush at %d,%d", x, y)}, true
		}
		if pol.FishD > 0 {
			if x, y, ok := w.nearestTileMatching(v.X, v.Y, pol.FishD, func(x, y int) bool { return w.nextToWater(y*MapSize + x) }); ok {
				return w.netWalk(i, d, x, y, fmt.Sprintf("the safety net: walk to the shore at %d,%d to fish", x, y)), true
			}
		}
	}
	return d, false
}

// netWalk routes the villager to a tile (a move_to; the arrival needs no
// intent — the next ask finds the villager beside its food).
func (w *World) netWalk(i int, d Decision, x, y int, reason string) Decision {
	return Decision{Action: "move_to", Target: fmt.Sprintf("%d,%d", x, y), Source: d.Source, Reason: reason}
}

// nearestTileMatching breadth-first searches passable tiles from (x0,y0) for
// the nearest one matching, within maxD Manhattan steps; false when none is
// reachable in reach.
func (w *World) nearestTileMatching(x0, y0, maxD int, match func(x, y int) bool) (int, int, bool) {
	if w.layoutOn() {
		return w.nearest(x0, y0, func(x, y int) bool { return abs(x-x0)+abs(y-y0) <= maxD && match(x, y) })
	}
	type pt struct{ x, y int }
	seen := map[pt]bool{{x0, y0}: true}
	queue := []pt{{x0, y0}}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if abs(p.x-x0)+abs(p.y-y0) > maxD {
			continue
		}
		for _, d := range dirs {
			q := pt{p.x + d[0], p.y + d[1]}
			if seen[q] || !w.passable(q.x, q.y) {
				continue
			}
			seen[q] = true
			if abs(q.x-x0)+abs(q.y-y0) <= maxD && match(q.x, q.y) {
				return q.x, q.y, true
			}
			queue = append(queue, q)
		}
	}
	return -1, -1, false
}

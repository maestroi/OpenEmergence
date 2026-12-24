package sim

// T4 (TICKETS T4, bug normal 2026-12-24, GOAL Conventions "replay stays
// exact"): a recorded stub world replays exactly. The synchronous day plan
// (engine.go's "No plan: a Planner answers" path) never rode the save — only
// the async arrival handler recorded plans — so a full-history replay of a
// stub world rebuilt villagers without the plans the recorded run lived with
// and diverged (wiki [[Replay parity limit]]). The save must carry the
// synchronous plan with its tick, and the replay must re-set it where the
// live run set it.

import "testing"

// g6t4syncPlanner is a deterministic synchronous Planner: every plan ask
// answers the same fixed plan, like the stub, so the recorded run and the
// replay can only agree if the plan itself rides the save.
type g6t4syncPlanner struct{}

func (b *g6t4syncPlanner) Decide(v VillagerView) (Decision, error) {
	return Decision{Action: "idle", Reason: "test brain"}, nil
}

func (b *g6t4syncPlanner) Plan(v VillagerView) (Plan, error) {
	return Plan{Goal: "the day's walk", Steps: []PlanStep{
		{Action: "move_to", Target: "30,30", Why: "to the field"},
		{Action: "idle", Why: "stand a moment"},
		{Action: "move_to", Target: "32,32", Why: "back"},
	}}, nil
}

// TestG6T4SyncPlanRidesSaveAndReplays: a synchronous-Planner world's save
// carries its day plans, and ReplaySave answers OK on it.
func TestG6T4SyncPlanRidesSaveAndReplays(t *testing.T) {
	w := NewWorldScaled(1, 6, 1)
	w.SetRule("shifts", 0) // the ask-driven world the defect lives in
	w.SetBrain(&g6t4syncPlanner{})
	for i := 0; i < 150; i++ {
		w.Tick()
	}
	doc := w.Snapshot()
	sync := 0
	for _, p := range doc.Plans {
		if p.Sync {
			sync++
		}
	}
	if sync == 0 {
		t.Fatal("the save carries no synchronous day plan — a recorded stub world cannot replay exactly")
	}
	if res := ReplaySave(doc); res.Err != nil || !res.OK {
		t.Fatalf("sync-plan world must replay ok, got %+v", res)
	}
}

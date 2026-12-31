package llm

// Spawn-night sleep (fix item, 2026-12-19): the world spawns at 00:00, inside
// GOAL.md L23's night (22:00-06:00), and GOAL.md L30's stub sleeps at night —
// so on a fresh boot the villagers must be asleep, not idle with draining
// energy (the ux play saw all 10 idle at 00:40, energy 80->76).
//
// Expected values come from GOAL.md: L23 (night 22:00-06:00), L24 (energy
// +3/tick asleep), L25 (hunger 20, +1/tick), L27 (06:00 is an event; ask when
// the action ends or fails), L30 (stub sleeps at night).

import (
	"testing"

	"openemergence/internal/sim"
)

// TestSpawnNightVillagersSleep counts sleeping villagers after four ticks of
// a fresh world (the item check samples at ~00:40 and wants >= 8 sleeping).
func TestSpawnNightVillagersSleep(t *testing.T) {
	w := sim.NewWorld(42)
	w.SetBrain(NewStub(42))
	for i := 0; i < 4; i++ {
		w.Tick()
	}
	if !w.IsNight() {
		t.Fatal("tick 4 (00:40) must be night (GOAL.md L23)")
	}
	sleeping := 0
	for _, v := range w.Villagers() {
		if v.Action == "sleep" {
			sleeping++
		}
		// GOAL.md L24: energy rises +3 a tick while asleep — after tick 1's
		// -1 and ticks 2-4's +3 a sleeper is at 88, an idler at 76.
		if v.Energy < 80 {
			t.Errorf("%s energy %d at 00:40: a sleeper must not drain (GOAL.md L24)", v.Name, v.Energy)
		}
	}
	if sleeping < 8 {
		t.Fatalf("spawn night: want >= 8 of 10 villagers sleeping at 00:40, got %d", sleeping)
	}
}

// TestSpawnNightSleepEndsAtSix: the 06:00 event (GOAL.md L27) must wake the
// village — at tick 36 (06:00, day) the stub is neither night-bound nor
// low-energy, so nobody sleeps. This keeps the fix from becoming "always
// sleep": sleep is the night's decision, not a permanent state.
func TestSpawnNightSleepEndsAtSix(t *testing.T) {
	w := sim.NewWorld(42)
	w.SetRule("spread_day", 0) // pinning the common 06:00 wake; spread_day moves it by design
	w.SetBrain(NewStub(42))
	for i := 0; i < 36; i++ {
		w.Tick()
	}
	if w.IsNight() {
		t.Fatal("tick 36 (06:00) must be day (GOAL.md L23)")
	}
	for _, v := range w.Villagers() {
		if v.Action == "sleep" {
			t.Errorf("%s still asleep at 06:00: the morning event must wake the village", v.Name)
		}
	}
}

// idleBrain always decides idle — it never resolves a need, so the engine
// must keep asking while the need state persists (GOAL.md L27: the ask comes
// when the current action ends or fails).
type idleBrain struct{}

func (idleBrain) Decide(v sim.VillagerView) (sim.Decision, error) {
	return sim.Decision{Action: "idle", Reason: "test idle"}, nil
}

// TestNeedStateReAskedWhileIdle: hunger passes 70 at tick 50 (hunger 20, +1 a
// tick — GOAL.md L25); the ask decides idle, leaving the villager awake and
// idle with hunger >= 70, so tick 51 must ask again. The old one-shot edge
// asked only at 50 and at the 06:00/22:00 times — a villager stranded there
// at energy 0 lost health and died between events (GOAL.md #2: villagers
// survive on their own; the seed-1 10000-tick run lost four villagers this
// way once the spawn night put the village to sleep).
func TestNeedStateReAskedWhileIdle(t *testing.T) {
	w := sim.NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(idleBrain{})
	asked51 := 0
	for tick := 1; tick <= 60; tick++ {
		for _, ev := range w.Tick() {
			if ev.Tick == 51 {
				asked51++
			}
		}
	}
	if asked51 == 0 {
		t.Fatal("hunger >= 70 with the villager awake and idle was never re-asked: no ask at tick 51")
	}
}

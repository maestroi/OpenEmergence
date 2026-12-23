package sim

// goal-5 M2 (GOAL "World": "feed or wake the selected villager"; PLAN
// contract: villager action add|feed|wake): the admin wakes a sleeping
// villager on the live village. Red until AdminWake exists.

import "testing"

// sleepingIndex returns the id of a sleeping villager within a bounded
// number of ticks (the world starts at 00:00 — inside the night — so the
// stub's night rule puts the village to sleep quickly).
func sleepingIndex(t *testing.T, w *World) int {
	t.Helper()
	for i := 0; i < 60; i++ {
		for j, v := range w.Villagers() {
			if !v.Dead && v.Sleeping {
				return j
			}
		}
		w.Tick()
	}
	t.Fatal("no villager fell asleep within 60 ticks")
	return -1
}

// TestAdminWakeWakesSleepingVillager: wake clears the sleeping state and the
// action, records a god action, and refuses a villager that is not sleeping.
func TestAdminWakeWakesSleepingVillager(t *testing.T) {
	w := NewWorld(1)
	i := sleepingIndex(t, w)
	if err := w.AdminWake(i); err != nil {
		t.Fatalf("AdminWake(%d) on a sleeping villager: %v", i, err)
	}
	v := w.Villagers()[i]
	if v.Sleeping {
		t.Errorf("villager %d still marked sleeping after the wake", i)
	}
	if v.Action != "idle" {
		t.Errorf("villager %d action %q after the wake, want idle", i, v.Action)
	}
	found := false
	for _, g := range w.GodActions() {
		if g.Action == "wake" && g.ID == i {
			found = true
		}
	}
	if !found {
		t.Errorf("the god log lacks the wake action for id %d: %+v", i, w.GodActions())
	}
	// waking the same (now awake) villager again is refused
	if err := w.AdminWake(i); err == nil {
		t.Errorf("AdminWake on a villager that is not sleeping was not refused")
	}
	if err := w.AdminWake(9999); err == nil {
		t.Errorf("AdminWake on an unknown id was not refused")
	}
}

// TestReplayAppliesWake: a save taken right after an admin wake replays to
// the same state — the recorded god action re-fires on replay (GOAL "Admin
// changes are part of the save and the replay").
func TestReplayAppliesWake(t *testing.T) {
	w := NewWorld(1)
	for i := 0; i < 3; i++ {
		w.Tick()
	}
	i := sleepingIndex(t, w)
	if err := w.AdminWake(i); err != nil {
		t.Fatalf("AdminWake: %v", err)
	}
	doc := w.Snapshot()
	res := ReplaySave(doc)
	if res.Err != nil {
		t.Fatalf("replay error: %v", res.Err)
	}
	if !res.OK {
		t.Fatalf("replay of a save taken right after the wake differs at tick %d", res.DifferTick)
	}
}

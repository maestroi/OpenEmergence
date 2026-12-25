package sim

// M9 (T5's retained death-report leg, GOAL "How a person uses it" L9): the
// day-by-day report says for each death what the villager was doing, how far
// it was from food and how much food was in store — the form the retired
// G6M8 yardstick pinned: `Name: died (starved: was <action> <N> tiles from
// food, <M> food in store)`. An ordinary test on prepared deaths (a starving
// villager and an exhausted one, needs re-pinned every tick so the routine
// cannot feed or rest them back) — never the scarce milestone (T5 dropped
// it). Red until the engine carries the fields (the retired yardstick's red
// record measured 19 of 19 death lines without them).

import (
	"fmt"
	"regexp"
	"testing"
)

// deathReportRe is the reason half of the death line: cause, the doing, the
// tiles from food, the food in store.
var deathReportRe = regexp.MustCompile(`^([a-z]+): was ([a-z_]+) ([0-9]+) tiles from food, ([0-9]+) food in store$`)

// runDeathLineRe is the whole line the `run` feed prints (`Name: action
// (reason)`, main.go) — the retired G6M8 yardstick's own pattern.
var runDeathLineRe = regexp.MustCompile(`^.*: died \([a-z]+: was [a-z_]+ [0-9]+ tiles from food, [0-9]+ food in store\)$`)

func TestG6M9DeathReportNamesDoingDistanceAndStore(t *testing.T) {
	w := NewWorld(1)
	starved, tired := &w.villagers[0], &w.villagers[1]
	seen := map[string]string{} // villager name -> cause on its death line
	for n := 0; n < 400 && len(seen) < 2; n++ {
		// Re-pin every tick: eating or sleeping mid-tick cannot lift the
		// pinned need, so both prepared deaths land within ~100 ticks.
		starved.Hunger = 100 // above HealthHungerAt: health falls each tick
		tired.Hunger = 0     // stays below the health line: the cause is exhaustion
		tired.Energy = 0     // below HealthEnergyAt: health falls each tick
		for _, ev := range w.Tick() {
			if ev.Action != "died" {
				continue
			}
			m := deathReportRe.FindStringSubmatch(ev.Reason)
			if m == nil {
				t.Fatalf("death line %q names neither the doing, the tiles from food nor the food in store (GOAL L9; form `Name: died (starved: was <action> <N> tiles from food, <M> food in store)`)", ev.Villager+": died ("+ev.Reason+")")
			}
			if !knownAction(m[2]) {
				t.Fatalf("the doing %q on the death line %q is not an action", m[2], ev.Reason)
			}
			line := fmt.Sprintf("%s: died (%s)", ev.Villager, ev.Reason)
			if !runDeathLineRe.MatchString(line) {
				t.Fatalf("the run feed's death line %q does not match the report form", line)
			}
			seen[ev.Villager] = m[1]
		}
	}
	if len(seen) < 2 {
		t.Fatalf("the prepared deaths never happened (only %v) — the test premise (deaths to report) is gone", seen)
	}
	if seen[starved.Name] != "starved" {
		t.Fatalf("the starving villager's cause is %q, want starved", seen[starved.Name])
	}
	if seen[tired.Name] != "exhausted" {
		t.Fatalf("the exhausted villager's cause is %q, want exhausted", seen[tired.Name])
	}
}

func knownAction(name string) bool {
	for _, a := range ActionNames {
		if a == name {
			return true
		}
	}
	return false
}

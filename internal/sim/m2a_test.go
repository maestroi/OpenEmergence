package sim

// M2a: headless run steps the world — the stub brain is driven at event ticks
// only, villagers walk along paths avoiding water and trees, and the engine
// carries decisions out (eating lowers hunger). These tests use only the
// public API that existed before M2a, so they compile against the old tree
// and fail there for real reasons (no movement, no action execution).

import (
	"fmt"
	"testing"
)

type walkBrain struct{ target string }

func (b walkBrain) Decide(v VillagerView) (Decision, error) {
	return Decision{Action: "move_to", Target: b.target, Reason: "test walk"}, nil
}

type eatBrain struct{}

func (eatBrain) Decide(v VillagerView) (Decision, error) {
	return Decision{Action: "eat", Reason: "test eat"}, nil
}

func TestM2AVillagersWalkAvoidingWaterAndTrees(t *testing.T) {
	w := NewWorld(1)
	tiles := w.Tiles()
	starts := map[int]bool{}
	for _, v := range w.Villagers() {
		starts[v.Y*MapSize+v.X] = true
	}
	target := -1
	for i, tl := range tiles {
		if tl == Grass && !starts[i] {
			target = i
			break
		}
	}
	if target < 0 {
		t.Fatal("no free grass tile to walk to")
	}
	w.SetBrain(walkBrain{fmt.Sprintf("%d,%d", target%MapSize, target/MapSize)})
	before := w.Villagers()
	for i := 0; i < 80; i++ {
		w.Tick()
	}
	moved := 0
	for i, v := range w.Villagers() {
		tl := tiles[v.Y*MapSize+v.X]
		if tl == Tree || tl == Water {
			t.Fatalf("villager %s ended on an impassable tile (%d): paths must avoid water and trees", v.Name, tl)
		}
		if v.X != before[i].X || v.Y != before[i].Y {
			moved++
		}
	}
	if moved == 0 {
		t.Fatal("no villager moved: the engine must carry out move_to decisions along a path")
	}
}

func TestM2AEatingLowersHungerAndConsumesCarry(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(eatBrain{})
	// The world start is an event, so the eat decision lands at tick 1: a
	// short run shows its effect (carry spent, hunger far below the 20 it
	// started at). Over 80 ticks hunger would climb back up once the carry
	// is gone — that is the food economy, not this test's subject.
	for i := 0; i < 10; i++ {
		w.Tick()
	}
	for _, v := range w.Villagers() {
		if v.Carry >= 3 {
			t.Fatalf("%s still carries %d: eating must consume one carried item", v.Name, v.Carry)
		}
		if v.Hunger > 60 {
			t.Fatalf("%s hunger is %d: eating must lower hunger by 30 (GOAL.md L25)", v.Name, v.Hunger)
		}
	}
}

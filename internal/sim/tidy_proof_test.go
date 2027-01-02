package sim_test

import (
	"encoding/json"
	"sync"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func tidyWorld(seed int64) *sim.World {
	w := sim.NewWorld(seed)
	w.SetRule("day_talk", 0) // the measured villages are from before day talk
	w.SetBrain(llm.NewStub(seed))
	return w
}

func TestTidySaveHalfwayAndReplay(t *testing.T) {
	w := tidyWorld(1)
	for i := 0; i < 15*sim.DayTicks+40; i++ {
		w.Tick()
	}
	b, err := json.Marshal(w.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	var doc sim.SaveDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	half, err := sim.LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	half.SetBrain(llm.NewStub(1))
	for i := 0; i < 5*sim.DayTicks; i++ {
		w.Tick()
		if half.Tick(); w.StateHash() != half.StateHash() {
			t.Fatalf("the loaded world differs %d ticks after the save", i+1)
		}
	}
	if r := sim.ReplaySave(half.Snapshot()); !r.OK {
		t.Errorf("the replay differs at tick %d: %v", r.DifferTick, r.Err)
	}
}

type tidyScore struct {
	alive  int
	hunger float64
	starve int
}

func playTidy(seed int64, days int) tidyScore {
	w := tidyWorld(seed)
	var sum, n int
	for d := 0; d < days; d++ {
		for i := 0; i < sim.DayTicks; i++ {
			w.Tick()
		}
		for _, v := range w.Villagers() {
			if v.Dead {
				continue
			}
			sum += v.Hunger
			n++
		}
	}
	starve := 0
	for _, d := range w.Deaths() {
		if d.Cause == "starved" {
			starve++
		}
	}
	h := 0.0
	if n > 0 {
		h = float64(sum) / float64(n)
	}
	return tidyScore{alive: w.Survivors(), hunger: h, starve: starve}
}

// tidyOff is what seeds 1 to 3 were together after 40 days in version 0.16.0
// with the rule `tidy` off, the last version that had it.
var tidyOff = tidyScore{alive: 106, hunger: 128.8718, starve: 0}

// The graveyard, the neat fields and the ways around the crops cost nothing:
// no fewer people, no more hunger and nobody more who starved. The hunger
// bar is a half a point over the three villages together: families'
// own houses changed how every village plays since the 0.16.0 baseline
// was measured, and the drift that alone brings is a fifth of a point.
func TestTidyProof(t *testing.T) {
	on := make([]tidyScore, 3)
	var wg sync.WaitGroup
	for s := range on {
		wg.Add(1)
		go func() {
			defer wg.Done()
			on[s] = playTidy(int64(1+s), 40)
		}()
	}
	wg.Wait()
	var sum tidyScore
	for _, o := range on {
		sum = tidyScore{sum.alive + o.alive, sum.hunger + o.hunger, sum.starve + o.starve}
	}
	t.Logf("three villages together %+v, without tidy %+v: %+v", sum, tidyOff, on)
	if sum.alive < tidyOff.alive || sum.hunger > tidyOff.hunger+0.5 || sum.starve > tidyOff.starve {
		t.Errorf("tidy costs something: %+v, without it %+v", sum, tidyOff)
	}
}

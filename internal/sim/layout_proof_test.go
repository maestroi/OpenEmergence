package sim_test

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

const month = 30 * sim.DayTicks

// village is a new world with the stub brain: "chosen" as the game is and
// "random" with any allowed spot for a building.
func village(seed int64, how string) *sim.World {
	w := sim.NewWorld(seed)
	_ = w.SetRule("people_max", 60) // not a growth test
	if how == "random" {
		w.RandomSpots(seed)
	}
	w.SetBrain(llm.NewStub(seed))
	return w
}

type outcome struct {
	walked                        float64 // squares a person a day
	alive, births, houses, deaths int
}

func live(w *sim.World) (o outcome) {
	days := 0 // person-ticks
	for i := 0; i < month; i++ {
		w.Tick()
		days += w.Survivors()
	}
	o = outcome{walked: float64(w.SquaresWalked()) * sim.DayTicks / float64(days), alive: w.Survivors(), births: w.Births(), deaths: len(w.Deaths())}
	for _, b := range w.Buildings() {
		if b.Done && b.Kind == "house" {
			o.houses++
		}
	}
	return o
}

// TestLayoutProof compares chosen spots with random ones over 30 days.
// LAYOUT_PROOF=1-10 prints the whole table for those seeds.
func TestLayoutProof(t *testing.T) {
	from, to := 1, 3
	full := os.Getenv("LAYOUT_PROOF")
	if full != "" {
		if _, err := fmt.Sscanf(full, "%d-%d", &from, &to); err != nil {
			t.Fatal(err)
		}
	}
	hows := []string{"chosen", "random"}
	got := make([][2]outcome, to-from+1)
	var wg sync.WaitGroup
	for s := range got {
		for h := range hows {
			wg.Add(1)
			go func() {
				defer wg.Done()
				got[s][h] = live(village(int64(from+s), hows[h]))
			}()
		}
	}
	wg.Wait()
	var walked [2]float64
	var deaths [2]int
	fewer := 0
	table := "seed | walked a person a day, alive, births, houses, deaths for chosen | random\n"
	for s, o := range got {
		table += fmt.Sprintf("%4d", from+s)
		for h := range hows {
			table += fmt.Sprintf(" | %5.1f %2d %2d %2d %d", o[h].walked, o[h].alive, o[h].births, o[h].houses, o[h].deaths)
			walked[h] += o[h].walked
			deaths[h] += o[h].deaths
		}
		table += "\n"
		if o[0].walked < o[1].walked {
			fewer++
		}
	}
	t.Log("\n" + table)
	if walked[0] >= walked[1] || deaths[0] > deaths[1] {
		t.Errorf("chosen spots do not save walking\n%s", table)
	}
	if full != "" && fewer*10 < len(got)*8 { // three seeds are too few for the 8 of 10 rule
		t.Errorf("chosen spots walk less than random ones on only %d of %d seeds", fewer, len(got))
	}
}

func TestLayoutNobodyIsEverCutOff(t *testing.T) {
	for seed := int64(1); seed <= 4; seed++ {
		for _, how := range []string{"chosen", "random"} {
			t.Run(fmt.Sprintf("%s-%d", how, seed), func(t *testing.T) {
				t.Parallel()
				w := village(seed, how)
				if seed == 4 { // the older engine walks by the same rules
					w.SetRule("shifts", 0)
				}
				for i := 1; i <= month; i++ {
					if w.Tick(); w.CutOff() != "" {
						t.Fatalf("tick %d: %s", i, w.CutOff())
					}
				}
			})
		}
	}
}

func TestLayoutSaveHalfway(t *testing.T) {
	for seed := int64(1); seed <= 3; seed++ {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			w := village(seed, "chosen")
			for i := 0; i < 10*sim.DayTicks+50; i++ { // in the middle of a day, with people on their way
				w.Tick()
			}
			b, err := json.Marshal(w.Snapshot())
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(b), `"wear"`) || !strings.Contains(string(b), `"why"`) {
				t.Error("the save has no path wear or no reasons")
			}
			var doc sim.SaveDoc
			if err := json.Unmarshal(b, &doc); err != nil {
				t.Fatal(err)
			}
			half, err := sim.LoadSave(doc)
			if err != nil {
				t.Fatal(err)
			}
			half.SetBrain(llm.NewStub(seed))
			for i := 0; i < 5*sim.DayTicks; i++ {
				w.Tick()
				if half.Tick(); w.StateHash() != half.StateHash() {
					t.Fatalf("the loaded world differs %d ticks after the save", i+1)
				}
			}
			if r := sim.ReplaySave(half.Snapshot()); !r.OK {
				t.Errorf("the replay differs at tick %d: %v", r.DifferTick, r.Err)
			}
		})
	}
}

// With `shifts` 0 a loaded world forgets who was asked last, with or without a
// layout, so there the whole world is played again from its save instead.
func TestLayoutReplaysTheOlderEngine(t *testing.T) {
	w := village(2, "chosen")
	w.SetRule("shifts", 0)
	for i := 0; i < month; i++ {
		w.Tick()
	}
	if r := sim.ReplaySave(w.Snapshot()); !r.OK {
		t.Errorf("the replay differs at tick %d: %v", r.DifferTick, r.Err)
	}
}

// Villages that want more fields and houses than there is room for play
// as the current rules produce: a quicker search for a spot must find
// the same one.
func TestVillagesWithoutRoomPlayTheSame(t *testing.T) {
	for _, c := range []struct {
		size  int
		seed  int64
		days  int
		state uint64
	}{{64, 6, 80, 0x6b7da7bdf9cf9e24}, {128, 3, 60, 0xe5f29525078ad822}} {
		t.Run(fmt.Sprintf("%d-seed%d", c.size, c.seed), func(t *testing.T) {
			t.Parallel()
			w := sized(c.seed, c.size)
			for name, value := range map[string]int{"eat_relief": 20, "berry_regrow_ticks": 144, "day_talk": 0, "own_plans": 0} {
				if err := w.SetRule(name, value); err != nil {
					t.Fatal(err)
				}
			}
			if ticks(w, c.days*sim.DayTicks); w.StateHash() != c.state {
				t.Errorf("state %#x, was %#x", w.StateHash(), c.state)
			}
		})
	}
}

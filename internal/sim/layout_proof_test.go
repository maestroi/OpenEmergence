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

// village is a new world with the stub brain: "off" is layout 0, "chosen" is
// layout 1 and "random" is layout 1 with any allowed spot for a building.
func village(seed int64, how string) *sim.World {
	w := sim.NewWorld(seed)
	layout := 1
	if how == "off" {
		layout = 0
	}
	if err := w.SetRule("layout", layout); err != nil {
		panic(err)
	}
	if err := w.SetRule("evolve", 0); err != nil { // what the layout does by itself
		panic(err)
	}
	w.SetRule("years", 0)
	w.SetRule("people", 0)
	w.SetRule("disasters", 0) // the pinned worlds predate fires (M14)
	w.SetRule("tidy", 0)
	w.SetRule("go_home", 0) // layout 0 has no doors to walk home to: not part of the comparison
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

// TestLayoutProof compares chosen spots with random ones and with layout 0
// over 30 days. LAYOUT_PROOF=1-10 prints the whole table for those seeds.
func TestLayoutProof(t *testing.T) {
	from, to := 1, 3
	full := os.Getenv("LAYOUT_PROOF")
	if full != "" {
		if _, err := fmt.Sscanf(full, "%d-%d", &from, &to); err != nil {
			t.Fatal(err)
		}
	}
	hows := []string{"off", "chosen", "random"}
	got := make([][3]outcome, to-from+1)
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
	var sum [3]outcome
	var fewer [3]int
	table := "seed | walked a person a day, alive, births, houses, deaths for off | chosen | random\n"
	for s, o := range got {
		table += fmt.Sprintf("%4d", from+s)
		for h := range hows {
			table += fmt.Sprintf(" | %5.1f %2d %2d %2d %d", o[h].walked, o[h].alive, o[h].births, o[h].houses, o[h].deaths)
			sum[h].walked += o[h].walked
			sum[h].alive += o[h].alive
			sum[h].births += o[h].births
			sum[h].houses += o[h].houses
			sum[h].deaths += o[h].deaths
			if o[1].walked < o[h].walked {
				fewer[h]++
			}
		}
		table += "\n"
	}
	n := float64(len(got))
	for h, how := range hows {
		table += fmt.Sprintf("%-6s mean: walked %.2f alive %.1f births %.1f houses %.1f, %d deaths; chosen walks less on %d of %d\n", how,
			sum[h].walked/n, float64(sum[h].alive)/n, float64(sum[h].births)/n, float64(sum[h].houses)/n, sum[h].deaths, fewer[h], len(got))
	}
	t.Log("\n" + table)
	if full == "" { // three seeds are too few for the 8 of 10 rule
		if sum[1].walked >= sum[2].walked || sum[1].walked >= sum[0].walked || sum[1].deaths > sum[0].deaths {
			t.Errorf("chosen spots do not save walking\n%s", table)
		}
		return
	}
	for h, how := range map[int]string{0: "layout 0", 2: "random spots"} {
		if fewer[h]*10 < len(got)*8 {
			t.Errorf("chosen spots walk less than %s on only %d of %d seeds", how, fewer[h], len(got))
		}
	}
	if sum[1].deaths > sum[0].deaths || sum[1].alive < sum[0].alive {
		t.Errorf("layout 1 costs lives: %d deaths and %d alive, against %d and %d", sum[1].deaths, sum[1].alive, sum[0].deaths, sum[0].alive)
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

// The state hashes the build before this rule (ee8b69e) had after 30 days.
var oldHashes = map[int64]uint64{1: 0x95b033ea25bfe45d, 2: 0xbf6a875688d892cd, 3: 0x40c894601fc0c5a2}

func TestLayoutOffIsTheOldGame(t *testing.T) {
	for seed, want := range oldHashes {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			w := village(seed, "off")
			w.SetRule("writing", 0)    // the proof hashes are the ones from before writing
			w.SetRule("land", 0)       // and from before land
			w.SetRule("care", 0)       // and long lives
			w.SetRule("real_names", 0) // and old seed names
			w.SetRule("go_home", 0)    // and from before go_home
			w.SetRule("life_days", 120)
			w.SetRule("child_days", 12)
			for i := 0; i < month; i++ {
				w.Tick()
			}
			if got := w.StateHash(); got != want {
				t.Errorf("state %016x after 30 days, was %016x", got, want)
			}
		})
	}
}

// Villages that want more fields and houses than there is room for play as they
// did before the search for a spot became quick (0c041f1).
func TestVillagesWithoutRoomPlayTheSame(t *testing.T) {
	for _, c := range []struct {
		size  int
		seed  int64
		off   string
		days  int
		state uint64
	}{
		{64, 6, "town", 80, 0x24e1033a4fbe2960}, {64, 6, "layout", 60, 0x6bdbcfe806b54356}, {128, 3, "town", 60, 0x36a7af625ed26b20},
	} {
		t.Run(fmt.Sprintf("%d-seed%d-%s", c.size, c.seed, c.off), func(t *testing.T) {
			t.Parallel()
			w := sized(c.seed, c.size, 1)
			for name, value := range map[string]int{"years": 0, "eat_relief": 20, "berry_regrow_ticks": 144, "writing": 0, "land": 0, "care": 0, "real_names": 0, "go_home": 0, "life_days": 120, "child_days": 12, c.off: 0} {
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

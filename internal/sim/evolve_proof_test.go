package sim_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// The proof for a village that grows and for the rule `rebuild`, written down before the first
// line of the feature and before any tuning. The stub brain plays 120 days on
// maps of 64 and of 128, and every point has to hold on each of the two sizes.
// Numbers are tuned on seeds 1-10 only; seeds 21-30 are run once at the end and
// reported whatever they say.
//
// Points 1, 2 and 4 compared it with the game from before it and are gone.
//
//  3. At least 8 of 10 villages are a stone village by day 90 and none is on
//     day 1. At least 8 of 10 finish an upgrade between day 90 and day 120.
//  5. rebuild 1 against 0: fewer squares walked per person
//     per day between day 90 and day 120 on at least 8 of 10 seeds, no more
//     deaths and no fewer people. If this fails, rebuild is 0 by default. It
//     did, on seeds 21-30: 9 of 10 on maps of 128, but 5 of 10 on maps of 64.
//  6. No building is moved twice within 30 days.
//  7. After every tick: nobody is cut off, nobody who had a home has none, and
//     the store holds no less than before but for what people ate and took.
//  8. Saved halfway through an upgrade, a demolition and a move, and loaded, a
//     village has the state hashes of one that was never saved. It replays.

// evolved is what became of one village in 120 days.
type evolved struct {
	deaths, day30, day120    int // people
	stone                    int // the day the stone village came, 0 for never
	upgrades, late           int // finished, and those between day 90 and 120
	moves, demolished, stuck int // stuck: work that was open for more than ten days
	land, walk               float64
	bad                      string
}

func evolveRun(seed int64, size, rebuild int) (r evolved) {
	w := sized(seed, size)
	if err := w.SetRule("rebuild", rebuild); err != nil {
		panic(err)
	}
	guard := sim.NewGuard(w)
	walked, days := 0, 0
	open := map[struct {
		kind, task  string
		x, y, level int
	}]int{}
	for day := 1; day <= 120; day++ {
		if day == 91 {
			walked = w.SquaresWalked()
		}
		for i := 0; i < sim.DayTicks; i++ {
			for _, ev := range w.Tick() {
				switch {
				case ev.Action != "village":
				case strings.Contains(ev.Reason, "is now a stone village"):
					r.stone = day
				case strings.Contains(ev.Reason, " is now a "):
					if r.upgrades++; day > 90 {
						r.late++
					}
				case strings.Contains(ev.Reason, "has moved"):
					r.moves++
				case strings.Contains(ev.Reason, "taken down"):
					r.demolished++
				}
			}
			if r.bad == "" {
				if bad := guard.Check(); bad != "" {
					r.bad = fmt.Sprintf("tick %d: %s", w.TickCount(), bad)
				}
			}
		}
		if day == 30 {
			r.day30 = w.Survivors()
		}
		if day > 90 {
			days += w.Survivors()
		}
		for _, b := range w.Buildings() {
			if b.Task != "" {
				open[struct {
					kind, task  string
					x, y, level int
				}{b.Kind, b.Task, b.X, b.Y, b.Level}]++
			}
		}
	}
	for _, n := range open {
		if n > 10 {
			r.stuck++
		}
	}
	r.deaths, r.day120 = len(w.Deaths()), w.Survivors()
	r.walk = float64(w.SquaresWalked()-walked) / float64(max(1, days))
	for _, b := range w.Buildings() {
		if b.Kind == "house" {
			r.land += 4 / float64(max(1, r.day120))
		}
	}
	return r
}

// Points 3 to 7. EVOLVE_PROOF=1-10 plays seeds 1 to 10: 40 villages in all.
func TestEvolveProof(t *testing.T) {
	var from, to int
	if n, _ := fmt.Sscanf(os.Getenv("EVOLVE_PROOF"), "%d-%d", &from, &to); n != 2 || to < from {
		t.Skip("EVOLVE_PROOF=1-10 runs it")
	}
	seeds := to - from + 1
	const still, on = 0, 1 // without rebuild and with it
	names := []string{"rebuild 0", "rebuild 1"}
	for _, size := range []int{64, 128} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			t.Parallel()
			var runs [2][]evolved
			t.Run("runs", func(t *testing.T) {
				for how := range runs {
					runs[how] = make([]evolved, seeds)
					for i := range runs[how] {
						t.Run(fmt.Sprintf("%s, seed %d", names[how], from+i), func(t *testing.T) {
							t.Parallel()
							runs[how][i] = evolveRun(int64(from+i), size, how)
						})
					}
				}
			})
			mean := func(how int, of func(evolved) float64) (n float64) {
				for _, r := range runs[how] {
					n += of(r)
				}
				return n / float64(seeds)
			}
			count := func(ok func(i int) bool) (n int) {
				for i := range seeds {
					if ok(i) {
						n++
					}
				}
				return n
			}
			for how, name := range names {
				t.Logf("map %d, %s", size, name)
				for i, r := range runs[how] {
					t.Logf("  seed %2d: people %d/%d deaths %d, stone day %3d, upgrades %2d (%2d late), moves %2d, demolished %2d, stuck %d, land %.2f, walk %.1f",
						from+i, r.day30, r.day120, r.deaths, r.stone, r.upgrades, r.late, r.moves, r.demolished, r.stuck, r.land, r.walk)
					if r.bad != "" {
						t.Errorf("%s, seed %d: %s", name, from+i, r.bad)
					}
				}
			}
			deaths := func(r evolved) float64 { return float64(r.deaths) }
			day30 := func(r evolved) float64 { return float64(r.day30) }
			day120 := func(r evolved) float64 { return float64(r.day120) }
			judge := func(ok bool, format string, args ...any) {
				t.Helper()
				if text := fmt.Sprintf(format, args...); ok {
					t.Log("ok: " + text)
				} else {
					t.Error("NOT ENOUGH: " + text)
				}
			}
			most := (seeds*8 + 9) / 10
			noWorse := func(than, how int) {
				judge(mean(how, deaths) <= mean(than, deaths), "deaths %.1f, were %.1f", mean(how, deaths), mean(than, deaths))
				judge(mean(how, day30) >= mean(than, day30), "people on day 30 %.1f, were %.1f", mean(how, day30), mean(than, day30))
				judge(mean(how, day120) >= mean(than, day120), "people on day 120 %.1f, were %.1f", mean(how, day120), mean(than, day120))
			}
			for _, how := range []int{still, on} {
				t.Logf("map %d, %s:", size, names[how])
				n := count(func(i int) bool { r := runs[how][i]; return r.stone > 1 && r.stone <= 90 })
				judge(n >= most, "a stone village by day 90 on %d of %d", n, seeds)
				n = count(func(i int) bool { return runs[how][i].stone == 1 })
				judge(n == 0, "a stone village on day 1 on %d", n)
				n = count(func(i int) bool { return runs[how][i].late > 0 })
				judge(n >= most, "upgrades finished after day 90 on %d of %d", n, seeds)
			}
			t.Logf("map %d, rebuild 1 against rebuild 0:", size)
			noWorse(still, on)
			n := count(func(i int) bool { return runs[on][i].walk < runs[still][i].walk })
			judge(n >= most, "less walking on %d of %d", n, seeds)
		})
	}
}

// Point 8, on a village of its own accord: the first upgrade, move and
// demolition of seed 8, each saved halfway. The window is 200 days:
// families' own houses slow seed 8's road to the stone village by a
// few days, and the first move and demolition come after it.
func TestEvolveSaveAndReplay(t *testing.T) {
	w := sized(8, 64)
	w.SetRule("day_talk", 0)  // seed 8 does all three before day talk
	w.SetRule("own_plans", 0) // and before plans of their own
	if err := w.SetRule("rebuild", 1); err != nil {
		t.Fatal(err)
	}
	docs := map[string]sim.SaveDoc{}
	for i := 0; i < 200*sim.DayTicks && len(docs) < 3; i++ {
		w.Tick()
		for _, b := range w.Buildings() {
			if _, ok := docs[b.Task]; !ok && b.Task != "" && b.Work > 0 {
				docs[b.Task] = roundTrip(t, w.Snapshot())
			}
		}
	}
	if len(docs) < 3 {
		t.Fatalf("in 200 days only %d of an upgrade, a move and a demolition", len(docs))
	}
	end := w.TickCount() + 2*sim.DayTicks
	ticks(w, end-w.TickCount())
	for task, doc := range docs {
		t.Run(task, func(t *testing.T) {
			t.Parallel()
			half, err := sim.LoadSave(doc)
			if err != nil {
				t.Fatal(err)
			}
			half.SetBrain(llm.NewStub(1))
			if ticks(half, end-half.TickCount()); half.StateHash() != w.StateHash() {
				t.Errorf("state %016x, without the save %016x", half.StateHash(), w.StateHash())
			}
			if r := sim.ReplaySave(doc); !r.OK {
				t.Errorf("it does not replay: tick %d %v", r.DifferTick, r.Err)
			}
		})
	}
}

package sim_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// The proof for the rules `evolve` and `rebuild`, written down before the first
// line of the feature and before any tuning. The stub brain plays 120 days on
// maps of 64 and of 128, and every point has to hold on each of the two sizes.
// Numbers are tuned on seeds 1-10 only; seeds 21-30 are run once at the end and
// reported whatever they say.
//
//  1. evolve 0: the same state hash as before the change, on seeds 1-20.
//  2. evolve 1 against 0: no more deaths in all, and on average no fewer people
//     alive on day 30 and on day 120.
//  3. At least 8 of 10 villages are a stone village by day 90 and none is on
//     day 1. At least 8 of 10 finish an upgrade between day 90 and day 120.
//  4. On average fewer squares under houses per person on day 120 than with
//     evolve 0.
//  5. rebuild 1 against 0, both with evolve 1: fewer squares walked per person
//     per day between day 90 and day 120 on at least 8 of 10 seeds, no more
//     deaths and no fewer people. If this fails, rebuild is 0 by default. It
//     did, on seeds 21-30: 9 of 10 on maps of 128, but 5 of 10 on maps of 64.
//  6. No building is moved twice within 30 days.
//  7. After every tick: nobody is cut off, nobody who had a home has none, and
//     the store holds no less than before but for what people ate and took.
//  8. Saved halfway through an upgrade, a demolition and a move, and loaded, a
//     village has the state hashes of one that was never saved. It replays.

// The state hashes of the base branch (1595467), layout 1, seeds 1-20.
var beforeEvolve = map[int]struct{ day30, day120 [20]uint64 }{
	64: {
		day30: [20]uint64{
			0x8281a21dbb355977, 0x3f2588eb1557ac9a, 0x46ee04f7249b0116, 0xba4bd7aa744bc3f6,
			0xdeb0683456dd9837, 0x5d999f3149eccaee, 0x28071b4e2067fc79, 0x527ae18a9acc987a,
			0xe2e9af706bc0ed51, 0x589c0d113a3121e5, 0x743d238c4cca7fc3, 0x78ff339cc27a621a,
			0x8f4aa13d293bd944, 0x8712118863885cc5, 0xca2b535bef6d5f12, 0x1c14909ca32311ad,
			0x1511a820bb3183e6, 0x5d2fbcb4dd1ed894, 0xc2c9cfaf06a2c26c, 0x0e0a998ace8ac859,
		},
		day120: [20]uint64{
			0x3bf12aca452faa56, 0x16de736e2d1515ea, 0x99455a795de12a1a, 0x2c269b17ffde9c35,
			0x0edb17adc34c68d2, 0xd7429169b2e2554f, 0x1b4f4e0c13152340, 0x4bdeb2d798181019,
			0x08cc8ce524df776a, 0x5e4334570df0cfd8, 0x2e415ea7a88e569a, 0xa9255f41caffd07a,
			0xd87ff59f6d1364c0, 0x6c0dbcda7071e5b6, 0x42f70cb7f490931a, 0x758a3ee9f450c83f,
			0x68095cb27a16458f, 0xb7e9ce36563f3c01, 0x09a20e1ed9d3562a, 0xc1819eccb3b9e95b,
		},
	},
	128: {
		day30: [20]uint64{
			0x98deaaecf9fb6b32, 0xad491ada4204210b, 0x68de6886ca36814b, 0xfd59b6fc663eddd5,
			0xaa0bbeda3494ff44, 0x81460013a6181146, 0x19f71515788c3102, 0x9ee27bbb250e8abe,
			0x4cf5994f007dbd98, 0x7241b12330ebd64b, 0xac0bb0fe1c010791, 0xfde9b3a6a49f1c8b,
			0x0809c87f7df012c4, 0x7a800cd02d05f6d9, 0x993600dfd4fff93f, 0xb3c99aac369b414d,
			0x3e2331b929a257da, 0xe8b11330275e8485, 0xa05661dc898955e0, 0xfa770a0fd9f899d6,
		},
		day120: [20]uint64{
			0x98d5885c3a5a59b1, 0x9c10dadebfb349c6, 0x46578f6bfd74301b, 0x5044b714f09410d4,
			0x2812fb0760f63018, 0x6d1a3354a5f0d8bc, 0x7244c213259ceeaa, 0x56d83e70e441373d,
			0x260f94b691b4da9a, 0x29b17748e6238926, 0xf50eecce1eceac00, 0x441e6c2a7cb67733,
			0x8f6e7fdfc2faf626, 0xf4c9057133281d06, 0x250904ac865aa45f, 0xed178cea92648b8f,
			0x7c06aa7ffaae807c, 0x2ed8e4a53151f440, 0xf60643f9440470db, 0x35d1a9507543c2be,
		},
	},
}

// Point 1. The 120 days take minutes: EVOLVE_PROOF=1-10 plays them too.
func TestEvolveOffIsTheOldGame(t *testing.T) {
	for size, want := range beforeEvolve {
		for i := range want.day30 {
			t.Run(fmt.Sprintf("%d-seed%d", size, i+1), func(t *testing.T) {
				if size != 64 && os.Getenv("EVOLVE_PROOF") == "" {
					t.Skip("EVOLVE_PROOF=1-10 runs it")
				}
				t.Parallel()
				w := sized(int64(i+1), size, 1)
				if err := w.SetRule("evolve", 0); err != nil {
					t.Fatal(err)
				}
				w.SetRule("years", 0)
				w.SetRule("tidy", 0)       // the proof hashes are the ones from before it
				w.SetRule("writing", 0)    // and from before writing
				w.SetRule("land", 0)       // and from before land
				w.SetRule("care", 0)       // and long lives
				w.SetRule("real_names", 0) // and old seed names
				w.SetRule("go_home", 0)    // and from before go_home
				w.SetRule("life_days", 120)
				w.SetRule("child_days", 12)
				if ticks(w, month); w.StateHash() != want.day30[i] {
					t.Fatalf("state %016x after 30 days, was %016x", w.StateHash(), want.day30[i])
				}
				if os.Getenv("EVOLVE_PROOF") == "" {
					return
				}
				if ticks(w, 90*sim.DayTicks); w.StateHash() != want.day120[i] {
					t.Errorf("state %016x after 120 days, was %016x", w.StateHash(), want.day120[i])
				}
			})
		}
	}
}

// evolved is what became of one village in 120 days.
type evolved struct {
	deaths, day30, day120    int // people
	stone                    int // the day the stone village came, 0 for never
	upgrades, late           int // finished, and those between day 90 and 120
	moves, demolished, stuck int // stuck: work that was open for more than ten days
	land, walk               float64
	bad                      string
}

func evolveRun(seed int64, size, evolve, rebuild int) (r evolved) {
	w := sized(seed, size, 1)
	for name, v := range map[string]int{"evolve": evolve, "rebuild": rebuild} {
		if err := w.SetRule(name, v); err != nil {
			panic(err)
		}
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
			if evolve > 0 && r.bad == "" {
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

// Points 2 to 7. EVOLVE_PROOF=1-10 plays seeds 1 to 10: 60 villages in all.
func TestEvolveProof(t *testing.T) {
	var from, to int
	if n, _ := fmt.Sscanf(os.Getenv("EVOLVE_PROOF"), "%d-%d", &from, &to); n != 2 || to < from {
		t.Skip("EVOLVE_PROOF=1-10 runs it")
	}
	seeds := to - from + 1
	const off, still, on = 0, 1, 2 // evolve 0, evolve 1 without rebuild and with it
	names := []string{"evolve 0", "evolve 1, rebuild 0", "evolve 1, rebuild 1"}
	for _, size := range []int{64, 128} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			t.Parallel()
			var runs [3][]evolved
			t.Run("runs", func(t *testing.T) {
				for how := range runs {
					runs[how] = make([]evolved, seeds)
					for i := range runs[how] {
						t.Run(fmt.Sprintf("%s, seed %d", names[how], from+i), func(t *testing.T) {
							t.Parallel()
							runs[how][i] = evolveRun(int64(from+i), size, min(how, 1), how/2)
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
			land := func(r evolved) float64 { return r.land }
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
				t.Logf("map %d, %s against evolve 0:", size, names[how])
				noWorse(off, how)
				n := count(func(i int) bool { r := runs[how][i]; return r.stone > 1 && r.stone <= 90 })
				judge(n >= most, "a stone village by day 90 on %d of %d", n, seeds)
				n = count(func(i int) bool { return runs[how][i].stone == 1 })
				judge(n == 0, "a stone village on day 1 on %d", n)
				n = count(func(i int) bool { return runs[how][i].late > 0 })
				judge(n >= most, "upgrades finished after day 90 on %d of %d", n, seeds)
				judge(mean(how, land) < mean(off, land), "squares under houses per person %.2f, were %.2f", mean(how, land), mean(off, land))
			}
			t.Logf("map %d, rebuild 1 against rebuild 0:", size)
			noWorse(still, on)
			n := count(func(i int) bool { return runs[on][i].walk < runs[still][i].walk })
			judge(n >= most, "less walking on %d of %d", n, seeds)
		})
	}
}

// Point 8, on a village of its own accord: the first upgrade, move and
// demolition of seed 1, each saved halfway.
func TestEvolveSaveAndReplay(t *testing.T) {
	w := sized(1, 64, 1)
	if err := w.SetRule("rebuild", 1); err != nil {
		t.Fatal(err)
	}
	w.SetRule("care", 0)       // from before long lives
	w.SetRule("real_names", 0) // and old seed names
	w.SetRule("go_home", 0)    // and from before go_home
	w.SetRule("life_days", 120)
	w.SetRule("child_days", 12)
	docs := map[string]sim.SaveDoc{}
	for i := 0; i < 80*sim.DayTicks && len(docs) < 3; i++ {
		w.Tick()
		for _, b := range w.Buildings() {
			if _, ok := docs[b.Task]; !ok && b.Task != "" && b.Work > 0 {
				docs[b.Task] = roundTrip(t, w.Snapshot())
			}
		}
	}
	if len(docs) < 3 {
		t.Fatalf("in 80 days only %d of an upgrade, a move and a demolition", len(docs))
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

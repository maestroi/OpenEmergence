package sim_test

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// sized is a new world of that size with the stub brain, before the rules town,
// nature, people and disasters (the proof hashes are the ones from before them).
func sized(seed int64, size, layout int) *sim.World {
	w := sim.NewWorldSized(seed, 20, 1, size)
	if err := w.SetRule("layout", layout); err != nil {
		panic(err)
	}
	for _, later := range []string{"town", "nature", "people", "disasters"} {
		if err := w.SetRule(later, 0); err != nil {
			panic(err)
		}
	}
	if err := w.SetRule("tidy", 0); err != nil { // the proof hashes are the ones from before it
		panic(err)
	}
	w.SetBrain(llm.NewStub(seed))
	return w
}

func ticks(w *sim.World, n int) {
	for i := 0; i < n; i++ {
		w.Tick()
	}
}

// The state after 30 days on seeds 1-10 before maps had a size, for layout 0
// and layout 1.
var hashes64 = [2][10]uint64{
	{
		0x95b033ea25bfe45d,
		0xbf6a875688d892cd,
		0x40c894601fc0c5a2,
		0xba711679adf622bd,
		0xd58a75d981178bdd,
		0x18b8ab0d6c8572f2,
		0x57967aeef343a0e2,
		0xe56b7a2247b6c8c6,
		0x6bf460a65707fcd2,
		0x3d2169ca79a5e5af,
	},
	{
		0x8281a21dbb355977,
		0x3f2588eb1557ac9a,
		0x46ee04f7249b0116,
		0xba4bd7aa744bc3f6,
		0xdeb0683456dd9837,
		0x5d999f3149eccaee,
		0x28071b4e2067fc79,
		0x527ae18a9acc987a,
		0xe2e9af706bc0ed51,
		0x589c0d113a3121e5,
	},
}

func TestMapSize64IsTheOldGame(t *testing.T) {
	for layout, want := range hashes64 {
		for i, want := range want {
			t.Run(fmt.Sprintf("layout%d-seed%d", layout, i+1), func(t *testing.T) {
				t.Parallel()
				w := sized(int64(i+1), 64, layout)
				w.Rules().Set("evolve", 0)
				w.Rules().Set("years", 0)
				w.Rules().Set("writing", 0)    // the proof hashes are the ones from before writing
				w.Rules().Set("land", 0)       // and from before land
				w.Rules().Set("care", 0)       // and long lives
				w.Rules().Set("real_names", 0) // and old seed names
				w.Rules().Set("go_home", 0)    // and from before go_home
				w.Rules().Set("life_days", 120)
				w.Rules().Set("child_days", 12)
				if ticks(w, month); w.StateHash() != want {
					t.Errorf("state %016x after 30 days, was %016x", w.StateHash(), want)
				}
			})
		}
	}
}

func roundTrip(t *testing.T, doc sim.SaveDoc) sim.SaveDoc {
	t.Helper()
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	var out sim.SaveDoc
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// A save from before maps had a size is a 64 map, and goes on as one.
func TestMapSizeOldSaveIs64(t *testing.T) {
	w := sized(1, 64, 1)
	ticks(w, 500)
	b, err := json.Marshal(w.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	if raw["size"] != 64.0 {
		t.Errorf("a new save says size %v, want 64", raw["size"])
	}
	doc := roundTrip(t, w.Snapshot())
	doc.Size = 0
	old, err := sim.LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	if old.Size() != 64 || old.StateHash() != w.StateHash() {
		t.Errorf("a save without a size loads as %d, state %016x, want 64 and %016x", old.Size(), old.StateHash(), w.StateHash())
	}
	if r := sim.ReplaySave(doc); !r.OK {
		t.Errorf("a save without a size does not replay: tick %d, %v", r.DifferTick, r.Err)
	}
	for _, bad := range []int{65, 128, -64} { // 128 has four times the tiles
		doc.Size = bad
		if _, err := sim.LoadSave(doc); err == nil {
			t.Errorf("a save of 64x64 tiles that says size %d loads", bad)
		}
		if r := sim.ReplaySave(doc); r.OK {
			t.Errorf("a save of 64x64 tiles that says size %d replays", bad)
		}
	}
}

func TestMapSizeSaveHalfwayAndReplay(t *testing.T) {
	for _, size := range []int{96, 128} {
		for seed := int64(1); seed <= 3; seed++ {
			for layout := 0; layout <= 1; layout++ {
				t.Run(fmt.Sprintf("%d-seed%d-layout%d", size, seed, layout), func(t *testing.T) {
					t.Parallel()
					w := sized(seed, size, layout)
					ticks(w, month/2+50) // in the middle of a day, with people on their way
					half, err := sim.LoadSave(roundTrip(t, w.Snapshot()))
					if err != nil {
						t.Fatal(err)
					}
					if half.Size() != size {
						t.Fatalf("saved %d, loaded %d", size, half.Size())
					}
					half.SetBrain(llm.NewStub(seed))
					for i := w.TickCount(); i < month; i++ {
						w.Tick()
						if half.Tick(); w.StateHash() != half.StateHash() {
							t.Fatalf("the loaded world differs at tick %d", i+1)
						}
					}
					again := sized(seed, size, layout)
					if ticks(again, month); again.StateHash() != w.StateHash() {
						t.Error("the same seed, size and rules give another village")
					}
					if r := sim.ReplaySave(roundTrip(t, half.Snapshot())); !r.OK {
						t.Errorf("the replay differs at tick %d: %v", r.DifferTick, r.Err)
					}
				})
			}
		}
	}
}

// The older engine loses who was asked last when it loads a save, on every map,
// so it is only replayed.
func TestMapSizeReplaysTheOlderEngine(t *testing.T) {
	for _, size := range []int{96, 128} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			t.Parallel()
			w := sized(2, size, 1)
			w.SetRule("shifts", 0)
			ticks(w, 10*sim.DayTicks)
			if r := sim.ReplaySave(roundTrip(t, w.Snapshot())); !r.OK {
				t.Errorf("the replay differs at tick %d: %v", r.DifferTick, r.Err)
			}
		})
	}
}

func TestMapSizeIsInTheHash(t *testing.T) {
	seen := map[uint64]int{}
	for _, size := range sim.MapSizes {
		h := sized(1, size, 1).StateHash()
		if other, ok := seen[h]; ok {
			t.Errorf("sizes %d and %d have the same state", size, other)
		}
		seen[h] = size
	}
}

func TestMapSizeNobodyIsEverCutOff(t *testing.T) {
	for _, size := range []int{96, 128} {
		for seed := int64(1); seed <= 2; seed++ {
			t.Run(fmt.Sprintf("%d-%d", size, seed), func(t *testing.T) {
				t.Parallel()
				w := sized(seed, size, 1)
				for i := 1; i <= month; i++ {
					if w.Tick(); w.CutOff() != "" {
						t.Fatalf("tick %d: %s", i, w.CutOff())
					}
				}
			})
		}
	}
}

// TestMapSizeProof plays every size for 30 and 120 days and compares them. It
// takes minutes, so it runs on request: MAPSIZE_PROOF=1-10.
func TestMapSizeProof(t *testing.T) {
	var from, to int
	if _, err := fmt.Sscanf(os.Getenv("MAPSIZE_PROOF"), "%d-%d", &from, &to); err != nil {
		t.Skip("MAPSIZE_PROOF=1-10 runs it")
	}
	type row struct {
		alive, deaths, births, houses, stores int
		walked, seconds                       float64
		cut                                   string
	}
	days := []int{30, 120}
	n := to - from + 1
	got := make([][][2]row, len(sim.MapSizes))
	var wg sync.WaitGroup
	slots := make(chan bool, 4) // few enough to leave the clock alone
	for k, size := range sim.MapSizes {
		got[k] = make([][2]row, n)
		for s := range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				slots <- true
				defer func() { <-slots }()
				w := sized(int64(from+s), size, 1)
				people, cut := 0, ""
				var busy time.Duration
				for i, d := 0, 0; d < len(days); i++ {
					began := time.Now()
					w.Tick()
					busy += time.Since(began)
					people += w.Survivors()
					if cut == "" {
						cut = w.CutOff()
					}
					if i+1 < days[d]*sim.DayTicks {
						continue
					}
					r := row{alive: w.Survivors(), deaths: len(w.Deaths()), births: w.Births(), seconds: busy.Seconds(), cut: cut}
					r.walked = float64(w.SquaresWalked()) * sim.DayTicks / float64(people)
					for _, b := range w.Buildings() {
						if b.Done && b.Kind == "house" {
							r.houses++
						} else if b.Done && b.Kind == "storehouse" {
							r.stores++
						}
					}
					got[k][s][d] = r
					d++
				}
			}()
		}
	}
	wg.Wait()
	var table strings.Builder
	var sum [3][2]row
	for d := range days {
		fmt.Fprintf(&table, "\nday %d\nsize seed alive deaths births houses stores walked seconds\n", days[d])
		for k, size := range sim.MapSizes {
			a := &sum[k][d]
			for s, r := range got[k] {
				fmt.Fprintf(&table, "%4d %4d %5d %6d %6d %6d %6d %6.1f %7.2f %s\n", size, from+s, r[d].alive, r[d].deaths, r[d].births, r[d].houses, r[d].stores, r[d].walked, r[d].seconds, r[d].cut)
				a.alive, a.deaths, a.births, a.houses, a.stores = a.alive+r[d].alive, a.deaths+r[d].deaths, a.births+r[d].births, a.houses+r[d].houses, a.stores+r[d].stores
				a.walked, a.seconds = a.walked+r[d].walked, a.seconds+r[d].seconds
				if r[d].cut != "" {
					t.Errorf("size %d seed %d: %s", size, from+s, r[d].cut)
				}
			}
		}
		for k, size := range sim.MapSizes {
			a, f := sum[k][d], float64(n)
			fmt.Fprintf(&table, "%4d mean %5.1f %6.1f %6.1f %6.1f %6.1f %6.1f %7.2f\n", size, float64(a.alive)/f, float64(a.deaths)/f, float64(a.births)/f, float64(a.houses)/f, float64(a.stores)/f, a.walked/f, a.seconds/f)
			if a.alive < sum[0][d].alive || a.deaths > sum[0][d].deaths {
				t.Errorf("day %d: size %d has %d alive and %d deaths, 64 has %d and %d", days[d], size, a.alive, a.deaths, sum[0][d].alive, sum[0][d].deaths)
			}
		}
	}
	if a, b := sum[2][0].seconds, sum[0][0].seconds; a > 4*b {
		t.Errorf("30 days on 128 take %.1f times as long as on 64", a/b)
	}
	t.Log(table.String())
}

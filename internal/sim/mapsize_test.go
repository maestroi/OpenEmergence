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

// sized is a new world of that size with the stub brain, pinned to
// people_max 60: tests built on it are not about growth.
func sized(seed int64, size int) *sim.World {
	w := sim.NewWorldSized(seed, 20, 1, size)
	_ = w.SetRule("people_max", 60)
	w.SetBrain(llm.NewStub(seed))
	return w
}

func ticks(w *sim.World, n int) {
	for i := 0; i < n; i++ {
		w.Tick()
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

// A save whose map is not the size it says does not load.
func TestMapSizeWrongInASave(t *testing.T) {
	w := sized(1, 64)
	ticks(w, 50)
	doc := roundTrip(t, w.Snapshot())
	if doc.Size != 64 {
		t.Errorf("a save says size %d, want 64", doc.Size)
	}
	for _, bad := range []int{0, 65, 128, -64} { // 128 has four times the tiles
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
			t.Run(fmt.Sprintf("%d-seed%d", size, seed), func(t *testing.T) {
				t.Parallel()
				w := sized(seed, size)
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
				again := sized(seed, size)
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

// The older engine loses who was asked last when it loads a save, on every map,
// so it is only replayed.
func TestMapSizeReplaysTheOlderEngine(t *testing.T) {
	for _, size := range []int{96, 128} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			t.Parallel()
			w := sized(2, size)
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
		h := sized(1, size).StateHash()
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
				w := sized(seed, size)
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
				w := sized(int64(from+s), size)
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

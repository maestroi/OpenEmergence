package sim_test

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"sync"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

var tidyOffHashes = map[int64]uint64{
	1: 0x87a5119c91ed12b1,
	2: 0x6446fdf0c86d8c06,
	3: 0x8745213bb4c52eba,
}

func tidyWorld(seed int64, tidy int) *sim.World {
	w := sim.NewWorld(seed)
	if err := w.SetRule("tidy", tidy); err != nil {
		panic(err)
	}
	w.SetBrain(llm.NewStub(seed))
	return w
}

func TestTidyOffIsTheOldGame(t *testing.T) {
	for seed, want := range tidyOffHashes {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			w := tidyWorld(seed, 0)
			w.SetRule("writing", 0)    // the proof hashes are the ones from before writing
			w.SetRule("land", 0)       // and from before land
			w.SetRule("care", 0)       // and long lives
			w.SetRule("real_names", 0) // and old seed names
			w.SetRule("go_home", 0)    // and from before go_home
			w.SetRule("life_days", 120)
			w.SetRule("child_days", 12)
			for i := 0; i < 30*sim.DayTicks; i++ {
				w.Tick()
			}
			if got := w.StateHash(); got != want {
				t.Errorf("state %016x after 30 days, was %016x", got, want)
			}
		})
	}
}

func TestTidyOldSaveLoadsOff(t *testing.T) {
	w := tidyWorld(1, 0)
	for i := 0; i < 200; i++ {
		w.Tick()
	}
	doc := w.Snapshot()
	doc.Rules = slices.DeleteFunc(doc.Rules, func(r sim.SaveRule) bool { return r.Name == "tidy" || r.Name == "crop_cost" })
	loaded, err := sim.LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Rule("tidy"); got != 0 {
		t.Fatalf("a save without the rule loads with tidy %d, want 0", got)
	}
}

func TestTidySwitchedOnInAnOldVillage(t *testing.T) {
	w := tidyWorld(2, 0)
	for i := 0; i < 20*sim.DayTicks; i++ {
		w.Tick()
	}
	old := append([]sim.FieldTile(nil), w.Field()...)
	if err := w.SetRule("tidy", 1); err != nil {
		t.Fatal(err)
	}
	w.SetBrain(llm.NewStub(2))
	for i := 0; i < 10*sim.DayTicks; i++ {
		w.Tick()
	}
	now := w.Field()
	if len(now) < len(old) {
		t.Fatal("old field squares disappeared after switching tidy on")
	}
	for i, f := range old {
		if now[i].X != f.X || now[i].Y != f.Y {
			t.Errorf("old field square %d moved from %d,%d to %d,%d", i, f.X, f.Y, now[i].X, now[i].Y)
		}
	}
}

func TestTidySaveHalfwayAndReplay(t *testing.T) {
	w := tidyWorld(1, 1)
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

func playTidy(seed int64, tidy, days int) tidyScore {
	w := tidyWorld(seed, tidy)
	w.SetRule("land", 0)       // it needs tidy: compare tidy alone
	w.SetRule("care", 0)       // and long lives
	w.SetRule("real_names", 0) // and old seed names
	w.SetRule("go_home", 0)    // and from before go_home
	w.SetRule("life_days", 120)
	w.SetRule("child_days", 12)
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

func TestTidyProof(t *testing.T) {
	from, to, days := 1, 3, 40
	if os.Getenv("TIDY_PROOF") != "" {
		from, to, days = 1, 20, 200
	}
	off := make([]tidyScore, to-from+1)
	on := make([]tidyScore, to-from+1)
	var wg sync.WaitGroup
	for s := range off {
		wg.Add(2)
		go func() {
			defer wg.Done()
			off[s] = playTidy(int64(from+s), 0, days)
		}()
		go func() {
			defer wg.Done()
			on[s] = playTidy(int64(from+s), 1, days)
		}()
	}
	wg.Wait()
	var popOff, popOn, hungOff, hungOn, stOff, stOn float64
	table := "seed | alive hunger starved for tidy 0 | tidy 1\n"
	for s := range off {
		table += fmt.Sprintf("%4d | %2d %8.4f %2d | %2d %8.4f %2d\n", from+s, off[s].alive, off[s].hunger, off[s].starve, on[s].alive, on[s].hunger, on[s].starve)
		popOff += float64(off[s].alive)
		popOn += float64(on[s].alive)
		hungOff += off[s].hunger
		hungOn += on[s].hunger
		stOff += float64(off[s].starve)
		stOn += float64(on[s].starve)
	}
	n := float64(len(off))
	table += fmt.Sprintf("mean alive %.1f/%.1f hunger %.3f/%.3f starved %.1f/%.1f\n", popOff/n, popOn/n, hungOff/n, hungOn/n, stOff/n, stOn/n)
	t.Log("\n" + table)
	if popOn+0.01 < popOff {
		t.Errorf("tidy 1 has fewer people: %.1f against %.1f\n%s", popOn/n, popOff/n, table)
	}
	if hungOn/n > hungOff/n+0.01 {
		t.Errorf("tidy 1 is hungrier: %.1f against %.1f\n%s", hungOn/n, hungOff/n, table)
	}
}

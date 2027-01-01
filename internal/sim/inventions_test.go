package sim_test

import (
	"slices"
	"strings"
	"sync"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

var withInventions = map[string]int{"inventions": 1}

// With the rule off nobody has an idea, and nothing of it is in the save.
func TestInventionsOff(t *testing.T) {
	w := peopled(t, 1, 64, nil)
	ticks(w, 60*sim.DayTicks)
	doc := w.Snapshot()
	if doc.Inventions != nil || len(w.Inventions()) > 0 {
		t.Error("there are inventions with the rule off")
	}
	for i, v := range doc.Villagers {
		if v.Inventor != nil || w.TryLine(i) != "" {
			t.Errorf("%s has an idea with the rule off", v.Name)
		}
	}
}

// watchful is the built-in brain. It looks whether somebody waits for a job
// choice while a question about an invention is asked.
type watchful struct {
	*llm.Stub
	w       *sim.World
	waiting []string
}

func (b *watchful) Choose(v sim.ChoiceView) (sim.Choice, error) {
	if v.Slot == "invent" {
		for i, o := range b.w.Villagers() {
			if b.w.Shift(i).Need && !o.Dead && !o.Sleeping && !b.w.Reacting(i) {
				b.waiting = append(b.waiting, o.Name)
			}
		}
	}
	return b.Stub.Choose(v)
}

// Twelve villages of 400 days find different things in a different order.
func TestInventionsTwelve(t *testing.T) {
	const seeds = 12
	runs, brains := make([]inventRun, seeds), make([]*watchful, seeds)
	var wg sync.WaitGroup
	for k := range runs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := peopled(t, int64(k+1), 64, withInventions)
			brains[k] = &watchful{Stub: llm.NewStub(int64(k + 1)), w: w}
			w.SetBrain(brains[k])
			runs[k] = playOn(w, 400)
		}()
	}
	wg.Wait()
	two, trials, failed, again, orders := 0, 0, 0, 0, map[string]int{}
	for k, r := range runs {
		s := r.stats
		if s.Ideas == 0 {
			t.Errorf("seed %d: nobody had an idea", k+1)
		}
		if len(r.found) >= 2 {
			two++
		}
		if n := len(inventionKeys); len(r.found) == n && r.found[n-1].Day < 200 {
			t.Errorf("seed %d found everything by day %d", k+1, r.found[n-1].Day)
		}
		order := ""
		for _, d := range r.found {
			order += d.Key + " "
			if d.By == "" {
				t.Errorf("seed %d: nobody found %s", k+1, d.Key)
			}
		}
		orders[order]++
		trials, failed, again = trials+s.Trials, failed+s.Failed, again+s.Again
		if 10*s.Asked > r.asks-s.Asked {
			t.Errorf("seed %d: %d questions about inventions beside %d others", k+1, s.Asked, r.asks-s.Asked)
		}
		if len(brains[k].waiting) > 0 {
			t.Errorf("seed %d: %v waited for a job choice behind an invention", k+1, brains[k].waiting)
		}
	}
	if two < 9 {
		t.Errorf("only %d of %d villages found two inventions", two, seeds)
	}
	if 3*failed < trials || again == 0 {
		t.Errorf("%d of %d trials failed, %d worked after a failure", failed, trials, again)
	}
	for order, n := range orders {
		if n > 3 {
			t.Errorf("%d villages found the same in the same order: %s", n, order)
		}
	}
	t.Logf("%d villages with two or more, %d trials, %d failed, %d worked after a failure, %d orders", two, trials, failed, again, len(orders))
}

// A village saved with a trial half done goes on like one that was never saved,
// and it replays.
func TestInventionsSaves(t *testing.T) {
	w := peopled(t, 1, 64, withInventions)
	trial := func() bool {
		for i := range w.Villagers() {
			if in := w.Inventor(i); in.Trial && in.Work > 2 {
				return true
			}
		}
		return false
	}
	for range 3 {
		for !trial() {
			if w.Tick(); w.CurrentTick() > 200*sim.DayTicks {
				t.Fatal("no trial in 200 days")
			}
		}
		loaded := load(t, w.Snapshot())
		for range 6 * sim.DayTicks {
			w.Tick()
			loaded.Tick()
			if w.StateHash() != loaded.StateHash() {
				t.Fatalf("tick %d: the loaded village differs from the one that was never saved", w.CurrentTick())
			}
		}
	}
	for !trial() {
		w.Tick()
	}
	if r := sim.ReplaySave(roundTrip(t, w.Snapshot())); !r.OK {
		t.Errorf("replay differs at tick %d (%v)", r.DifferTick, r.Err)
	}
}

// What only one person knows dies with them, and comes back from the book.
func TestInventionsLostAndBack(t *testing.T) {
	w := peopled(t, 1, 64, withInventions)
	key := ""
	for key == "" {
		if ticks(w, sim.DayTicks); w.CurrentTick() > 350*sim.DayTicks {
			t.Fatal("no book about an invention in 350 days")
		}
		for _, b := range w.Buildings() {
			for _, bk := range b.Books {
				if slices.Contains(inventionKeys, bk.Subject) {
					key = bk.Subject
				}
			}
		}
	}
	who, said := w.LeaveOneKnower(key), ""
	listen := func(until func() bool, days int) bool {
		for range days * sim.DayTicks {
			for _, e := range w.Tick() {
				said += e.Reason + "\n"
			}
			if until() {
				return true
			}
		}
		return false
	}
	if !listen(func() bool { return !w.KnowsNow(key) }, 2) {
		t.Fatalf("%s still lives, or %s is still known", who, key)
	}
	if want := who + " was the last who knew about " + sim.InventionName(key) + "."; !strings.Contains(said, want) {
		t.Errorf("the feed does not say %q", want)
	}
	if !listen(func() bool { return w.KnowsNow(key) }, 40) {
		t.Fatalf("nobody learned %s from the book in 40 days", key)
	}
	if want := " learned about " + sim.InventionName(key) + " from "; !strings.Contains(said, want) {
		t.Errorf("the feed does not say %q", want)
	}
}

// A pit makes room for food, and is gone after a year.
func TestInventionsRoom(t *testing.T) {
	w := peopled(t, 1, 64, withInventions)
	ticks(w, 30*sim.DayTicks)
	x, y := -1, -1
	size := w.Size()
	for i, kind := range w.Tiles() {
		if kind == sim.Grass && w.Free(i%size, i/size) {
			x, y = i%size, i/size
			break
		}
	}
	before := w.FoodRoom()
	w.PutMade(sim.Made{Kind: sim.Pits, X: x, Y: y, Since: w.CurrentTick()})
	if got := w.FoodRoom() - before; got <= 0 {
		t.Errorf("a pit gives room for %d", got)
	}
	ticks(w, 41*sim.DayTicks)
	for _, m := range w.Inventions() {
		if m.Kind == sim.Pits && m.X == x && m.Y == y {
			t.Error("the pit is still there after a year")
		}
	}
}

// The inventions' own code takes at most 3% of the time.
func TestInventionsStayFast(t *testing.T) {
	w := peopled(t, 2, 64, withInventions)
	share := costShare(t, `/inventions\.go|llm\.(stubInvent|inventPrompt)`, func() { ticks(w, 300*sim.DayTicks) })
	t.Logf("inventions take %.1f%% of the time of 300 days", share)
	if share > 3 {
		t.Errorf("inventions take %.1f%% of the time, want at most 3%%", share)
	}
}

// What the state hash keeps of the inventions is what it would work out now,
// in every tick of a village that finds things, makes them and loses them.
func TestInventionsKeptSums(t *testing.T) {
	w := peopled(t, 1, 64, withInventions)
	for range 150 * sim.DayTicks {
		w.Tick()
		if stale := w.StaleHash(); stale != "" {
			t.Fatal(stale)
		}
	}
	if s := w.InventionStats(); s.Trials == 0 || len(w.Inventions()) == 0 {
		t.Error("nothing was tried or made, so this test saw no change")
	}
}

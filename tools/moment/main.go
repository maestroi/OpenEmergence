// Command moment saves a village at a moment when people react to a birth, a
// fire or a death, and prints its tick. At a birth or a death two visitors stand
// together, at a fire one or
// more (-people) walk there or stand there, and three ticks later
// that is still so: a check loads the save and pauses it a few ticks on. Which
// tick that is differs with every change to how villages live, so the checks ask
// for it instead of holding it.
//
//	go run ./tools/moment -kind birth -save FILE [-alone]
//
// With -alone it is one person who stands there, with nobody near. It is the
// first of the villages 1 to 40 that has the moment in 300 days, without plans
// of their own (own_plans 0).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"sync"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

var atFire int

func main() {
	kind := flag.String("kind", "birth", "birth, fire or death")
	save := flag.String("save", "", "write the save to FILE")
	alone := flag.Bool("alone", false, "one person, with nobody near")
	flag.IntVar(&atFire, "people", 1, "how many people at a fire")
	flag.Parse()
	type found struct {
		tick int
		doc  sim.SaveDoc
		ok   bool
	}
	side := runtime.NumCPU() // villages side by side; the first seed that has it counts
	for first := 1; first <= 40; first += side {
		all := make([]found, min(side, 41-first))
		var wg sync.WaitGroup
		for i := range all {
			wg.Add(1)
			go func() {
				defer wg.Done()
				all[i].tick, all[i].doc, all[i].ok = find(int64(first+i), *kind, *alone)
			}()
		}
		wg.Wait()
		for _, f := range all {
			if !f.ok {
				continue
			}
			b, err := json.Marshal(f.doc)
			if err == nil {
				err = os.WriteFile(*save, b, 0o644)
			}
			if err != nil {
				fail(err)
			}
			fmt.Println(f.tick)
			return
		}
	}
	fail(fmt.Errorf("no moment with people at a %s in 300 days of seeds 1 to 40", *kind))
}

// find plays a village until the moment has lasted four ticks, and gives the first of them.
func find(seed int64, kind string, alone bool) (tick int, doc sim.SaveDoc, ok bool) {
	w := sim.NewWorld(seed)
	w.SetRule("own_plans", 0)
	w.SetSafetyNet(true)
	w.SetBrain(llm.NewStub(seed))
	since := 0
	for w.TickCount() < 300*sim.DayTicks {
		w.Tick()
		if alone && !single(w, kind) || !alone && !together(w, kind) {
			since = 0
			continue
		}
		if since++; since == 1 {
			tick, doc = w.TickCount(), w.Snapshot()
		}
		if since > 3 {
			return tick, doc, true
		}
	}
	return 0, doc, false
}

// single reports whether somebody reacts with nobody else, and no other reaction, near.
func single(w *sim.World, kind string) bool {
	all := w.Villagers()
	for i, v := range all {
		if k, ok := w.ReactKind(i); !ok || k != kind || v.Action == "move_to" || v.Y < 3 {
			continue
		}
		near := 0
		for _, o := range all {
			if !o.Dead && max(v.X-o.X, o.X-v.X) <= 2 && max(v.Y-o.Y, o.Y-v.Y) <= 2 {
				near++
			}
		}
		return near == 1
	}
	return false
}

// together reports whether people react to an event of this kind as the page is to show it.
func together(w *sim.World, kind string) bool {
	var stand, walk [][2]int
	fire := 0
	for i, v := range w.Villagers() {
		if k, ok := w.ReactKind(i); !ok || k != kind {
			continue
		}
		if kind == "fire" {
			fire++
			continue
		}
		if v.Action == "move_to" {
			walk = append(walk, [2]int{v.X, v.Y})
			continue
		}
		if v.Y < 10 { // near the top edge a picture runs off the map, and a phone does not keep it in view
			continue
		}
		crowd := 0
		for _, o := range w.Villagers() {
			if !o.Dead && o.X == v.X && o.Y == v.Y {
				crowd++
			}
		}
		if crowd > 3 { // the page draws one body for more people than that
			continue
		}
		stand = append(stand, [2]int{v.X, v.Y})
	}
	if kind == "fire" {
		return fire >= atFire
	}
	if len(stand) != 2 { // in a bigger crowd the pictures are in each other's way
		return false
	}
	for _, a := range stand { // nor is anybody just arriving, under the name of who stands there
		for _, b := range walk {
			if max(a[0]-b[0], b[0]-a[0]) <= 8 && max(a[1]-b[1], b[1]-a[1]) <= 8 {
				return false
			}
		}
	}
	for i, a := range stand {
		for _, b := range stand[i+1:] {
			if max(a[0]-b[0], b[0]-a[0]) <= 3 && max(a[1]-b[1], b[1]-a[1]) <= 3 {
				return true
			}
		}
	}
	return false
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "moment:", err)
	os.Exit(1)
}

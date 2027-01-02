package sim_test

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"openemergence/internal/sim"
)

var inventionKeys = []string{sim.Rotation, sim.Traps, sim.Drying, sim.Pits, sim.Orchard, sim.Ovens}

// inventRun is one village played for the proof.
type inventRun struct {
	people, food float64 // averages from day 300
	starved      int
	asks         int
	found        []sim.Discovery // in the order they were found
	stats        sim.Inventions
}

func playInventions(t *testing.T, seed int64, days int, rules map[string]int, without string) inventRun {
	w := peopled(t, seed, 64, rules)
	w.WithoutInvention(without)
	return playOn(w, days)
}

func playOn(w *sim.World, days int) (r inventRun) {
	ticks(w, days*sim.DayTicks)
	n, people := 0, 0
	for _, d := range w.DayStats() {
		if d.Day >= days*3/4 {
			n++
			people += d.Population
			r.food += float64(d.Stock.Food + d.Stock.Fish)
		}
	}
	r.people, r.food = float64(people)/float64(n), r.food/float64(n)
	for _, d := range w.Deaths() {
		if d.Cause == "starved" {
			r.starved++
		}
	}
	for _, d := range w.Discoveries() {
		if d.Found && slices.Contains(inventionKeys, d.Key) {
			r.found = append(r.found, d)
		}
	}
	slices.SortFunc(r.found, func(a, b sim.Discovery) int { return cmp.Compare(a.Tick, b.Tick) })
	r.asks, r.stats = w.AskCounts()["decision"], w.InventionStats()
	return r
}

// sideBySide plays n seeds from firstSeed on at the same time.
var firstSeed = int64(1)

func sideBySide(n int, play func(seed int64) inventRun) []inventRun {
	out := make([]inventRun, n)
	var wg sync.WaitGroup
	for k := range out {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[k] = play(firstSeed + int64(k))
		}()
	}
	wg.Wait()
	return out
}

func together(rs []inventRun) (people, each float64, starved, asks int) {
	food := 0.0
	for _, r := range rs {
		people, food, starved, asks = people+r.people, food+r.food, starved+r.starved, asks+r.asks
	}
	return people / float64(len(rs)), food / people, starved, asks
}

// TestInventionsProof prints the tables of the README. It is started by hand:
// INVENTIONS_PROOF=60,150 go test -run TestInventionsProof -v -timeout 60m ./internal/sim
// with the sizes (people_max) to play. INVENTIONS_SEEDS is how many villages (12)
// and INVENTIONS_FROM the first of them (1),
// and INVENTIONS_EACH=1 also plays them with each invention left out in turn.
func TestInventionsProof(t *testing.T) {
	sizes := os.Getenv("INVENTIONS_PROOF")
	if sizes == "" {
		t.Skip("by hand: INVENTIONS_PROOF=60")
	}
	seeds := 12
	fmt.Sscan(os.Getenv("INVENTIONS_SEEDS"), &seeds)
	fmt.Sscan(os.Getenv("INVENTIONS_FROM"), &firstSeed)
	for _, size := range strings.Split(sizes, ",") {
		var most int
		fmt.Sscan(size, &most)
		rules := func(on int) map[string]int { return map[string]int{"inventions": on, "people_max": most} }
		off := sideBySide(seeds, func(s int64) inventRun { return playInventions(t, s, 400, rules(0), "") })
		p0, e0, s0, a0 := together(off)
		on := sideBySide(seeds, func(s int64) inventRun { return playInventions(t, s, 400, rules(1), "") })
		p1, e1, s1, a1 := together(on)
		fmt.Printf("\npeople_max %d\n| seed | people off/on | food each off/on | starved off/on | ideas | trials | failed | worked after failing | found, by day |\n|---|---|---|---|---|---|---|---|---|\n", most)
		for k, r := range on {
			var found []string
			for _, d := range r.found {
				found = append(found, fmt.Sprintf("%s %d", d.Key, d.Day))
			}
			o := off[k]
			fmt.Printf("| %d | %.1f / %.1f | %.1f / %.1f | %d / %d | %d | %d | %d | %d | %s |\n", int(firstSeed)+k, o.people, r.people, o.food/o.people, r.food/r.people,
				o.starved, r.starved, r.stats.Ideas, r.stats.Trials, r.stats.Failed, r.stats.Again, strings.Join(found, ", "))
		}
		fmt.Printf("\n| | people | food each | against off | starved | choices |\n|---|---|---|---|---|---|\n")
		row := func(name string, p, e float64, s, a int) {
			fmt.Printf("| %s | %.1f | %.2f | %+.1f%% | %d | %d |\n", name, p, e, 100*(e/e0-1), s, a)
		}
		row("rule off", p0, e0, s0, a0)
		row("all six", p1, e1, s1, a1)
		if os.Getenv("INVENTIONS_EACH") == "" {
			continue
		}
		for _, key := range inventionKeys {
			p, e, s, a := together(sideBySide(seeds, func(s int64) inventRun { return playInventions(t, s, 400, rules(1), key) }))
			row(fmt.Sprintf("without %s (%.0f%% of the gain)", key, 100*(e1-e)/(e1-e0)), p, e, s, a)
		}
	}
}

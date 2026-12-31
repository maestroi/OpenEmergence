package sim_test

import (
	"sync"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestDayTalkTwelve is GOAL outcome 1, side by side: the twelve villages
// (seeds 1 to 12, built-in brain, default rules, map 64) for 200 days.
// In every village at least 20 conversations a day begin between 08:00
// and 17:00 on average, and on an average day more than half of the
// grown-ups have one. The same two never talk by day twice in a day.
func TestDayTalkTwelve(t *testing.T) {
	type result struct {
		avg      float64
		fraction float64
	}
	results := make([]result, 12)
	var wg sync.WaitGroup
	for s := 1; s <= 12; s++ {
		wg.Add(1)
		go func(s int) {
			defer wg.Done()
			w := sim.NewWorld(int64(s))
			w.SetBrain(llm.NewStub(int64(s)))
			w.SetSafetyNet(true)                  // run's default (--safety-net on)
			seen := map[[3]int]bool{}             // A, B, Since of each day talk
			pairsDay := map[int]map[[2]int]bool{} // day -> pair that talked by day
			counts := map[int]int{}               // day -> day conversations
			talked := map[int]map[int]bool{}      // day -> grown-ups in a day talk
			adultsDay := map[int]int{}            // day -> grown-ups alive at day end
			for day := 0; day < 200; day++ {
				for range sim.DayTicks {
					w.Tick()
					for _, tk := range w.Talks() {
						if !tk.Day {
							continue
						}
						k := [3]int{tk.A, tk.B, tk.Since}
						if seen[k] {
							continue
						}
						seen[k] = true
						tod := tk.Since % sim.DayTicks
						if tod < 48 || tod >= w.Rule("evening_at") {
							t.Errorf("seed %d: day talk at tick %d of the day, outside 08:00 to the evening", s, tod)
							continue
						}
						d := tk.Since / sim.DayTicks
						if pairsDay[d] == nil {
							pairsDay[d] = map[[2]int]bool{}
						}
						pair := [2]int{tk.A, tk.B}
						if tk.B < tk.A {
							pair = [2]int{tk.B, tk.A}
						}
						if pairsDay[d][pair] {
							t.Errorf("seed %d: %v talked by day twice on day %d", s, pair, d)
						}
						pairsDay[d][pair] = true
						counts[d]++
						if talked[d] == nil {
							talked[d] = map[int]bool{}
						}
						talked[d][tk.A], talked[d][tk.B] = true, true
					}
				}
				adults := 0
				for _, v := range w.Villagers() {
					if !v.Dead && !v.IsChild {
						adults++
					}
				}
				adultsDay[day] = adults
			}
			total := 0
			fracSum := 0.0
			for d := 0; d < 200; d++ {
				total += counts[d]
				if a := adultsDay[d]; a > 0 {
					fracSum += float64(len(talked[d])) / float64(a)
				}
			}
			results[s-1] = result{avg: float64(total) / 200, fraction: fracSum / 200}
		}(s)
	}
	wg.Wait()
	for s, r := range results {
		t.Logf("seed %d: %.1f day talks a day, %.0f%% of grown-ups on an average day", s+1, r.avg, 100*r.fraction)
		if r.avg < 20 {
			t.Errorf("seed %d: %.1f day talks a day, want at least 20", s+1, r.avg)
		}
		if r.fraction <= 0.5 {
			t.Errorf("seed %d: %.0f%% of grown-ups talk by day on an average day, want more than half", s+1, 100*r.fraction)
		}
	}
}

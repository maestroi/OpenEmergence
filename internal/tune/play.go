package tune

import (
	"context"
	"fmt"
	"hash/fnv"
	"runtime/debug"
	"slices"
	"sync"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// Village is one world: a seed on a map.
type Village struct {
	Seed int64 `json:"seed"`
	Size int   `json:"map"`
}

func (v Village) String() string { return fmt.Sprintf("seed %d on map %d", v.Seed, v.Size) }

// Start makes a village as `run --seed --map-size --rules` does, with the
// built-in brain.
func Start(v Village, rules map[string]int) (*sim.World, error) {
	w := sim.NewWorldSized(v.Seed, 20, 1, v.Size)
	for name, value := range rules {
		if err := w.SetRule(name, value); err != nil {
			return nil, err
		}
	}
	w.SetBrain(llm.NewStub(v.Seed))
	w.SetSafetyNet(true)
	return w, nil
}

// Play plays a village for so many days, or until nobody is left.
func Play(ctx context.Context, v Village, rules map[string]int, days int) (p *Played, err error) {
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("%v with %v: panic: %v", v, rules, x)
		}
	}()
	w, err := Start(v, rules)
	if err != nil {
		return nil, err
	}
	p = &Played{Stages: map[string]int{}}
	for day := 1; day <= days && w.Survivors() > 0; day++ {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		for range sim.DayTicks {
			w.Tick()
		}
		if stage, _, _ := w.Stage(); stage != "" && p.Stages[stage] == 0 {
			p.Stages[stage] = day
		}
	}
	p.State = w.StateHash()
	p.Days = w.DayStats()[:w.TickCount()/sim.DayTicks] // without the day just begun
	return p, nil
}

// SideBySide does n things on jobs workers at a time. The worlds of a pool make
// garbage together: with Go's default the collector eats half the gain, so it
// runs less often (tools/sweep-gogc.sh: 2.24 times as fast as one by one, and
// 3.5 times with 800).
func SideBySide(jobs, n int, do func(i int)) {
	debug.SetGCPercent(800)
	next := make(chan int)
	var wg sync.WaitGroup
	for range max(1, jobs) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				do(i)
			}
		}()
	}
	for i := range n {
		next <- i
	}
	close(next)
	wg.Wait()
}

// Villages are all seeds on all maps.
func Villages(maps []int, seeds []int64) (all []Village) {
	for _, size := range maps {
		for _, seed := range seeds {
			all = append(all, Village{Seed: seed, Size: size})
		}
	}
	return all
}

// FreshSeeds picks n seeds for a final check, other ones for every search and
// none that is for tuning. So nobody tunes on them by doing it over and over.
func FreshSeeds(search string, n int, tuning []int64) (seeds []int64) {
	h := fnv.New64a()
	h.Write([]byte(search))
	for seed := int64(1_000_000 + h.Sum64()%1_000_000_000); len(seeds) < n; seed++ {
		if !slices.Contains(tuning, seed) {
			seeds = append(seeds, seed)
		}
	}
	return seeds
}

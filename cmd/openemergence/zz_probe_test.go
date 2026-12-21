package main

// Throwaway measurement probe for M1d-pre Economy (deleted after the session):
// runs the seed-1 stock world with a stub brain that records every ask, and
// prints where the villagers' asks go — jobs, actions, water geometry,
// storehouse food per day.

import (
	"fmt"
	"sort"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

type probeAsk struct {
	tick  int
	kind  string // decide|plan
	name  string
	job   string
	v     sim.VillagerView
	d     sim.Decision
	steps []sim.PlanStep
}

type probeBrain struct {
	*llm.Stub
	tick int
	asks []probeAsk
}

func (p *probeBrain) Decide(v sim.VillagerView) (sim.Decision, error) {
	d, err := p.Stub.Decide(v)
	p.asks = append(p.asks, probeAsk{tick: p.tick, kind: "decide", name: v.Name, job: v.Job, v: v, d: d})
	return d, err
}

func (p *probeBrain) Plan(v sim.VillagerView) (sim.Plan, error) {
	pl, err := p.Stub.Plan(v)
	p.asks = append(p.asks, probeAsk{tick: p.tick, kind: "plan", name: v.Name, job: v.Job, v: v, steps: pl.Steps})
	return pl, err
}

func TestProbeM1dpre(t *testing.T) {
	w := sim.NewWorld(1)
	pb := &probeBrain{Stub: llm.NewStub(1)}
	w.SetBrain(pb)
	for t := 0; t < 4320; t++ {
		pb.tick = t
		w.Tick()
	}

	// Water geometry from the first views.
	t0 := map[string]probeAsk{}
	for _, a := range pb.asks {
		if _, ok := t0[a.name]; !ok {
			t0[a.name] = a
		}
	}
	fmt.Println("== first-ask geometry (name job x,y -> nearestWater, dist, villageFood)")
	names := []string{}
	for n := range t0 {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		a := t0[n]
		d := -1
		if a.v.NearestWaterX >= 0 {
			d = abs2(a.v.X-a.v.NearestWaterX) + abs2(a.v.Y-a.v.NearestWaterY)
		}
		fmt.Printf("%s job=%s at %d,%d water %d,%d d=%d nearWater=%v vFood=%d\n",
			n, a.v.Job, a.v.X, a.v.Y, a.v.NearestWaterX, a.v.NearestWaterY, d, a.v.NearWater, a.v.VillageFood)
	}

	// Per-day: village food (last view of the day), fish decisions by job.
	fmt.Println("== day, vFood(last view), decides, fish-by-job, plan-steps fish")
	byDay := map[int][]probeAsk{}
	for _, a := range pb.asks {
		byDay[a.tick/144] = append(byDay[a.tick/144], a)
	}
	days := []int{}
	for d := range byDay {
		days = append(days, d)
	}
	sort.Ints(days)
	for _, d := range days {
		aa := byDay[d]
		sort.Slice(aa, func(i, j int) bool { return aa[i].tick < aa[j].tick })
		last := aa[len(aa)-1]
		fish := map[string]int{}
		for _, a := range aa {
			if a.d.Action == "fish" {
				fish[a.job]++
			}
			for _, s := range a.steps {
				if s.Action == "fish" {
					fish["plan:"+a.job]++
				}
			}
		}
		if d%5 == 0 || d == 29 {
			fmt.Printf("day %2d vFood=%3d asks=%3d fish %v\n", d, last.v.VillageFood, len(aa), fish)
		}
	}

	// What do "fisher"-job villagers get asked, and what do they answer?
	fmt.Println("== fisher-job decides (job, action histogram, hunger/energy at ask)")
	fh := map[string]int{}
	fnear := 0
	fed := 0
	for _, a := range pb.asks {
		if a.kind == "decide" && a.job == "fisher" {
			fh[a.d.Action]++
			if a.v.NearWater {
				fnear++
			}
			if a.v.Hunger < 70 {
				fed++
			}
		}
	}
	fmt.Println("fisher decides:", fh, "nearWater:", fnear, "fed:", fed)

	// Job timeline for a few villagers: first day each job is seen.
	fmt.Println("== job changes (villager: day job...)")
	seen := map[string]string{}
	for _, a := range pb.asks {
		d := a.tick / 144
		key := a.name
		if seen[key] != a.job {
			fmt.Printf("%s d%d:%s ", a.name, d, a.job)
			seen[key] = a.job
		}
	}
	fmt.Println()
}

func abs2(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

package main

// goal-6 M1a (walking skeleton) + M1: `sweep` runs many settings side by
// side. A vary file is a JSON array of settings, each
// {"name": …, "rules": {…overrides}, "target": {"alive":N,"houses":H,
// "births":B}}; the rule overrides go through the goal-5 rules registry
// (World.Rules().Set) before the first tick, exactly like --rules. Every
// (setting, seed) pair steps a fresh world through sim + the chosen brain
// (--llm stub by default) on a job pool (--jobs N; default half the cores,
// GOAL outcome 1), and the command prints one table row per setting, best
// first: seeds meeting the setting's target (default GOAL outcome 4:
// {alive 25, houses 3, births 1}), starved, starved-with-food-in-store,
// houses, births, final population — summed over that setting's seeds — and
// failed_seeds, the seeds that missed the target or errored (semicolon-
// joined; GOAL outcome 1 "the seeds that failed").
//
// The output shape is the contract checks/G6M1.sh pins (CHECKS.md goal-6
// section): stderr carries the startup line `sweep: settings=N seeds=M
// runs=R jobs=J` and one per-seed line per run —
// `<name> seed <S>: alive=A starved=X starved_food=Y houses=H births=B
// births_by_day=<per-game-day csv, day 0 first> run=<ok|fail>`; stdout is
// the table only; --out FILE writes the full table as CSV with the header
// `setting,met_target,starved,starved_food_in_store,houses,births,
// final_pop,failed_seeds`.

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"

	"openemergence/internal/sim"
)

// sweepTarget is one setting's "meets target" bar: its own target from the
// vary file, or the default GOAL outcome 4 (25 alive, 3 houses, 1 birth).
type sweepTarget struct {
	Alive  int `json:"alive"`
	Houses int `json:"houses"`
	Births int `json:"births"`
}

func defaultSweepTarget() sweepTarget { return sweepTarget{Alive: 25, Houses: 3, Births: 1} }

// sweepSetting is one vary-file entry: a name, rule overrides applied
// through the registry, and an optional target.
type sweepSetting struct {
	Name   string         `json:"name"`
	Rules  map[string]int `json:"rules"`
	Target *sweepTarget   `json:"target"`
}

func (s sweepSetting) target() sweepTarget {
	if s.Target != nil {
		return *s.Target
	}
	return defaultSweepTarget()
}

// sweepRowMetrics is one setting's aggregated row.
type sweepRowMetrics struct {
	metTarget   int
	starved     int
	starvedSF   int
	houses      int
	births      int
	finalPop    int
	failedSeeds []string
}

// sweepRunResult is one (setting, seed) run's numbers.
type sweepRunResult struct {
	setting     int
	seed        int64
	alive       int
	starved     int
	starvedSF   int
	houses      int
	births      int
	birthsByDay []int
	err         error
}

// playSweepRun steps one fresh world for one (setting, seed): rules through
// the registry before the first tick, the chosen brain, the safety-net
// switch — the same path `run` takes, so a row equals that single run.
func playSweepRun(seed int64, mapSize int, setting sweepSetting, rulesPath, llmSpec, modelName string, safetyNet bool, ticks int) (r sweepRunResult, retErr error) {
	r = sweepRunResult{seed: seed}
	defer func() {
		if p := recover(); p != nil {
			retErr = fmt.Errorf("panic: %v", p)
		}
	}()
	w := sim.NewWorldSized(seed, 20, 1, mapSize)
	if rulesPath != "" {
		if err := applyRulesFile(rulesPath, w); err != nil {
			return r, err
		}
	}
	for name, value := range setting.Rules { // goal-5 rules registry, as --rules does
		if err := w.Rules().Set(name, value); err != nil {
			return r, err
		}
	}
	brain, err := newBrain(llmSpec, modelName, seed)
	if err != nil {
		return r, err
	}
	w.SetBrain(brain)
	w.SetSafetyNet(safetyNet)
	stepRun(w, ticks, -1, nil)
	r.alive = w.Survivors()
	for _, d := range w.Deaths() {
		if d.Cause == "starved" {
			r.starved++
		}
	}
	r.starvedSF = w.StarvedWhileFoodInStore()
	for _, b := range w.Buildings() {
		if b.Kind == "house" && b.Done {
			r.houses++
		}
	}
	r.births = w.Births()
	for _, d := range w.DayStats() { // completed days, day 0 first (+ partial day)
		r.birthsByDay = append(r.birthsByDay, d.Births)
	}
	return r, nil
}

// parseSeedList reads "1-20", "1,3,5-7": comma-separated singles and A-B
// ranges, in order, duplicates dropped.
func parseSeedList(spec string) ([]int64, error) {
	var out []int64
	seen := map[int64]bool{}
	add := func(s int64) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		lo, hi := part, part
		if i := strings.Index(part, "-"); i > 0 {
			lo, hi = part[:i], part[i+1:]
		}
		a, err := strconv.ParseInt(strings.TrimSpace(lo), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("--seeds: bad seed %q", part)
		}
		b, err := strconv.ParseInt(strings.TrimSpace(hi), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("--seeds: bad seed %q", part)
		}
		if a > b {
			return nil, fmt.Errorf("--seeds: range %q runs backwards", part)
		}
		for s := a; s <= b; s++ {
			add(s)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("--seeds: no seeds given")
	}
	return out, nil
}

func sweep(stdout, stderr io.Writer, args []string) int { return sweepTo(stdout, stderr, args) }

func sweepTo(stdout, stderr io.Writer, args []string) int {
	fs := flag.NewFlagSet("sweep", flag.ExitOnError)
	varyPath := fs.String("vary", "", "vary file: a JSON array of {name, rules, target} settings")
	rulesPath := fs.String("rules", "", "base rules document (the `rules` command's shape) applied before every setting's overrides")
	seedSpec := fs.String("seeds", "1-1", "seeds to run, e.g. 1-20 or 1,3,5-7")
	ticks := fs.Int("ticks", 0, "ticks per run")
	llmSpec := fs.String("llm", "stub", "brain: stub, or an OpenAI-compatible base URL ending /v1")
	modelName := fs.String("model", "", "model name for an --llm URL")
	mapSize := fs.Int("map-size", sim.DefaultMapSize, "squares on a side of every run's map: 64, 96 or 128")
	jobs := fs.Int("jobs", 0, "runs side by side (default: half the computer's cores)")
	safetyNet := fs.String("safety-net", "on", "safety-net setting: on (default) or off")
	outPath := fs.String("out", "", "write the full table as CSV to FILE")
	fs.Parse(args)

	if *varyPath == "" {
		fmt.Fprintln(stderr, "sweep: --vary FILE is required")
		return 2
	}
	if *safetyNet != "on" && *safetyNet != "off" {
		fmt.Fprintf(stderr, "--safety-net must be on or off, got %q\n", *safetyNet)
		return 2
	}
	if err := sim.CheckMapSize(*mapSize); err != nil {
		fmt.Fprintln(stderr, "--map-size: "+err.Error())
		return 2
	}
	data, err := os.ReadFile(*varyPath)
	if err != nil {
		fmt.Fprintf(stderr, "sweep: --vary: %v\n", err)
		return 2
	}
	var settings []sweepSetting
	if err := json.Unmarshal(data, &settings); err != nil {
		fmt.Fprintf(stderr, "sweep: --vary %s: %v\n", *varyPath, err)
		return 2
	}
	if len(settings) == 0 {
		fmt.Fprintf(stderr, "sweep: --vary %s holds no settings\n", *varyPath)
		return 2
	}
	for i := range settings {
		if settings[i].Name == "" {
			settings[i].Name = "setting" + strconv.Itoa(i)
		}
	}
	seeds, err := parseSeedList(*seedSpec)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	// Refuse unknown/out-of-range rules before any run: the registry's own
	// message names the rule and its bound.
	rs := sim.NewRuleset()
	for _, s := range settings {
		for name, value := range s.Rules {
			if err := rs.Set(name, value); err != nil {
				fmt.Fprintln(stderr, err)
				return 2
			}
		}
	}
	if *jobs <= 0 {
		*jobs = runtime.NumCPU() / 2 // GOAL outcome 1: half the computer's cores
	}
	if *jobs < 1 {
		*jobs = 1
	}
	// No cap at the run count: the startup line reports the configured pool
	// (checks/G6M1.sh leg 1 greps jobs=HALF even for a one-run invocation);
	// workers beyond the run count just find the channel closed.

	fmt.Fprintf(stderr, "sweep: settings=%d seeds=%d runs=%d jobs=%d\n",
		len(settings), len(seeds), len(settings)*len(seeds), *jobs)

	// The pool runs worlds concurrently: at Go's default GC target the
	// collective heap churns GC and the parallel leg lands at 2.2x the serial
	// wall — under GOAL outcome 1's 3x floor (tools/sweep-gogc.sh, quiet
	// window: GOGC=100 → 2.24x, 400 → 3.4x, 800 → 3.5x, peaks 118/224 MB on
	// the 200-run leg). GC timing never touches the seeded RNG, so every row
	// stays the single run's row.
	debug.SetGCPercent(800)

	type job struct{ si, ki int }
	jobsCh := make(chan job)
	results := make(chan sweepRunResult, len(settings)*len(seeds))
	var wg sync.WaitGroup
	for j := 0; j < *jobs; j++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for jb := range jobsCh {
				setting := settings[jb.si]
				r, err := playSweepRun(seeds[jb.ki], *mapSize, setting, *rulesPath, *llmSpec, *modelName, *safetyNet == "on", *ticks)
				r.setting = jb.si
				r.err = err
				results <- r
			}
		}()
	}
	go func() {
		for si := range settings {
			for ki := range seeds {
				jobsCh <- job{si, ki}
			}
		}
		close(jobsCh)
	}()
	wg.Wait()
	close(results)

	byRun := make(map[[2]int]sweepRunResult, len(settings)*len(seeds))
	for r := range results {
		byRun[[2]int{r.setting, int(r.seed)}] = r
	}

	// Per-seed lines in (setting, seed) order, then the aggregated rows.
	rows := make([]sweepRowMetrics, len(settings))
	for si, s := range settings {
		target := s.target()
		for _, seed := range seeds {
			r := byRun[[2]int{si, int(seed)}]
			if r.err != nil {
				fmt.Fprintf(stderr, "%s seed %d: run=fail (%v)\n", s.Name, seed, r.err)
				rows[si].failedSeeds = append(rows[si].failedSeeds, strconv.FormatInt(seed, 10))
				continue
			}
			byday := make([]string, len(r.birthsByDay))
			for i, b := range r.birthsByDay {
				byday[i] = strconv.Itoa(b)
			}
			fmt.Fprintf(stderr, "%s seed %d: alive=%d starved=%d starved_food=%d houses=%d births=%d births_by_day=%s run=ok\n",
				s.Name, seed, r.alive, r.starved, r.starvedSF, r.houses, r.births, strings.Join(byday, ","))
			rows[si].starved += r.starved
			rows[si].starvedSF += r.starvedSF
			rows[si].houses += r.houses
			rows[si].births += r.births
			rows[si].finalPop += r.alive
			if r.alive >= target.Alive && r.houses >= target.Houses && r.births >= target.Births {
				rows[si].metTarget++
			} else { // GOAL outcome 1: the seeds that failed are the ones that missed the target
				rows[si].failedSeeds = append(rows[si].failedSeeds, strconv.FormatInt(seed, 10))
			}
		}
	}

	// Best first: seeds meeting target descending, then name.
	order := make([]int, len(settings))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		if rows[order[a]].metTarget != rows[order[b]].metTarget {
			return rows[order[a]].metTarget > rows[order[b]].metTarget
		}
		return settings[order[a]].Name < settings[order[b]].Name
	})

	fmt.Fprintln(stdout, "setting met_target starved starved_food_in_store houses births final_pop failed_seeds")
	writeRow := func(name string, r sweepRowMetrics) {
		fmt.Fprintf(stdout, "%s %d %d %d %d %d %d %s\n", name, r.metTarget, r.starved, r.starvedSF,
			r.houses, r.births, r.finalPop, strings.Join(r.failedSeeds, ";"))
	}
	for _, i := range order {
		writeRow(settings[i].Name, rows[i])
	}
	if *outPath != "" {
		f, err := os.Create(*outPath)
		if err != nil {
			fmt.Fprintf(stderr, "sweep: --out: %v\n", err)
			return 1
		}
		defer f.Close()
		cw := csv.NewWriter(f)
		if err := cw.Write([]string{"setting", "met_target", "starved", "starved_food_in_store", "houses", "births", "final_pop", "failed_seeds"}); err != nil {
			fmt.Fprintf(stderr, "sweep: --out: %v\n", err)
			return 1
		}
		for _, i := range order {
			r := rows[i]
			if err := cw.Write([]string{settings[i].Name, strconv.Itoa(r.metTarget), strconv.Itoa(r.starved),
				strconv.Itoa(r.starvedSF), strconv.Itoa(r.houses), strconv.Itoa(r.births),
				strconv.Itoa(r.finalPop), strings.Join(r.failedSeeds, ";")}); err != nil {
				fmt.Fprintf(stderr, "sweep: --out: %v\n", err)
				return 1
			}
		}
		cw.Flush()
		if err := cw.Error(); err != nil {
			fmt.Fprintf(stderr, "sweep: --out: %v\n", err)
			return 1
		}
	}
	return 0
}

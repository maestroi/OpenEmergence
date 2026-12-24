package main

// goal-5 M5a (GOAL outcome 3, "AI and stub side by side"): the `compare`
// command plays the same worlds with the stub and with the model side by
// side and prints both columns per seed — alive, starved, starved-while-
// food-in-store, houses, births, questions asked, answers failed — plus a
// header saying which safety-net setting ran (the net itself is M6b; until
// then the setting is reported, on by default per GOAL outcome 4).

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// compareMetrics is one column's numbers for one world: the compare row's
// seven counts.
type compareMetrics struct {
	alive          int
	starved        int
	starvedInStore int
	houses         int
	births         int
	asks           int
	failed         int
}

func (m compareMetrics) String() string {
	return fmt.Sprintf("alive=%d starved=%d starved_in_store=%d houses=%d births=%d asks=%d failed=%d",
		m.alive, m.starved, m.starvedInStore, m.houses, m.births, m.asks, m.failed)
}

// playCompare steps one fresh world (sim.NewWorld — never an admin-touched
// save; GOAL "Facts about the target": compare never uses such a world) for
// ticks ticks with the given brain and collects the row's counts.
func playCompare(seed int64, brain sim.Brain, ticks int, safetyNet bool, rulesPath string) (compareMetrics, error) {
	w := sim.NewWorld(seed)
	w.SetBrain(brain)
	w.SetSafetyNet(safetyNet) // GOAL outcome 4: both columns run under the flag's setting (the stub's own choices the net never corrects)
	if rulesPath != "" {
		if err := applyRulesFile(rulesPath, w); err != nil {
			return compareMetrics{}, err
		}
	}
	stepRun(w, ticks, -1, nil)
	m := compareMetrics{alive: w.Survivors(), births: w.Births()}
	for _, d := range w.Deaths() {
		if d.Cause == "starved" {
			m.starved++
		}
	}
	m.starvedInStore = w.StarvedWhileFoodInStore()
	for _, b := range w.Buildings() {
		if b.Kind == "house" && b.Done {
			m.houses++
		}
	}
	ac := w.AskCounts()
	m.asks = ac["decision"] + ac["plan"]
	if c, ok := brain.(*llm.HTTPClient); ok {
		m.failed = int(c.FailureCount())
	}
	return m, nil
}

// parseSeeds reads a seed spec: one seed (N), a range (N-M, N <= M) or a
// comma-separated list of those.
func parseSeeds(spec string) ([]int64, error) {
	var out []int64
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, errors.New("empty seed in " + strconv.Quote(spec))
		}
		if lo, hi, found := strings.Cut(part, "-"); found {
			a, err := strconv.ParseInt(strings.TrimSpace(lo), 10, 64)
			if err != nil {
				return nil, fmt.Errorf("bad seed %q", part)
			}
			b, err := strconv.ParseInt(strings.TrimSpace(hi), 10, 64)
			if err != nil {
				return nil, fmt.Errorf("bad seed %q", part)
			}
			if b < a {
				return nil, fmt.Errorf("seed range %q runs backwards", part)
			}
			for s := a; s <= b; s++ {
				out = append(out, s)
			}
			continue
		}
		n, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("bad seed %q", part)
		}
		out = append(out, n)
	}
	if len(out) == 0 {
		return nil, errors.New("no seeds in " + strconv.Quote(spec))
	}
	return out, nil
}

// compareCmd is `openemergence compare --llm URL --model NAME --seeds 1-5
// --ticks 1440 [--safety-net on|off]`: the stub column and the model column
// for every seed, one row each, starting `seed N:`.
func compareCmd(stdout io.Writer, args []string) int {
	fs := flag.NewFlagSet("compare", flag.ExitOnError)
	llmSpec := fs.String("llm", "", "OpenAI-compatible base URL ending /v1 (the model column)")
	modelName := fs.String("model", "", "model name for --llm")
	seedsSpec := fs.String("seeds", "1-5", "seeds to compare: N, N-M or a comma list of those")
	ticks := fs.Int("ticks", 1440, "ticks each world plays")
	safetyNet := fs.String("safety-net", "on", "safety-net setting: on (default) or off")
	rulesPath := fs.String("rules", "", "rules document applied before the first tick (the run/serve shape; T3a: a rules-less compare lives by the thriving defaults)")
	fs.Parse(args)
	seeds, err := parseSeeds(*seedsSpec)
	if err != nil {
		fmt.Fprintln(fs.Output(), err)
		return 2
	}
	if *ticks <= 0 {
		fmt.Fprintln(fs.Output(), "--ticks must be positive")
		return 2
	}
	if *safetyNet != "on" && *safetyNet != "off" {
		fmt.Fprintf(fs.Output(), "--safety-net must be on or off, got %q\n", *safetyNet)
		return 2
	}
	if !strings.HasPrefix(*llmSpec, "http://") && !strings.HasPrefix(*llmSpec, "https://") {
		fmt.Fprintf(fs.Output(), "compare needs --llm URL (an http(s) base ending /v1), got %q\n", *llmSpec)
		return 2
	}
	if *modelName == "" {
		fmt.Fprintln(fs.Output(), "compare needs --model NAME")
		return 2
	}
	fmt.Fprintf(stdout, "compare: seeds %s, %d ticks each, safety-net %s\n", *seedsSpec, *ticks, *safetyNet)
	for _, seed := range seeds {
		stub, err := playCompare(seed, llm.NewStub(seed), *ticks, *safetyNet == "on", *rulesPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			return 2
		}
		c := llm.NewHTTP(*llmSpec, *modelName)
		c.Parallel = 2 // the run defaults: one gate of two, 10s timeout, think off
		c.Timeout = llmTimeoutDefault
		model, err := playCompare(seed, c, *ticks, *safetyNet == "on", *rulesPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			return 2
		}
		fmt.Fprintf(stdout, "seed %d: stub %s | model %s\n", seed, stub, model)
	}
	return 0
}

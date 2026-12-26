package main

// `balance` says how the rules do on a file with targets (internal/tune): how
// each target is met, how sure that is, which villages are furthest off and,
// with --effects, which rules move what.

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"openemergence/internal/sim"
	"openemergence/internal/tune"
)

// todaysRules is every rule of the game with the values of a rules file, if any.
func todaysRules(path string) ([]sim.Rule, error) {
	w := sim.NewWorld(1)
	if path != "" {
		if err := applyRulesFile(path, w); err != nil {
			return nil, err
		}
	}
	return w.Rules().List(), nil
}

// labFlags are the flags that `balance` and `tune` share.
type labFlags struct {
	targets, rules, seeds *string
	jobs                  *int
}

func addLabFlags(fs *flag.FlagSet) labFlags {
	return labFlags{
		targets: fs.String("targets", "", "file with what a good game is, such as targets/good-game.json"),
		rules:   fs.String("rules", "", "rules document to start from (default: the game's own rules)"),
		seeds:   fs.String("seeds", "1-20", "villages to play on every map, e.g. 1-20 or 1,3,5-7"),
		jobs:    fs.Int("jobs", 0, "villages side by side (default: half the computer's cores)"),
	}
}

// lab reads the files and makes a lab and its villages.
func (f labFlags) lab() (*tune.Lab, []tune.Village, error) {
	if *f.targets == "" {
		return nil, nil, errors.New("--targets FILE is required")
	}
	data, err := os.ReadFile(*f.targets)
	if err != nil {
		return nil, nil, fmt.Errorf("--targets: %v", err)
	}
	ts, err := tune.Parse(data)
	if err != nil {
		return nil, nil, fmt.Errorf("--targets %s: %v", *f.targets, err)
	}
	rules, err := todaysRules(*f.rules)
	if err != nil {
		return nil, nil, err
	}
	seeds, err := parseSeedList(*f.seeds)
	if err != nil {
		return nil, nil, err
	}
	if *f.jobs <= 0 {
		*f.jobs = max(1, runtime.NumCPU()/2)
	}
	return tune.NewLab(ts, rules, *f.jobs), tune.Villages(ts.Maps, seeds), nil
}

// changedRules says which rules differ from the game's own.
func changedRules(rules []sim.Rule) (text string) {
	for _, r := range rules {
		if r.Value != r.Default {
			text += fmt.Sprintf(", %s %d", r.Name, r.Value)
		}
	}
	if text == "" {
		return "the game's own rules"
	}
	return "the game's own rules but " + text[2:]
}

func balanceCmd(stdout, stderr io.Writer, args []string) int {
	fs := flag.NewFlagSet("balance", flag.ExitOnError)
	f := addLabFlags(fs)
	effects := fs.Bool("effects", false, "also move every rule down and up, to see what it does to each target (plays some 70 times as many villages)")
	fs.Parse(args)
	lab, villages, err := f.lab()
	if err != nil {
		fmt.Fprintln(stderr, "balance:", err)
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ts := lab.Targets
	fmt.Fprintf(stderr, "balance: %d villages of %d days, %d side by side\n", len(villages), ts.Days, *f.jobs)
	runs, err := lab.Runs(ctx, []tune.Setting{nil}, villages)
	if err != nil {
		fmt.Fprintln(stderr, "balance:", err)
		return 1
	}
	r := ts.Judge(villages, runs[0])
	fmt.Fprintf(stdout, "%s\nseeds %s, %d days\nscore %.2f of 1\n\n%s", changedRules(lab.Rules), *f.seeds, ts.Days, r.Score, r.Text())
	if off := ts.Furthest(villages, runs[0], 5); len(off) > 0 {
		fmt.Fprintln(stdout, "\nFurthest off:")
		for _, line := range off {
			fmt.Fprintln(stdout, "-", line)
		}
	}
	if *effects {
		es, err := lab.Effects(ctx, villages, lab.Rules, false)
		if err != nil {
			fmt.Fprintln(stderr, "balance:", err)
			return 1
		}
		fmt.Fprintf(stdout, "\nWhat each rule does, moved alone to about half and double:\n\n%s", tune.EffectsText(ts, es))
	}
	return 0
}

package main

// `tune` looks for rules that meet a file with targets (internal/tune), checks
// them on villages it never used, and writes a rules file and a report.

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"openemergence"
	"openemergence/internal/sim"
	"openemergence/internal/tune"
)

func tuneCmd(stdout, stderr io.Writer, args []string) int {
	fs := flag.NewFlagSet("tune", flag.ExitOnError)
	f := addLabFlags(fs)
	finalSpec := fs.String("final-seeds", "", "villages for the final check (default: 20 new ones for every search)")
	runs := fs.Int("runs", 1500, "villages to play at most, the final check not counted")
	limit := fs.Duration("time", time.Hour, "stop after this long; the same command goes on from there")
	seed := fs.Uint64("search-seed", 1, "seed of the choices the search makes")
	dir := fs.String("out", "tuned", "directory for rules.json, report.md and runs.jsonl (every run, to go on from)")
	fs.Parse(args)
	begin := time.Now()
	fail := func(err error) int {
		fmt.Fprintln(stderr, "tune:", err)
		return 2
	}
	lab, villages, err := f.lab()
	if err != nil {
		return fail(err)
	}
	plan := tune.Plan{Runs: *runs, Seed: *seed}
	if plan.Seeds, err = parseSeedList(*f.seeds); err != nil {
		return fail(err)
	}
	what, err := searchName(lab, plan, villages[0], *finalSpec)
	if err != nil {
		return fail(err)
	}
	if plan.Final = tune.FreshSeeds(what, 20, plan.Seeds); *finalSpec != "" {
		if plan.Final, err = parseSeedList(*finalSpec); err != nil {
			return fail(fmt.Errorf("--final-seeds: %v", err))
		}
	}
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		return fail(err)
	}
	if err := lab.Remember(filepath.Join(*dir, "runs.jsonl"), what); err != nil {
		return fail(err)
	}
	defer lab.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, *limit)
	defer cancel()
	lab.Say = func(format string, a ...any) {
		fmt.Fprintf(stderr, "%7s  %s\n", time.Since(begin).Round(time.Second), fmt.Sprintf(format, a...))
	}
	r, err := lab.Tune(ctx, plan)
	if r == nil {
		return fail(err)
	}
	fmt.Fprint(stdout, r.Text())
	if err := os.WriteFile(filepath.Join(*dir, "report.md"), []byte(r.Text()), 0o644); err != nil {
		return fail(err)
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		fmt.Fprintf(stderr, "tune: the time limit of %v is over; the same command goes on from here\n", *limit)
		return 3
	case errors.Is(err, context.Canceled):
		fmt.Fprintln(stderr, "tune: stopped; the same command goes on from here")
		return 3
	case err != nil:
		return fail(err)
	}
	if err := writeRules(filepath.Join(*dir, "rules.json"), r); err != nil {
		return fail(err)
	}
	fmt.Fprintf(stderr, "tune: wrote rules.json and report.md in %s\n", *dir)
	return 0
}

// searchName is all that decides what a search finds: when any of it is
// different, it is another search. The state of a village after ten days stands
// for the game itself.
func searchName(lab *tune.Lab, plan tune.Plan, v tune.Village, final string) (string, error) {
	rules := map[string]int{}
	for _, r := range lab.Rules {
		rules[r.Name] = r.Value
	}
	w, err := tune.Start(v, rules)
	if err != nil {
		return "", err
	}
	for range 10 * sim.DayTicks {
		w.Tick()
	}
	b, err := json.Marshal(struct {
		Version, State string
		Targets        *tune.Targets
		Rules          []sim.Rule
		Plan           tune.Plan
		Final          string
	}{openemergence.Version, fmt.Sprintf("%016x", w.StateHash()), lab.Targets, lab.Rules, plan, final})
	return string(b), err
}

// writeRules writes the result as a file for --rules: every number that isn't
// the game's own.
func writeRules(path string, r *tune.Report) error {
	type entry struct {
		Name  string `json:"name"`
		Value int    `json:"value"`
	}
	doc := struct {
		Rules []entry `json:"rules"`
	}{[]entry{}}
	for _, rule := range r.Rules {
		value, changed := r.Setting[rule.Name]
		if !changed {
			value = rule.Value
		}
		if value != rule.Default {
			doc.Rules = append(doc.Rules, entry{rule.Name, value})
		}
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

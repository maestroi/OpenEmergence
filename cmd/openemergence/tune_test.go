package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"openemergence/internal/sim"
	"openemergence/internal/tune"
)

// stockTargets are met in two days when food feeds well enough.
const stockTargets = `{"days": 2, "maps": [64], "targets": [
	{"name": "a stock", "measure": "food_days", "day": 2, "min": 0.8, "max": 40}],
	"rules": {%s"eat_relief": [5, 100]}}`

// stockGame is a targets file that lets only eat_relief move, so that the
// tests of the command play few and short villages.
func stockGame(t *testing.T) string {
	held := ""
	for _, r := range sim.NewRuleset().List() {
		if r.Name != "eat_relief" {
			b, _ := json.Marshal([]int{r.Default, r.Default})
			held += `"` + r.Name + `": ` + string(b) + ", "
		}
	}
	return tempFile(t, "t.json", strings.Replace(stockTargets, "%s", held, 1))
}

func TestTuneWritesRulesAndReport(t *testing.T) {
	targets, dir := stockGame(t), filepath.Join(t.TempDir(), "out")
	poor := tempFile(t, "r.json", `{"rules": [{"name": "eat_relief", "value": 5}, {"name": "carry_cap", "value": 9}]}`)
	args := []string{"--targets", targets, "--rules", poor, "--seeds", "1-4", "--runs", "300", "--out", dir}
	// carry_cap is held at the game's own number, but today it is another one
	var out, errs bytes.Buffer
	if rc := tuneCmd(&out, &errs, args); rc != 0 {
		t.Fatalf("rc %d: %s", rc, errs.String())
	}
	report, err := os.ReadFile(filepath.Join(dir, "report.md"))
	if err != nil || !strings.Contains(string(report), "**Better**") || !strings.Contains(out.String(), "**Better**") {
		t.Fatalf("%v\n%s", err, report)
	}
	rules, err := todaysRules(filepath.Join(dir, "rules.json")) // as --rules reads it
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rules {
		switch {
		case r.Name == "eat_relief" && r.Value < 10:
			t.Errorf("eat_relief is %d", r.Value)
		case r.Name == "carry_cap" && r.Value != 9:
			t.Errorf("carry_cap is %d, today's rules say 9", r.Value)
		case r.Name != "eat_relief" && r.Name != "carry_cap" && r.Value != r.Default:
			t.Errorf("%s is %d", r.Name, r.Value)
		}
	}

	// again: nothing is played, the same report
	before, _ := os.ReadFile(filepath.Join(dir, "runs.jsonl"))
	if rc := tuneCmd(&out, &errs, args); rc != 0 {
		t.Fatalf("rc %d: %s", rc, errs.String())
	}
	after, _ := os.ReadFile(filepath.Join(dir, "runs.jsonl"))
	again, _ := os.ReadFile(filepath.Join(dir, "report.md"))
	if !bytes.Equal(before, after) || !bytes.Equal(report, again) {
		t.Error("the second time is another search")
	}

	// another search doesn't mix with this one
	if rc := tuneCmd(&out, &errs, append(args, "--search-seed", "2")); rc != 2 || !strings.Contains(errs.String(), "another search") {
		t.Errorf("rc %d: %s", rc, errs.String())
	}
}

func TestTuneStopsAtItsTimeLimit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out")
	var out, errs bytes.Buffer
	rc := tuneCmd(&out, &errs, []string{"--targets", stockGame(t), "--seeds", "1-4", "--runs", "300", "--out", dir, "--time", "1ms"})
	if rc != 3 || !strings.Contains(out.String(), "Not finished") || !strings.Contains(errs.String(), "time limit") {
		t.Errorf("rc %d\n%s\n%s", rc, out.String(), errs.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "rules.json")); err == nil {
		t.Error("wrote rules that were never checked")
	}
}

func TestTheFinalSeedsAreOthersForEverySearch(t *testing.T) {
	tuning := []int64{1, 2, 3}
	a, b := tune.FreshSeeds("one search", 20, tuning), tune.FreshSeeds("another", 20, tuning)
	if len(a) != 20 || a[0] == b[0] || a[0] < 1000 || a[0] != tune.FreshSeeds("one search", 20, tuning)[0] {
		t.Errorf("%v\n%v", a, b)
	}
	for _, s := range tune.FreshSeeds("one search", 20, a[3:5]) {
		if s == a[3] || s == a[4] {
			t.Error("a seed for tuning is a final one too")
		}
	}
}

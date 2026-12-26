package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"openemergence/internal/sim"
	"openemergence/internal/tune"
)

func tempFile(t *testing.T, name, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

const smallTargets = `{"days": 4, "maps": [64], "targets": [
	{"name": "everybody lives", "measure": "people", "day": 4, "min": 20, "villages": 0.5},
	{"name": "a crowd", "measure": "people", "day": 4, "min": 100, "villages": 0.5}]}`

func TestTheShippedTargetsAreValid(t *testing.T) {
	data, err := os.ReadFile("../../targets/good-game.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tune.Parse(data); err != nil {
		t.Error(err)
	}
}

func TestBalanceReportsEveryTarget(t *testing.T) {
	var out, errs bytes.Buffer
	if rc := balanceCmd(&out, &errs, []string{"--targets", tempFile(t, "t.json", smallTargets), "--seeds", "1-3"}); rc != 0 {
		t.Fatalf("rc %d: %s", rc, errs.String())
	}
	for _, want := range []string{"score 0.", "everybody lives", "3 of 3", "a crowd", "0 of 3", "missed", "Furthest off", "seed 2 on map 64: a crowd"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in\n%s", want, out.String())
		}
	}
}

func TestBalanceUsesTheRulesFileAndTriesEveryRule(t *testing.T) {
	var out, errs bytes.Buffer
	rules := tempFile(t, "r.json", `{"rules": [{"name": "starting_stock", "value": 77}]}`)
	doc := strings.ReplaceAll(smallTargets, `"days": 4`, `"days": 1`)
	doc = strings.ReplaceAll(doc, `"day": 4`, `"day": 1`)
	if rc := balanceCmd(&out, &errs, []string{"--targets", tempFile(t, "t.json", doc), "--rules", rules, "--seeds", "1-2", "--effects"}); rc != 0 {
		t.Fatalf("rc %d: %s", rc, errs.String())
	}
	for _, want := range append([]string{"starting_stock 77"}, ruleNames()...) {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in\n%s", want, out.String())
		}
	}
}

func ruleNames() (all []string) {
	for _, r := range sim.NewRuleset().List() {
		all = append(all, r.Name)
	}
	return all
}

func TestBalanceRefusesBadInput(t *testing.T) {
	good := tempFile(t, "t.json", smallTargets)
	for want, args := range map[string][]string{
		"--targets":     {},
		"no such file":  {"--targets", "nowhere.json"},
		"unknown field": {"--targets", tempFile(t, "b.json", `{"dayz": 3}`)},
		"bad seed":      {"--targets", good, "--seeds", "x"},
		"unknown rule":  {"--targets", good, "--rules", tempFile(t, "r.json", `{"rules": [{"name": "nope", "value": 1}]}`)},
	} {
		var out, errs bytes.Buffer
		if rc := balanceCmd(&out, &errs, args); rc != 2 || !strings.Contains(errs.String(), want) {
			t.Errorf("%v: rc %d, %q, want 2 and %q", args, rc, errs.String(), want)
		}
	}
}

// What is measured has to be the game a person gets with the same file.
func TestATunedVillageIsTheOneOfRun(t *testing.T) {
	rules := tempFile(t, "r.json", `{"rules": [{"name": "carry_cap", "value": 7}, {"name": "harvest_food", "value": 4}]}`)
	var out bytes.Buffer
	if rc := runTo(&out, []string{"--seed", "5", "--ticks", "720", "--rules", rules}); rc != 0 {
		t.Fatal(out.String())
	}
	today, err := todaysRules(rules)
	if err != nil {
		t.Fatal(err)
	}
	all := map[string]int{}
	for _, r := range today {
		all[r.Name] = r.Value
	}
	w, err := tune.Start(tune.Village{Seed: 5, Size: 64}, all)
	if err != nil {
		t.Fatal(err)
	}
	for range 720 {
		w.Tick()
	}
	if want := fmt.Sprintf("state: %016x", w.StateHash()); !strings.Contains(out.String(), want) {
		t.Errorf("run doesn't end with %s", want)
	}
}

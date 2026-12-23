package main

import (
	"encoding/json"
	"fmt"
	"io"

	"openemergence/internal/sim"
)

// rulesCmd is goal-5 M3a: `openemergence rules` writes the registry — every
// game number with its name, unit, default and allowed range — as the same
// document shape the --rules file takes (minus the per-entry value; M3b adds
// --rules FILE). Pinned by TestG5M3aRulesCommand.
func rulesCmd(out io.Writer) int {
	type entry struct {
		Name    string `json:"name"`
		Unit    string `json:"unit"`
		Default int    `json:"default"`
		Min     int    `json:"min"`
		Max     int    `json:"max"`
	}
	list := sim.NewRuleset().List()
	rules := make([]entry, len(list))
	for i, r := range list {
		rules[i] = entry{r.Name, r.Unit, r.Default, r.Min, r.Max}
	}
	buf, err := json.MarshalIndent(struct {
		Rules []entry `json:"rules"`
	}{rules}, "", "  ")
	if err != nil {
		fmt.Fprintln(out, "rules:", err)
		return 1
	}
	fmt.Fprintln(out, string(buf))
	return 0
}

package main

import (
	"encoding/json"
	"fmt"
	"os"

	"openemergence/internal/sim"
)

// rulesFileDoc is the --rules document (goal-5 M3b): the `rules` command's
// shape with a value per entry. An entry without a value keeps its default,
// so the printed document itself is a valid file (M3 "replays identically").
type rulesFileDoc struct {
	Rules []struct {
		Name  string `json:"name"`
		Value *int   `json:"value"`
	} `json:"rules"`
}

// applyRulesFile reads FILE and applies every rule value to w's registry
// before the first tick. An unknown name or a value out of range is refused
// with the registry's message naming the rule and its bound.
func applyRulesFile(path string, w *sim.World) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("--rules: %v", err)
	}
	var doc rulesFileDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("--rules %s: %v", path, err)
	}
	for _, r := range doc.Rules {
		if r.Value == nil {
			continue // default stands
		}
		if err := w.Rules().Set(r.Name, *r.Value); err != nil {
			return err
		}
	}
	return nil
}

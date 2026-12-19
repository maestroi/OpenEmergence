package main

// Save-file I/O (cmd owns it, GOAL.md conventions): the save document is the
// sim's Snapshot — seed, tick, rng, tiles, bushes, field, villagers,
// decisions[{tick, villager, ...}], god[{tick, action}] (PLAN contract,
// GOAL.md L32) — marshalled as JSON.

import (
	"encoding/json"
	"os"

	"openemergence/internal/sim"
)

// writeSaveFile writes the world's save JSON to path.
func writeSaveFile(path string, w *sim.World) error {
	b, err := json.MarshalIndent(w.Snapshot(), "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// loadSaveFile reads a save file and rebuilds the world from it, so
// `serve --load FILE` continues that world where it stopped.
func loadSaveFile(path string) (*sim.World, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc sim.SaveDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	return sim.LoadSave(doc)
}

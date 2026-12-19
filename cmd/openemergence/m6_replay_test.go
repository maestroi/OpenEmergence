package main

// M6 Saves replay exactly (GOAL.md L12, PLAN contract): `openemergence
// replay FILE` prints the run's state hash plus `replay ok` (exit 0), or
// `tick N differs` (exit 1) for a save whose state differs.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// m6World runs the stub world headlessly (as `run` does) and saves it.
func m6World(t *testing.T, ticks int) (*sim.World, string) {
	t.Helper()
	w := sim.NewWorld(11)
	w.SetBrain(llm.NewStub(11))
	for i := 0; i < ticks; i++ {
		w.Tick()
	}
	p := filepath.Join(t.TempDir(), "save.json")
	if err := writeSaveFile(p, w); err != nil {
		t.Fatal(err)
	}
	return w, p
}

func TestM6ReplayPrintsStateAndOk(t *testing.T) {
	w, p := m6World(t, 120)
	var buf bytes.Buffer
	code := replay([]string{p}, &buf)
	// The replay's state line is the save's last per-tick hash (world state +
	// that tick's decision digest — the hash covers the decision log).
	last := w.Snapshot().Hashes
	want := fmt.Sprintf("state: %016x\nreplay ok\n", last[len(last)-1])
	if code != 0 || buf.String() != want {
		t.Fatalf("replay: code %d, got %q, want %q", code, buf.String(), want)
	}
}

func TestM6ReplayTamperedExitsOneWithTick(t *testing.T) {
	_, p := m6World(t, 120)
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var doc sim.SaveDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	doc.Decisions[0].Tick++
	b, err = json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	code := replay([]string{p}, &buf)
	if code != 1 {
		t.Fatalf("tampered save must exit 1, got %d (%q)", code, buf.String())
	}
	m := regexp.MustCompile(`^tick ([1-9][0-9]*) differs\n$`).FindStringSubmatch(buf.String())
	if m == nil {
		t.Fatalf("want a 'tick N differs' line, got %q", buf.String())
	}
}

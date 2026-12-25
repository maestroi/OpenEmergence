package main

// goal-7 M1a walking skeleton (GOAL "How a person uses it"): `run` ends its
// day-by-day report with the stage, quarry pits, workshops and tools lines —
// zero-valued on a fresh world — and /api/state's village block carries a
// tools count beside food/wood/stone.

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

func TestG7M1aRunReportLines(t *testing.T) {
	var buf bytes.Buffer
	rc := runTo(&buf, []string{"--seed", "1", "--ticks", "144"})
	if rc != 0 {
		t.Fatalf("run rc = %d, output: %s", rc, buf.String())
	}
	out := buf.String()
	// A fresh world (144 ticks = 1 day) is still a wooden camp with no
	// quarry pit, no workshop and no tool — exact zero values, not "any".
	for _, want := range []string{"stage: wooden camp\n", "quarry pits: 0\n", "workshops: 0\n", "tools: 0\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("run report lacks %q:\n%s", want, out)
		}
	}
}

func TestG7M1aStateVillageTools(t *testing.T) {
	w := sim.NewWorld(1)
	b, err := json.Marshal(stateOf(w, nil))
	if err != nil {
		t.Fatalf("marshal state: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("unmarshal state: %v", err)
	}
	v, ok := m["village"].(map[string]any)
	if !ok {
		t.Fatalf("state lacks the village block: %s", string(b[:min(len(b), 200)]))
	}
	tools, ok := v["tools"]
	if !ok {
		t.Fatal("the village block carries no tools count beside food/wood/stone")
	}
	if tools.(float64) != 0 {
		t.Errorf("a fresh world has 0 tools in store, got %v", tools)
	}
}

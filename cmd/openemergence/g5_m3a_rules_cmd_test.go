package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// TestG5M3aRulesCommand pins goal-5 M3a: `openemergence rules` writes every
// game number of the registry as {"rules":[{name,unit,default,min,max}]}.
// Reference: internal/sim/rules.go's registry mirrors the engine's
// compile-time constants (sim.go CarryCap=10, EatRelief=50, StorehouseCap=300 — the T3a thriving defaults).
func TestG5M3aRulesCommand(t *testing.T) {
	var buf bytes.Buffer
	if rc := rulesCmd(&buf); rc != 0 {
		t.Fatalf("rulesCmd rc=%d, want 0", rc)
	}
	var doc struct {
		Rules []map[string]any `json:"rules"`
	}
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatalf("output is not one JSON document: %v\n%s", err, buf.String())
	}
	if len(doc.Rules) < 10 {
		t.Fatalf("registry has %d rules, want >= 10", len(doc.Rules))
	}
	for i, r := range doc.Rules {
		for _, k := range []string{"name", "unit", "default", "min", "max"} {
			if _, ok := r[k]; !ok {
				t.Fatalf("rule %d (%v) has no %q", i, r["name"], k)
			}
		}
	}
	byName := map[string]map[string]any{}
	for _, r := range doc.Rules {
		n, _ := r["name"].(string)
		byName[n] = r
	}
	want := map[string][3]int{"carry_cap": {10, 1, 50}, "storehouse_cap": {300, 10, 1000}, "eat_relief": {50, 5, 100}} // storehouse_cap 300: T3a thriving default
	for name, d := range want {
		r, ok := byName[name]
		if !ok {
			t.Fatalf("rules output lacks rule %q", name)
		}
		if int(r["default"].(float64)) != d[0] || int(r["min"].(float64)) != d[1] || int(r["max"].(float64)) != d[2] {
			t.Fatalf("rule %q: default/min/max = %v/%v/%v, want %d/%d/%d", name, r["default"], r["min"], r["max"], d[0], d[1], d[2])
		}
	}
	if !strings.HasPrefix(strings.TrimSpace(buf.String()), "{") {
		t.Fatalf("output must be a single JSON object, got %q", buf.String()[:40])
	}
}

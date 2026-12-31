package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// goal-5 M2a (GOAL "Rules"): the registry lists every game number with
// name, unit, default and allowed range, editable while the village runs;
// a changed rule is marked and one reset button puts it back. Red until the
// admin rules API exists.

type ruleJSON struct {
	Name    string `json:"name"`
	Unit    string `json:"unit"`
	Default int    `json:"default"`
	Min     int    `json:"min"`
	Max     int    `json:"max"`
	Value   int    `json:"value"`
	Changed bool   `json:"changed"`
}

func fetchRules(t *testing.T, srv *httptest.Server) []ruleJSON {
	t.Helper()
	resp, err := http.Get(srv.URL + "/api/admin/rules")
	if err != nil {
		t.Fatal(err)
	}
	body := new(bytes.Buffer)
	body.ReadFrom(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("GET /api/admin/rules answered %d: %s", resp.StatusCode, body.String())
	}
	var doc struct {
		Rules []ruleJSON `json:"rules"`
	}
	if err := json.Unmarshal(body.Bytes(), &doc); err != nil {
		t.Fatalf("GET /api/admin/rules: %v (%s)", err, body.String())
	}
	return doc.Rules
}

func postRule(t *testing.T, srv *httptest.Server, payload string) (int, string) {
	t.Helper()
	resp, err := http.Post(srv.URL+"/api/admin/rules", "application/json", strings.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	body := new(bytes.Buffer)
	body.ReadFrom(resp.Body)
	resp.Body.Close()
	return resp.StatusCode, body.String()
}

func TestG5M2aRulesRegistryListsEveryGameNumber(t *testing.T) {
	w := sim.NewWorld(1)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()

	rules := fetchRules(t, srv)
	if len(rules) < 10 {
		t.Fatalf("the registry lists %d game numbers, want >= 10 (GOAL \"Rules\": every game number)", len(rules))
	}
	for _, r := range rules {
		if r.Name == "" || r.Unit == "" {
			t.Errorf("rule %+v lacks a name or unit", r)
		}
		// A default is a legal value: inside the range, ends included (T3a:
		// shifts defaults to 1; goal-9 M1: disasters starts at 0, its off end).
		if !(r.Min <= r.Default && r.Default <= r.Max) {
			t.Errorf("rule %s: default %d is not inside its allowed range %d..%d", r.Name, r.Default, r.Min, r.Max)
		}
		if r.Value != r.Default || r.Changed {
			t.Errorf("rule %s: a fresh world must show its default %d unmarked, got value %d changed %v", r.Name, r.Default, r.Value, r.Changed)
		}
	}
}

func TestG5M2aRulesEditableMarkedAndReset(t *testing.T) {
	w := sim.NewWorld(1)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()

	rules := fetchRules(t, srv)
	var pick ruleJSON
	for _, r := range rules {
		if r.Max > r.Min {
			pick = r
			break
		}
	}
	if pick.Name == "" {
		t.Fatal("no rule carries an allowed range (max > min)")
	}
	v := pick.Min
	if pick.Min == pick.Default {
		v = pick.Max
	}

	code, body := postRule(t, srv, fmt.Sprintf(`{"name":%q,"value":%d}`, pick.Name, v))
	if code != 200 {
		t.Fatalf("POST /api/admin/rules answered %d: %s", code, body)
	}
	for _, r := range fetchRules(t, srv) {
		if r.Name == pick.Name {
			if r.Value != v {
				t.Errorf("rule %s: value %d, want the edited %d", r.Name, r.Value, v)
			}
			if !r.Changed {
				t.Errorf("rule %s: the edited rule is not marked changed", r.Name)
			}
		}
	}

	// Out of range: refused 400 naming the rule and its bound.
	code, body = postRule(t, srv, fmt.Sprintf(`{"name":%q,"value":%d}`, pick.Name, pick.Max+1))
	if code != 400 || !strings.Contains(body, "outside") || !strings.Contains(body, pick.Name) {
		t.Errorf("out-of-range value answered %d: %s (want 400 naming the rule and bound)", code, body)
	}
	// Unknown name: refused 400 naming it.
	code, body = postRule(t, srv, `{"name":"__nope__","value":1}`)
	if code != 400 || !strings.Contains(body, "__nope__") {
		t.Errorf("unknown rule answered %d: %s (want 400 naming it)", code, body)
	}

	// One reset puts every rule back.
	resp, err := http.Post(srv.URL+"/api/admin/rules/reset", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("POST /api/admin/rules/reset answered %d", resp.StatusCode)
	}
	for _, r := range fetchRules(t, srv) {
		if r.Value != r.Default || r.Changed {
			t.Errorf("rule %s: reset left value %d changed %v (want default %d unmarked)", r.Name, r.Value, r.Changed, r.Default)
		}
	}
}

// TestG5M2aRuleCountsFromNextTick: a changed rule counts from the next tick
// (GOAL "Facts about the target") — energy_routine_at raised to 60 sends the
// awake villagers to sleep once their energy drops under it (measured: the
// first sleepers appear by tick 85), which the default (15) does not do by
// tick 110 (its first sleepers come later, ~tick 121).
func TestG5M2aRuleCountsFromNextTick(t *testing.T) {
	sawSleep := func(ruleValue int) bool {
		w := sim.NewWorld(1)
		w.SetRule("spread_day", 0) // the comparison is about energy_routine_at alone
		srv := httptest.NewServer(newHandler(w))
		defer srv.Close()
		if ruleValue > 0 {
			code, body := postRule(t, srv, fmt.Sprintf(`{"name":"energy_routine_at","value":%d}`, ruleValue))
			if code != 200 {
				t.Fatalf("POST /api/admin/rules answered %d: %s", code, body)
			}
		}
		for i := 0; i < 110; i++ {
			w.Tick()
			if i < 36 {
				continue // the night's sleep before the 06:00 wake is not the rule's doing
			}
			for _, v := range w.Villagers() {
				if v.Action == "sleep" {
					return true
				}
			}
		}
		return false
	}
	if !sawSleep(60) {
		t.Error("energy_routine_at 60 never sent a villager to sleep by tick 110 — the rule does not count from the next tick")
	}
	if sawSleep(0) {
		t.Error("the default energy_routine_at already put a villager to sleep by tick 110 — the comparison proves nothing")
	}
}

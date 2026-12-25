package main

// M5b (GOAL.md L10 "Brain"): the admin panel switches the whole village
// between stub and model while the village runs, and gives one selected
// villager the other brain; /api/state carries the brain block (mode, model,
// avg_reply_ms, failures, last_prompt, last_answer, per_villager) and the
// root numbers. Expected values come from GOAL.md and the item's contract
// (POST /api/admin/brain {"mode":...,"id":...}), never from this code's own
// output; the fake model server is checks/g5fake.py's shape.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestG5M5bBrainPanelSwitchesVillageAndVillager(t *testing.T) {
	var asks int64
	msrv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&asks, 1)
		rw.Header().Set("Content-Type", "application/json")
		_, _ = rw.Write([]byte(`{"choices":[{"message":{"content":"{\"action\":\"idle\",\"target\":\"\",\"say\":\"\",\"reason\":\"model said so\"}"}}]}`))
	}))
	t.Cleanup(msrv.Close)

	w := sim.NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	tracker := newAskTracker()
	tracker.setModel()
	c := llm.NewHTTP(msrv.URL+"/v1", "fake")
	panel := newBrainPanel(llm.NewStub(1), c, tracker)
	w.SetBrain(panel)
	srv := httptest.NewServer(newHandlerBox(newWorldBox(w), nil, &paceCtrl{speed: 1}, "", "", tracker, 1, nil, panel))
	t.Cleanup(srv.Close)

	getRaw := func(t *testing.T) map[string]json.RawMessage {
		t.Helper()
		resp, err := http.Get(srv.URL + "/api/state")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var m map[string]json.RawMessage
		if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	post := func(t *testing.T, body string) int {
		t.Helper()
		resp, err := http.Post(srv.URL+"/api/admin/brain", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}
	brainOf := func(t *testing.T) map[string]json.RawMessage {
		t.Helper()
		raw, ok := getRaw(t)["brain"]
		if !ok {
			t.Fatal("/api/state has no brain block")
		}
		var b map[string]json.RawMessage
		if err := json.Unmarshal(raw, &b); err != nil {
			t.Fatal(err)
		}
		return b
	}
	strOf := func(t *testing.T, b map[string]json.RawMessage, key string) string {
		t.Helper()
		var s string
		if err := json.Unmarshal(b[key], &s); err != nil {
			t.Fatalf("brain.%s: %v", key, err)
		}
		return s
	}

	// (1) The whole village switches to the model while the village runs.
	if code := post(t, `{"mode":"model"}`); code != http.StatusOK {
		t.Fatalf("POST /api/admin/brain {mode:model} answered %d", code)
	}
	if m := strOf(t, brainOf(t), "mode"); m != "model" {
		t.Errorf("brain.mode after the switch: %q, want model", m)
	}

	// (2) The panel shows the model, the reply time, the failures and what
	// the villager was told and answered — after a landed ask.
	w.Tick() // tick 1 spawns every villager: the model is asked for all of them
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(strOf(t, brainOf(t), "last_answer"), "model said so") {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	b := brainOf(t)
	if got := strOf(t, b, "model"); got != "fake" {
		t.Errorf("brain.model: %q, want fake", got)
	}
	if got := strOf(t, b, "last_prompt"); !strings.Contains(got, "Villager") {
		t.Errorf("brain.last_prompt does not show what the villager was told: %q", got)
	}
	if got := strOf(t, b, "last_answer"); !strings.Contains(got, "model said so") {
		t.Errorf("brain.last_answer: %q", got)
	}
	var avg float64
	if err := json.Unmarshal(b["avg_reply_ms"], &avg); err != nil || avg <= 0 {
		t.Errorf("brain.avg_reply_ms: %v (err %v), want > 0 after a landed reply", b["avg_reply_ms"], err)
	}
	var fails int64
	if err := json.Unmarshal(b["failures"], &fails); err != nil || fails != 0 {
		t.Errorf("brain.failures: %v (err %v), want 0", b["failures"], err)
	}

	// (3) One selected villager gets the stub while the village keeps the
	// model: per_villager says so, and the routing follows it.
	if code := post(t, `{"mode":"stub","id":2}`); code != http.StatusOK {
		t.Fatalf("POST /api/admin/brain {mode:stub,id:2} answered %d", code)
	}
	pv := brainOf(t)["per_villager"]
	var pvm map[string]string
	if err := json.Unmarshal(pv, &pvm); err != nil {
		t.Fatal(err)
	}
	if pvm["2"] != "stub" {
		t.Errorf("brain.per_villager[\"2\"] = %q, want stub", pvm["2"])
	}
	if m := strOf(t, brainOf(t), "mode"); m != "model" {
		t.Errorf("brain.mode with one villager overridden: %q, want model", m)
	}
	// Routing: the overridden villager is answered by the stub at once; a
	// village-mode villager's ask goes to the fake (in flight, empty reply).
	name2 := w.Villagers()[2].Name
	before := atomic.LoadInt64(&asks)
	d2, err := panel.Decide(sim.VillagerView{Name: name2, Hunger: 50, Energy: 50, Health: 100})
	if err != nil {
		t.Fatal(err)
	}
	if d2.Action == "" {
		t.Errorf("the overridden villager got no stub answer: %+v", d2)
	}
	dm, err := panel.Decide(sim.VillagerView{Name: w.Villagers()[3].Name, Hunger: 50, Energy: 50, Health: 100})
	if err != nil {
		t.Fatal(err)
	}
	if dm.Action != "" {
		t.Errorf("a village-model villager must wait for the model: %+v", dm)
	}
	deadline = time.Now().Add(5 * time.Second)
	for atomic.LoadInt64(&asks) == before && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if atomic.LoadInt64(&asks) == before {
		t.Error("the village-model villager's ask never reached the model")
	}

	// (4) The whole village back to the stub clears the individual choice.
	if code := post(t, `{"mode":"stub"}`); code != http.StatusOK {
		t.Fatalf("POST /api/admin/brain {mode:stub} answered %d", code)
	}
	b = brainOf(t)
	if m := strOf(t, b, "mode"); m != "stub" {
		t.Errorf("brain.mode after the reset: %q, want stub", m)
	}
	var pvm2 map[string]string
	if err := json.Unmarshal(b["per_villager"], &pvm2); err != nil {
		t.Fatal(err)
	}
	if len(pvm2) != 0 {
		t.Errorf("per_villager after the village reset: %v, want empty", pvm2)
	}

	// (5) The state carries the numbers at the root too (the item check's
	// jq has() runs on the whole document).
	root := getRaw(t)
	for _, k := range []string{"model", "avg_reply_ms", "failures", "last_prompt", "last_answer"} {
		if _, ok := root[k]; !ok {
			t.Errorf("/api/state lacks the root key %q", k)
		}
	}
	for _, k := range []string{"mode", "model", "avg_reply_ms", "failures", "last_prompt", "last_answer", "per_villager"} {
		if _, ok := b[k]; !ok {
			t.Errorf("the brain block lacks %q", k)
		}
	}
}

func TestG5M5bBrainPanelRefusesBadMode(t *testing.T) {
	w := sim.NewWorld(1)
	tracker := newAskTracker()
	panel := newBrainPanel(llm.NewStub(1), nil, tracker) // no model URL wired
	w.SetBrain(panel)
	srv := httptest.NewServer(newHandlerBox(newWorldBox(w), nil, &paceCtrl{speed: 1}, "", "", tracker, 1, nil, panel))
	t.Cleanup(srv.Close)
	resp, err := http.Post(srv.URL+"/api/admin/brain", "application/json", strings.NewReader(`{"mode":"nonsense"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("an unknown mode answered %d, want 400", resp.StatusCode)
	}
	resp2, err := http.Post(srv.URL+"/api/admin/brain", "application/json", strings.NewReader(`{"mode":"model"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusBadRequest {
		t.Errorf("switching to the model without a model URL answered %d, want 400", resp2.StatusCode)
	}
}

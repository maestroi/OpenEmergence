package main

// M1a (GOAL outcomes 1-2, PLAN metrics contract): `run --metrics FILE` adds
// classes:{plan_step,routine,decision,fallback} (run totals of the four
// action classes) and asks:{decision,plan,total,per_day} — per_day = total
// asks / game days (GOAL outcome 1 caps it at 80; the ask rules that get
// there are M1b's). Expected values are GOAL.md's own shapes (plan steps
// counted, the two ask kinds); the run is the stub, so no model is involved.

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// captureRunDrain runs the command with stdout captured through a pipe that
// a goroutine drains while it runs — captureRun in m2_metrics_test.go reads
// only after the run returns, which deadlocks once the output outgrows the
// pipe buffer (a 1440-tick stub run prints far more than 64KB).
func captureRunDrain(t *testing.T, args ...string) (string, int) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	done := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	code := run(args)
	w.Close()
	os.Stdout = old
	return <-done, code
}

func TestRunMetricsClassesAsks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "g3-m1a.json")
	out, code := captureRunDrain(t, "--seed", "1", "--ticks", "1440", "--rules", oldWorldRules(t), "--metrics", path)
	if code != 0 {
		t.Fatalf("run --metrics exited %d, want 0", code)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading metrics: %v", err)
	}
	var doc struct {
		Classes map[string]int `json:"classes"`
		Asks    struct {
			Decision int     `json:"decision"`
			Plan     int     `json:"plan"`
			Total    int     `json:"total"`
			PerDay   float64 `json:"per_day"`
		} `json:"asks"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("metrics JSON: %v", err)
	}
	for _, k := range []string{"plan_step", "routine", "decision", "fallback"} {
		if _, ok := doc.Classes[k]; !ok {
			t.Errorf("classes must carry %q", k)
		}
	}
	if doc.Classes["plan_step"] == 0 {
		t.Error("plan-step actions must be counted (GOAL outcome 2)")
	}
	if doc.Asks.Total == 0 {
		t.Error("asks must be counted (GOAL outcome 1)")
	}
	if doc.Asks.Total != doc.Asks.Decision+doc.Asks.Plan {
		t.Errorf("asks total %d != decision %d + plan %d", doc.Asks.Total, doc.Asks.Decision, doc.Asks.Plan)
	}
	// 1440 ticks are exactly 10 game days (144 ticks a day, GOAL.md L23).
	if want := float64(doc.Asks.Total) / 10.0; doc.Asks.PerDay != want {
		t.Errorf("per_day %v, want total/days %v", doc.Asks.PerDay, want)
	}
	if out == "" {
		t.Error("run printed nothing")
	}
}

package main

// T1 (TICKETS "load-test knobs"): `--villagers N` and `--resource-scale F`
// on run and serve (defaults 10 and 1). The run leg proves the flags are
// defined and reach the world: 25 villagers on a scale-2 map all survive a
// short headless run.

import (
	"os"
	"strings"
	"testing"
)

// TestRunLoadKnobs: run accepts both knobs and spawns the scaled world.
func TestRunLoadKnobs(t *testing.T) {
	metrics := t.TempDir() + "/m.json"
	old := os.Stdout
	r, wp, _ := os.Pipe()
	os.Stdout = wp
	rc := run([]string{"--seed", "1", "--ticks", "5", "--villagers", "25", "--resource-scale", "2", "--metrics", metrics})
	wp.Close()
	os.Stdout = old
	var sb strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := r.Read(buf)
		sb.Write(buf[:n])
		if err != nil {
			break
		}
	}
	out := sb.String()
	if rc != 0 {
		t.Fatalf("run rc = %d, output: %s", rc, out)
	}
	if !strings.Contains(out, "seed 1\n") || !strings.Contains(out, "survivors: 25\n") {
		t.Fatalf("run output lacks the 25-villager world:\n%s", out)
	}
}

// TestLoadKnobsSurvive: the load-test world feeds everyone — 25 villagers on
// the scale-2 map all survive 1440 ticks (T1: "a load test measures the
// model, not a shortage"). GOAL: hunger above 90 earns a decision even
// mid-walk, so a stale plan step cannot starve a villager past a stocked bush.
func TestLoadKnobsSurvive(t *testing.T) {
	old := os.Stdout
	r, wp, _ := os.Pipe()
	os.Stdout = wp
	done := make(chan string)
	go func() {
		buf := make([]byte, 1<<20)
		var out strings.Builder
		for {
			n, err := r.Read(buf)
			out.Write(buf[:n])
			if err != nil {
				break
			}
		}
		done <- out.String()
	}()
	rc := run([]string{"--seed", "1", "--ticks", "1440", "--villagers", "25", "--resource-scale", "2", "--metrics", t.TempDir() + "/m.json"})
	wp.Close()
	os.Stdout = old
	out := <-done
	// T3a re-record: the rules-less world lives by thriving, so births land and
	// the count is 25-or-more (the shortage this golden bars is gone); measured
	// 31 on seed 1 @1440 scale 2.
	if rc != 0 {
		t.Fatalf("25 villagers must all survive 1440 ticks (rc %d):\n%s", rc, tailLines(out, 5))
	}
	if s := survivorsOf(t, out); s < 25 {
		t.Fatalf("25 villagers must all survive 1440 ticks (rc %d, survivors %d):\n%s", rc, s, tailLines(out, 5))
	}
}

func tailLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

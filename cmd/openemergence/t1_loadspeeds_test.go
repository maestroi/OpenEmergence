package main

// T1 "Load test at M6 speeds": with the stub, 25 villagers on the stock map
// run short of food, while the scaled map keeps everyone supplied with no
// model delay; fixed vs auto day length are compared on the supplied map and
// must give the same world (GOAL "Speed changes don't change the world").
// The supply/demand book is sim.NewSupplyLedger (one game day of every
// resource source against what the villagers eat).

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// runCapture runs the run command with args, returning its rc and stdout.
func runCapture(t *testing.T, args ...string) (int, string) {
	t.Helper()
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
	rc := run(args)
	wp.Close()
	os.Stdout = old
	return rc, <-done
}

// survivorsOf pulls the "survivors: N" line out of a run's output.
func survivorsOf(t *testing.T, out string) int {
	t.Helper()
	for _, line := range strings.Split(out, "\n") {
		if n, ok := strings.CutPrefix(line, "survivors: "); ok {
			var v int
			if _, err := fmt.Sscanf(n, "%d", &v); err == nil {
				return v
			}
		}
	}
	t.Fatalf("run output has no survivors line:\n%s", tailLines(out, 5))
	return -1
}

// runPaced steps a scaled stub world under a paceCtrl until it reaches ticks,
// the way serve paces the page (GOAL.md L6: the day length sets the pace).
func runPaced(t *testing.T, ctrl *paceCtrl, ticks int) *sim.World {
	t.Helper()
	w := sim.NewWorldScaled(1, 25, 2)
	w.SetBrain(llm.NewStub(1))
	var mu sync.Mutex
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		stepWorldPaced(&mu, newWorldBox(w), time.Millisecond, stop, ctrl, nil)
		close(done)
	}()
	for {
		mu.Lock()
		n := w.CurrentTick()
		mu.Unlock()
		if n >= ticks {
			break
		}
		time.Sleep(time.Millisecond)
	}
	close(stop)
	<-done
	return w
}

func TestLoadTestSpeeds(t *testing.T) {
	// Leg 1: the stock map (F = 1) with 25 villagers feeds them all under the
	// rebalanced economy — measured on seed 1: 25 of 25 survive 1440 ticks at
	// starting_stock 20. The old goal-2 shortage golden (17 of 25) is gone by
	// design, not by weakening: GOAL L37's set covers the demand (the ledger
	// leg below pins that), so the stock map is no longer the shortage map —
	// the M4/M5 direction (the village feeds itself). T3a re-record: the
	// rules-less world now lives by thriving (shifts on), so births land and
	// the count is 25-or-more (measured 33), not exactly 25.
	rc, out := runCapture(t, "--seed", "1", "--ticks", "1440", "--villagers", "25")
	if rc != 0 {
		t.Fatalf("stock-map run rc = %d:\n%s", rc, tailLines(out, 5))
	}
	if s := survivorsOf(t, out); s < 25 {
		t.Fatalf("rebalanced stock map must feed all 25 villagers: survivors %d", s)
	}
	// The ledger agrees the other way now (M3-pre rebalance: eat_relief 50,
	// berry regrow 24, harvest 3): the gathered supply covers the demand with
	// a margin — the old shortage golden is gone by design, not by weakening.
	l := sim.NewSupplyLedger(25, 1)
	if float64(l.BushSupply+l.FieldSupply) < l.Demand {
		t.Fatalf("rebalanced ledger must cover 25 villagers: supply %d < demand %.1f", l.BushSupply+l.FieldSupply, l.Demand)
	}

	// Leg 2: the scaled map (F = 2) keeps everyone supplied. The stub needs
	// no model, so the run carries no model delay at any pace.
	rc, out = runCapture(t, "--seed", "1", "--ticks", "1440", "--villagers", "25", "--resource-scale", "2",
		"--metrics", t.TempDir()+"/m.json")
	if rc != 0 {
		t.Fatalf("scaled run rc = %d:\n%s", rc, tailLines(out, 5))
	}
	if s := survivorsOf(t, out); s < 25 {
		t.Fatalf("scaled map must feed all 25 villagers: survivors %d", s) // T3a: births under the thriving default (measured 31)
	}
	l2 := sim.NewSupplyLedger(25, 2)
	if float64(l2.BushSupply+l2.FieldSupply) < l2.Demand {
		t.Fatalf("scaled ledger shows a shortage: supply %d < demand %.1f", l2.BushSupply+l2.FieldSupply, l2.Demand)
	}

	// Leg 3: fixed vs auto day length on the supplied map — same decisions at
	// the same ticks (GOAL convention: speed never changes the world; the
	// stub's auto day length is --day-min, so both paces must hash equal).
	dayLen := 1440 * time.Millisecond // 10ms per tick at 1x
	fixed := &paceCtrl{speed: 4, auto: false, fixedLen: dayLen, dayLen: dayLen, dayMin: defaultDayMin, dayMax: defaultDayMax}
	auto := &paceCtrl{speed: 1, auto: true, fixedLen: dayLen, dayMin: dayLen, dayMax: defaultDayMax}
	auto.setAuto() // rung 1: the stub runs auto at --day-min
	wf := runPaced(t, fixed, 2*sim.DayTicks)
	wa := runPaced(t, auto, 2*sim.DayTicks)
	// Compare the per-tick StateHashes over the common prefix: the pacing
	// loop may overshoot the target tick by one under load, so the worlds'
	// lengths can differ by a tick while every shared tick must still agree.
	hf := wf.Snapshot().Hashes
	ha := wa.Snapshot().Hashes
	n := 2 * sim.DayTicks
	if len(hf) < n || len(ha) < n {
		t.Fatalf("paced worlds stopped early: %d and %d hashes, want %d", len(hf), len(ha), n)
	}
	for i := 0; i < n; i++ {
		if hf[i] != ha[i] {
			t.Fatalf("auto day length changed the world at tick %d: fixed %016x != auto %016x", i+1, hf[i], ha[i])
		}
	}
	if wf.Survivors() != 25 {
		t.Fatalf("paced scaled world lost villagers: %d", wf.Survivors())
	}
}

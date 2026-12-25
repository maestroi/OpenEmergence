package main

// goal-6 M1: the yardstick's first leg (checks/G6M1.sh) asserts the default
// job pool is half the computer's cores on the startup line — including for
// an invocation with a single run, where the old code capped jobs at the run
// count (jobs=1 for one seed) and so never printed jobs=HALF. The pool size
// is the configured pool, not the run count: workers beyond the run count
// simply find the channel closed.

import (
	"bytes"
	"fmt"
	"runtime"
	"strings"
	"testing"
)

func TestSweepDefaultJobPoolIsHalfTheCoresEvenForOneRun(t *testing.T) {
	vary := writeVary(t, `[{"name":"one"}]`)
	want := runtime.NumCPU() / 2
	if want < 1 {
		want = 1
	}
	var out, errb bytes.Buffer
	rc := sweepTo(&out, &errb, []string{"--vary", vary, "--seeds", "1-1", "--ticks", "1", "--llm", "stub"})
	if rc != 0 {
		t.Fatalf("sweep rc = %d, want 0 (stderr: %s)", rc, errb.String())
	}
	wantLine := fmt.Sprintf("sweep: settings=1 seeds=1 runs=1 jobs=%d", want)
	if !strings.Contains(errb.String(), wantLine) {
		t.Errorf("startup line lacks %q (the yardstick greps jobs=%d on %d cores); stderr: %q",
			wantLine, want, runtime.NumCPU(), errb.String())
	}
}

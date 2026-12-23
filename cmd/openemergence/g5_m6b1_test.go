package main

// M6b (first rung): the safety net is off-able. `run --safety-net off` is
// accepted and runs (the fixture-model starvation leg lives in the item
// check, which drives checks/g5fake.py), and a bad value is refused with
// rc 2 the way compare already refuses it. Reference: the item check's own
// command `run --seed 1 --ticks 1440 --llm URL --model fake --safety-net off`.

import (
	"bytes"
	"strings"
	"testing"
)

func TestG5M6b1RunAcceptsSafetyNetOff(t *testing.T) {
	var buf bytes.Buffer
	if rc := runTo(&buf, []string{"--seed", "1", "--ticks", "20", "--safety-net", "off"}); rc != 0 {
		t.Fatalf("run --safety-net off rc=%d, want 0 (%s)", rc, buf.String())
	}
	if !strings.Contains(buf.String(), "survivors:") {
		t.Fatalf("run --safety-net off did not run the world: %s", buf.String())
	}
}

func TestG5M6b1RunRefusesBadSafetyNet(t *testing.T) {
	var buf bytes.Buffer
	if rc := runTo(&buf, []string{"--ticks", "5", "--safety-net", "maybe"}); rc != 2 {
		t.Fatalf("bad --safety-net rc=%d, want 2 (%s)", rc, buf.String())
	}
}

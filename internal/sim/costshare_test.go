package sim_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime/pprof"
	"strconv"
	"testing"
)

// costShare is how much of the processor time of play goes, in percent, into the
// code that matches focus (names of files or functions, what they call included).
// It must not match the test itself, which everything is called by.
//
// The speed tests measure a rule by it, not by a second village without the rule:
// those two villages go different ways, one builds a bridge and the other does
// not, and that alone made one of them up to 13% slower or 10% faster
// (2027-01-01). The share is the same in every village, also beside other tests.
func costShare(t *testing.T, focus string, play func()) float64 {
	t.Helper()
	file := filepath.Join(t.TempDir(), "cpu")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := pprof.StartCPUProfile(f); err != nil {
		t.Fatal(err)
	}
	play()
	pprof.StopCPUProfile()
	out, err := exec.Command("go", "tool", "pprof", "-top", "-focus="+focus, file).CombinedOutput()
	if err != nil {
		t.Fatalf("pprof: %v\n%s", err, out)
	}
	m := regexp.MustCompile(`accounting for [^,]+, ([0-9.]+)% of`).FindSubmatch(out)
	if m == nil {
		t.Fatalf("no share in pprof's answer:\n%s", out)
	}
	share, err := strconv.ParseFloat(string(m[1]), 64)
	if err != nil {
		t.Fatal(err)
	}
	if share == 0 {
		t.Errorf("no time at all in %q: were its files renamed?", focus)
	}
	return share
}

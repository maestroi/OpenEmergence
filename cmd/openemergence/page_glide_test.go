package main

import (
	"os"
	"os/exec"
	"regexp"
	"testing"
)

// A walker takes a tile a tick and the page polls beside that, so its glide
// has to last a tick and a poll at every pace, or it stands still between two
// tiles (at the live village's pace it stood more than half the time).
func TestGlideLastsUntilTheNextTile(t *testing.T) {
	page, err := os.ReadFile("../../web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	src := ""
	for _, re := range []string{`(?m)^const POLL_MS = .*$`, `(?m)^const glideMs = .*$`} {
		line := regexp.MustCompile(re).Find(page)
		if line == nil {
			t.Fatalf("web/app.js has no line %s", re)
		}
		src += string(line) + "\n"
	}
	if n := len(regexp.MustCompile(`a\.t0\) / glideMs\(`).FindAll(page, -1)); n != 2 {
		t.Errorf("glideMs times the glide in %d places, want 2: the frame and the next target", n)
	}
	src += `for (const day of [4.5, 72, 144, 1800]) {
  const ms = glideMs({pace: {day_seconds: day}}), want = day*1000/144 + POLL_MS;
  if (ms < want) { console.error('day of', day, 's: glide', ms, 'ms, want', want); process.exit(1); }
}
if (!(glideMs({}) > 0)) { console.error('no pace: no glide'); process.exit(1); }`
	if out, err := exec.Command("node", "-e", src).CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
}

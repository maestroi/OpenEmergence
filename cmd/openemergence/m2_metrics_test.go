package main

// M2 (GOAL.md L16, outcome 2): `run --metrics FILE` reports, per game day,
// the population, the food stored and the count of each action; the stub is
// deterministic from the seed.

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"openemergence/internal/sim"
	"strings"
	"testing"
)

var feedLine = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*: [a-z_]+ \(.+\)$`)

// oldWorldRules writes a rules file pinning the pre-T3a ask-driven world:
// T3a made the rules-less default world live by rules/thriving.json (shifts
// 1, storehouse_cap 300, catch_fish 2), and these goldens describe the old
// ask-driven world (shifts 0, storehouse_cap 100, catch_fish 1) the rules
// keep reachable unchanged.
func oldWorldRules(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "old-world.json")
	if err := os.WriteFile(p, []byte(`{"rules":[{"name":"shifts","value":0},{"name":"storehouse_cap","value":100},{"name":"catch_fish","value":1},{"name":"layout","value":0},{"name":"disasters","value":0},{"name":"school","value":0}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// pinOldWorld pins a sim world to the pre-T3a ask-driven defaults (the world
// the goal-3/4/5 goldens measured: shifts 0, storehouse_cap 100, catch_fish
// 1); T3a made the rules-less world live by rules/thriving.json.
func pinOldWorld(t *testing.T, w *sim.World) {
	t.Helper()
	for _, r := range []struct {
		name string
		val  int
	}{{"shifts", 0}, {"storehouse_cap", 100}, {"catch_fish", 1}, {"layout", 0}, {"disasters", 0}, {"school", 0}} { // disasters 0: the pinned world predates fires (M14); school 0: predates the school (GOAL: older tests set school to 0)
		if err := w.Rules().Set(r.name, r.val); err != nil {
			t.Fatal(err)
		}
	}
}

// captureRun runs the run command with stdout captured.
func captureRun(t *testing.T, args ...string) (string, int) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	var out []byte
	read := make(chan error, 1)
	go func() { // read while it runs: a full pipe would block the run forever
		var err error
		out, err = io.ReadAll(r)
		read <- err
	}()
	code := run(args)
	w.Close()
	os.Stdout = old
	if err := <-read; err != nil {
		t.Fatalf("read captured stdout: %v", err)
	}
	return string(out), code
}

type metricsDoc struct {
	Days []struct {
		Day        int            `json:"day"`
		Population int            `json:"population"`
		Food       int            `json:"food"`
		Actions    map[string]int `json:"actions"`
	} `json:"days"`
}

func readMetrics(t *testing.T, path string) metricsDoc {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading metrics file: %v", err)
	}
	var doc metricsDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("metrics file is not the contract JSON: %v", err)
	}
	return doc
}

func stateLine(out string) string {
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "state: ") {
			return line
		}
	}
	return ""
}

func TestRunMetricsPerDayReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.json")
	out, code := captureRun(t, "--seed", "1", "--ticks", "300", "--rules", oldWorldRules(t), "--metrics", path)
	if code != 0 {
		t.Fatalf("run --metrics exited %d, want 0", code)
	}
	doc := readMetrics(t, path)
	// 300 ticks span exactly three game days (144 ticks each, GOAL.md L23).
	if len(doc.Days) != 3 {
		t.Fatalf("want 3 day rows for 300 ticks, got %d", len(doc.Days))
	}
	// GOAL.md goal 4 M1c adds the village construction (propose/deliver/
	// build): the metrics now carry exactly the twenty-one (nineteen until
	// the school, which adds school and teach; fourteen until M1c, nine
	// until M1b, eight before that).
	wantActions := []string{"move_to", "gather", "plant", "harvest", "eat", "sleep", "talk", "idle", "give",
		"chop", "quarry", "fish", "deposit", "take", "propose", "deliver", "build", "write", "read", "school", "teach"}
	total := 0
	for i, d := range doc.Days {
		if d.Day != i {
			t.Errorf("row %d: day %d, want %d", i, d.Day, i)
		}
		if d.Population != 20 {
			t.Errorf("day %d: population %d, want 20 (all survive)", i, d.Population)
		}
		if d.Food < 0 || d.Food > 100 {
			t.Errorf("day %d: food %d outside the map's 20 bushes x 5 berries", i, d.Food)
		}
		if len(d.Actions) != len(wantActions) {
			t.Errorf("day %d: actions %v, want exactly the nine %v", i, d.Actions, wantActions)
		}
		for _, a := range wantActions {
			if _, ok := d.Actions[a]; !ok {
				t.Errorf("day %d: no count for action %q", i, a)
			}
		}
		for _, n := range d.Actions {
			total += n
		}
	}
	// Every counted action is one feed line, and every feed line is counted.
	feed := 0
	for _, line := range strings.Split(out, "\n") {
		if feedLine.MatchString(line) {
			feed++
		}
	}
	if total != feed {
		t.Errorf("action counts sum %d, but the run printed %d feed lines", total, feed)
	}
}

func TestRunMetricsDeterministicFromSeed(t *testing.T) {
	p1 := filepath.Join(t.TempDir(), "m1.json")
	p2 := filepath.Join(t.TempDir(), "m2.json")
	out1, code1 := captureRun(t, "--seed", "7", "--ticks", "300", "--metrics", p1)
	out2, code2 := captureRun(t, "--seed", "7", "--ticks", "300", "--metrics", p2)
	if code1 != 0 || code2 != 0 {
		t.Fatalf("exit codes %d/%d, want 0/0", code1, code2)
	}
	b1, err1 := os.ReadFile(p1)
	b2, err2 := os.ReadFile(p2)
	if err1 != nil || err2 != nil {
		t.Fatalf("metrics files: %v / %v", err1, err2)
	}
	if string(b1) != string(b2) {
		t.Errorf("same seed gave different metrics JSON")
	}
	if stateLine(out1) == "" || stateLine(out1) != stateLine(out2) {
		t.Errorf("same seed gave different state hashes: %q vs %q", stateLine(out1), stateLine(out2))
	}
}

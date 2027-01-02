package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// postM3 POSTs body to path and returns the status code.
func postM3(t *testing.T, srv *httptest.Server, path, body string) int {
	t.Helper()
	resp, err := http.Post(srv.URL+path, "application/x-www-form-urlencoded", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}

// TestM3PausePlaySpeedControls: the page's Pause/Play button and speed
// selector drive the server's own pace (PLAN contract: POST /api/pause,
// /api/play, /api/speed (1|4|16); GOAL.md L7). Pause freezes the world,
// play resumes it, 16x runs faster than 4x, and a speed outside 1|4|16 is
// refused. The raw-body encoding "16" is checked too — that is the first
// attempt checks/M3.sh makes.
func TestM3PausePlaySpeedControls(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	mu := &sync.Mutex{}
	stop := make(chan struct{})
	defer close(stop)
	ctrl := &paceCtrl{speed: 1}
	go stepWorldPaced(mu, newWorldBox(w), 100*time.Millisecond, stop, ctrl, nil)
	srv := httptest.NewServer(newHandlerLocked(w, mu, ctrl, "", nil))
	defer srv.Close()
	tick := func() int { return stateTick(t, srv.URL) }

	if code := postM3(t, srv, "/api/pause", ""); code != 200 {
		t.Fatalf("POST /api/pause: want 200, got %d", code)
	}
	a := tick()
	time.Sleep(250 * time.Millisecond)
	b := tick()
	if b != a {
		t.Fatalf("paused world kept ticking: %d -> %d", a, b)
	}
	if code := postM3(t, srv, "/api/play", ""); code != 200 {
		t.Fatalf("POST /api/play: want 200, got %d", code)
	}
	time.Sleep(250 * time.Millisecond)
	c := tick()
	if c <= b {
		t.Fatalf("play did not resume pacing: %d -> %d", b, c)
	}
	if code := postM3(t, srv, "/api/speed", "speed=4"); code != 200 {
		t.Fatalf("POST /api/speed speed=4: want 200, got %d", code)
	}
	d1 := tick()
	time.Sleep(300 * time.Millisecond)
	r4 := tick() - d1
	if code := postM3(t, srv, "/api/speed", "16"); code != 200 {
		t.Fatalf("POST /api/speed 16 (raw body): want 200, got %d", code)
	}
	e1 := tick()
	time.Sleep(300 * time.Millisecond)
	r16 := tick() - e1
	if r16 <= r4 {
		t.Fatalf("16x not faster than 4x: %d vs %d ticks in 300ms", r16, r4)
	}
	if code := postM3(t, srv, "/api/speed", "speed=8"); code != 400 {
		t.Fatalf("POST /api/speed speed=8: want 400, got %d", code)
	}
}

// TestM3PanelMarkupServed: the served page carries the M3 side panel —
// day/time display, Pause/Play button and a speed selector with 1x/4x/16x
// (GOAL.md L7). Expected values come from GOAL.md's panel list, not from
// the page's own output.
func TestM3PanelMarkupServed(t *testing.T) {
	w := sim.NewWorld(42)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/classic")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	s := string(body)
	for _, want := range []string{`id="clock"`, `id="pause"`, `id="speed"`,
		`value="1"`, `value="4"`, `value="16"`} {
		if !strings.Contains(s, want) {
			t.Errorf("served index.html must contain %q (GOAL.md L7 side panel)", want)
		}
	}
	// The map canvas is no longer hand-made markup: since M1a rung-1 second
	// half the page draws through the vendored PixiJS, which creates its own
	// canvas at runtime (GOAL.md Success 1).
	if strings.Contains(s, "<canvas") {
		t.Error("index.html must not carry a hand-made <canvas> (PixiJS creates it)")
	}
}

// TestM3PanelHeadless drives the real web/app.js through tools/oe-mapshot
// with a known state and the driver actions --click pause --select speed 16:
// the clock must show the one-based day and time, clicking Pause must POST
// /api/pause and flip the button, changing the speed must POST /api/speed
// with 16. LESSONS.md: greps cannot see the page working.
func TestM3PanelHeadless(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless panel drive needs it")
	}
	statePath := filepath.Join(t.TempDir(), "state.json")
	b, err := json.Marshal(map[string]any{
		"tick": 500, "day": 3, "time": "14:20",
		"tiles": make([]int, 4096), "bushes": []any{},
		"villagers": []any{}, "feed": []any{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, b, 0o644); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join("..", "..")
	cmd := exec.Command(node, filepath.Join(root, "tools", "oe-mapshot"),
		filepath.Join(root, "web", "app.js"), statePath,
		"--click", "pause", "--select", "speed", "16")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("oe-mapshot: %v\n%s", err, out)
	}
	var sum struct {
		Texts map[string]string `json:"texts"`
		Posts []struct {
			URL    string `json:"url"`
			Method string `json:"method"`
			Body   string `json:"body"`
		} `json:"posts"`
	}
	if err := json.Unmarshal(out, &sum); err != nil {
		t.Fatalf("bad oe-mapshot output %q: %v", out, err)
	}
	if c := sum.Texts["clock"]; !strings.Contains(c, "Day 4") || !strings.Contains(c, "14:20") {
		t.Errorf("clock must show the one-based day and time (GOAL.md L7): got %q", c)
	}
	if p := sum.Texts["pause"]; p != "Play" {
		t.Errorf("pause button after click: want %q, got %q", "Play", p)
	}
	var sawPause, sawSpeed bool
	for _, p := range sum.Posts {
		if p.URL == "/api/pause" && p.Method == "POST" {
			sawPause = true
		}
		if p.URL == "/api/speed" && strings.Contains(p.Body, "16") {
			sawSpeed = true
		}
	}
	if !sawPause {
		t.Errorf("clicking Pause must POST /api/pause; posts: %v", sum.Posts)
	}
	if !sawSpeed {
		t.Errorf("selecting speed 16 must POST /api/speed with 16; posts: %v", sum.Posts)
	}
}

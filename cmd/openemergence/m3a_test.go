package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// stateTick fetches /api/state and returns its tick.
func stateTick(t *testing.T, url string) int {
	t.Helper()
	resp, err := http.Get(url + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var st struct {
		Tick int `json:"tick"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		t.Fatal(err)
	}
	return st.Tick
}

// TestPacedHandlerAdvances: serve steps the world itself (GOAL.md L23: at 1×
// the page runs 2 ticks a second), so /api/state advances with no client
// action. The pace is 10ms here so the test stays fast; serve uses 500ms.
func TestPacedHandlerAdvances(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	mu := &sync.Mutex{}
	stop := make(chan struct{})
	defer close(stop)
	go stepWorld(mu, w, 10*time.Millisecond, stop)
	srv := httptest.NewServer(newHandlerLocked(w, mu, &paceCtrl{speed: 1}, "", nil))
	defer srv.Close()
	a := stateTick(t, srv.URL)
	time.Sleep(120 * time.Millisecond)
	b := stateTick(t, srv.URL)
	if b <= a {
		t.Fatalf("tick must advance with no client action: %d -> %d", a, b)
	}
}

// TestAppJSServedWithPoll: the page's script lives in web/app.js (served at
// /app.js), polls /api/state and draws on a canvas — the previous increment
// left the script inline and app.js missing, and this item's check requires
// the served file.
func TestAppJSServedWithPoll(t *testing.T) {
	w := sim.NewWorld(42)
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/app.js")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("GET /app.js: want 200, got %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	// M1a rung-1 second half: the renderer is the vendored PixiJS, so the
	// page draws through PIXI.Application — the canvas 2d getContext drawing
	// (and its pin) is gone (PLAN Rulings).
	for _, want := range []string{"api/state", "PIXI.Application"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("/app.js must contain %q", want)
		}
	}
	idx, err := http.Get(srv.URL + "/classic")
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Body.Close()
	ibody, _ := io.ReadAll(idx.Body)
	if !strings.Contains(string(ibody), `src="/app.js"`) {
		t.Error("index.html must load same-origin /app.js")
	}
}

// TestStepWorldStopsOnSignal: the pacing loop ends when stop is closed
// (SIGTERM/Ctrl+C proxy), so the world stops stepping.
func TestStepWorldStopsOnSignal(t *testing.T) {
	w := sim.NewWorld(2)
	w.SetBrain(llm.NewStub(2))
	mu := &sync.Mutex{}
	stop := make(chan struct{})
	go stepWorld(mu, w, 10*time.Millisecond, stop)
	deadline := time.Now().Add(2 * time.Second)
	for {
		mu.Lock()
		n := w.CurrentTick()
		mu.Unlock()
		if n > 0 || time.Now().After(deadline) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	close(stop)
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	a := w.CurrentTick()
	mu.Unlock()
	time.Sleep(60 * time.Millisecond)
	mu.Lock()
	b := w.CurrentTick()
	mu.Unlock()
	if a != b {
		t.Fatalf("world kept stepping after stop: %d -> %d", a, b)
	}
}

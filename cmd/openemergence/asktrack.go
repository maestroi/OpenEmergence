package main

// M5b (GOAL.md L10): "While a villager waits for the model, its panel says
// `thinking…`". The ask tracker records which villagers have a model request
// in flight; /api/state exposes it per villager and the page renders it. It
// carries its own mutex because the pacing goroutine writes from inside the
// (blocking) model call while HTTP handlers read — the world itself is not
// touched, so nothing races with it. Villagers are keyed by name (the ten
// spawn names are unique, sim's fixed list).
//
// M2a (GOAL "How a person uses it" + "The model panel is honest"): the
// tracker also carries the model panel's live numbers — whether a model URL
// is wired (`mode` model/stub), how many requests are open and waiting, and
// the average reply time — measured around every tracked ask.
//
// Note the boundary M5 landed: serve's asks run in the background (cmd's
// asyncBrain — GOAL.md "Model requests": the clock keeps running and
// /api/state is reachable mid-request); the tracker marks the in-flight asks
// this surface reports.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"openemergence/internal/sim"
)

// AIStats are the model panel's cumulative counts (persisted, world-free).
type AIStats struct {
	Requests   int `json:"requests"`
	Failed     int `json:"failed"`
	Prompt     int `json:"prompt_tokens"`
	Completion int `json:"completion_tokens"`
}

type askTracker struct {
	mu          sync.Mutex
	in          map[string]time.Time
	model       bool // true when serve has a model URL (the panel shows shares, not stub)
	replies     int
	totalMS     float64
	gateOpen    int  // requests open at the model (sent, waiting its reply)
	gateWaiting int  // requests waiting for a free slot (the llm client's gate)
	hasReporter bool // the HTTP client reports open/waiting/reply times (M4a)
	stats       AIStats
	today       AIStats
	day         int
	statsPath   string
}

func newAskTracker() *askTracker {
	return &askTracker{in: map[string]time.Time{}}
}

// setModel marks the tracker as wired to a model URL (serve sets it when the
// brain is the HTTP client): /api/state's model panel then reports mode
// "model" and the day's shares instead of `stub`.
func (t *askTracker) setModel() {
	t.mu.Lock()
	t.model = true
	t.mu.Unlock()
}

func (t *askTracker) isModel() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.model
}

func (t *askTracker) begin(name string) {
	t.mu.Lock()
	t.in[name] = time.Now()
	t.mu.Unlock()
}

func (t *askTracker) end(name string) {
	t.mu.Lock()
	// With an HTTP model client the reporter measures reply time from send
	// to reply (M4a); a synchronous brain without one measures the ask.
	if started, ok := t.in[name]; ok && !t.hasReporter {
		t.totalMS += float64(time.Since(started).Microseconds()) / 1000.0
		t.replies++
	}
	delete(t.in, name)
	t.mu.Unlock()
}

// persistedStats is the on-disk form: totals plus today's counts and the
// day they belong to, so a restart on the same day keeps today's counts.
type persistedStats struct {
	Stats AIStats `json:"stats"`
	Today AIStats `json:"today"`
	Day   int     `json:"day"`
}

// loadStats reads persisted totals from path (missing file = zeros). Files
// written before today's counts were persisted hold a bare AIStats.
func (t *askTracker) loadStats(path string) {
	t.statsPath = path
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var p persistedStats
	if err := json.Unmarshal(b, &p); err == nil && (p.Stats != (AIStats{}) || p.Today != (AIStats{}) || p.Day != 0) {
		t.stats, t.today, t.day = p.Stats, p.Today, p.Day
		return
	}
	_ = json.Unmarshal(b, &t.stats)
}

func (t *askTracker) persist() {
	if t.statsPath == "" {
		return
	}
	// Caller holds t.mu (Requested).
	p := persistedStats{Stats: t.stats, Today: t.today, Day: t.day}
	if b, err := json.Marshal(p); err == nil {
		_ = os.MkdirAll(filepath.Dir(t.statsPath), 0o755)
		_ = os.WriteFile(t.statsPath+".tmp", b, 0o644)
		_ = os.Rename(t.statsPath+".tmp", t.statsPath)
	}
}

// Requested implements llm.Reporter: one sent request and its token usage.
func (t *askTracker) Requested(failed bool, prompt, completion int) {
	t.mu.Lock()
	t.stats.Requests++
	t.today.Requests++
	if failed {
		t.stats.Failed++
		t.today.Failed++
	}
	t.stats.Prompt += prompt
	t.stats.Completion += completion
	t.today.Prompt += prompt
	t.today.Completion += completion
	t.persist()
	t.mu.Unlock()
}

// setDay resets today's counts when the village's day changes.
func (t *askTracker) setDay(day int) {
	t.mu.Lock()
	if day != t.day {
		t.day, t.today = day, AIStats{}
	}
	t.mu.Unlock()
}

func (t *askTracker) statsSnapshot() (AIStats, AIStats) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.stats, t.today
}

// useReporter marks that an HTTPClient attaches its live counts (M4a): the
// panel then reports open/waiting from the request gate and measures the
// reply time from send to reply.
func (t *askTracker) useReporter() {
	t.mu.Lock()
	t.hasReporter = true
	t.mu.Unlock()
}

// Waiting implements llm.Reporter (M4a, GOAL "The model panel is honest"):
// delta requests enter or leave the wait for a free slot.
func (t *askTracker) Waiting(delta int) {
	t.mu.Lock()
	t.gateWaiting += delta
	t.mu.Unlock()
}

// Open implements llm.Reporter: delta requests are sent to the model or
// their replies have been read.
func (t *askTracker) Open(delta int) {
	t.mu.Lock()
	t.gateOpen += delta
	t.mu.Unlock()
}

// Replied implements llm.Reporter: one request's reply time, measured from
// when the request was sent to when its reply was read.
func (t *askTracker) Replied(d time.Duration) {
	t.mu.Lock()
	t.totalMS += float64(d.Microseconds()) / 1000.0
	t.replies++
	t.mu.Unlock()
}

func (t *askTracker) waiting(name string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	_, ok := t.in[name]
	return ok
}

// snapshot reports the model panel's live numbers (M4a): requests open at
// the model, requests waiting for a free slot, and the average reply time
// in ms from send to reply. A synchronous brain with no HTTP gate reports
// its in-flight asks as open and nothing waiting.
func (t *askTracker) snapshot() (open, waiting int, avgReplyMS float64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.hasReporter {
		open, waiting = t.gateOpen, t.gateWaiting
	} else {
		open = len(t.in)
	}
	if t.replies > 0 {
		avgReplyMS = t.totalMS / float64(t.replies)
	}
	return
}

// trackedBrain wraps a Brain so every Decide marks its villager waiting
// while the request is in flight. serve wraps the HTTP client with it; the
// stub never waits, and headless run has no panel (GOAL.md L12: the run
// waits for each reply).
func trackedBrain(b sim.Brain, t *askTracker) sim.Brain {
	return trackingBrain{b, t}
}

type trackingBrain struct {
	sim.Brain
	t *askTracker
}

func (b trackingBrain) Decide(v sim.VillagerView) (sim.Decision, error) {
	b.t.begin(v.Name)
	defer b.t.end(v.Name)
	return b.Brain.Decide(v)
}

// ModelBacked forwards through the wrapper (M4b: the engine's model-first
// cadence must see the inner brain's mark).
func (b trackingBrain) ModelBacked() bool {
	mb, ok := b.Brain.(interface{ ModelBacked() bool })
	return ok && mb.ModelBacked()
}

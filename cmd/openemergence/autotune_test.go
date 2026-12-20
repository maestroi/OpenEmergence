package main

// TestAutoTune — M6b rung 2 (GOAL.md L40, the reference for every expected
// value): every 10 real seconds the game looks at the model requests —
// any request waited > 3 s for a slot, or more requests wait than there are
// slots (a 503 counts as "no free slot") → the day gets 25% longer, up to
// --day-max; none waited and fewer than half the slots busy → 25% shorter,
// down to --day-min. Against a server slower than the timeout the replies
// still come from the model — no fallback for slowness, only on a timeout or
// an invalid reply.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestAutoTune(t *testing.T) {
	const dayMin = 72 * time.Second
	const dayMax = 30 * time.Minute

	// One window each (GOAL.md L40), exact expected lengths.
	slow := llm.WaitWindow{MaxWait: 4 * time.Second, Waiting: 1, Open: 1, Slots: 8}
	calm := llm.WaitWindow{Waiting: 0, Open: 1, Slots: 8}
	if got := tuneDayLen(72*time.Second, dayMin, dayMax, slow); got != 90*time.Second {
		t.Errorf("slow window: tuneDayLen(72s) = %v, want 90s (+25%%)", got)
	}
	if got := tuneDayLen(90*time.Second, dayMin, dayMax, calm); got != 72*time.Second {
		t.Errorf("calm window: tuneDayLen(90s) = %v, want 72s (67.5s floored at --day-min)", got)
	}
	if got := tuneDayLen(112500*time.Millisecond, dayMin, dayMax, calm); got != 84375*time.Millisecond {
		t.Errorf("calm window: tuneDayLen(112.5s) = %v, want 84.375s (−25%%)", got)
	}
	// The ceiling and the floor hold over many windows.
	cur := 72 * time.Second
	for i := 0; i < 30; i++ {
		cur = tuneDayLen(cur, dayMin, dayMax, slow)
	}
	if cur != dayMax {
		t.Errorf("30 slow windows: day length %v, want capped at --day-max %v", cur, dayMax)
	}
	for i := 0; i < 30; i++ {
		cur = tuneDayLen(cur, dayMin, dayMax, calm)
	}
	if cur != dayMin {
		t.Errorf("30 calm windows: day length %v, want floored at --day-min %v", cur, dayMin)
	}
	// More requests waiting than slots lengthens even with no long wait.
	if got := tuneDayLen(72*time.Second, dayMin, dayMax, llm.WaitWindow{Waiting: 9, Open: 8, Slots: 8}); got != 90*time.Second {
		t.Errorf("waiting 9 > 8 slots: tuneDayLen(72s) = %v, want 90s", got)
	}
	// A 503 counts as "no free slot" for auto speed (GOAL "Model server").
	if got := tuneDayLen(72*time.Second, dayMin, dayMax, llm.WaitWindow{NoSlot: 1, Slots: 8}); got != 90*time.Second {
		t.Errorf("one 503: tuneDayLen(72s) = %v, want 90s", got)
	}
	// Exactly 3 s is not "> 3 s", and open == slots is not "fewer than
	// half busy": neither rule fires, the day stays.
	if got := tuneDayLen(72*time.Second, dayMin, dayMax, llm.WaitWindow{MaxWait: 3 * time.Second, Open: 8, Slots: 8}); got != 72*time.Second {
		t.Errorf("3s wait, all slots busy: tuneDayLen(72s) = %v, want unchanged 72s", got)
	}

	// The 10 s loop moves the auto paceCtrl (fast interval, bounded polling).
	// One slow window lengthens the day exactly once (72 → 90s), then a
	// neutral window (a ≤3s wait with all slots busy — neither rule) holds.
	ctrl := &paceCtrl{speed: 1, auto: true, dayLen: dayMin, dayMin: dayMin, dayMax: dayMax}
	neutral := llm.WaitWindow{MaxWait: time.Second, Open: 8, Slots: 8}
	fake := &fakeWaitObserver{w: slow}
	stop := make(chan struct{})
	defer close(stop)
	go autoTuneLoop(ctrl, fake, 20*time.Millisecond, stop)
	// The loop lengthens the day on the slow window (the exact 72→90 step is
	// pinned by the pure tuneDayLen legs above); poll >= 90 because further
	// slow windows may fire before the first sample under suite load.
	if !pollFor(t, 3*time.Second, func() bool { return ctrl.paceOf().DaySeconds >= 90 }) {
		t.Errorf("auto loop with a slow window: pace stayed %v, want lengthened past 90s", ctrl.paceOf())
	}
	// A neutral window never moves the pace — measured from wherever the
	// loop stands when the neutral window lands (the 20ms loop keeps
	// applying the slow window until the set takes effect, so the length
	// at that point is load-dependent, not 90 by contract).
	fake.set(neutral)
	time.Sleep(100 * time.Millisecond)
	held := ctrl.paceOf().DaySeconds
	time.Sleep(200 * time.Millisecond)
	if p := ctrl.paceOf(); p.DaySeconds != held {
		t.Errorf("neutral window moved the pace from %v to %v, want held", held, p)
	}
	fake.set(calm)
	if !pollFor(t, 3*time.Second, func() bool { return ctrl.paceOf().DaySeconds == 72 }) {
		t.Errorf("auto loop with a calm window: pace stayed %v, want back to 72s", ctrl.paceOf())
	}
	// Fixed mode is never tuned.
	fixed := &paceCtrl{speed: 1, fixedLen: 72 * time.Second, dayLen: 72 * time.Second}
	go autoTuneLoop(fixed, fake, 20*time.Millisecond, stop)
	time.Sleep(150 * time.Millisecond)
	if fixed.paceOf().DaySeconds != 72 {
		t.Errorf("fixed pace was tuned to %v, want unchanged 72s", fixed.paceOf())
	}

	// No fallback for slowness: a server slower than usual but inside the
	// timeout still answers every ask from the model (GOAL outcome 7), and
	// the client's window records the slot waits the tuner reads.
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		content, _ := json.Marshal(map[string]string{"action": "idle", "reason": "x"})
		env := map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": string(content)}}}}
		rw.Header().Set("Content-Type", "application/json")
		json.NewEncoder(rw).Encode(env)
	}))
	defer srv.Close()
	c := llm.NewHTTP(srv.URL+"/v1", "test")
	c.Parallel = 2
	c.Timeout = 5 * time.Second // slower than the 300ms replies, well inside
	tracker := newAskTracker()
	b := newAsyncBrain(c, tracker)
	for i := 0; i < 6; i++ {
		b.Decide(sim.VillagerView{Name: fmt.Sprintf("V%d", i)})
	}
	deadline := time.Now().Add(10 * time.Second)
	got := 0
	sources := []string{}
	for time.Now().Before(deadline) && got < 6 {
		for _, a := range b.Arrivals() {
			got++
			sources = append(sources, a.Decision.Source)
		}
		if got < 6 {
			time.Sleep(50 * time.Millisecond)
		}
	}
	if got < 6 {
		t.Fatalf("only %d of 6 asks landed", got)
	}
	for i, s := range sources {
		if s != "model" {
			t.Errorf("slow (300ms) reply %d came as %q, want model (no fallback for slowness)", i, s)
		}
	}
	w := c.TakeWindow()
	if w.MaxWait <= 0 {
		t.Errorf("6 asks on 2 slots: window max wait %v, want > 0 (requests waited for a slot)", w.MaxWait)
	}
	if w.Slots != 2 {
		t.Errorf("window slots = %d, want 2 (--llm-parallel gate)", w.Slots)
	}
	if w.NoSlot != 0 {
		t.Errorf("window 503s = %d, want 0", w.NoSlot)
	}
	// TakeWindow resets the window counters.
	w2 := c.TakeWindow()
	if w2.MaxWait != 0 || w2.NoSlot != 0 {
		t.Errorf("second window: maxWait %v 503s %d, want reset to 0", w2.MaxWait, w2.NoSlot)
	}
	_ = io.Discard
}

// fakeWaitObserver feeds the tuner a canned window (the llm client's
// TakeWindow shape, GOAL.md L40).
type fakeWaitObserver struct {
	mu sync.Mutex
	w  llm.WaitWindow
}

func (f *fakeWaitObserver) set(w llm.WaitWindow) {
	f.mu.Lock()
	f.w = w
	f.mu.Unlock()
}

func (f *fakeWaitObserver) TakeWindow() llm.WaitWindow {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.w
}

// pollFor waits up to d for cond, reporting whether it came true (bounded
// polling — never a wall-clock sampling that can flake, LESSONS M4c).
func pollFor(t *testing.T, d time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if cond() {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return cond()
}

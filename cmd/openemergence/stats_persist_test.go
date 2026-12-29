package main

import (
	"path/filepath"
	"sync"
	"testing"
	"time"

	"openemergence/internal/sim"
)

// "Today" must follow the world even when nobody polls /api/state: the
// pacing loop advances the tracker's day on every tick.
func TestTodayFollowsWorldWithoutPolling(t *testing.T) {
	w := sim.NewWorld(1)
	box := newWorldBox(w)
	tr := newAskTracker()
	tr.setModel()
	stop := make(chan struct{})
	defer close(stop)
	go stepWorldPaced(&sync.Mutex{}, box, time.Millisecond, stop, &paceCtrl{speed: 1}, tr)
	waitTicks := func(n int) {
		deadline := time.Now().Add(10 * time.Second)
		for time.Now().Before(deadline) && w.TickCount() < n {
			time.Sleep(5 * time.Millisecond)
		}
		if w.TickCount() < n {
			t.Fatalf("world only reached tick %d, want %d", w.TickCount(), n)
		}
	}
	waitTicks(1)
	tr.Requested(false, 1, 1) // day 0
	waitTicks(2 * sim.DayTicks)
	tr.Requested(false, 7, 3) // day 2, nobody polled in between
	_, today := tr.statsSnapshot()
	if today != (AIStats{1, 0, 7, 3}) {
		t.Fatalf("today %v, want only the request made on the current day", today)
	}
}

func TestAIStatsPersistAndToday(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ai-stats.json")
	tr := newAskTracker()
	tr.loadStats(path)
	tr.Requested(false, 10, 4)
	tr.Requested(true, 0, 0)
	tr.setDay(1)
	tr.Requested(false, 5, 2)
	total, today := tr.statsSnapshot()
	if total != (AIStats{3, 1, 15, 6}) || today != (AIStats{1, 0, 5, 2}) {
		t.Fatalf("total %v today %v", total, today)
	}
	tr2 := newAskTracker()
	tr2.loadStats(path)
	if got, _ := tr2.statsSnapshot(); got != total {
		t.Fatalf("reloaded %v, want %v", got, total)
	}
	// A restart on the same day keeps today's counts too.
	if _, today := tr2.statsSnapshot(); today != (AIStats{1, 0, 5, 2}) {
		t.Fatalf("reloaded today %v, want {1 0 5 2}", today)
	}
}

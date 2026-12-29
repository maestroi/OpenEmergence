package main

import (
	"path/filepath"
	"testing"
)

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

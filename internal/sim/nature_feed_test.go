package sim

import "testing"

// nature_feed_test.go — goal-8 M7 (GOAL "The feed tells … the first hen
// slaughtered in a hungry time"): the feed says the first hen slaughtered, and
// "first" is read from the world — the counter rides the save — so it is not
// told again after loading. The other three first lines (sapling, winter
// roots, henhouse) are organic and pinned by the cmd test.

// firstSlaughters counts the feed lines that tell of a slaughtered hen.
func firstSlaughters(t *testing.T, w *World) int {
	t.Helper()
	n := 0
	for _, e := range w.feed {
		if contains(e.Reason, "hen is slaughtered") {
			n++
		}
	}
	return n
}

func TestNatureFeedSlaughter(t *testing.T) {
	w := henWorld(t)
	// A finished henhouse with 2 hens; henDay reads only kind, done, hens and
	// eggs, so the house is added where it stands.
	w.buildings = append(w.buildings, Building{Kind: "henhouse", Done: true, Hens: 2})

	// --- the hungry day: one hen is slaughtered and the feed tells of it ---
	w.village.Food = 0
	w.henDay()
	if got := firstSlaughters(t, w); got != 1 {
		t.Fatalf("the first hungry day told %d slaughter lines, want 1", got)
	}
	if b := w.buildings[len(w.buildings)-1]; b.Hens != 1 {
		t.Fatalf("the hungry day left %d hens, want 1", b.Hens)
	}

	// --- the second hungry slaughter is not told as first again ---
	w.village.Food = 0
	w.henDay()
	if got := firstSlaughters(t, w); got != 1 {
		t.Fatalf("the second slaughter told %d slaughter lines, want 1", got)
	}

	// --- the counter rides the save: a loaded world tells of no first again ---
	doc := w.Snapshot()
	w2, err := LoadSave(doc)
	if err != nil {
		t.Fatalf("LoadSave: %v", err)
	}
	w2.village.Food = 0
	w2.henDay()
	if got := firstSlaughters(t, w2); got != 0 {
		t.Fatalf("the loaded world told %d slaughter lines, want 0", got)
	}
	if b := w2.buildings[len(w2.buildings)-1]; b.Hens != 0 {
		t.Fatalf("the loaded hungry day left %d hens, want 0", b.Hens)
	}
}

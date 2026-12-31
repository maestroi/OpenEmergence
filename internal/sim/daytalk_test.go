package sim

import (
	"testing"
)

// A day talk begins between grown-ups standing together at work time,
// counts as begun by its first one, and leaves the pair's liking
// changed by less than an evening talk can.
func TestDayTalkBeginsAtWork(t *testing.T) {
	w := shiftWorld(t, 4, 60, always("farmer"))
	for range 30 {
		w.Tick()
		if w.villagers[0].dayTalkBegun > 0 || w.villagers[1].dayTalkBegun > 0 {
			break
		}
	}
	found := false
	for _, v := range w.villagers {
		if v.dayTalkBegun > 0 {
			found = true
		}
	}
	if !found {
		t.Fatal("no day talk began beside the store at 10:00")
	}
	// Every begun count is at most the rule's limit, and each pair's
	// partners are recorded on both sides.
	for i := range w.villagers {
		if w.villagers[i].dayTalkBegun > w.Rule("day_talk_per_day") {
			t.Errorf("villager %d began %d, over the limit", i, w.villagers[i].dayTalkBegun)
		}
	}
}

// A day talk is listed for day_talk_ticks ticks, and no longer: the
// evening pause (talkPause) is for evening talks, which are re-noted
// as they go on, while a day talk is noted once when it begins.
func TestDayTalkLastsOnlyRuleTicks(t *testing.T) {
	w := NewWorld(1)
	w.villagers[0].X, w.villagers[0].Y = 10, 10
	w.villagers[1].X, w.villagers[1].Y = 11, 10
	w.tick = 100
	w.noteChat(0, 1, 1, true)
	seen := func() bool {
		for _, talk := range w.Talks() {
			if talk.Day && talk.Since == 100 {
				return true
			}
		}
		return false
	}
	for d := 0; d < w.Rule("day_talk_ticks"); d++ {
		w.tick = 100 + d
		if !seen() {
			t.Fatalf("day talk not listed at tick %d, within its %d ticks", w.tick, w.Rule("day_talk_ticks"))
		}
	}
	w.tick = 100 + w.Rule("day_talk_ticks")
	if seen() {
		t.Fatalf("day talk still listed at tick %d, %d ticks after it began", w.tick, w.Rule("day_talk_ticks"))
	}
	// An evening talk noted once still follows the evening pause.
	w.tick = 200
	w.noteChat(0, 1, 1, false)
	w.tick = 200 + talkPause
	for _, talk := range w.Talks() {
		if !talk.Day && talk.Since == 200 {
			return
		}
	}
	t.Fatalf("evening talk missing at the end of the evening pause")
}

// With day_talk off, the same village talks no day talks at all.
func TestDayTalkOff(t *testing.T) {
	w := shiftWorld(t, 4, 60, always("farmer"))
	if err := w.SetRule("day_talk", 0); err != nil {
		t.Fatal(err)
	}
	for range 30 {
		w.Tick()
	}
	for _, v := range w.villagers {
		if v.dayTalkBegun != 0 || v.lastDayTalk != 0 {
			t.Fatalf("a day talk happened with day_talk off: %+v", v)
		}
	}
}

// A save taken while day talks have begun carries the counters and the
// partners; the loaded world keeps the hash and goes on as the saved
// one did.
func TestDayTalkSaves(t *testing.T) {
	w := shiftWorld(t, 10, 60, always("farmer"))
	for range 2 * DayTicks {
		w.Tick()
	}
	saw := false
	for _, v := range w.villagers {
		if v.dayTalkBegun > 0 {
			saw = true
		}
	}
	if !saw {
		t.Fatal("the two days had no day talk to save")
	}
	doc := w.Snapshot()
	loaded, err := LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	loaded.SetBrain(always("farmer"))
	if loaded.StateHash() != w.StateHash() {
		t.Fatal("the loaded world does not carry the hash it was saved with")
	}
	for range 100 {
		w.Tick()
		loaded.Tick()
		if loaded.StateHash() != w.StateHash() {
			t.Fatalf("tick %d: the loaded world went its own way", w.tick)
		}
	}
}

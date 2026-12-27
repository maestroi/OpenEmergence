package sim_test

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestZZDebugWriting(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	for day := 0; day < 400; day++ {
		for range sim.DayTicks {
			w.Tick()
		}
		if day == 199 {
			for i, v := range w.Villagers() {
				if p, ok := w.Person(i); ok && !v.Dead {
					t.Logf("person %s canWrite=%v work=%v skills=%v", v.Name, v.CanWrite, p.Work, w.Skills(i))
				}
			}
		}
		if day%20 == 19 || day == 399 {
			cw, books := 0, 0
			var arch bool
			for _, v := range w.Villagers() {
				if !v.Dead && v.CanWrite {
					cw++
				}
			}
			for _, b := range w.Buildings() {
				if b.Kind == "archive" && b.Done {
					arch = true
					books = len(b.Books)
				}
			}
			t.Logf("day %d: canWrite %d archive %v books %d short-check survivors %d", day+1, cw, arch, books, w.Survivors())
		}
	}
	for _, e := range w.Feed() {
		if len(e.Reason) > 0 && (e.Action == "write" || e.Action == "read") {
			t.Logf("feed: %+v", e)
		}
	}
}

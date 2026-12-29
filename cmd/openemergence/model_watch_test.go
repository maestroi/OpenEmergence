package main

import (
	"sync"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestVillageWaitsForItsModel(t *testing.T) {
	var mu, amu sync.Mutex
	why := ""
	set := func(s string) { amu.Lock(); why = s; amu.Unlock() }
	away := func() string { amu.Lock(); defer amu.Unlock(); return why }
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	ctrl := &paceCtrl{speed: 1}
	panel := newBrainPanel(llm.NewStub(1), llm.NewHTTP("http://127.0.0.1:1/v1", "mine"), newAskTracker())
	stop := make(chan struct{})
	defer close(stop)
	// tickBase sets the pace from the day length: 144 ms a day is 1 ms a tick
	ctrl.fixedLen, ctrl.dayLen = 144*time.Millisecond, 144*time.Millisecond
	go stepWorldPaced(&mu, newWorldBox(w), time.Millisecond, stop, ctrl, nil)
	go watchModel(ctrl, panel, away, 5*time.Millisecond, stop)
	ticks := func() int { mu.Lock(); defer mu.Unlock(); return w.TickCount() }
	moves := func(want bool, when string) {
		t.Helper()
		for i := 0; i < 100; i++ { // up to 5 s to get there
			a := ticks()
			time.Sleep(50 * time.Millisecond)
			if (ticks() > a) == want {
				return
			}
		}
		t.Fatalf("%s: moving should be %v", when, want)
	}
	moves(true, "model there")
	set("its AI is offline")
	moves(false, "model gone")
	if p, _ := ctrl.current(); p {
		t.Fatal("waiting for the model may not press Pause")
	}
	set("")
	moves(true, "model back")
	set("another AI model is loaded")
	moves(false, "wrong model")
	panel.set("stub", "")
	moves(true, "switched to the stub")
	ctrl.setPaused(true)
	moves(false, "paused by a person")
	panel.set("model", "")
	set("")
	time.Sleep(50 * time.Millisecond)
	moves(false, "still paused when the model is back")
}

package main

// M6b rung 2 (GOAL.md L40, auto speed trades time for thinking): every 10
// real seconds the game looks at the model requests. If any request waited
// more than 3 seconds for a free slot, or more requests are waiting than the
// server has slots (a 503 counts as "no free slot"), the day gets 25% longer,
// up to --day-max; if no request waited and fewer than half the slots were
// busy, the day gets 25% shorter, down to --day-min. In auto a villager
// waiting for the model keeps its current action (asyncBrain's pending
// asks) — there is never a fallback for slowness, only on a timeout or an
// invalid reply (llm.HTTPClient).

import (
	"time"

	"openemergence/internal/llm"
)

const (
	autoTuneInterval = 10 * time.Second // the 10-real-seconds look (GOAL.md L40)
	autoSlowWait     = 3 * time.Second  // a slot wait longer than this is contention
)

// waitObserver is the model client's window stats (llm.HTTPClient's
// TakeWindow); the tuner reads one window per interval.
type waitObserver interface {
	TakeWindow() llm.WaitWindow
}

// tuneDayLen applies one auto-speed window to the 1× day length: a slow
// window (a wait over 3s, more waiting than slots, or any 503) lengthens the
// day 25% towards --day-max; a calm window (nothing waited and fewer than
// half the slots busy) shortens it 25% towards --day-min; anything else
// leaves the day alone.
func tuneDayLen(cur, dayMin, dayMax time.Duration, w llm.WaitWindow) time.Duration {
	slow := w.MaxWait > autoSlowWait || w.Waiting > w.Slots || w.NoSlot > 0
	calm := w.MaxWait == 0 && w.Waiting == 0 && w.NoSlot == 0 && w.Open*2 < w.Slots
	switch {
	case slow:
		d := cur + cur/4
		if d > dayMax {
			d = dayMax
		}
		return d
	case calm:
		d := cur - cur/4
		if d < dayMin {
			d = dayMin
		}
		return d
	}
	return cur
}

// autoTuneLoop retunes the auto day length every `every` from the model
// client's request window until stop closes (serve runs it with the real
// 10s interval; tests drive it with a fast one). Fixed mode is never tuned —
// the page's speed choice wins.
func autoTuneLoop(ctrl *paceCtrl, obs waitObserver, every time.Duration, stop <-chan struct{}) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			if ctrl == nil || !ctrl.isAuto() || obs == nil {
				continue
			}
			w := obs.TakeWindow()
			dayMin, dayMax := ctrl.autoBounds()
			ctrl.setAutoLen(tuneDayLen(ctrl.autoLen(), dayMin, dayMax, w))
		}
	}
}

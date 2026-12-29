package main

import (
	"log"
	"time"
)

const modelWatchEvery = 10 * time.Second

// watchModel holds the village still while its AI model is offline or another
// one is loaded, and lets it go on by itself when the model is back. It leaves
// Pause alone: a village somebody paused stays paused. Two misses in a row
// hold it, so one lost request does not. A village switched to the stub in the
// panel does not wait.
func watchModel(ctrl *paceCtrl, panel *brainPanel, away func() string, every time.Duration, stop <-chan struct{}) {
	t := time.NewTicker(every)
	defer t.Stop()
	misses := 0
	for {
		why := ""
		if panel.villageMode() == "model" {
			why = away()
		}
		if why == "" {
			misses = 0
		} else {
			misses++
		}
		if why == "" || misses >= 2 {
			if was := ctrl.hold(why); was != why {
				if why == "" {
					log.Print("the village goes on: its AI is back")
				} else {
					log.Printf("the village waits: %s", why)
				}
			}
		}
		select {
		case <-stop:
			return
		case <-t.C:
		}
	}
}

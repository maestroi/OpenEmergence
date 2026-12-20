package main

import (
	"fmt"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestZZOskar(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	oi := -1
	for i, v := range w.Villagers() {
		if v.Name == "Oskar" {
			oi = i
		}
	}
	for i := 1; i <= 310; i++ {
		w.Tick()
		if i >= 145 {
			v := w.Villagers()[oi]
			fmt.Printf("t%d tod=%d h=%d c=%d e=%d hp=%d act=%s Z=%t dead=%t\n",
				i, i%144, v.Hunger, v.Carry, v.Energy, v.Health, v.Action, v.Sleeping, v.Dead)
		}
		if v0 := w.Villagers()[oi]; v0.Dead {
			break
		}
	}
}

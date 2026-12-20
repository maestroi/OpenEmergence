package main

import (
	"fmt"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestZZSurvival(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	printed := map[string]bool{}
	for i := 1; i <= 10000; i++ {
		w.Tick()
		for _, v := range w.Villagers() {
			if v.Dead && !printed[v.Name] {
				printed[v.Name] = true
				fmt.Printf("DEATH %s at tick %d (day %d)\n", v.Name, i, i/sim.DayTicks)
			}
		}
		if i%144 == 0 {
			fmt.Printf("day %d: ", i/sim.DayTicks)
			for _, v := range w.Villagers() {
				if v.Dead {
					continue
				}
				z := ""
				if v.Sleeping {
					z = "Z"
				}
				fmt.Printf("%s(h=%d,c=%d,e=%d,hp=%d,%s%s) ", v.Name, v.Hunger, v.Carry, v.Energy, v.Health, v.Action, z)
			}
			fmt.Println()
		}
	}
}

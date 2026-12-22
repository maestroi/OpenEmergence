// Command m1map prints the seed-1 world geography as a 64×64 character map:
// water ~, field #, bush o (with berries) / - (empty), rock R, tree T,
// storehouse/buildings H/S/etc, and the villager start positions @.
// Usage: go run ./tools/m1map [seed]
package main

import (
	"fmt"
	"os"
	"strconv"

	"openemergence/internal/sim"
)

func main() {
	seed := int64(1)
	if len(os.Args) > 1 {
		seed, _ = strconv.ParseInt(os.Args[1], 10, 64)
	}
	w := sim.NewWorld(seed)
	m := make([]rune, 64*64)
	for i := range m {
		m[i] = '.'
	}
	for i, t := range w.Tiles() {
		switch t {
		case sim.Water:
			m[i] = '~'
		}
	}
	for _, f := range w.Field() {
		m[f.Y*64+f.X] = '#'
	}
	for _, b := range w.Bushes() {
		c := '-'
		if b.Berries > 0 {
			c = 'o'
		}
		m[b.Y*64+b.X] = c
	}
	for _, v := range w.Villagers() {
		if m[v.Y*64+v.X] == '.' {
			m[v.Y*64+v.X] = '@'
		}
	}
	for y := 0; y < 64; y++ {
		fmt.Println(string(m[y*64 : y*64+64]))
	}
}

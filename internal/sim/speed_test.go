package sim

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand"
	"sort"
	"testing"
)

// The quick hash must give what FNV-1a gives, or every saved hash would change.
func TestQuickHashIsFNV(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	ints := []int64{0, 1, 255, 256, -1, -2, 65535, math.MaxInt64, math.MinInt64}
	for i := 0; i < 1000; i++ {
		ints = append(ints, r.Int63n(300)-100, r.Int63())
	}
	want, got := fnv.New64a(), &quickHash{sum: fnvStart}
	plain := func(x int64) {
		var buf [8]byte
		for i := range buf {
			buf[i] = byte(x >> (8 * i))
		}
		want.Write(buf[:])
	}
	for _, x := range ints {
		plain(x)
		putInt(got, x)
		if want.Sum64() != got.Sum64() {
			t.Fatalf("after %d: %x, want %x", x, got.Sum64(), want.Sum64())
		}
	}
	for n := 0; n < 300; n += 37 {
		m := map[int]int{}
		for i := 0; i < n; i++ {
			m[r.Intn(16384)] = r.Intn(90)
		}
		var keys []int
		for k := range m {
			keys = append(keys, k)
		}
		sort.Ints(keys)
		plain(int64(len(keys)))
		for _, k := range keys {
			plain(int64(k))
			plain(int64(m[k]))
		}
		putResourceMap(got, m)
	}
	s := ShiftState{Do: "farmer", Why: "it is \"time\"", Last: "fisher", Slot: "again", Need: true, Goal: "meal", TX: 3, TY: 61, AskedAt: 1234, LastTalk: 99, Partner: 4, Parents: [2]int{1, 2}, LastKid: 17280}
	for _, s := range []ShiftState{{}, s} {
		fmt.Fprintf(want, "%+v", s)
		got.shift(&s)
	}
	fmt.Fprint(want, "end", 1, 2)
	fmt.Fprint(got, "end", 1, 2)
	if want.Sum64() != got.Sum64() {
		t.Fatalf("%x, want %x", got.Sum64(), want.Sum64())
	}
}

// A search among marked squares ends where the search that asks every square does.
func TestMarkedSquaresFindTheSame(t *testing.T) {
	for seed := int64(1); seed <= 3; seed++ {
		w := NewWorld(seed)
		w.SetRule("path_speed", 150)
		w.SetRule("crop_cost", 150) // nearest() and nearestField agree when crops slow nobody
		r := rand.New(rand.NewSource(seed))
		for i := range w.bushes {
			w.bushes[i].Berries = r.Intn(6)
		}
		for i := range w.field {
			w.field[i].Planted, w.field[i].Growth = r.Intn(2) == 0, r.Intn(2)*CropRipeTicks
		}
		w.field = append(w.field, FieldTile{X: w.field[0].X, Y: w.field[0].Y, Planted: true, Growth: CropRipeTicks}) // two plots can share a square: the first counts
		for i := range w.villagers {
			if i%2 == 0 { // somebody walks to a square beside a bush
				b := w.bushes[i%len(w.bushes)]
				w.villagers[i].path, w.villagers[i].shift.TX, w.villagers[i].shift.TY = [][2]int{{b.X + 1, b.Y}}, b.X+1, b.Y
			}
		}
		for i := range w.villagers {
			for least := 1; least <= 6; least++ {
				x, y, ok := w.find(i, func(t int) bool { return w.bushBeside(t, least) && !w.claimed(i, t%w.size, t/w.size) })
				if gx, gy, gok := w.findBush(i, least); gx != x || gy != y || gok != ok {
					t.Fatalf("seed %d, villager %d, bush with %d: %d,%d %v, want %d,%d %v", seed, i, least, gx, gy, gok, x, y, ok)
				}
			}
			v := &w.villagers[i]
			ripe := func(f FieldTile) bool { return f.Ripe() }
			x, y, ok := w.nearest(v.X, v.Y, func(x, y int) bool { fi := w.fieldAt(x, y); return fi >= 0 && ripe(w.field[fi]) })
			if gx, gy, gok := w.nearestFieldTileMatching(v.X, v.Y, ripe); gx != x || gy != y || gok != ok {
				t.Fatalf("seed %d, villager %d, field: %d,%d %v, want %d,%d %v", seed, i, gx, gy, gok, x, y, ok)
			}
			x, y, ok = w.find(i, func(t int) bool { return w.adjacentRock(t) >= 0 && !w.claimed(i, t%w.size, t/w.size) })
			if gx, gy, gok := w.findRock(i); gx != x || gy != y || gok != ok {
				t.Fatalf("seed %d, villager %d, rock: %d,%d %v, want %d,%d %v", seed, i, gx, gy, gok, x, y, ok)
			}
		}
	}
}

// bushBeside reports whether a bush with at least n berries is next to tile t.
func (w *World) bushBeside(t, n int) bool {
	for _, d := range dirs {
		x, y := t%w.size+d[0], t/w.size+d[1]
		if x < 0 || y < 0 || x >= w.size || y >= w.size {
			continue
		}
		if bi, ok := w.bushAt[y*w.size+x]; ok && w.bushes[bi].Berries >= n {
			return true
		}
	}
	return false
}

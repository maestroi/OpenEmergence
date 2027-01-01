package sim

// What makes a long run quick without changing it: searches that know their
// goals before they start, and a hash that takes a number in one step.

import (
	"hash"
	"math/bits"
	"slices"
	"strconv"
)

// marks is a set of squares that can be emptied at no cost.
type marks struct {
	at  []int32
	now int32
}

func (m *marks) clear(n int) {
	if len(m.at) != n {
		m.at, m.now = make([]int32, n), 0
	}
	m.now++
}

// findMarked is find for the squares that mark adds and nobody else walks to.
// It does not search when there are none: that was most of the work of a hungry
// village, one search over the whole map for each forager and tick.
func (w *World) findMarked(i int, mark func(add func(x, y int))) (int, int, bool) {
	w.goals.clear(len(w.tiles))
	v, land, any := &w.villagers[i], w.lands(), false
	mark(func(x, y int) {
		if x < 0 || y < 0 || x >= w.size || y >= w.size {
			return
		}
		if t := y*w.size + x; land[t] == land[v.Y*w.size+v.X] && w.goals.at[t] != w.goals.now && !w.claimed(i, x, y) {
			w.goals.at[t], any = w.goals.now, true
		}
	})
	if !any {
		return -1, -1, false
	}
	return w.find(i, func(t int) bool { return w.goals.at[t] == w.goals.now })
}

// lands numbers the pieces of land: nobody can walk from one to another. It looks
// once a tick whether the map is still the same. A finished bridge is not a change
// of the map: the way across counts from the next tree felled or grown, so a save
// carries the bridges the pieces were numbered with (landKnew).
func (w *World) lands() []int32 {
	if w.landAt == w.tick+1 || slices.Equal(w.landOf, w.tiles) {
		w.landAt = w.tick + 1
		return w.land
	}
	w.landAt = w.tick + 1
	w.landOf, w.land, w.landKnew = slices.Clone(w.tiles), make([]int32, len(w.tiles)), copyTileSet(w.bridgeTiles)
	n := int32(0)
	for t := range w.tiles {
		if w.tiles[t] != Grass || w.land[t] > 0 {
			continue
		}
		n++
		w.land[t] = n
		for todo := []int{t}; len(todo) > 0; {
			at := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			for _, d := range dirs {
				x, y := at%w.size+d[0], at/w.size+d[1]
				if w.passable(x, y) && w.land[y*w.size+x] == 0 {
					w.land[y*w.size+x] = n
					todo = append(todo, y*w.size+x)
				}
			}
		}
	}
	return w.land
}

// findBush is the nearest square beside a bush with at least that many berries,
// findRock the nearest one beside a rock with stone.
func (w *World) findBush(i, least int) (int, int, bool) {
	return w.findMarked(i, func(add func(x, y int)) {
		for _, b := range w.bushes {
			for _, d := range dirs {
				if b.Berries >= least {
					add(b.X+d[0], b.Y+d[1])
				}
			}
		}
	})
}

func (w *World) findRock(i int) (int, int, bool) {
	return w.findMarked(i, func(add func(x, y int)) {
		for t, stone := range w.rockAt {
			for _, d := range dirs {
				if stone > 0 {
					add(t%w.size+d[0], t/w.size+d[1])
				}
			}
		}
	})
}

// nearestField is the nearest field square that fits. Two farm plots can share
// a square; the first in the list counts, as in fieldAt.
func (w *World) nearestField(x0, y0 int, match func(FieldTile) bool) (int, int, bool) {
	w.goals.clear(len(w.tiles))
	any, yes, no := false, w.goals.now, -w.goals.now
	for _, f := range w.field {
		t := f.Y*w.size + f.X
		if w.goals.at[t] == yes || w.goals.at[t] == no {
			continue
		}
		if w.goals.at[t] = no; match(f) {
			w.goals.at[t], any = yes, true
		}
	}
	if !any {
		return -1, -1, false
	}
	w.fieldDest = true
	x, y, ok := w.nearestSquare(y0*w.size+x0, func(t int) bool { return w.goals.at[t] == yes })
	w.fieldDest = false
	return x, y, ok
}

// FNV-1a, 64 bits.
const (
	fnvStart = 14695981039346656037
	fnvPrime = 1099511628211
)

// What a byte and the zero bytes after it multiply the sum by: fnvPrime to the
// power of 7 and of 8.
const (
	fnvPrime7 = fnvPrime * fnvPrime * fnvPrime * fnvPrime * fnvPrime * fnvPrime * fnvPrime % (1 << 64)
	fnvPrime8 = fnvPrime7 * fnvPrime % (1 << 64)
)

// quickHash gives the sums of fnv.New64a.
type quickHash struct {
	hash.Hash64 // the methods nobody calls here
	sum         uint64
	seen        []uint64 // for note: which keys there are
	value       []int
	text        []byte
	shifts      []shiftText   // by villager
	inventors   []inventorSum // by villager (inventions.go)
	made        madeSum

	events []uint64 // by the number of the event (react.go)
}

// shiftText is what shiftOf last wrote for one villager.
type shiftText struct {
	of   ShiftState
	text []byte
}

func (h *quickHash) Sum64() uint64 { return h.sum }

func (h *quickHash) Write(p []byte) (int, error) {
	s := h.sum
	for _, b := range p {
		s = (s ^ uint64(b)) * fnvPrime
	}
	h.sum = s
	return len(p), nil
}

// str is Write for a string.
func (h *quickHash) str(text string) {
	s := h.sum
	for i := 0; i < len(text); i++ {
		s = (s ^ uint64(text[i])) * fnvPrime
	}
	h.sum = s
}

// int adds the eight bytes of x, the lowest first. Nearly every number of a
// village is small, and then six or seven of them are zero.
func (h *quickHash) int(x int64) {
	if uint64(x) < 256 {
		h.sum = (h.sum ^ uint64(x)) * fnvPrime8
		return
	}
	h.long(uint64(x))
}

func (h *quickHash) long(x uint64) {
	if x < 1<<16 {
		h.sum = ((h.sum^x&255)*fnvPrime ^ x>>8) * fnvPrime7
		return
	}
	s := h.sum
	for i := 0; i < 64; i += 8 {
		s = (s ^ uint64(byte(x>>i))) * fnvPrime
	}
	h.sum = s
}

// resources adds a map by square in the order of the squares.
func (h *quickHash) resources(m map[int]int) {
	h.int(int64(len(m)))
	for k, v := range m {
		h.note(k, v)
	}
	h.noted()
}

// note keeps a square and its number for noted.
func (h *quickHash) note(k, v int) {
	if k >= len(h.value) {
		h.value = append(h.value, make([]int, k+1-len(h.value))...)
		h.seen = append(h.seen, make([]uint64, k/64+1-len(h.seen))...)
	}
	h.value[k] = v
	h.seen[k/64] |= 1 << (k % 64)
}

// noted adds what note kept, in the order of the squares, and forgets it.
func (h *quickHash) noted() {
	for i, word := range h.seen {
		for ; word != 0; word &= word - 1 {
			k := i*64 + bits.TrailingZeros64(word)
			h.int(int64(k))
			h.int(int64(h.value[k]))
		}
		h.seen[i] = 0
	}
}

// shift adds what fmt writes for "%+v". The fields are written out because the
// hashes of old saves depend on them: a new field of a villager goes elsewhere.
func (h *quickHash) shift(s *ShiftState) {
	h.text = s.appendText(h.text[:0])
	h.Write(h.text)
}

// shiftOf is shift for villager i: its text is written again only when its
// state is another one.
func (h *quickHash) shiftOf(i int, s *ShiftState) {
	for i >= len(h.shifts) {
		h.shifts = append(h.shifts, shiftText{})
	}
	last := &h.shifts[i]
	if last.text == nil || last.of != *s {
		last.of, last.text = *s, s.appendText(last.text[:0])
	}
	h.Write(last.text)
}

func (s *ShiftState) appendText(b []byte) []byte {
	str := func(name, v string) { b = append(append(b, name...), v...) }
	num := func(name string, v int) { b = strconv.AppendInt(append(b, name...), int64(v), 10) }
	str("{Do:", s.Do)
	str(" Why:", s.Why)
	str(" Last:", s.Last)
	str(" Failed:", s.Failed)
	str(" Slot:", s.Slot)
	str(" Need:", strconv.FormatBool(s.Need))
	str(" Goal:", s.Goal)
	num(" TX:", s.TX)
	num(" TY:", s.TY)
	num(" AskedAt:", s.AskedAt)
	num(" LastTalk:", s.LastTalk)
	num(" Partner:", s.Partner)
	num(" Parents:[", s.Parents[0])
	num(" ", s.Parents[1])
	num("] LastKid:", s.LastKid)
	return append(b, '}')
}

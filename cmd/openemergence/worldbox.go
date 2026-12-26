package main

// worldBox is the swappable world handle (goal-5 M2c: the panel starts a new
// world or loads a save while serve runs). serve's world mutex guards get and
// set and every read through it; the nil-mu handlers (tests) are
// single-threaded. cmd owns the swap; sim owns the worlds.

import (
	"crypto/rand"
	"encoding/hex"

	"openemergence/internal/sim"
)

type worldBox struct {
	w         *sim.World
	rulesPath string // serve's --rules FILE: a new world from the panel starts with it too
}

func newWorldBox(w *sim.World) *worldBox {
	b := &worldBox{}
	b.set(w)
	return b
}

// get returns the current world; the caller holds the world mutex.
func (b *worldBox) get() *sim.World { return b.w }

// set swaps the world; the caller holds the world mutex.
// A village without a name of its own gets
// one, so that somebody who comes back sees that it was started again, also with
// the same seed.
func (b *worldBox) set(w *sim.World) {
	id := make([]byte, 8)
	rand.Read(id)
	w.NameVillage(hex.EncodeToString(id))
	b.w = w
}

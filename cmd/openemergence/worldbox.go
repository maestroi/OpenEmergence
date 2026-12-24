package main

// worldBox is the swappable world handle (goal-5 M2c: the panel starts a new
// world or loads a save while serve runs). serve's world mutex guards get and
// set and every read through it; the nil-mu handlers (tests) are
// single-threaded. cmd owns the swap; sim owns the worlds.

import "openemergence/internal/sim"

type worldBox struct {
	w         *sim.World
	rulesPath string // serve's --rules FILE: a new world from the panel starts with it too
}

func newWorldBox(w *sim.World) *worldBox { return &worldBox{w: w} }

// get returns the current world; the caller holds the world mutex.
func (b *worldBox) get() *sim.World { return b.w }

// set swaps the world; the caller holds the world mutex.
func (b *worldBox) set(w *sim.World) { b.w = w }

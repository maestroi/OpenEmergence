package sim

import (
	"os"
	"strconv"
)

// EconomyKnobs holds the free routing numbers of the village economy (NOTES
// 2026-12-22, M1 re-filed session: the free numbers of a behaviour live in
// one struct, defaults keep today's behaviour). GOAL-pinned constants (fish
// ticks, EatRelief, BushRegrowEvery, the birth gate's 2 food/villager) never
// live here. Env vars let a sweep rank shapes in parallel without rebuilding;
// the product runs the defaults.
type EconomyKnobs struct {
	// SustainMode gates multi-tick work below the subsistence line:
	// 0 surplus only (committed), 1 surplus OR no open site, 2 surplus OR
	// Food >= 12, 3 surplus OR (no open site AND Food >= 12), 4 always.
	SustainMode int
	// SustainFisher limits the below-surplus sustain to fisher work.
	SustainFisher bool
	// FishHold is the fish a fisher banks before a trip (committed: 2).
	FishHold int
	// BankHungerAt is the hunger under which a fisher starts a bank trip
	// (committed: 65).
	BankHungerAt int
	// SuppressEat sends a hungry fish-only carrier to the storehouse instead
	// of eating its catch in place (GOAL mandates neither in-place eating nor
	// the walk — NOTES 2026-12-22, twelfth session).
	SuppressEat bool
	// RoomFix lets a full-hold fisher deposit (the deposit check runs before
	// the carry-room check).
	RoomFix bool
	// AdjDeposit deposits the remaining fish at the storehouse even below the
	// hold (the bank walk eats on the way).
	AdjDeposit bool
	// TakeMatOnly hauls only what the open sites still need (no food ride).
	TakeMatOnly bool
	// HutChain opens the shore chain the M1 item names (GOAL L36/L37: a second
	// storehouse + a fishing hut the 4-tick fish scales): 0 off (committed),
	// 1 right after house-1, 2 after the third house.
	HutChain int
	// Shore places the chain's storehouse/hut on the legal tile closest to
	// water (the 12-tile placement rule binds; the shore commute does not).
	Shore int
}

func envInt(name string, d int) int {
	if s := os.Getenv(name); s != "" {
		if n, err := strconv.Atoi(s); err == nil {
			return n
		}
	}
	return d
}

func envBool(name string, d bool) bool {
	if s := os.Getenv(name); s != "" {
		return s == "1" || s == "true"
	}
	return d
}

// Economy is the knob set the engine and the stub read; the defaults are the
// committed behaviour (seed-1 4320 baseline `state: a8029c0ea6b8ce20`).
var Economy = EconomyKnobs{
	SustainMode:   envInt("OE_SUSTAIN", 0),
	SustainFisher: envBool("OE_SUSTF", false),
	FishHold:      envInt("OE_HOLD", 2),
	BankHungerAt:  envInt("OE_BANKH", 65),
	SuppressEat:   envBool("OE_SUPPRESS", false),
	RoomFix:       envBool("OE_ROOMFIX", false),
	AdjDeposit:    envBool("OE_ADJDEP", false),
	TakeMatOnly:   envBool("OE_TAKEMAT", false),
	HutChain:      envInt("OE_HUT", 0),
	Shore:         envInt("OE_SHORE", 0),
}

// SustainAllows reports whether a villager's multi-tick work advances this
// tick (M1e's ask-economy rework gate): above the subsistence line (GOAL's
// own birth number, 2 food per villager) always; below it, only under the
// Economy.SustainMode gate — mode 0 (committed) keeps the work latent there,
// the refiled MVP's banking shapes open it around the build chain.
func (w *World) SustainAllows(i int) bool {
	alive := 0
	for _, v := range w.villagers {
		if !v.Dead {
			alive++
		}
	}
	if alive >= 15 && w.village.Food+w.village.Fish > 2*alive {
		return true
	}
	if Economy.SustainFisher && w.villagers[i].Job != "fisher" {
		return false
	}
	switch Economy.SustainMode {
	case 1:
		return len(w.openSites()) == 0
	case 2:
		return w.village.Food >= 12
	case 3:
		return len(w.openSites()) == 0 && w.village.Food >= 12
	case 4:
		return true
	}
	return false
}

// SuppressRoutineEat reports whether the routine meal is suppressed for a
// hungry fish-only carrier under the health line (Economy.SuppressEat): the
// catch is banked, not eaten in place.
func (w *World) SuppressRoutineEat(i int) bool {
	v := &w.villagers[i]
	return Economy.SuppressEat && v.Carry == 0 && v.CarryFish > 0 && v.Hunger < HealthHungerAt
}

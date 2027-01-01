package main

import (
	"fmt"
	"math"
	"strconv"
	"time"
)

// Auto day length (M6a, GOAL.md L6): `--day D` sets how long a game day
// lasts in real time at 1× (default 72s = goal 1's 2 ticks a second);
// `--day auto` lets the game choose between --day-min and --day-max.
const (
	defaultDayLen = 72 * time.Second
	defaultDayMin = 72 * time.Second
	defaultDayMax = 30 * time.Minute
)

// parseDaySpec resolves the --day flag: "auto" lets the game choose the day
// length (rung 1: the stub runs at --day-min; M6b tunes it against the
// model's request waits), a positive duration sets it at 1×.
func parseDaySpec(spec string, dayMin time.Duration) (auto bool, d time.Duration, err error) {
	if spec == "auto" {
		return true, dayMin, nil
	}
	d, err = time.ParseDuration(spec)
	if err != nil || d <= 0 {
		return false, 0, fmt.Errorf("--day must be auto or a positive duration, got %q", spec)
	}
	return false, d, nil
}

// formatPace renders the panel's pace line (GOAL.md L6: `1 day = 4 min
// (auto)`); whole minutes read as "N min", anything else as "N s" (a
// fractional day like 4.5 s at 16× reads as "4.5 s").
func formatPace(daySeconds float64, auto bool) string {
	daySeconds = math.Round(daySeconds*10) / 10 // a tenth of a second is plenty
	s := "1 day = "
	if daySeconds >= 60 && math.Mod(daySeconds, 60) == 0 {
		s += fmt.Sprintf("%d min", int(daySeconds)/60)
	} else {
		s += strconv.FormatFloat(daySeconds, 'f', -1, 64) + " s"
	}
	if auto {
		s += " (auto)"
	}
	return s
}

// paceJSON is the panel's pace (M6a, GOAL.md L6 + checks/G3M6.sh contract):
// mode is "auto" while the game chooses the day length, else "fixed";
// day_seconds is the CURRENT day length at the chosen speed (the 1× day
// length divided by the speed multiplier — README: 1× = 2 ticks/s so 16×
// = 4.5 s per day at the 72 s default); text is the rendered line.
type paceJSON struct {
	Mode       string  `json:"mode"`
	DaySeconds float64 `json:"day_seconds"`
	Text       string  `json:"text"`
	Speed      int     `json:"speed,omitempty"` // 1, 4 or 16: which one is chosen
}

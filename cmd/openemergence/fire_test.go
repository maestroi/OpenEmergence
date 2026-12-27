package main

// goal-9 M9 (GOAL "How a person uses it": `run` prints a line for every
// fire, `--metrics` writes the same numbers): TestFireReport runs seed 1 for
// 200 days with disasters 3 and fire_chance 200, and checks the printed fire
// lines against the metrics `fires` records — in number and in every value —
// that every death with cause `fire` rides a record, and that with disasters
// 0 there is no fire line and no `fires` key.

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// mFire is one metrics `fires` record.
type mFire struct {
	Day      int      `json:"day"`
	Building string   `json:"building"`
	X        int      `json:"x"`
	Y        int      `json:"y"`
	Cause    string   `json:"cause"`
	Ticks    int      `json:"ticks"`
	Lost     []string `json:"lost"`
	Goods    int      `json:"goods"`
	Died     []string `json:"died"`
	Fought   int      `json:"fought"`
}

type mRow struct {
	Deaths []struct {
		Name  string `json:"name"`
		Cause string `json:"cause"`
	} `json:"deaths"`
	Fires []mFire `json:"fires"`
}

type mDoc struct {
	Days []mRow `json:"days"`
}

// printedFire is one `fire: ...` line the run printed, taken apart.
type printedFire struct {
	day   int
	build string
	x, y  int
	cause string
	ticks int
	lost  []string
	goods int
	died  []string
	still bool
}

var fireLineRe = regexp.MustCompile(`^fire: day (\d+), (\S+) at \((\d+), (\d+)\), (.*?), burned (\d+) ticks, (.*?), (died .+|nobody died)$`)

func atoi(t *testing.T, s string) int {
	t.Helper()
	n, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("%q is not a number", s)
	}
	return n
}

func parseFireLines(t *testing.T, out string) []printedFire {
	t.Helper()
	var lines []printedFire
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(line, "fire: ") {
			continue
		}
		m := fireLineRe.FindStringSubmatch(line)
		if m == nil {
			t.Fatalf("the fire line does not parse: %q", line)
		}
		p := printedFire{day: atoi(t, m[1]), build: m[2], x: atoi(t, m[3]), y: atoi(t, m[4]), cause: m[5], ticks: atoi(t, m[6])}
		lost := m[7]
		switch {
		case lost == "still burning":
			p.still = true
		case lost != "lost nothing":
			if !strings.HasPrefix(lost, "lost ") {
				t.Fatalf("the fire line's lost clause is %q", lost)
			}
			for _, part := range strings.Split(strings.TrimPrefix(lost, "lost "), " and ") {
				sp := strings.IndexByte(part, ' ')
				if sp < 0 {
					t.Fatalf("the fire line's lost part %q has no count", part)
				}
				if strings.HasSuffix(part, " goods") {
					p.goods = atoi(t, part[:sp])
				} else {
					p.lost = append(p.lost, strings.Split(part[sp+1:], ", ")...)
				}
			}
		}
		if m[8] != "nobody died" {
			p.died = strings.Split(strings.TrimPrefix(m[8], "died "), ", ")
		}
		lines = append(lines, p)
	}
	return lines
}

// dayOf maps a tick to the 0-based game day it stands on, the way the day
// rows do (a death at tick t rides the day with day*DT < t <= (day+1)*DT).
func dayOf(tick int) int { return (tick - 1) / sim.DayTicks }

func sameNames(a, b []string) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestFireReport(t *testing.T) {
	rules := `{"rules":[{"name":"disasters","value":3},{"name":"fire_chance","value":200}]}`
	out, metrics := runWith(t, "28800", rules) // 200 days
	var doc mDoc
	if err := json.Unmarshal([]byte(metrics), &doc); err != nil {
		t.Fatal(err)
	}
	var records []mFire
	for _, row := range doc.Days {
		records = append(records, row.Fires...)
	}
	if len(records) == 0 {
		t.Fatal("no fire in the metrics over 200 days with disasters 3 and fire_chance 200")
	}
	printed := parseFireLines(t, out)
	still := 0
	for _, p := range printed {
		if p.still {
			still++
		}
	}
	if still > 1 {
		t.Fatalf("%d fires still burning, want at most one", still)
	}
	if len(printed) != len(records)+still {
		t.Fatalf("%d printed fire lines, want %d records plus %d still burning", len(printed), len(records), still)
	}
	if still == 1 && !printed[len(printed)-1].still {
		t.Fatal("the fire still burning is not printed last")
	}
	used := make([]bool, len(records))
	for i, p := range printed {
		if p.still {
			continue // not in the metrics
		}
		found := false
		for j := range records {
			r := &records[j]
			if used[j] || r.Building != p.build || r.X != p.x || r.Y != p.y || r.Cause != p.cause ||
				r.Ticks != p.ticks || r.Goods != p.goods || !sameNames(r.Lost, p.lost) ||
				!sameNames(r.Died, p.died) {
				continue
			}
			// `day` is the one it began on, 0-based like the rows: the printed
			// day (1-based, the day it ended) is the start day's own or the one
			// after when the fire crossed a midnight — the start tick lies in
			// [day*DT+1, (day+1)*DT], so the end tick and the day lie in range.
			lo := dayOf(r.Day*sim.DayTicks+r.Ticks) + 1
			hi := dayOf((r.Day+1)*sim.DayTicks-1+r.Ticks) + 1
			if p.day < lo || p.day > hi {
				t.Fatalf("record %d: the printed day %d is outside [%d, %d]", j, p.day, lo, hi)
			}
			used[j] = true
			found = true
			break
		}
		if !found {
			t.Errorf("printed fire line %d (%s) matches no metrics record", i, lineAt(out, i))
		}
	}
	for j := range records {
		if !used[j] {
			t.Errorf("metrics record %d (day %d, %s at (%d, %d)) has no printed line", j, records[j].Day, records[j].Building, records[j].X, records[j].Y)
		}
	}
	// every death with cause `fire` in the metrics rides a record's died list.
	for _, row := range doc.Days {
		for _, d := range row.Deaths {
			if d.Cause != "fire" {
				continue
			}
			found := false
			for _, r := range records {
				for _, n := range r.Died {
					if n == d.Name {
						found = true
					}
				}
			}
			if !found {
				t.Errorf("the metrics say %s died by fire and no record names them", d.Name)
			}
		}
	}
	// with disasters 0: no fire line and no `fires` key.
	out0, metrics0 := runWith(t, "2880", `{"rules":[{"name":"disasters","value":0}]}`)
	for _, line := range strings.Split(out0, "\n") {
		if strings.HasPrefix(line, "fire: ") {
			t.Errorf("with disasters 0 the run printed %q", line)
		}
	}
	if strings.Contains(metrics0, `"fires"`) {
		t.Error("with disasters 0 the metrics carry a fires key")
	}
}

// lineAt returns the i-th line of out, for the failure message only.
func lineAt(out string, i int) string {
	lines := strings.Split(out, "\n")
	n := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "fire: ") {
			if n == i {
				return line
			}
			n++
		}
	}
	return "?"
}

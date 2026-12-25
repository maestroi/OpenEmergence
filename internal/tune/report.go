package tune

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

// table writes a Markdown table that can be read in a terminal as well.
func table(rows [][]string) string {
	var b strings.Builder
	wide := make([]int, len(rows[0]))
	for _, r := range rows {
		for i, c := range r {
			wide[i] = max(wide[i], utf8.RuneCountInString(c))
		}
	}
	for k, r := range rows {
		for i, c := range r {
			b.WriteString("| " + c + strings.Repeat(" ", wide[i]-utf8.RuneCountInString(c)+1))
		}
		b.WriteString("|\n")
		if k == 0 {
			for _, n := range wide {
				b.WriteString("|" + strings.Repeat("-", n+2))
			}
			b.WriteString("|\n")
		}
	}
	return b.String()
}

func num(v float64) string {
	if math.Abs(v) >= 100 || v == math.Round(v) {
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.1f", v)
}

func percent(v float64) string { return fmt.Sprintf("%.0f%%", 100*v) }

// Asks says in words what the target wants.
func (t *Target) Asks() string {
	what, count := t.Measure, addUp[t.Measure]
	if stage, ok := strings.CutPrefix(t.Measure, stageDay); ok {
		what = "the day it becomes a " + stage
	} else if t.At != "" {
		what += " on the " + t.At
	} else if t.From == t.To {
		what += fmt.Sprintf(" on day %d", t.From)
	} else if count {
		what += fmt.Sprintf(" from day %d to %d", t.From, t.To)
	} else {
		what += fmt.Sprintf(" on average from day %d to %d", t.From, t.To)
	}
	within := ""
	switch {
	case t.Min != nil && t.Max != nil:
		within = num(*t.Min) + " to " + num(*t.Max)
	case t.Min != nil:
		within = num(*t.Min) + " or more"
	default:
		within = num(*t.Max) + " or less"
	}
	if t.Spread {
		return "between villages, " + what + ": " + within + " apart"
	}
	return fmt.Sprintf("%s: %s, in %s of villages", what, within, percent(t.Villages))
}

// got is what the villages did, for a cell of a table.
func (v Verdict) got() string {
	if v.Target.Spread {
		return num(v.Value) + " apart"
	}
	return fmt.Sprintf("%d of %d", v.In, v.Of)
}

func (v Verdict) range90() string {
	if v.Target.Spread {
		return num(v.Lo) + " to " + num(v.Hi)
	}
	return fmt.Sprintf("%.0f to %s", 100*v.Lo, percent(v.Hi))
}

func (v Verdict) typical() string {
	if v.Typical == out {
		return "none"
	}
	if days := v.Target.Measure; strings.HasPrefix(days, stageDay) && v.Target.never == v.Typical {
		return "never"
	}
	return num(v.Typical)
}

// word is the verdict with the doubt that so few villages leave.
func (v Verdict) word() string {
	switch {
	case v.Met && v.Sure >= 0.9:
		return "met"
	case v.Met:
		return "met, not sure"
	case v.Sure <= 0.1:
		return "missed"
	}
	return "missed, not sure"
}

// Text is the table of all targets.
func (r Result) Text() string {
	rows := [][]string{{"target", "asks", "weight", "map", "got", "middle village", "with all villages", "verdict", "chance it is met"}}
	last := ""
	for _, v := range r.Verdicts {
		row := []string{v.Target.Name, v.Target.Asks(), num(v.Target.Weight)}
		if v.Target.Name == last {
			row = []string{"", "", ""}
		}
		last = v.Target.Name
		rows = append(rows, append(row, fmt.Sprint(v.Map), v.got(), v.typical(), v.range90(), v.word(), percent(v.Sure)))
	}
	return table(rows)
}

// Furthest are the n villages that are furthest off, each with what is wrong.
func (ts *Targets) Furthest(villages []Village, runs []Run, n int) (lines []string) {
	type row struct {
		off  float64
		text string
	}
	var rows []row
	for i, r := range runs {
		x := row{}
		var wrong []string
		if r.Lived < 1-1e-9 {
			wrong = append(wrong, fmt.Sprintf("died out on day %.0f", r.Lived*float64(ts.Days)))
		}
		for k := range ts.Targets {
			t := &ts.Targets[k]
			if near := t.near(r.Values[k]); !t.Spread && near < 1 {
				x.off += t.Weight * (1 - near)
				if v := (Verdict{Target: t, Typical: r.Values[k]}); r.Values[k] != out {
					wrong = append(wrong, t.Name+" "+v.typical())
				}
			}
		}
		if x.off > 0 {
			x.text = villages[i].String() + ": " + strings.Join(wrong, ", ")
			rows = append(rows, x)
		}
	}
	slices.SortStableFunc(rows, func(a, b row) int { return cmp.Compare(b.off, a.off) })
	for _, r := range rows[:min(n, len(rows))] {
		lines = append(lines, r.text)
	}
	return lines
}

// EffectsText is the table of what every rule does. A cell has the middle
// village and the share within the range, or how far apart villages are, for the
// lower and the higher number.
func EffectsText(ts *Targets, es []Effect) string {
	head := []string{"rule", "today", "tried"}
	var nothing []string
	rows := [][]string{nil}
	for _, e := range es {
		if len(e.Moves) == 0 {
			continue
		}
		if rows[0] == nil {
			for _, v := range e.Moves[0].Result.Verdicts {
				name := v.Target.Name
				if len(ts.Maps) > 1 {
					name += fmt.Sprintf(" (%d)", v.Map)
				}
				head = append(head, name)
			}
			rows[0] = head
		}
		if e.Weight == 0 {
			nothing = append(nothing, e.Rule.Name)
			continue
		}
		var tried []string
		for _, m := range e.Moves {
			tried = append(tried, fmt.Sprint(m.Value))
		}
		row := []string{e.Rule.Name, fmt.Sprint(e.Rule.Value), strings.Join(tried, " / ")}
		for q := range e.Moves[0].Result.Verdicts {
			var cell []string
			clear := false
			for _, m := range e.Moves {
				v := m.Result.Verdicts[q]
				text := "="
				if m.Clear[q] {
					clear = true
					if text = v.typical() + " (" + percent(v.Value) + ")"; v.Target.Spread {
						text = num(v.Value)
					}
				}
				cell = append(cell, text)
			}
			if !clear {
				cell = nil
			}
			row = append(row, strings.Join(cell, " / "))
		}
		rows = append(rows, row)
	}
	text := ""
	if len(rows) > 1 {
		text = table(rows) + "\n`=` is no clear difference from today, an empty cell none for either number.\n"
	}
	if len(nothing) > 0 {
		text += "\nNothing clear: " + strings.Join(nothing, ", ") + ".\n"
	}
	return text
}

package tune

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"openemergence/internal/sim"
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
	var nothing, idle []string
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
		if e.Idle {
			idle = append(idle, e.Rule.Name)
			continue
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
	if len(idle) > 0 {
		text += "\nThese do nothing at all, every village ended in the very same state: " + strings.Join(idle, ", ") + ".\n"
	}
	return text
}

// Report is what Tune found.
type Report struct {
	*Lab
	Plan    Plan
	Done    bool    // false: it was stopped, and Setting is the best until then
	Setting Setting // the result, by what is not as today
	Runs    int     // villages played for it, without the final check

	TunedBefore, TunedAfter Result // on the villages it was tuned on
	Villages                []Village
	Before, After           Result   // on the final ones
	Without                 []Result // for each change, in order: the result without it
	Shaken                  []Shaken
	Unshaken                Result // the result on the villages of Without and Shaken
	Some, Few               int    // how many of the tuning villages those are, and those of Effects
	Missed                  []Missed
	Effects                 []Effect
}

// Holds reports whether the score on the final villages is at most 10% below
// that on the villages it was tuned on.
func (r *Report) Holds() bool { return r.After.Score >= 0.9*r.TunedAfter.Score }

// Better reports whether the final villages do better than with today's rules.
func (r *Report) Better() bool { return r.After.Score > r.Before.Score+0.01 }

func (r *Report) changes() string {
	rows := [][]string{{"rule", "today", "proposed", "without this change", "what it does"}}
	for i, name := range names(r.Setting) {
		rule := r.rule(name)
		row := []string{name, fmt.Sprint(rule.Value), fmt.Sprintf("%d %s", r.Setting[name], rule.Unit), "", ""}
		if i < len(r.Without) {
			w := r.Without[i]
			row[3] = fmt.Sprintf("score %.2f, not %.2f", w.Score, r.Unshaken.Score)
			var why []string
			for q, v := range w.Verdicts {
				if now := r.Unshaken.Verdicts[q]; now.Score > v.Score+0.02 {
					why = append(why, fmt.Sprintf("%s: %s, without it %s", r.on(now), now.got(), v.got()))
				}
			}
			if row[4] = strings.Join(why, "; "); len(why) == 0 {
				row[4] = "makes targets safer that are met without it too"
			}
		}
		rows = append(rows, row)
	}
	return table(rows)
}

// on names a target, with the map if there are more.
func (r *Report) on(v Verdict) string {
	if len(r.Targets.Maps) > 1 {
		return fmt.Sprintf("%s (map %d)", v.Target.Name, v.Map)
	}
	return v.Target.Name
}

// worse are the lines about what the final villages do less well than with
// today's rules, also where the target is met all the same.
func (r *Report) worse() (lines []string) {
	for q, now := range r.After.Verdicts {
		old := r.Before.Verdicts[q]
		if now.Score >= old.Score && (now.Target.Spread || now.In >= old.In) {
			continue
		}
		line := fmt.Sprintf("%s: %s, was %s", r.on(now), now.got(), old.got())
		if now.Met {
			line += ", still met"
		} else if old.Met {
			line += ", **no longer met**"
		}
		if _, clear := now.moved(old); !clear {
			line += " (this can be chance)"
		}
		lines = append(lines, line)
	}
	return lines
}

func (r *Report) headline() string {
	switch {
	case !r.Done:
		return fmt.Sprintf("**Not finished**: stopped after %d of %d runs, before the final check. The same command goes on from here. The best until now, not checked on other villages: %v.", r.Spent, r.Plan.Runs, r.Setting)
	case len(r.Setting) == 0 && r.After.Met():
		return fmt.Sprintf("**Nothing to change.** Today's rules meet every target on %d new villages.", len(r.Villages))
	case len(r.Setting) == 0:
		return fmt.Sprintf("**Nothing to change.** No other numbers do clearly better than today's, which score %.2f of 1 on %d new villages.", r.After.Score, len(r.Villages))
	case !r.Better():
		return fmt.Sprintf("**Keep today's rules.** What looked better in the search does not do better on %d new villages: score %.2f, today %.2f.", len(r.Villages), r.After.Score, r.Before.Score)
	}
	text := fmt.Sprintf("**Better**: score %.2f of 1 on %d villages that were never used before, today's rules %.2f. Changes: %v.", r.After.Score, len(r.Villages), r.Before.Score, r.Setting)
	if r.After.Met() {
		text += " Every target is met."
	}
	return text
}

// Text is the report in Markdown.
func (r *Report) Text() string {
	var b strings.Builder
	p := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	p("# Tuning report\n\n%s", r.headline())
	if !r.Done {
		return b.String()
	}
	if len(r.Setting) > 0 {
		p("\n## What changed, and why\n\n%s", r.changes())
		p("Both columns on the right are about %d of the villages it was tuned on.", r.Some)
	}
	p("\n## Before and after, on the final villages\n")
	rows := [][]string{{"target", "asks", "map", "today", "proposed", "verdict", "chance it is met"}}
	for q, v := range r.After.Verdicts {
		old := r.Before.Verdicts[q]
		rows = append(rows, []string{v.Target.Name, v.Target.Asks(), fmt.Sprint(v.Map), old.got() + ", middle " + old.typical(), v.got() + ", middle " + v.typical(), v.word(), percent(v.Sure)})
	}
	p("%s", table(rows))
	p("The chance is the one that it is met by all villages there are, seen these %d a map. Not sure means it takes more villages to tell.", len(r.Plan.Final))

	p("\n## What got worse\n")
	if worse := r.worse(); len(r.Setting) == 0 {
		p("Nothing changed.")
	} else if len(worse) == 0 {
		p("No target.")
	} else {
		for _, line := range worse {
			p("- %s", line)
		}
	}

	p("\n## Targets that are not met, and why\n")
	if len(r.Missed) == 0 {
		p("None: the villages it was tuned on meet every target.")
	}
	for _, m := range r.Missed {
		var how []string
		for _, v := range m.Result.Verdicts {
			if v.Target.Name == m.Target.Name {
				how = append(how, fmt.Sprintf("%s, middle %s (map %d)", v.got(), v.typical(), v.Map))
			}
		}
		if m.Found {
			if len(m.Costs) > 0 {
				p("- **%s** is in conflict with the others. `%v` meets it (%s), but then this is missed: %s.", m.Target.Name, m.Nearest, strings.Join(how, "; "), strings.Join(m.Costs, ", "))
			} else {
				p("- **%s** is met by `%v` (%s), which misses nothing else and scores %.2f where the result has %.2f. It wasn't chosen because it is less sure, changes more, or does badly when a number moves by 20%%. Worth a look by a person.",
					m.Target.Name, m.Nearest, strings.Join(how, "; "), m.Result.Score, r.TunedAfter.Score)
			}
		} else if !m.Settled {
			p("- **%s** (%s) is not met, and the search was too short to say whether it can be. Of %d settings tried `%v` comes nearest: %s. More `--runs` will tell.",
				m.Target.Name, m.Target.Asks(), m.Tried, m.Nearest, strings.Join(how, "; "))
		} else {
			p("- **%s** (%s) is out of reach. None of the %d settings tried meets it, also when nothing else counts. The nearest is `%v`: %s. Numbers alone don't do it: the game misses a feature for this, or the target asks too much. It was left out of the search, so nothing was bent for it.",
				m.Target.Name, m.Target.Asks(), m.Tried, m.Nearest, strings.Join(how, "; "))
		}
	}

	for q, v := range r.After.Verdicts {
		if !v.Met && r.TunedAfter.Verdicts[q].Met {
			p("- **%s** is met on the villages it was tuned on, but not on the final ones.", r.on(v))
		}
	}

	p("\n## Does it hold?\n")
	holds := "It holds: at most 10% less."
	if !r.Holds() {
		holds = "**It does not hold**: more than 10% less. These numbers fit the villages they were tuned on."
	}
	p("Score %.2f on the villages it was tuned on, %.2f on the final ones. %s", r.TunedAfter.Score, r.After.Score, holds)
	if len(r.Shaken) > 0 {
		p("\nEach new number 20%% lower and higher, on the same %d villages, where the result itself scores %.2f:\n", r.Some, r.Unshaken.Score)
		rows = [][]string{{"with", "score", "targets missed"}}
		for _, x := range r.Shaken {
			var missed []string
			for _, v := range x.Result.Verdicts {
				if !v.Met {
					missed = append(missed, r.on(v))
				}
			}
			rows = append(rows, []string{fmt.Sprintf("%s %d", x.Rule, x.Value), fmt.Sprintf("%.2f", x.Result.Score), strings.Join(missed, ", ")})
		}
		p("%s", table(rows))
	} else if len(r.Setting) > 0 {
		p("\nHow it does with each number moved by 20%% was not tried: too few runs.")
	}

	p("\n## Which rules matter\n\nEach rule alone, moved halfway to the lower and the upper end of its range (as doublings go), on %d villages.\n\n%s", r.Few, EffectsText(r.Targets, r.Effects))

	p("\n## How it was done\n")
	p("- Tuned on seeds %s, checked on seeds %s, %d days each, maps %s.", spans(r.Plan.Seeds), spans(r.Plan.Final), r.Targets.Days, strings.Trim(fmt.Sprint(r.Targets.Maps), "[]"))
	p("- %d of at most %d runs for tuning, search seed %d.", r.Runs, r.Plan.Runs, r.Plan.Seed)
	var held []string
	for _, rule := range r.Rules {
		if !slices.ContainsFunc(r.movable(), func(m sim.Rule) bool { return m.Name == rule.Name }) {
			held = append(held, rule.Name)
		}
	}
	if len(held) > 0 {
		p("- Not moved, because they are switches or the targets file holds them: %s.", strings.Join(held, ", "))
	}
	for text := b.String(); ; {
		one := strings.ReplaceAll(text, "\n\n\n", "\n\n")
		if one == text {
			return text
		}
		text = one
	}
}

// spans writes seeds short: 1-20, 31.
func spans(seeds []int64) string {
	sorted, text := slices.Clone(seeds), ""
	slices.Sort(sorted)
	for i := 0; i < len(sorted); {
		k := i
		for k+1 < len(sorted) && sorted[k+1] == sorted[k]+1 {
			k++
		}
		if text += fmt.Sprintf(", %d", sorted[i]); k > i {
			text += fmt.Sprintf("-%d", sorted[k])
		}
		i = k + 1
	}
	return strings.TrimPrefix(text, ", ")
}

package sim_test

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// The proof for the rule `years`, written down before the first line of the
// rule and before any tuning. The built-in brain plays, on maps of 64 and of
// 128, and every point has to hold on each of the two sizes. Numbers are tuned
// on seeds 1-20 only; seeds 801-820 are run once at the end and reported
// whatever they say. "Nearly all" is 16 of 20, "most" 14 of 20.
//
//  0. years 0: the same state hash as before the change, seeds 1-20, day 30
//     and day 120.
//  1. Seasons are real: in winter no crop and no bush gains anything and a
//     fish takes longer; in spring they go on. The same seed gives the same.
//  2. The village prepares: nearly all have more days of food in store on the
//     first day of the first winter than on the first day of that autumn, and
//     less at the end of the winter than at its start.
//  3. The first winter: nearly all have at least 20 people on day 45.
//  4. The next generation takes over: on day 200, in most villages no founder
//     is alive and at least 20 people born there are.
//  5. It can go wrong: with winter_days 20 nearly all have fewer people on
//     day 60 than with the default, and every death has its cause.
//  6. Nobody is left behind, checked every day of every run: nobody loses a
//     home by a death, a home without people is free, an orphan has a home
//     when there is room and grows up, and no house is begun while the empty
//     ones are enough.
//  7. It keeps running: of 1,000 days the last 100 take at most twice as long
//     as days 200 to 300, and the save of day 1,000 is at most twice the size
//     of that of day 300. Seeds 1 and 2.
//  8. Old villages stay as they are: a save from before the rule plays on
//     with the same hashes, also with rules/thriving.json. With the rule
//     switched on, everybody gets an age from the seed, and in no ten days
//     does more than a third die of it.
//  9. The outcomes of before hold: the replay is exact, and a villager with a
//     model is asked at most 10 times a day.
//  10. Over 400 days most villages neither die out nor sit at the limit: alive
//     on day 400, and at 60 people on fewer than half of the days after 100.
//  11. When a village dies out, the report says why in a line or two, and it is
//     right: it agrees with the deaths and births that were counted apart.
//  12. No number does all the work: each important new number 20% up and 20%
//     down keeps points 3, 4 and 10.
//  13. Saved in winter, just before a death and just after an inheritance, and
//     loaded, a village has the hashes of one that was never saved.

// The state hashes of the base (21e6da4), its own rules, seeds 1-20.
var beforeYears = map[int]struct{ day30, day120 [20]uint64 }{
	64: {
		day30: [20]uint64{
			0xf97dfd43c6088278, 0x63ec539be54cef6a, 0x7d30b6f2e5e5913c, 0xcf3bf19628e944d8,
			0xce05b988df40f8cd, 0xdfd44f23d775540f, 0xa49468d03846f8e4, 0xb8aedeb50ed9fed0,
			0x9df2a16edc3c24a5, 0xca5702c6b566ecf9, 0x49d12c2874b30369, 0x9aec601c7c99b839,
			0x2cf2672c1807c524, 0x38a067ef9fc590af, 0xf1f032a167357012, 0x70bbff45f2ed24ae,
			0x95cb7c00cd633693, 0xbb9129e97b14a9d3, 0x7e8751ea4ce36c66, 0x62f298fb0767cfa7,
		},
		day120: [20]uint64{
			0x2113efbd6c59bba6, 0x6de0d9b214156245, 0x77288a8cc64ee618, 0x717ef5ee3dbc2e42,
			0x9f5f1af4ec1d258a, 0xe317f35c552ffec2, 0x49f378a9b5f66e1c, 0xd8d2ec1706227fde,
			0xac6d0c36e77c0209, 0x205de6a653f37f93, 0xd7c813615473c3f7, 0xba307e352fa59e3f,
			0xe4f45052c4f7113b, 0x0b94f1e7cbcc7bc7, 0x8ef2d88d71c2f81b, 0x5bdfdec4c4370e14,
			0xdc690f022150ee46, 0x03efbbcaa0be5ed2, 0x6890deaf7e07470e, 0x8fd8038a464e18cf,
		},
	},
	128: {
		day30: [20]uint64{
			0x784cf9a84e6e2b63, 0xb22d4edb1afc7018, 0x8d01c5b89a1bfec3, 0x11f3121b4221befa,
			0x38b7c18756fa2ed5, 0xbd65b2bc81c950cf, 0xbf7d7ef29ca96ac8, 0x6208b5657aeed063,
			0x720a6c8068be2841, 0x60ccb7d2d53f9bc3, 0x425aba1cf808557e, 0x27f8320d45ce4703,
			0x4c6ee63fdb90a39f, 0xd071e76ff1190d8f, 0xed9d8f7909477841, 0x1d729e998f410d1d,
			0x4c8acd471d63997e, 0x3e38632a7862286a, 0xf4b2bec33699ec85, 0x8c5a887e147a5115,
		},
		day120: [20]uint64{
			0x46c6c1367d3bc8e5, 0x833c0e7cd2f1762f, 0x67f12573b26b8659, 0xf2f6e4555641f5fc,
			0xec28b2e36cf5eff1, 0xdfc78477a0f909c3, 0x62a2e8c684117209, 0x33c3f13eb30d3771,
			0x0669574cab690467, 0xd577d08ecfba0fe4, 0x57ebaf2e920c3e23, 0xb563dfe68212b37d,
			0xcbcedd1532c77a6f, 0xaa13ea79cb443ba7, 0x7401d97c0c39b0a1, 0x0e1a398cbd53d32a,
			0x77407f4e20fe99b0, 0x0b45770f6b119087, 0xa5f24989738cfc9b, 0xe87695d095545ec7,
		},
	},
}

// Point 0. YEARS_PROOF=1-20 also plays the maps of 128 and the 120 days.
func TestYearsOffIsTheOldGame(t *testing.T) {
	all := os.Getenv("YEARS_PROOF") != ""
	for size, want := range beforeYears {
		for i := range want.day30 {
			t.Run(fmt.Sprintf("%d-seed%d", size, i+1), func(t *testing.T) {
				if size != 64 && !all {
					t.Skip("YEARS_PROOF=1-20 runs it")
				}
				t.Parallel()
				w := sized(int64(i+1), size, 1)
				if err := w.SetRule("years", 0); err != nil {
					t.Fatal(err)
				}
				w.SetRule("tidy", 0)       // the proof hashes are the ones from before it
				w.SetRule("writing", 0)    // and from before writing
				w.SetRule("land", 0)       // and from before land
				w.SetRule("care", 0)       // and long lives
				w.SetRule("real_names", 0) // and old seed names
				w.SetRule("go_home", 0)    // and from before go_home
				w.SetRule("life_days", 120)
				w.SetRule("child_days", 12)
				if ticks(w, month); w.StateHash() != want.day30[i] {
					t.Fatalf("state %016x after 30 days, was %016x", w.StateHash(), want.day30[i])
				}
				if !all {
					return
				}
				if ticks(w, 90*sim.DayTicks); w.StateHash() != want.day120[i] {
					t.Errorf("state %016x after 120 days, was %016x", w.StateHash(), want.day120[i])
				}
			})
		}
	}
}

// aYears is what became of one village.
type aYears struct {
	pop, food []int // at the end of each day; food in tenths of a day
	founders  []int // alive at the end of each day
	seasons   []sim.SeasonStat
	deaths    []sim.Death
	born      int
	decline   string
	bad       string // the first thing that must never happen
}

// playYears plays one village with the stub brain. Every day it looks for what
// point 6 forbids.
func playYears(seed int64, size, days int, rules map[string]int) (r aYears) {
	w := sized(seed, size, 1)
	for name, v := range rules {
		if err := w.SetRule(name, v); err != nil {
			panic(err)
		}
	}
	first := map[string]bool{}
	for _, v := range w.Villagers() {
		first[v.Name] = true
	}
	homes, houses := map[string]int{}, 0
	for day := 1; day <= days; day++ {
		ticks(w, sim.DayTicks)
		n, lives := 0, map[int]int{}
		for _, v := range w.Villagers() {
			if v.Dead {
				continue
			}
			if first[v.Name] {
				n++
			}
			if lives[v.Home]++; v.Home < 0 && homes[v.Name] > 0 && r.bad == "" {
				r.bad = fmt.Sprintf("day %d: %s lost its home", day, v.Name)
			}
			homes[v.Name] = v.Home + 1
		}
		all, empty := 0, 0
		for i, b := range w.Buildings() {
			if b.Kind != "house" {
				continue
			}
			if all++; b.Done && b.Task == "" && lives[i] == 0 {
				empty++
			}
		}
		if all > houses && empty > 1 && r.bad == "" { // one can have been left on the day the other was begun
			r.bad = fmt.Sprintf("day %d: a house is begun while %d stand empty", day, empty)
		}
		if houses = all; empty > 0 && lives[-1] > 0 && r.bad == "" {
			r.bad = fmt.Sprintf("day %d: %d sleep outside while %d houses stand empty", day, lives[-1], empty)
		}
		r.pop, r.food, r.founders = append(r.pop, w.Survivors()), append(r.food, w.FoodDays()), append(r.founders, n)
	}
	r.seasons, r.deaths, r.born, r.decline = w.Seasons(), w.Deaths(), w.Births(), w.Decline()
	return r
}

// eachSeed plays all seeds from from to to, some side by side.
func eachSeed(from, to int, play func(seed int64) aYears) []aYears {
	out := make([]aYears, to-from+1)
	gate, wg := make(chan bool, 16), sync.WaitGroup{}
	for i := range out {
		wg.Add(1)
		go func() {
			defer wg.Done()
			gate <- true
			out[i] = play(int64(from + i))
			<-gate
		}()
	}
	wg.Wait()
	return out
}

func many(rows []aYears, ok func(r aYears) bool) (n int) {
	for _, r := range rows {
		if ok(r) {
			n++
		}
	}
	return n
}

// The points 2 to 6 and 10. YEARS_PROOF=1-20 plays them on both map sizes;
// YEARS_RULES=life_days=96,crowd_places=24 with other numbers (point 12),
// YEARS_DAYS other than 400 days, and YEARS_SIZE one map size only.
func TestYearsProof(t *testing.T) {
	var from, to int
	if n, _ := fmt.Sscanf(os.Getenv("YEARS_PROOF"), "%d-%d", &from, &to); n != 2 {
		t.Skip("YEARS_PROOF=1-20 runs it")
	}
	days, rules := 400, map[string]int{}
	if n, err := strconv.Atoi(os.Getenv("YEARS_DAYS")); err == nil {
		days = n
	}
	for _, r := range strings.FieldsFunc(os.Getenv("YEARS_RULES"), func(c rune) bool { return c == ',' }) {
		name, v, _ := strings.Cut(r, "=")
		rules[name], _ = strconv.Atoi(v)
	}
	hard := map[string]int{"winter_days": 20}
	for name, v := range rules {
		if name != "winter_days" {
			hard[name] = v
		}
	}
	for _, size := range []int{64, 128} {
		if only := os.Getenv("YEARS_SIZE"); only != "" && only != strconv.Itoa(size) {
			continue
		}
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			rows := eachSeed(from, to, func(seed int64) aYears { return playYears(seed, size, days, rules) })
			all := len(rows)
			var b strings.Builder
			fmt.Fprintf(&b, "map %d, %d days, rules %v\nalive on day", size, days, rules)
			for d := 20; d <= days; d += 20 {
				fmt.Fprintf(&b, " %3d", d)
			}
			inner, full, dead, old, hungry := []int{}, 0, 0, 0, 0
			for i, r := range rows {
				fmt.Fprintf(&b, "\n seed %-6d", from+i)
				for d := 19; d < days; d += 20 {
					fmt.Fprintf(&b, " %3d", r.pop[d])
				}
				for d := 100; d < days; d++ {
					if inner = append(inner, r.pop[d]); r.pop[d] >= sim.PopulationCap {
						full++
					}
				}
				for _, d := range r.deaths {
					if d.Cause == "old age" {
						old++
					} else {
						hungry++
					}
				}
				if r.pop[days-1] == 0 {
					dead++
				}
				if r.bad != "" {
					t.Errorf("point 6, seed %d: %s", from+i, r.bad)
				}
				if r.decline != "" {
					fmt.Fprintf(&b, "   %s", r.decline)
				}
			}
			if slices.Sort(inner); len(inner) > 0 {
				q := func(p int) int { return inner[(len(inner)-1)*p/100] }
				fmt.Fprintf(&b, "\nafter day 100: people 5/25/50/75/95%% %d/%d/%d/%d/%d, at the limit %d%% of the days; died out %d; deaths of old age %d, others %d\n",
					q(5), q(25), q(50), q(75), q(95), 100*full/len(inner), dead, old, hungry)
			}
			check := func(what string, n, need int) {
				verdict := "holds"
				if n*20 < need*all {
					verdict = "FAILS"
					t.Errorf("%s: %d of %d, need %d of 20", what, n, all, need)
				}
				fmt.Fprintf(&b, "%s  %s: %d of %d\n", verdict, what, n, all)
			}
			winter := 40
			if w, ok := rules["winter_days"]; ok {
				winter = 30 + w
			}
			if days >= 60 {
				fmt.Fprint(&b, "food in store, days: first of autumn, first and last of winter:")
				for _, r := range rows {
					fmt.Fprintf(&b, " %.1f/%.1f/%.1f", float64(r.food[19])/10, float64(r.food[29])/10, float64(r.food[winter-1])/10)
				}
				fmt.Fprintln(&b)
				check("point 2, more food on the first of winter than of autumn", many(rows, func(r aYears) bool { return r.food[29] > r.food[19] }), 16)
				check("point 2, less at the end of winter than at its start", many(rows, func(r aYears) bool { return r.food[winter-1] < r.food[29] }), 16)
				check("point 3, 20 people on day 45", many(rows, func(r aYears) bool { return r.pop[44] >= 20 }), 16)
				long := eachSeed(from, to, func(seed int64) aYears { return playYears(seed, size, 60, hard) })
				n := 0
				for i := range rows {
					if long[i].pop[59] < rows[i].pop[59] {
						n++
					}
					if slices.ContainsFunc(long[i].deaths, func(d sim.Death) bool { return d.Cause == "" }) {
						t.Errorf("point 5, seed %d: a death without a cause", from+i)
					}
				}
				fmt.Fprint(&b, "alive on day 60, winter of 10 and of 20 days:")
				for i := range rows {
					fmt.Fprintf(&b, " %d/%d", rows[i].pop[59], long[i].pop[59])
				}
				fmt.Fprintln(&b)
				check("point 5, fewer on day 60 with a winter of 20 days", n, 16)
			}
			if days >= 200 {
				check("point 4, on day 200 no founder and 20 people", many(rows, func(r aYears) bool { return r.founders[199] == 0 && r.pop[199] >= 20 }), 14)
			}
			if days >= 400 {
				check("point 10, alive on day 400 and not at the limit most days", many(rows, func(r aYears) bool {
					n := 0
					for _, p := range r.pop[100:] {
						if p >= sim.PopulationCap {
							n++
						}
					}
					return r.pop[days-1] > 0 && 2*n < days-100
				}), 14)
			}
			t.Log(b.String())
		})
	}
}

// seedsOf reads YEARS_PROOF=1-20.
func seedsOf(t *testing.T) (from, to int) {
	if n, _ := fmt.Sscanf(os.Getenv("YEARS_PROOF"), "%d-%d", &from, &to); n != 2 {
		t.Skip("YEARS_PROOF=1-20 runs it")
	}
	return from, to
}

// Point 7: 1,000 days on both map sizes, one after the other for the time they
// take. The save is what serve writes every morning, and the whole history that
// `run --save` keeps for a replay from the first day.
func TestYearsLong(t *testing.T) {
	from, to := seedsOf(t)
	for _, size := range []int{64, 128} {
		for seed := from; seed <= to; seed++ {
			w, whole := sized(int64(seed), size, 1), sized(int64(seed), size, 1)
			took, saves, all, people := map[int]time.Duration{}, map[int]int{}, map[int]int{}, []int{}
			for day := 100; day <= 1000; day += 100 {
				begin := time.Now()
				for range 100 {
					ticks(w, sim.DayTicks)
					b, err := json.Marshal(w.Snapshot())
					if err != nil {
						t.Fatal(err)
					}
					saves[day] = len(b)
					w.TrimLogs(w.CurrentTick())
				}
				took[day] = time.Since(begin)
				people = append(people, w.Survivors())
				ticks(whole, 100*sim.DayTicks)
				b, _ := json.Marshal(whole.Snapshot())
				all[day] = len(b)
			}
			t.Logf("map %d, seed %d: people %v; days 200-300 took %v, days 900-1000 %v; the morning save has %d kB on day 300 and %d kB on day 1,000, the whole history %d and %d kB",
				size, seed, people, took[300].Round(time.Millisecond), took[1000].Round(time.Millisecond), saves[300]>>10, saves[1000]>>10, all[300]>>10, all[1000]>>10)
			if took[1000] > 2*took[300] || saves[1000] > 2*saves[300] {
				t.Errorf("map %d, seed %d: point 7 fails", size, seed)
			}
			if w.StateHash() != whole.StateHash() {
				t.Errorf("map %d, seed %d: forgetting the old decisions changed the game", size, seed)
			}
		}
	}
}

// Point 8, the second half: 60 days without the rule, saved, loaded and then
// switched on. In no ten days does more than a third die of old age.
func TestYearsSwitchedOn(t *testing.T) {
	from, to := seedsOf(t)
	for _, size := range []int{64, 128} {
		worst := make([]string, to-from+1)
		eachSeed(from, to, func(seed int64) (r aYears) {
			w := sized(seed, size, 1)
			w.SetRule("years", 0)
			ticks(w, 60*sim.DayTicks)
			w, err := sim.LoadSave(w.Snapshot())
			if err != nil {
				t.Error(err)
				return r
			}
			w.SetBrain(llm.NewStub(seed))
			w.SetRule("years", 1)
			pop := []int{w.Survivors()}
			for range 200 {
				ticks(w, sim.DayTicks)
				pop = append(pop, w.Survivors())
			}
			share := 0
			for day := 0; day+10 <= 200; day++ {
				n := 0
				for _, d := range w.Deaths() {
					if at := d.Tick/sim.DayTicks - 60; d.Cause == "old age" && at >= day && at < day+10 {
						n++
					}
				}
				share = max(share, 100*n/max(1, pop[day]))
			}
			if worst[int(seed)-from] = fmt.Sprintf("%d%%, %d people at the end", share, pop[200]); share > 33 {
				t.Errorf("map %d, seed %d: %d%% died of old age in ten days", size, seed, share)
			}
			return r
		})
		t.Logf("map %d, most that died of old age in ten days: %s", size, strings.Join(worst, "; "))
	}
}

// Point 11: villages that are made to fail in different ways. What the report
// says is checked against the news, counted here and not by the rule.
func TestYearsWhyItEnds(t *testing.T) {
	from, to := seedsOf(t)
	says := regexp.MustCompile(`In the (\w+) of year (\d+) it had (\d+) people; since then (\d+) died of old age, (\d+) of hunger(?:, (\d+) of exhaustion)? and (\d+) child(?:ren were| was) born\.`)
	for _, how := range []struct{ rules, why string }{
		{"winter_days=20 winter_fish=50", "Hunger did it"},
		{"life_days=30", "Too few children"},
		{"birth_gap_days=30 life_days=60", "Too few children"},
		{"birth_reserve=100 life_days=50", "Too few children"},
	} {
		lines, right, ended := map[string]int{}, 0, 0
		var mu sync.Mutex
		eachSeed(from, to, func(seed int64) (r aYears) {
			w := sized(seed, 64, 1)
			for _, rule := range strings.Fields(how.rules) {
				name, v, _ := strings.Cut(rule, "=")
				n, _ := strconv.Atoi(v)
				if err := w.SetRule(name, n); err != nil {
					t.Error(err)
				}
			}
			type news struct {
				tick int
				what string
			}
			var told []news
			pop := []int{w.Survivors()}
			for range 400 * sim.DayTicks {
				if (w.CurrentTick()+1)%sim.DayTicks == 0 { // the next tick may begin a season
					pop = append(pop, w.Survivors())
				}
				for _, e := range w.Tick() {
					if e.Action == "birth" {
						told = append(told, news{e.Tick, "born"})
					} else if e.Action == "died" {
						cause, _, _ := strings.Cut(e.Reason, ":")
						cause, _, _ = strings.Cut(cause, ",")
						told = append(told, news{e.Tick, cause})
					}
				}
				if w.Survivors() == 0 {
					break
				}
			}
			line := w.Decline()
			mu.Lock()
			defer mu.Unlock()
			if w.Survivors() > 0 && line == "" {
				return r
			}
			ended++
			m := says.FindStringSubmatch(line)
			if m == nil {
				t.Errorf("%s, seed %d: %d people left and the report says %q", how.rules, seed, w.Survivors(), line)
				return r
			}
			day := 0
			for _, s := range w.Seasons() {
				if s.Name == m[1] && strconv.Itoa(s.Year) == m[2] {
					day = s.Day
				}
			}
			count := map[string]int{}
			for _, n := range told {
				if n.tick >= day*sim.DayTicks {
					count[n.what]++
				}
			}
			want := []int{pop[day], count["old age"], count["starved"], count["exhausted"], count["born"]}
			got := make([]int, 5)
			for k := range got {
				got[k], _ = strconv.Atoi(m[3+k])
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s, seed %d: the news has %v, the report says %q", how.rules, seed, want, line)
				return r
			}
			hunger := count["starved"] > count["old age"]
			if hunger != strings.Contains(line, "Hunger did it") {
				t.Errorf("%s, seed %d: wrong reason: %q", how.rules, seed, line)
				return r
			}
			right++
			_, tail, _ := strings.Cut(line, " born. ")
			lines[regexp.MustCompile(`\d+`).ReplaceAllString(tail, "N")]++
			if right <= 2 {
				t.Logf("%s, seed %d: %s", how.rules, seed, line)
			}
			return r
		})
		t.Logf("%s: %d of %d died out or lost half; the numbers were right for %d; reasons %v", how.rules, ended, to-from+1, right, lines)
	}
}

// Switched on in a village of 100 days, `years` does not take most of its
// people: they die one after the other and children come after them. It was 60
// people down to 16, 18 and 22.
func TestYearsSwitchedOnLate(t *testing.T) {
	for seed := int64(1); seed <= 3; seed++ {
		t.Run(fmt.Sprint("seed", seed), func(t *testing.T) {
			t.Parallel()
			w := sized(seed, 64, 1)
			w.SetRule("years", 0)
			ticks(w, 100*sim.DayTicks)
			w.SetRule("years", 1)
			start := w.Survivors()
			for day := 101; day <= 200; day++ {
				if ticks(w, sim.DayTicks); w.Survivors() < 40 {
					t.Fatalf("%d of %d people are left on day %d", w.Survivors(), start, day)
				}
			}
		})
	}
}

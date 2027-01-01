package llm

import (
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// A plan comes up in talk: the holder says what it wants, the other
// asks how it is going, and the numbers are the plan's own.
func TestPlanSubjectsComeUp(t *testing.T) {
	cases := []struct {
		name string
		pair [2]sim.TalkPerson
		want []string
	}{
		{"trade", [2]sim.TalkPerson{
			{Name: "Ada", PlanSet: true, Plan: "trade", PlanJob: "builder", PlanLevel: 1, PlanTarget: 3, PlanDay: 3},
			{Name: "Bo"}}, []string{"good builder", "level 1 of 3"}},
		{"teacher learning", [2]sim.TalkPerson{
			{Name: "Ada", PlanSet: true, Plan: "teacher", PlanLevel: 0, PlanTarget: 1},
			{Name: "Bo"}}, []string{"teacher", "learn to write"}},
		{"teacher", [2]sim.TalkPerson{
			{Name: "Ada", PlanSet: true, Plan: "teacher", PlanLevel: 1, PlanTarget: 1},
			{Name: "Bo"}}, []string{"teacher", "school"}},
		{"near other", [2]sim.TalkPerson{
			{Name: "Ada", PlanSet: true, Plan: "near", PlanOther: "Cy", PlanRel: "sibling", PlanDist: 25},
			{Name: "Bo"}}, []string{"Cy", "25 squares"}},
		{"near partner", [2]sim.TalkPerson{
			{Name: "Ada", PlanSet: true, Plan: "near", PlanOther: "Bo", PlanRel: "sibling", PlanDist: 25},
			{Name: "Bo"}}, []string{"near you"}},
		{"closer other", [2]sim.TalkPerson{
			{Name: "Ada", PlanSet: true, Plan: "closer", PlanOther: "Cy", PlanScore: 12},
			{Name: "Bo"}}, []string{"Cy", "12 of 30"}},
		{"closer partner", [2]sim.TalkPerson{
			{Name: "Ada", PlanSet: true, Plan: "closer", PlanOther: "Bo", PlanScore: 12},
			{Name: "Bo"}}, []string{"closer to you"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v := sim.TalkView{Closer: true, Food: 30, Lot: 7, Pair: c.pair}
			// The first subject of a plan talk says it; over many lots
			// every plan kind must come up in some talk.
			seen := map[string]bool{}
			for lot := uint64(0); lot < 60; lot++ {
				v.Lot = lot
				for _, l := range BuiltInTalk(v) {
					for _, want := range c.want {
						if strings.Contains(l.Words, want) {
							seen[want] = true
						}
					}
				}
			}
			for _, want := range c.want {
				if !seen[want] {
					t.Errorf("no built-in talk says %q for %s: %v", want, c.name, BuiltInTalk(v))
				}
			}
		})
	}
}

// The built-in plan lines pass the check the model's lines have to
// pass, and the prompt is told the plan in the same words.
func TestPlanTalkIsTrue(t *testing.T) {
	v := sim.TalkView{Closer: true, Food: 30, Season: "summer", Lot: 3, Pair: [2]sim.TalkPerson{
		{Name: "Ada", PlanSet: true, Plan: "near", PlanOther: "Cy", PlanRel: "sibling", PlanDist: 25, PlanDay: 2, PlanWhy: "misses its sibling"},
		{Name: "Bo", Job: "farmer"}}}
	if facts := talkFacts(v); !strings.Contains(facts, "Has a plan") || !strings.Contains(facts, "25 squares") {
		t.Errorf("talkFacts lacks the plan: %q", facts)
	}
	for lot := uint64(0); lot < 40; lot++ {
		v.Lot = lot
		lines := BuiltInTalk(v)
		if len(lines) < talkMin || len(lines) > talkMax {
			t.Fatalf("lot %d: %d lines: %v", lot, len(lines), lines)
		}
		for _, l := range lines {
			if word := unfounded(l.Words, v); word != "" {
				t.Errorf("lot %d: built-in line %q says %q, which is not so", lot, l.Words, word)
			}
		}
	}
}

// In played villages, the built-in lines of a plan subject say only
// what the plan's own numbers allow. (unfounded gates the model's
// continuation lines; the plan subjects are the part this goal adds.)
func TestPlanTalkInPlayedVillagesIsTrue(t *testing.T) {
	seen := 0
	for seed := int64(1); seed <= 3; seed++ {
		w := sim.NewWorld(seed)
		w.SetRule("spread_day", 0)
		w.SetBrain(NewStub(seed))
		for w.CurrentTick() < 25*sim.DayTicks {
			w.Tick()
			if w.CurrentTick()%6 != 0 {
				continue
			}
			for _, talk := range w.Talks() {
				if talk.Since != w.CurrentTick() {
					continue
				}
				v := w.TalkView(talk)
				if !v.Pair[0].PlanSet && !v.Pair[1].PlanSet {
					continue
				}
				seen++
				var planSubs []subject
				planSubjects(v, func(by int, about string, says ...[]string) {
					planSubs = append(planSubs, subject{by: by, about: about, says: says})
				})
				if len(planSubs) == 0 {
					t.Errorf("seed %d: plan holder but no plan subject (%+v)", seed, v.Pair)
				}
				for _, s := range planSubs {
					for _, ways := range s.says {
						for _, line := range ways {
							if word := unfounded(line, v); word != "" {
								t.Errorf("seed %d: plan line %q says %q, which is not so (%+v)", seed, line, word, v.Pair)
							}
						}
					}
				}
			}
		}
	}
	if seen == 0 {
		t.Error("no talk in 25 days had a plan holder: the test would not say anything")
	}
	t.Logf("%d talks with a plan holder", seen)
}

// A model line that claims a level the plan does not have is refused
// by the number check, as a line about another plan is.
func TestReadTalkRefusesFalsePlan(t *testing.T) {
	v := sim.TalkView{Pair: [2]sim.TalkPerson{
		{Name: "Ada", PlanSet: true, Plan: "trade", PlanJob: "builder", PlanLevel: 1, PlanTarget: 2},
		{Name: "Bo"}}, Food: 30, Lot: 1}
	begun := []TalkLine{{"Ada", "I want to become a good builder."}}
	say := func(words string) string {
		return `{"lines":[{"who":"Bo","words":"` + words + `"}]}`
	}
	if _, err := readTalk(say("I am level 5 already."), v, begun); err == nil {
		t.Error("accepted a level the plan does not have")
	}
	if _, err := readTalk(say("I am level 1 of 2."), v, begun); err != nil {
		t.Errorf("refused the plan's own level: %v", err)
	}
}

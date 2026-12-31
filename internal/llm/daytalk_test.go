package llm

import (
	"math/rand"
	"regexp"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// The built-in lines of day talks never say it is evening or that the
// work is done, and they pass the same check the model's lines have
// to pass.
func TestDayTalkLinesAreDay(t *testing.T) {
	banned := regexp.MustCompile(`(?i)\b(evening|night|tonight|supper|good night|after work|all day|work (is|was) done)\b`)
	n := 0
	for seed := int64(1); seed <= 3; seed++ {
		w := sim.NewWorld(seed)
		w.SetRule("spread_day", 0) // pinning the talk lines of the unspread day
		w.SetBrain(NewStub(seed))
		for w.CurrentTick() < 6*sim.DayTicks {
			w.Tick()
			for _, talk := range w.Talks() {
				if !talk.Day || talk.Since != w.CurrentTick() {
					continue
				}
				v := w.TalkView(talk)
				if !v.Day || v.Tod < 48 || v.Tod >= 102 {
					t.Fatalf("a day talk outside the day hours: %+v", v)
				}
				lines := BuiltInTalk(v)
				if len(lines) < talkMin || len(lines) > talkMax {
					t.Fatalf("%d lines: %v", len(lines), lines)
				}
				for _, l := range lines {
					if banned.MatchString(l.Words) {
						t.Errorf("day line says evening or done work: %q", l.Words)
					}
					if l.Who != v.Pair[0].Name && l.Who != v.Pair[1].Name || l.Words == "" {
						t.Errorf("a wrong day line %+v", l)
					}
				}
				n++
			}
		}
	}
	if n < 20 {
		t.Errorf("only %d day talks in six days", n)
	}
}

// The model is told the hour, the weather and that the work is not
// done for a day talk, and its evening words are refused.
func TestDayTalkPromptIsDay(t *testing.T) {
	v := sim.TalkView{Day: true, Tod: 66, Rain: false, Food: 30, Season: "summer",
		Pair: [2]sim.TalkPerson{{Name: "Ada", Job: "farmer"}, {Name: "Bo", Job: "fisher"}}}
	if sys := talkSystem(v); !strings.Contains(sys, "during the day") || strings.Contains(sys, "in the evening") {
		t.Errorf("day system prompt: %q", sys)
	}
	facts := talkFacts(v)
	for _, want := range []string{"11:00", "midday", "not done", "working as farmer now", "The sky is clear."} {
		if !strings.Contains(facts, want) {
			t.Errorf("day facts lack %q: %s", want, facts)
		}
	}
	if strings.Contains(facts, "It is raining") {
		t.Errorf("clear-sky facts say it is raining: %s", facts)
	}
	// With rain, the facts say so.
	v.Rain = true
	if !strings.Contains(talkFacts(v), "It is raining") {
		t.Errorf("rainy facts lack the rain: %s", talkFacts(v))
	}
	begun := []TalkLine{{"Ada", "The rows are patient."}}
	for _, bad := range []string{"Evening is coming.", "Good night, Bo.", "The work is done now.", "What a long day it has been."} {
		if _, err := readTalk(`{"lines":[{"who":"Bo","words":"`+bad+`"}]}`, v, begun); err == nil {
			t.Errorf("accepted a day line that says evening or done work: %q", bad)
		}
	}
	if _, err := readTalk(`{"lines":[{"who":"Bo","words":"The water is calm today."}]}`, v, begun); err != nil {
		t.Errorf("a plain day line was refused: %v", err)
	}
}

// What is on a person's mind comes first in a day talk: a death or a
// birth heard of in the last three days opens the conversation.
func TestDayTalkMindComesFirst(t *testing.T) {
	for _, mind := range []sim.ReactionMind{
		{About: "Per died", Sad: true},
		{About: "Ada and Bo had a child: Wilma"},
	} {
		v := sim.TalkView{Day: true, Tod: 66, Food: 30, Season: "summer", Lot: 7,
			Pair: [2]sim.TalkPerson{
				{Name: "Ada", Job: "farmer", Mind: mind, MindSet: true},
				{Name: "Bo", Job: "fisher"},
			}}
		all, _ := talkSubjects(v, rand.New(rand.NewSource(7)))
		if len(all) == 0 || all[0].about != mind.About+"." {
			t.Errorf("mind %q: first subject = %+v, want the mind first", mind.About, all[:min(1, len(all))])
		}
	}
}

// A day talk is told by its hour in the prompt's plan too: the
// subjects it opens with are the day's, never an evening's.
func TestDayTalkSubjectsAreDay(t *testing.T) {
	v := sim.TalkView{Day: true, Tod: 84, Food: 30, Season: "summer", Lot: 7,
		Pair: [2]sim.TalkPerson{{Name: "Ada", Job: "farmer"}, {Name: "Bo", Job: "fisher"}}}
	for lot := uint64(0); lot < 20; lot++ {
		v.Lot = lot
		all, _ := talkSubjects(v, rand.New(rand.NewSource(int64(lot))))
		for _, s := range all {
			if strings.Contains(s.about, "evening") {
				t.Errorf("lot %d: evening subject by day: %q", lot, s.about)
			}
		}
	}
}

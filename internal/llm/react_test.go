package llm

import (
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// reactView is a reaction ask: a friend of Ada, who has just had a child.
func reactView() sim.ChoiceView {
	v := morning()
	v.Slot, v.Options = "react", []string{"go there", "carry on"}
	v.React = sim.ReactionView{Kind: "birth", Subject: "Wilma", Other: "Ada and Bo", Tick: 1200, Feeling: 40, Close: true}
	return v
}

func TestReactPromptTellsWhatHappened(t *testing.T) {
	for _, v := range []sim.ChoiceView{
		reactView(),
		func() sim.ChoiceView {
			v := reactView()
			v.React = sim.ReactionView{Kind: "death", Subject: "Per", Tick: 1200, Feeling: 30}
			return v
		}(),
		func() sim.ChoiceView {
			v := reactView()
			v.React = sim.ReactionView{Kind: "fire", Subject: "house", Other: "(20, 24)", Tick: 1200, Feeling: 10}
			return v
		}(),
	} {
		p := reactPrompt(v)
		for _, want := range []string{"Go there, or carry on with your work", "Actions: go there, carry on."} {
			if !strings.Contains(p, want) {
				t.Errorf("%s prompt has no %q:\n%s", v.React.Kind, want, p)
			}
		}
	}
	if p := reactPrompt(reactView()); !strings.Contains(p, "Ada and Bo had a child: Wilma") || !strings.Contains(p, "That person is family to you") || !strings.Contains(p, "Your work today is fisher") {
		t.Errorf("birth prompt misses the event, the closeness or the work:\n%s", p)
	}
	if p := reactPrompt(func() sim.ChoiceView {
		v := reactView()
		v.React = sim.ReactionView{Kind: "death", Subject: "Per", Tick: 1200, Feeling: 30}
		return v
	}()); !strings.Contains(p, "Per died") || !strings.Contains(p, "good friend") {
		t.Errorf("death prompt misses the event or the feeling:\n%s", p)
	}
	if p := reactPrompt(func() sim.ChoiceView {
		v := reactView()
		v.React = sim.ReactionView{Kind: "fire", Subject: "house", Other: "(20, 24)", Tick: 1200, Feeling: 10}
		return v
	}()); !strings.Contains(p, "The house at (20, 24) burned down") {
		t.Errorf("fire prompt misses the event:\n%s", p)
	}
}

// A reaction ask is a question like any other: with the years rule on it
// says how old the villager is, how long the stock food lasts, and the
// season and how long until winter (TestYearsQuestions checks every
// question the fake model hears over 45 days). Without the rule it says
// the stock food only, never an age or a season.
func TestReactPromptTellsAgeStockAndSeason(t *testing.T) {
	autumn := reactView()
	autumn.Season, autumn.Winter, autumn.WinterDays, autumn.Age, autumn.Reserve = "autumn", 5, 10, 33, 25
	if p := reactPrompt(autumn); !strings.Contains(p, "You are 33 days old.") ||
		!strings.Contains(p, "stock food for 2.5 days") ||
		!strings.Contains(p, "It is autumn. Winter comes in 5 days and lasts 10") {
		t.Errorf("autumn reaction prompt misses the age, the stock or the season:\n%s", p)
	}
	winter := reactView()
	winter.Season, winter.WinterDays, winter.Age, winter.Reserve = "winter", 7, 40, 15
	if p := reactPrompt(winter); !strings.Contains(p, "You are 40 days old.") ||
		!strings.Contains(p, "stock food for 1.5 days") ||
		!strings.Contains(p, "It is winter for 7 more days") {
		t.Errorf("winter reaction prompt misses the age, the stock or the season:\n%s", p)
	}
	plain := reactView()
	plain.Season, plain.Age, plain.Reserve = "", -1, 15
	if p := reactPrompt(plain); !strings.Contains(p, "stock food for 1.5 days") ||
		strings.Contains(p, "days old") || strings.Contains(p, "It is ") {
		t.Errorf("reaction prompt without the years rule must say the stock only:\n%s", p)
	}
}

// The model decides a reaction like a job: its answer counts only when
// it is one of the options, and what is on its mind rides in a job ask.
func TestReactModelChoice(t *testing.T) {
	srv, get := fakeOpenAI(t, 200, `{"do":"go there","why":"Ada is my sister"}`)
	c := NewHTTP(srv.URL+"/v1", "m")
	got, err := c.Choose(reactView())
	if err != nil || got != (sim.Choice{Do: "go there", Why: "Ada is my sister", Source: "model"}) {
		t.Errorf("react choice %+v, err %v", got, err)
	}
	_, body := get()
	if !strings.Contains(body, "Ada and Bo had a child: Wilma") {
		t.Errorf("request does not tell the model what happened:\n%s", body)
	}
	if got, _ := c.Choose(reactView()); got.Source != "model" || got.Do != "go there" {
		t.Errorf("second react choice %+v", got)
	}
	// A bad answer falls back to the built-in brain, marked.
	bad, _ := fakeOpenAI(t, 200, `{"do":"king","why":"why not"}`)
	if got, _ := NewHTTP(bad.URL+"/v1", "m").Choose(reactView()); got.Source != "fallback" || !strings.Contains(got.Why, "fallback") || got.Do != "go there" && got.Do != "carry on" {
		t.Errorf("bad react answer: %+v, want a marked built-in go/carry-on", got)
	}
	v := morning()
	v.Mind = "Per died"
	if p := choicePrompt(v); !strings.Contains(p, "On your mind: Per died.") {
		t.Errorf("job prompt misses the mind:\n%s", p)
	}
	ev := evening()
	ev.Mind = "Ada had a child"
	if p := choicePrompt(ev); !strings.Contains(p, "On your mind: Ada had a child.") {
		t.Errorf("evening prompt misses the mind:\n%s", p)
	}
}

// The built-in brain goes more often when close and sociable: at the
// extremes the draw from the name cannot change the answer.
func TestStubReactCloseAndSociable(t *testing.T) {
	s := NewStub(1)
	close := reactView()
	close.React.Feeling, close.React.Close, close.Charisma = 100, true, 10
	if got, _ := s.Choose(close); got.Do != "go there" {
		t.Errorf("close, sociable friend: %+v, want go there", got)
	}
	aloof := reactView()
	aloof.React.Feeling, aloof.React.Close, aloof.Charisma = -100, false, 0
	if got, _ := s.Choose(aloof); got.Do != "carry on" {
		t.Errorf("distant, shy stranger: %+v, want carry on", got)
	}
}

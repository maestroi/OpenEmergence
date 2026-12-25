package llm

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// morning is a fed village of 20 on a normal day with nothing to build.
func morning() sim.ChoiceView {
	return sim.ChoiceView{
		Name: "Mira", Personality: "loves berries", Slot: "morning", Options: sim.ShiftJobs, Tick: 1476,
		Hunger: 30, Energy: 90, Health: 100, Last: "fisher", Pop: 20, Adults: 20,
		Food: 90, Wood: 25, Stone: 12, Free: 170, Cap: 300, Reserve: 15,
		Tiles: 16, Ripe: 6, Bare: 4, Berries: 60, Jobs: map[string]int{},
	}
}

func evening() sim.ChoiceView {
	v := morning()
	v.Slot, v.Options, v.Tick = "evening", sim.EveningChoices, 1542
	return v
}

// everybody lets n villagers choose one after the other, each seeing the jobs
// already taken.
func everybody(t *testing.T, v sim.ChoiceView, n int) map[string]int {
	t.Helper()
	s := NewStub(1)
	v.Adults, v.Pop = n, n
	for i := 0; i < n; i++ {
		v.Name = fmt.Sprintf("P%d", i)
		c, err := s.Choose(v)
		if err != nil || !slices.Contains(v.Options, c.Do) || c.Why == "" || c.Source != "stub" {
			t.Fatalf("choice %+v, err %v", c, err)
		}
		v.Jobs[c.Do]++
	}
	return v.Jobs
}

// The built-in brain spreads the hands over what the village needs.
func TestStubChoosesByNeed(t *testing.T) {
	got := everybody(t, morning(), 20)
	if got["builder"]+got["woodcutter"]+got["quarrier"] != 0 {
		t.Errorf("nothing to build: %v", got)
	}
	if got["farmer"] < 1 || got["forager"] < 3 || got["fisher"] < 3 {
		t.Errorf("a normal day: %v; want farmers, foragers and fishers", got)
	}
	v := morning()
	v.Lacks, v.Wood, v.Stone, v.Reserve = "house", 0, 0, 30
	if got = everybody(t, v, 20); got["builder"] < 2 || got["woodcutter"] < 1 || got["quarrier"] < 1 {
		t.Errorf("a house to build, nothing in store: %v", got)
	}
	v = morning()
	v.Reserve, v.Cap, v.Wood, v.Stone = 30, 300, 5, 5
	if got = everybody(t, v, 20); got["woodcutter"] < 2 || got["quarrier"] < 2 {
		t.Errorf("well fed with an empty wood store: %v; spare hands should stock up", got)
	}
	if h := handsFor(v); h["woodcutter"] < 2 || h["quarrier"] < 1 {
		t.Errorf("the model is not told that a well-fed village can use wood and stone: %v", h)
	}
	v = morning()
	v.Failed = "forager"
	if got = everybody(t, v, 20); got["forager"] != 0 {
		t.Errorf("chose the job that just ran out: %v", got)
	}
}

func TestStubEvening(t *testing.T) {
	for reserve, want := range map[int]string{2: "work on", 3: "company", 40: "company"} {
		v := evening()
		v.Reserve = reserve
		if c, _ := NewStub(1).Choose(v); c.Do != want {
			t.Errorf("food for %d tenths of a day: %q, want %q", reserve, c.Do, want)
		}
	}
}

// The morning's prompt says where hands are missing. Building can wait while
// the village has less than 0.8 days of food.
func TestMorningPrompt(t *testing.T) {
	v := morning()
	v.Site, v.SiteWood, v.SiteStone, v.Jobs = "house", 6, 4, map[string]int{"fisher": 3, "builder": 3, "farmer": 1}
	line := func(p, job string) string {
		_, rest, _ := strings.Cut(p, "- "+job+": ")
		l, _, _ := strings.Cut(rest, "\n")
		return l
	}
	p := choicePrompt(v)
	for job, want := range map[string]string{
		"farmer": "work for 1, 1 at it, enough hands", "forager": "work for 6, 0 at it, hands missing",
		"fisher": "room for all, 3 at it", "builder": "work for 3, 3 at it, enough hands",
		"woodcutter": "no work now, 0 at it", "quarrier": "no work now, 0 at it",
	} {
		if got := line(p, job); !strings.HasPrefix(got, want) {
			t.Errorf("fed: %s %q, want %q", job, got, want)
		}
	}
	v.Reserve = 7
	p = choicePrompt(v)
	for job, want := range map[string]string{
		"fisher": "hands missing, room for all, 3 at it", "builder": "can wait until there is food for a day, 3 at it",
		"woodcutter": "can wait until there is food for a day", "quarrier": "can wait until there is food for a day",
	} {
		if got := line(p, job); !strings.HasPrefix(got, want) {
			t.Errorf("short of food: %s %q, want %q", job, got, want)
		}
	}
	v = morning()
	v.Slot, v.Failed = "again", "farmer"
	if p := choicePrompt(v); !strings.Contains(p, "nothing left to do as farmer") {
		t.Errorf("again: %s", p)
	}
}

// The evening's prompt says what each choice leads to, and names people.
func TestEveningPrompt(t *testing.T) {
	v := evening()
	v.Closest, v.ClosestAt = "Oskar", 34
	fed := choicePrompt(v)
	for _, want := range []string{"become a couple", "Closest to you is Oskar, 34 of the 50 it takes", "Nobody needs it tonight: there is food for 1.5 days", "Actions: company, rest, work on."} {
		if !strings.Contains(fed, want) {
			t.Errorf("no %q in:\n%s", want, fed)
		}
	}
	v.Partner, v.Children, v.Reserve = "Oskar", 2, 2
	hungry := choicePrompt(v)
	for _, want := range []string{"Your partner is Oskar and you have 2 young children", "The store is nearly empty, so more food tonight would help"} {
		if !strings.Contains(hungry, want) {
			t.Errorf("no %q in:\n%s", want, hungry)
		}
	}
	if strings.Contains(hungry, "Closest to you") || strings.Contains(hungry, "Nobody needs it") {
		t.Errorf("the wrong lines in:\n%s", hungry)
	}
}

// The model's answer counts only when it is one of the options; anything else
// is the built-in choice, marked and counted as a fallback.
func TestModelChoice(t *testing.T) {
	var body struct {
		MaxTokens int `json:"max_tokens"`
		Messages  []struct{ Content string }
	}
	reply, status := "", http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &body)
		rw.WriteHeader(status)
		json.NewEncoder(rw).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": reply}}}})
	}))
	defer srv.Close()
	c := NewHTTP(srv.URL+"/v1", "m")

	reply = `{"do":"quarrier","why":"stone sings to me"}`
	v := morning()
	v.Lacks, v.Friends = "storehouse", []string{"Ana", "Bea", "Oskar", "Tomas"}
	if got, err := c.Choose(v); err != nil || got != (sim.Choice{Do: "quarrier", Why: "stone sings to me", Source: "model"}) {
		t.Errorf("choice %+v, err %v", got, err)
	}
	if n := len(body.Messages[0].Content) + len(body.Messages[1].Content); n > 2200 {
		t.Errorf("the request is %d characters, want at most 2200", n)
	}
	if body.MaxTokens != 80 {
		t.Errorf("max_tokens %d, want 80", body.MaxTokens)
	}
	c.MaxTokens = 500
	c.Choose(v)
	if body.MaxTokens != 500 {
		t.Errorf("--llm-max-tokens 500 sent %d", body.MaxTokens)
	}
	for i, bad := range []struct {
		reply  string
		status int
	}{{`{"do":"king","why":"why not"}`, 200}, {`company`, 200}, {`{"do":"company"}`, 200}, {``, 500}} {
		reply, status = bad.reply, bad.status
		got, err := c.Choose(v)
		if err != nil || got.Source != "fallback" || !slices.Contains(sim.ShiftJobs, got.Do) || !strings.Contains(got.Why, "fallback") {
			t.Errorf("reply %q (%d): choice %+v, err %v; want a marked built-in choice", bad.reply, bad.status, got, err)
		}
		if n := c.FailureCount(); n != int64(i+1) {
			t.Errorf("reply %q: %d failures counted, want %d", bad.reply, n, i+1)
		}
	}
}

// An evening of rest restores nothing: the night does. A prompt that called
// rest "recover" sent half of Qwen's single villagers home alone; with the
// facts 81% of them chose company.
func TestEveningPromptIsHonestAboutRest(t *testing.T) {
	p := choicePrompt(evening())
	if strings.Contains(p, "recover") || !strings.Contains(p, "wake up fresh, whatever you choose") {
		t.Errorf("the evening prompt promises that rest restores energy:\n%s", p)
	}
}

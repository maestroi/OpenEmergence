package llm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"openemergence/internal/sim"
)

// The built-in lines of played villages keep their shape, and pass the check the
// model's lines have to pass.
func TestBuiltInTalkIsTrue(t *testing.T) {
	first := map[string]bool{}
	n := 0
	for seed := int64(1); seed <= 3; seed++ {
		w := sim.NewWorld(seed)
		w.SetRule("spread_day", 0) // pinning the talk lines of the unspread day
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
				lines := BuiltInTalk(v)
				if len(lines) < talkMin || len(lines) > talkMax {
					t.Fatalf("%d lines: %v", len(lines), lines)
				}
				for _, l := range lines {
					if l.Who != v.Pair[0].Name && l.Who != v.Pair[1].Name || l.Words == "" || len(l.Words) > talkChars {
						t.Errorf("a wrong line %+v", l)
					}
					if strings.Contains(l.Words, "%") {
						t.Errorf("not filled in: %q", l.Words)
					}
				}
				n++
				first[lines[0].Words] = true
			}
		}
	}
	if n < 100 || len(first) < 40 {
		t.Errorf("%d conversations begin in only %d ways", n, len(first))
	}
}

func TestReadTalkRefuses(t *testing.T) {
	v := sim.TalkView{Pair: [2]sim.TalkPerson{{Name: "Ada"}, {Name: "Bo"}}, Season: "summer", Food: 50}
	begun := []TalkLine{{"Ada", "Summer evenings are best."}}
	say := func(who, words string) string {
		return `{"lines":[{"who":"` + who + `","words":"` + words + `"}]}`
	}
	if lines, err := readTalk(say("Bo", "I like  them too."), v, begun); err != nil || lines[0].Words != "I like them too." {
		t.Errorf("good lines were refused: %v %v", lines, err)
	}
	for _, bad := range []string{
		"no JSON", `{"lines":[]}`, say("Cy", "Hello."), say("Bo", " "), say("Bo", strings.Repeat("a", talkChars+1)),
		say("Bo", "Summer evenings are best."), say("Bo", "The rain is cold."), say("Bo", "In winter we rest."),
		say("Bo", "The food is gone."), say("Bo", "I saw it."), say("Bo", "Let us ask Cyra."), say("Bo", "The road is long."),
	} {
		if lines, err := readTalk(bad, v, begun); err == nil {
			t.Errorf("accepted %v", lines)
		}
	}
}

// A decision doesn't wait for a conversation that has the only slot, and the
// conversation doesn't start while a decision has it.
func TestDecisionsGoBeforeTalk(t *testing.T) {
	t.Run("decision", func(t *testing.T) { goesBeforeTalk(t, true) })
	t.Run("plan", func(t *testing.T) { goesBeforeTalk(t, false) })
}

func goesBeforeTalk(t *testing.T, priority bool) {
	asked := make(chan struct{}, 8)
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		r.Body.Read(make([]byte, 1<<16)) // so that the server notices when the client leaves
		asked <- struct{}{}
		<-r.Context().Done()
	}))
	defer srv.Close()
	c := NewHTTP(srv.URL, "m")
	c.Parallel = 1
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := c.askBehind(ctx, "s", "u", 0, map[string]any{})
		done <- err
	}()
	<-asked // the conversation has the slot
	got := make(chan func(), 1)
	go func() { got <- c.acquire(priority) }()
	var release func()
	select {
	case release = <-got:
	case <-time.After(5 * time.Second):
		t.Fatal("the decision waits for a conversation")
	}
	select {
	case <-asked:
		t.Fatal("the conversation asked beside a decision")
	case <-time.After(200 * time.Millisecond):
	}
	release()
	select {
	case <-asked: // and goes on after it
	case <-time.After(5 * time.Second):
		t.Fatal("the conversation never went on")
	}
	cancel()
	if err := <-done; err == nil {
		t.Error("a stopped conversation gave no error")
	}
}

// The choice for the evening waits for a conversation, but not for long; other
// decisions don't wait for it.
func TestEveningWaitsForTalk(t *testing.T) {
	c := NewHTTP("http://unused", "m")
	c.Parallel, c.Timeout = 4, 1500*time.Millisecond // so it waits 0.5 s at most
	ask := func(patient bool) chan time.Duration {
		got, start := make(chan time.Duration, 1), time.Now()
		go func() {
			defer c.acquireAfterTalk(true, patient)()
			got <- time.Since(start)
		}()
		return got
	}
	if d := <-ask(true); d > 300*time.Millisecond {
		t.Errorf("waited %v while nobody talked", d)
	}
	c.speak(1)
	if d := <-ask(false); d > 300*time.Millisecond {
		t.Errorf("a decision of the day waited %v for a conversation", d)
	}
	if d := <-ask(true); d < 400*time.Millisecond || d > 2*time.Second {
		t.Errorf("the evening waited %v, want about 0.5 s", d)
	}
	got := ask(true)
	time.Sleep(100 * time.Millisecond)
	c.speak(-1)
	if d := <-got; d > 400*time.Millisecond {
		t.Errorf("the evening waited %v, the conversation was over after 0.1 s", d)
	}
}

// A friend's death is all two can talk about for a day, a child's for longer.
func TestGriefPasses(t *testing.T) {
	sad := func(as string, days int) (n int) {
		for lot := uint64(0); lot < 50; lot++ {
			v := sim.TalkView{Closer: true, Food: 20, Lot: lot, Pair: [2]sim.TalkPerson{
				{Name: "Ana", Job: "fisher", Lost: []sim.Kin{{Name: "Bo", As: as, Days: days}}}, {Name: "Cas", Job: "farmer"}}}
			if strings.Contains(talkPlan(v)[0].do+talkPlan(v)[1].do+BuiltInTalk(v)[0].Words, "Bo") {
				n++
			}
		}
		return n
	}
	if a, b, c := sad("friend", 1), sad("friend", 3), sad("child", 3); a < 40 || b == 0 || b > 35 || c < 40 {
		t.Errorf("of 50 talks about the dead: friend after a day %d, after three %d, child after three %d", a, b, c)
	}
}

// Somebody who listens can't hold a small server: the choice for the evening takes
// the only slot from a conversation, and the wait for it doesn't slow the days.
func TestEveningTakesTheSlot(t *testing.T) {
	c := NewHTTP("http://unused", "m")
	c.Parallel, c.Timeout = 1, 1500*time.Millisecond // it waits 0.5 s at most
	c.speak(1)
	defer c.speak(-1)
	talk, release, err := c.talkSlot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		<-talk.Done() // as send does
		release()
	}()
	got := make(chan func(), 1)
	go func() { got <- c.acquireAfterTalk(true, true) }()
	select {
	case free := <-got:
		free()
	case <-time.After(3 * time.Second):
		t.Fatal("a conversation keeps the only slot")
	}
	if w := c.TakeWindow(); w.MaxWait > 300*time.Millisecond {
		t.Errorf("the tuner sees a wait of %v because somebody listens", w.MaxWait)
	}
}

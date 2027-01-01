package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// talkModel answers every conversation with a line for each step it is given.
func talkModel(t *testing.T, asked *atomic.Int64, wait <-chan struct{}) *llm.HTTPClient {
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		var req struct {
			Format struct {
				Schema struct {
					Properties struct {
						Lines struct {
							Items []struct {
								Properties struct{ Who struct{ Enum []string } }
							} `json:"prefixItems"`
						}
					}
				}
			} `json:"response_format"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if wait != nil {
			select {
			case <-wait:
			case <-r.Context().Done():
				return
			}
		}
		var lines []llm.TalkLine
		for i, item := range req.Format.Schema.Properties.Lines.Items {
			lines = append(lines, llm.TalkLine{Who: item.Properties.Who.Enum[0], Words: "So" + strings.Repeat(", so", i) + " <b>then</b>."})
		}
		content, _ := json.Marshal(map[string]any{"lines": lines})
		json.NewEncoder(rw).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": string(content)}}}})
	}))
	t.Cleanup(srv.Close)
	c := llm.NewHTTP(srv.URL, "m")
	c.Parallel = 4
	return c
}

func stubWorld(seed int64) *sim.World {
	w := sim.NewWorld(seed)
	w.SetBrain(llm.NewStub(seed))
	return w
}

// evening plays the world until so many pairs talk.
func evening(t *testing.T, w *sim.World, pairs int) []sim.Talk {
	t.Helper()
	for range 5 * sim.DayTicks {
		w.Tick()
		if talks := w.Talks(); len(talks) >= pairs {
			return talks
		}
	}
	t.Fatalf("never %d conversations at once", pairs)
	return nil
}

func hear(t *testing.T, h http.Handler, a, b any) (int, []llm.TalkLine) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", fmt.Sprintf("/api/talk?a=%v&b=%v", a, b), nil))
	var got struct{ Lines []llm.TalkLine }
	if rec.Code == http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
	}
	return rec.Code, got.Lines
}

// Watching never changes the village: a world whose every conversation is read,
// by the model as long as it may and then built in, is the same after 10 days
// as one that nobody listens to.
func TestTalksLeaveTheWorldAlone(t *testing.T) {
	alone, watched := stubWorld(5), stubWorld(5)
	alone.NameVillage("same") // else the server gives the watched one a random name
	watched.NameVillage("same")
	var asked atomic.Int64
	h := http.NewServeMux()
	registerTalk(h, newWorldBox(watched), nil, newBrainPanel(llm.NewStub(5), talkModel(t, &asked, nil), newAskTracker()))
	heard := 0
	for watched.CurrentTick() < 10*sim.DayTicks {
		alone.Tick()
		watched.Tick()
		for _, talk := range watched.Talks() {
			if _, lines := hear(t, h, talk.A, talk.B); len(lines) < 3 || len(lines) > 6 {
				t.Fatalf("%d lines", len(lines))
			}
			heard++
		}
		if alone.StateHash() != watched.StateHash() {
			t.Fatalf("tick %d: the watched world is another one", watched.CurrentTick())
		}
	}
	if heard < 100 || asked.Load() == 0 {
		t.Fatalf("heard %d, the model was asked %d times: this proves nothing", heard, asked.Load())
	}
	a, _ := json.Marshal(alone.Snapshot())
	b, _ := json.Marshal(watched.Snapshot())
	if !bytes.Equal(a, b) {
		t.Error("the saves differ")
	}
}

func TestTalkIsWrittenOnceForAll(t *testing.T) {
	w := stubWorld(1)
	talk := evening(t, w, 1)[0]
	var asked atomic.Int64
	wait := make(chan struct{})
	var mu sync.Mutex
	h := http.NewServeMux()
	registerTalk(h, newWorldBox(w), &mu, newBrainPanel(llm.NewStub(1), talkModel(t, &asked, wait), newAskTracker()))
	answers := make([][]llm.TalkLine, 8)
	var wg sync.WaitGroup
	for i := range answers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a, b := talk.A, talk.B
			if i%2 == 1 {
				a, b = b, a
			}
			_, answers[i] = hear(t, h, a, b)
		}()
	}
	for asked.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	mu.Lock() // the world is free while the model writes
	mu.Unlock()
	close(wait)
	wg.Wait()
	if asked.Load() != 1 {
		t.Errorf("the model was asked %d times", asked.Load())
	}
	for _, lines := range answers {
		if fmt.Sprint(lines) != fmt.Sprint(answers[0]) || !strings.Contains(fmt.Sprint(lines), "<b>then</b>") {
			t.Errorf("not the model's conversation for all: %v", lines)
		}
	}
}

func TestTalkRefusesOthers(t *testing.T) {
	w := stubWorld(1)
	talks := evening(t, w, 2)
	var asked atomic.Int64
	h := http.NewServeMux()
	registerTalk(h, newWorldBox(w), nil, newBrainPanel(llm.NewStub(1), talkModel(t, &asked, nil), newAskTracker()))
	for _, bad := range [][2]any{{"Ada", talks[0].B}, {"", ""}, {"1;2", 3}} {
		if code, _ := hear(t, h, bad[0].(string), bad[1]); code != http.StatusBadRequest {
			t.Errorf("%v: %d", bad, code)
		}
	}
	for _, bad := range [][2]any{{talks[0].A, talks[1].B}, {talks[0].A, talks[0].A}, {-1, 999999}} {
		if code, lines := hear(t, h, bad[0], bad[1]); code != http.StatusOK || len(lines) != 0 {
			t.Errorf("%v: %d %v", bad, code, lines)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/talk?a=0&b=1", nil))
	if rec.Code != http.StatusMethodNotAllowed || asked.Load() != 0 {
		t.Errorf("POST answers %d, the model was asked %d times", rec.Code, asked.Load())
	}
}

func TestTalkFallsBack(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		http.Error(rw, "broken", http.StatusInternalServerError)
	}))
	defer srv.Close()
	for name, panel := range map[string]*brainPanel{
		"no panel": nil, "stub": newBrainPanel(llm.NewStub(1), nil, newAskTracker()),
		"failing model": newBrainPanel(llm.NewStub(1), llm.NewHTTP(srv.URL, "m"), newAskTracker()),
	} {
		w := stubWorld(1)
		talk := evening(t, w, 1)[0]
		h := http.NewServeMux()
		registerTalk(h, newWorldBox(w), nil, panel)
		if _, lines := hear(t, h, talk.A, talk.B); fmt.Sprint(lines) != fmt.Sprint(llm.BuiltInTalk(w.TalkView(talk))) {
			t.Errorf("%s: %v", name, lines)
		}
	}
}

func TestTalkLimits(t *testing.T) {
	r := &talkRoom{}
	now := time.Now()
	for i := range talksAMinute + 3 {
		if r.mayAsk(now) != (i < talksAMinute) {
			t.Errorf("request %d in a minute", i+1)
		}
	}
	if !r.mayAsk(now.Add(time.Minute)) {
		t.Error("refused a minute later")
	}

	w := stubWorld(1)
	talks := evening(t, w, talksAtOnce+1)
	var asked atomic.Int64
	wait := make(chan struct{})
	h := http.NewServeMux()
	registerTalk(h, newWorldBox(w), nil, newBrainPanel(llm.NewStub(1), talkModel(t, &asked, wait), newAskTracker()))
	var wg sync.WaitGroup
	for _, talk := range talks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			hear(t, h, talk.A, talk.B)
		}()
	}
	time.Sleep(300 * time.Millisecond)
	if asked.Load() != talksAtOnce {
		t.Errorf("%d conversations are written at once", asked.Load())
	}
	close(wait)
	wg.Wait()
}

// The page's own state names the talks, and its files are served.
func TestTalkOnThePage(t *testing.T) {
	w := stubWorld(1)
	talk := evening(t, w, 1)[0]
	srv := httptest.NewServer(newHandler(w))
	defer srv.Close()
	get := func(path string) string {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("%s: %d", path, res.StatusCode)
		}
		return string(b)
	}
	if want := fmt.Sprintf(`{"a":%d,"b":%d,"since":%d`, talk.A, talk.B, talk.Since); !strings.Contains(get("/api/state"), want) {
		t.Errorf("the state has no %s", want)
	}
	get("/talk.css")
	if js := get("/talk.js"); strings.Contains(js, "innerHTML") || !strings.Contains(get("/classic"), `src="/talk.js"`) {
		t.Error("the page doesn't have talk.js as it should")
	}
}

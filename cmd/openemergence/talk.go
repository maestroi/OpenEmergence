package main

// Conversations for whoever watches: /api/talk?a=ID&b=ID gives the words of two
// villagers who are talking now (sim/talk.go). The first page that asks has them
// written, every other page gets the same. The page may be open to strangers, so
// the only thing a request chooses is which conversation, and the model writes a
// limited number of them. Nothing of this goes back into the world.

import (
	"context"
	"net/http"
	"strconv"
	"sync"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

const (
	talksAtOnce  = 2                // conversations the model writes at the same time
	talksAMinute = 10               // and in one minute; the others get the built-in lines
	talkWait     = 15 * time.Second // then the built-in lines are there
)

// talkJSON is a conversation that goes on now, for /api/state.
type talkJSON struct {
	A     int  `json:"a"`
	B     int  `json:"b"`
	Since int  `json:"since"`         // with the two ids this names it
	Day   bool `json:"day,omitempty"` // begun by day, not in the evening
}

func talksOf(w *sim.World) []talkJSON {
	var out []talkJSON
	for _, t := range w.Talks() {
		out = append(out, talkJSON{t.A, t.B, t.Since, t.Day})
	}
	return out
}

type talkKey struct {
	world       *sim.World
	a, b, since int
}

// spokenTalk is a conversation that is written or being written: lines may be
// read once done is closed.
type spokenTalk struct {
	done  chan struct{}
	lines []llm.TalkLine
}

type talkRoom struct {
	mu      sync.Mutex
	spoken  map[talkKey]*spokenTalk
	asked   []time.Time   // when the model was asked, in the last minute
	writing chan struct{} // a place for each that may be written at once
}

// registerTalk adds the endpoint. A GET, as watchers may send nothing else.
func registerTalk(mux *http.ServeMux, box *worldBox, mu *sync.Mutex, panel *brainPanel) {
	room := &talkRoom{spoken: map[talkKey]*spokenTalk{}, writing: make(chan struct{}, talksAtOnce)}
	mux.HandleFunc("/api/talk", func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(rw, "GET only", http.StatusMethodNotAllowed)
			return
		}
		a, errA := strconv.Atoi(r.URL.Query().Get("a"))
		b, errB := strconv.Atoi(r.URL.Query().Get("b"))
		if errA != nil || errB != nil {
			http.Error(rw, "a and b must be the ids of two villagers", http.StatusBadRequest)
			return
		}
		s := room.hear(box, mu, panel, a, b)
		if s == nil { // they have just stopped, or never talked: no error, the page only came late
			writeJSON(rw, map[string]any{"lines": []llm.TalkLine{}})
			return
		}
		select {
		case <-s.done:
			writeJSON(rw, map[string]any{"lines": s.lines})
		case <-r.Context().Done():
		}
	})
}

// hear finds the conversation of a and b, and has it written when nobody asked
// for it before. nil: the two don't talk. The world is locked only while its
// facts are read.
func (t *talkRoom) hear(box *worldBox, mu *sync.Mutex, panel *brainPanel, a, b int) *spokenTalk {
	if mu != nil {
		mu.Lock()
		defer mu.Unlock()
	}
	w := box.get()
	for _, talk := range w.Talks() {
		if (talk.A != a || talk.B != b) && (talk.A != b || talk.B != a) {
			continue
		}
		t.mu.Lock()
		defer t.mu.Unlock()
		key := talkKey{w, talk.A, talk.B, talk.Since}
		if s := t.spoken[key]; s != nil {
			return s
		}
		for k := range t.spoken { // what nobody can ask for any more
			if k.world != w || w.CurrentTick()-k.since > sim.DayTicks {
				delete(t.spoken, k)
			}
		}
		s := &spokenTalk{done: make(chan struct{})}
		t.spoken[key] = s
		var model *llm.HTTPClient
		if panel != nil && panel.http != nil && panel.villageMode() == "model" && t.mayAsk(time.Now()) {
			model = panel.http
		}
		go t.write(s, w.TalkView(talk), model)
		return s
	}
	// They no longer talk: a conversation somebody already opened stays
	// readable to its last line after the two have parted, so return
	// the one being written or written for this pair.
	t.mu.Lock()
	defer t.mu.Unlock()
	for k, s := range t.spoken {
		if k.world == w && ((k.a == a && k.b == b) || (k.a == b && k.b == a)) {
			return s
		}
	}
	return nil
}

// mayAsk counts one more conversation for the model, false when this minute has
// had enough of them. The caller holds t.mu.
func (t *talkRoom) mayAsk(now time.Time) bool {
	for len(t.asked) > 0 && now.Sub(t.asked[0]) >= time.Minute {
		t.asked = t.asked[1:]
	}
	if len(t.asked) >= talksAMinute {
		return false
	}
	t.asked = append(t.asked, now)
	return true
}

// write fills in the words: the model's, or the built-in ones when there is no
// model, or it fails or takes too long.
func (t *talkRoom) write(s *spokenTalk, v sim.TalkView, model *llm.HTTPClient) {
	defer close(s.done)
	if model != nil {
		ctx, cancel := context.WithTimeout(context.Background(), talkWait)
		defer cancel()
		select {
		case t.writing <- struct{}{}:
			lines, err := model.Talk(ctx, v)
			<-t.writing
			if err == nil {
				s.lines = lines
				return
			}
		case <-ctx.Done():
		}
	}
	s.lines = llm.BuiltInTalk(v)
}

package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// What goes over the line: text is sent compressed, a browser that has an answer
// already gets "304 not modified", and the village state, which changes a little
// at every look, goes as what changed in it. checks/phone-bytes.sh measures it.

// tagOf names an answer by what is in it.
func tagOf(body []byte) string {
	h := sha256.Sum256(body)
	return base64.RawURLEncoding.EncodeToString(h[:12])
}

// lighter is put around everything serve answers.
func lighter(h http.Handler) http.Handler {
	var zipped sync.Map // the page's own files, by address: packed once for everybody
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Range") != "" {
			h.ServeHTTP(rw, r)
			return
		}
		lw := &lightWriter{ResponseWriter: rw}
		h.ServeHTTP(lw, r)
		if lw.through || !lw.started {
			return
		}
		body, head := lw.text.Bytes(), rw.Header()
		ours := head.Get("ETag") == webTag() // a file of this build: it never changes
		if head.Get("ETag") == "" && head.Get("Cache-Control") != "no-store" {
			head.Set("ETag", `W/"`+tagOf(body)+`"`)
			if head.Get("Cache-Control") == "" {
				head.Set("Cache-Control", "private, no-cache") // keep it, and ask each time
			}
		}
		if head.Get("Vary") == "" {
			head.Set("Vary", "Accept-Encoding")
		}
		if tag := head.Get("ETag"); tag != "" && strings.Contains(r.Header.Get("If-None-Match"), tag) {
			head.Del("Content-Type")
			head.Del("Content-Length")
			rw.WriteHeader(http.StatusNotModified)
			return
		}
		if len(body) > 200 && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			if z, ok := zipped.Load(r.URL.Path); ours && ok {
				body = z.([]byte)
			} else {
				body = gzipped(body)
				if ours {
					zipped.Store(r.URL.Path, body)
				}
			}
			head.Set("Content-Encoding", "gzip")
			head.Del("Accept-Ranges")
		}
		head.Set("Content-Length", strconv.Itoa(len(body)))
		rw.Write(body)
	})
}

func gzipped(b []byte) []byte {
	var z bytes.Buffer
	w := gzip.NewWriter(&z)
	w.Write(b)
	w.Close()
	return z.Bytes()
}

// lightWriter keeps a good answer in text back until it is whole. Anything else
// (an error, a picture, what is compressed already) goes straight through.
type lightWriter struct {
	http.ResponseWriter
	started, through bool
	text             bytes.Buffer
}

func (w *lightWriter) WriteHeader(code int) {
	if w.started {
		return
	}
	w.started = true
	kind, h := w.Header().Get("Content-Type"), w.Header()
	text := strings.HasPrefix(kind, "text/") || strings.Contains(kind, "json") || strings.Contains(kind, "javascript") || strings.Contains(kind, "xml")
	if w.through = code != http.StatusOK || !text || h.Get("Content-Encoding") != ""; w.through {
		w.ResponseWriter.WriteHeader(code)
	}
}

func (w *lightWriter) Write(b []byte) (int, error) {
	if !w.started {
		if w.Header().Get("Content-Type") == "" {
			w.Header().Set("Content-Type", http.DetectContentType(b))
		}
		w.WriteHeader(http.StatusOK)
	}
	if w.through {
		return w.ResponseWriter.Write(b)
	}
	return w.text.Write(b)
}

// ---- the village state ------------------------------------------------------

// sentStates remembers the last states that went out, so that a page that names
// the one it has gets what changed since.
// ponytail: 16 MB of them, over 200 for a town; a page that asks later than that
// gets the whole state once.
type sentStates struct {
	mu   sync.Mutex
	list []sentState
	size int
}

type sentState struct {
	tag, world string // world: only states of one world on one map are compared
	body       []byte
}

func (s *sentStates) keep(n sentState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if slices.ContainsFunc(s.list, func(o sentState) bool { return o.tag == n.tag }) {
		return
	}
	s.list, s.size = append(s.list, n), s.size+len(n.body)
	for s.size > 16<<20 && len(s.list) > 1 {
		s.size -= len(s.list[0].body)
		s.list = slices.Delete(s.list, 0, 1)
	}
}

func (s *sentStates) find(tag, world string) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, o := range s.list {
		if o.tag == tag && o.world == world {
			return o.body
		}
	}
	return nil
}

// stateReply answers /api/state?since=TAG: the whole state or, when the server
// still knows the one called TAG, a patch on it. web/state.js puts it together.
type stateReply struct {
	Tag    string          `json:"tag"`
	State  json.RawMessage `json:"state,omitempty"`
	Ground *groundJSON     `json:"ground,omitempty"` // with a whole state, unless the page named the map
	Patch  any             `json:"patch,omitempty"`  // left out when nothing changed
}

type groundJSON struct {
	Tiles []int `json:"tiles"`
	Soil  []int `json:"soil,omitempty"`
	Stony []int `json:"stony,omitempty"`
}

func (s *sentStates) reply(since, world string, body []byte, ground *groundJSON) stateReply {
	a := stateReply{Tag: tagOf(body)}
	old := s.find(since, world)
	s.keep(sentState{a.Tag, world, body})
	if old == nil {
		a.State, a.Ground = body, ground
	} else if since != a.Tag {
		a.Patch = patchOf(old, body)
	}
	return a
}

// patchOf says how a becomes b, both JSON; nil when they are the same. [v]: it is
// v now. An object is patched by name and a list by place, and a name that is gone
// has a 0. A list that has grown, shrunk or moved says first, under "", which runs
// of the old one it is made of: [from, count], and [-1, count] for places that are
// new. Only what differs is taken apart.
func patchOf(a, b json.RawMessage) any {
	if bytes.Equal(a, b) {
		return nil
	}
	p := map[string]any{}
	switch whole := []any{b}; {
	case a[0] == '{' && b[0] == '{':
		var old, now map[string]json.RawMessage
		if json.Unmarshal(a, &old) != nil || json.Unmarshal(b, &now) != nil {
			return whole
		}
		for k := range old {
			if _, ok := now[k]; !ok {
				p[k] = 0
			}
		}
		for k, v := range now {
			if was, ok := old[k]; !ok {
				p[k] = []any{v}
			} else if d := patchOf(was, v); d != nil {
				p[k] = d
			}
		}
	case a[0] == '[' && b[0] == '[':
		var old, now []json.RawMessage
		if json.Unmarshal(a, &old) != nil || json.Unmarshal(b, &now) != nil || len(old) == 0 || len(now) == 0 {
			return whole
		}
		from, runs := placesOf(old, now), [][2]int{}
		for j, i := range from {
			if j > 0 && (i < 0 && from[j-1] < 0 || i > 0 && i == from[j-1]+1) {
				runs[len(runs)-1][1]++
			} else {
				runs = append(runs, [2]int{i, 1})
			}
			if i < 0 {
				p[strconv.Itoa(j)] = []any{now[j]}
			} else if d := patchOf(old[i], now[j]); d != nil {
				p[strconv.Itoa(j)] = d
			}
		}
		if len(runs) > 2+len(now)/4 {
			return whole // shuffled: shorter as it is
		}
		if len(runs) > 1 || runs[0] != [2]int{0, len(old)} {
			p[""] = runs
		}
	default:
		return whole
	}
	return p
}

// placesOf finds for everything in b where it was in a, -1 when it is new: by its
// id, or by being the same, or else by following what came before it.
func placesOf(a, b []json.RawMessage) []int {
	name := func(v json.RawMessage) string {
		if bytes.HasPrefix(v, []byte(`{"id":`)) {
			id, _, _ := bytes.Cut(v, []byte(","))
			return string(id)
		}
		return string(v)
	}
	at, used, from := map[string][]int{}, make([]bool, len(a)), make([]int, len(b))
	for i, v := range a {
		k := name(v)
		at[k] = append(at[k], i)
	}
	for j, v := range b {
		k := name(v)
		from[j] = -1
		if l := at[k]; len(l) > 0 {
			from[j], at[k], used[l[0]] = l[0], l[1:], true
		}
	}
	for j := range b {
		if from[j] < 0 {
			i := 0
			if j > 0 {
				i = from[j-1] + 1
			}
			if i < len(a) && !used[i] {
				from[j], used[i] = i, true
			}
		}
	}
	return from
}

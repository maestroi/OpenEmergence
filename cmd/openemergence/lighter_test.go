package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

func parsed(b []byte) (v any) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	d.Decode(&v)
	return v
}

// patched is web/state.js in Go; checks/phone-bytes.sh holds the real one
// against the server.
func patched(old, p any) any {
	if v, ok := p.([]any); ok {
		return v[0]
	}
	patch := p.(map[string]any)
	if a, ok := old.([]any); ok {
		b := append([]any{}, a...)
		if runs, ok := patch[""].([]any); ok {
			b = nil
			for _, r := range runs {
				i, _ := r.([]any)[0].(json.Number).Int64()
				n, _ := r.([]any)[1].(json.Number).Int64()
				for ; n > 0; n-- {
					if i < 0 {
						b = append(b, nil)
					} else {
						b, i = append(b, a[i]), i+1
					}
				}
			}
		}
		for k, v := range patch {
			if k != "" {
				j, _ := strconv.Atoi(k)
				b[j] = patched(b[j], v)
			}
		}
		return b
	}
	o, _ := old.(map[string]any)
	b := map[string]any{}
	for k, v := range o {
		b[k] = v
	}
	for k, v := range patch {
		if v == json.Number("0") {
			delete(b, k)
		} else {
			b[k] = patched(b[k], v)
		}
	}
	return b
}

// A patch makes of the old value exactly the new one, and holds no more than
// what is new.
func TestPatchOf(t *testing.T) {
	for _, c := range []struct{ a, b, want string }{
		{`{"x":1,"y":[1,2]}`, `{"x":1,"y":[1,2]}`, `null`},
		{`{"x":1,"y":2}`, `{"x":3,"z":null}`, `{"x":[3],"y":0,"z":[null]}`},
		{`[1,2,3]`, `[1,9,3]`, `{"1":[9]}`},
		{`["c","b","a"]`, `["d","c","b"]`, `{"":[[-1,1],[0,2]],"0":["d"]}`}, // the feed moves on
		{`[[1,2],[3,4]]`, `[[1,2],[3,4],[5,6]]`, `{"":[[0,2],[-1,1]],"2":[[5,6]]}`},
		{`[{"id":1,"h":5},{"id":2,"h":5},{"id":3,"h":5}]`, `[{"id":1,"h":6},{"id":3,"h":5}]`, `{"":[[0,1],[2,1]],"0":{"h":[6]}}`}, // somebody is gone
		{`[{"x":1,"n":1},{"x":2,"n":1}]`, `[{"x":1,"n":2},{"x":2,"n":1}]`, `{"0":{"n":[2]}}`},
		{`[]`, `[1]`, `[[1]]`}, {`[1]`, `[]`, `[[]]`}, {`{"a":[]}`, `{"a":[]}`, `null`}, {`{"a":{"b":1}}`, `{"a":null}`, `{"a":[null]}`},
		{`[1,2,3,4,5]`, `[5,4,3,2,1]`, `[[5,4,3,2,1]]`},
	} {
		got, _ := json.Marshal(patchOf([]byte(c.a), []byte(c.b)))
		if string(got) != c.want {
			t.Errorf("%s → %s: %s, want %s", c.a, c.b, got, c.want)
		}
		if p := parsed(got); p != nil && !reflect.DeepEqual(patched(parsed([]byte(c.a)), p), parsed([]byte(c.b))) {
			t.Errorf("%s patched with %s is not %s", c.a, got, c.b)
		}
	}
}

// A page that names the state it has gets only what changed, and puts the same
// village together as one that asks for everything.
func TestStateSince(t *testing.T) {
	w := sim.NewWorld(3)
	h := lighter(newHandler(w))
	get := func(path string) []byte {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		return rec.Body.Bytes()
	}
	type reply struct{ tag, state, ground, patch any }
	ask := func(q string) reply {
		m := parsed(get("/api/state?since=" + q)).(map[string]any)
		return reply{m["tag"], m["state"], m["ground"], m["patch"]}
	}
	a := ask("")
	if a.state == nil || a.ground == nil || a.patch != nil {
		t.Fatal("the first answer is not the whole state with its ground")
	}
	village, tag, all, sent := a.state, a.tag.(string), 0, 0
	mapID := village.(map[string]any)["map"].(string)
	for i := 0; i < 400; i++ {
		for n := 0; n < 1+i%9; n++ {
			w.Tick()
		}
		a := ask(tag + "&map=" + mapID)
		if a.state != nil || a.ground != nil {
			t.Fatalf("look %d: the whole state went out again", i)
		}
		if a.patch != nil {
			village = patched(village, a.patch)
		}
		tag = a.tag.(string)
		full := get("/api/state?map=" + mapID)
		if !reflect.DeepEqual(village, parsed(full)) {
			t.Fatalf("look %d: the village put together is not the server's", i)
		}
		p, _ := json.Marshal(a.patch)
		all, sent = all+len(full), sent+len(p)
	}
	if sent*5 > all {
		t.Errorf("the patches are %d bytes of %d", sent, all)
	}
	if a := ask(tag); a.state != nil || a.patch != nil {
		t.Error("nothing changed, and something was sent")
	}
	if a := ask("somethingelse&map=" + mapID); a.state == nil || a.ground != nil {
		t.Error("a state the server doesn't know: want the whole one, without the ground the page has")
	}
}

// Text goes out compressed for who can read that, once, and everything else as it is.
func TestLighter(t *testing.T) {
	h := lighter(newHandler(sim.NewWorld(1)))
	get := func(method, path string, head ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		for i := 0; i+1 < len(head); i += 2 {
			r.Header.Set(head[i], head[i+1])
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec
	}
	for _, p := range []string{"/", "/classic", "/game", "/app.js", "/game/game.css", "/vendor/three/three.module.js", "/api/state", "/api/discoveries", "/api/families"} {
		plain := get("GET", p)
		if plain.Code != 200 || plain.Header().Get("Content-Encoding") != "" {
			t.Errorf("%s, plain: %d %v", p, plain.Code, plain.Header())
		}
		for range [2]int{} { // the second time it is packed already
			z := get("GET", p, "Accept-Encoding", "gzip, br")
			size := strconv.Itoa(z.Body.Len())
			r, err := gzip.NewReader(z.Body)
			if err != nil || z.Header().Get("Content-Encoding") != "gzip" || z.Header().Get("Content-Length") != size {
				t.Fatalf("%s is not compressed: %v %v", p, err, z.Header())
			}
			if b, _ := io.ReadAll(r); string(b) != plain.Body.String() {
				t.Errorf("%s, unpacked, is something else", p)
			}
			if again := get("GET", p, "Accept-Encoding", "gzip", "If-None-Match", z.Header().Get("ETag")); again.Code != http.StatusNotModified || again.Body.Len() != 0 {
				t.Errorf("%s again: %d, %d bytes", p, again.Code, again.Body.Len())
			}
		}
	}
	if r := get("GET", "/no/such/file", "Accept-Encoding", "gzip"); r.Code != 404 {
		t.Errorf("a missing file: %d", r.Code)
	}
	if r := get("POST", "/api/pause", "Accept-Encoding", "gzip"); !strings.Contains(r.Body.String(), "paused") {
		t.Errorf("a POST: %q", r.Body)
	}
}

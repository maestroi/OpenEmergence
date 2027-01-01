package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// "/" is the 3D game where the models are and the 2D page where they are not;
// OPENEMERGENCE_PAGE chooses one by hand, and /game and /classic are always there.
func TestPageByModels(t *testing.T) {
	with, without := t.TempDir(), t.TempDir()
	for _, f := range modelFiles {
		f = filepath.Join(with, f)
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	h := newHandler(sim.NewWorld(1))
	get := func(path string, head ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		for i := 0; i+1 < len(head); i += 2 {
			r.Header.Set(head[i], head[i+1])
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec
	}
	is := func(path string) string {
		if b := get(path).Body.String(); strings.Contains(b, "/game/main.js") {
			return "game"
		} else if strings.Contains(b, "/app.js") {
			return "classic"
		}
		return "neither"
	}
	for _, c := range []struct{ dir, page, want string }{
		{with, "", "game"}, {without, "", "classic"},
		{with, "classic", "classic"}, {without, "game", "game"},
		{without + "/nowhere", "", "classic"},
	} {
		t.Setenv("OE_3DASSETS", c.dir)
		t.Setenv("OPENEMERGENCE_PAGE", c.page)
		if is("/") != c.want || is("/index.html") != c.want || is("/game") != "game" || is("/classic") != "classic" {
			t.Errorf("models %v, OPENEMERGENCE_PAGE=%q: / is %s, want %s", c.dir == with, c.page, is("/"), c.want)
		}
		if has := strings.TrimSpace(get("/3dassets/").Body.String()) == "true"; has != (c.dir == with) {
			t.Errorf("the page is told that there are models: %v, in %s", has, c.dir)
		}
	}

	file := get("/game/main.js")
	if again := get("/game/main.js", "If-None-Match", file.Header().Get("ETag")); file.Code != 200 || again.Code != http.StatusNotModified {
		t.Errorf("a page file, and the same again: %d, %d", file.Code, again.Code)
	}

	// Models: kept for a week, checked after that, packed for who can unpack.
	t.Setenv("OPENEMERGENCE_PAGE", "")
	t.Setenv("OE_3DASSETS", with)
	house := "/3dassets/Ultimate%20Fantasy%20RTS%20-%20Aug%202022/glTF/Houses_SecondAge_1_Level1.gltf"
	first := get(house)
	if first.Code != 200 || !strings.Contains(first.Header().Get("Cache-Control"), "max-age=") || first.Header().Get("Last-Modified") == "" {
		t.Errorf("a model: %d %v", first.Code, first.Header())
	}
	if again := get(house, "If-Modified-Since", first.Header().Get("Last-Modified")); again.Code != http.StatusNotModified {
		t.Errorf("an unchanged model again: %d", again.Code)
	}
	var z bytes.Buffer
	gz := gzip.NewWriter(&z)
	gz.Write([]byte("{}"))
	gz.Close()
	if err := os.WriteFile(filepath.Join(with, modelFiles[3]+".gz"), z.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	if small := get(house, "Accept-Encoding", "gzip, br"); small.Header().Get("Content-Encoding") != "gzip" {
		t.Errorf("the packed model is not used: %v", small.Header())
	} else if r, err := gzip.NewReader(small.Body); err != nil {
		t.Error(err)
	} else if b, _ := io.ReadAll(r); string(b) != "{}" {
		t.Errorf("unpacked: %q", b)
	}
	if plain := get(house); plain.Header().Get("Content-Encoding") != "" || plain.Body.String() != "{}" {
		t.Errorf("who can't unpack gets %v %q", plain.Header(), plain.Body)
	}
	if out := get("/3dassets/..%2f..%2f..%2fetc%2fpasswd"); out.Code == 200 {
		t.Error("a file from outside the folder")
	}

	// A folder that lost one of them does not count.
	os.Remove(filepath.Join(with, modelFiles[0]))
	if is("/") != "classic" || get(house).Code != 404 {
		t.Error("half a folder should not put the 3D page first")
	}
}

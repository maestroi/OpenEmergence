package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func sizedWorld(size, ticks int) *sim.World {
	w := sim.NewWorldSized(1, 20, 1, size)
	w.SetBrain(llm.NewStub(1))
	for i := 0; i < ticks; i++ {
		w.Tick()
	}
	return w
}

func getState(t *testing.T, url string) (st struct {
	Tiles []int
	Size  int
	Map   string
	Tick  int
}) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestMapSizeRun(t *testing.T) {
	dir := t.TempDir()
	save, metrics := filepath.Join(dir, "s.json"), filepath.Join(dir, "m.json")
	for _, size := range []int{0, 64, 96, 128} { // 0: no flag
		args, want := []string{"--seed", "3", "--ticks", "200", "--save", save, "--metrics", metrics}, size
		if size == 0 {
			want = 64
		} else {
			args = append(args, "--map-size", fmt.Sprint(size))
		}
		if out, code := captureRun(t, args...); code != 0 {
			t.Fatalf("size %d: run exited %d: %s", size, code, out)
		}
		w, err := loadSaveFile(save)
		if err != nil {
			t.Fatal(err)
		}
		var m struct {
			MapSize int `json:"map_size"`
			Terrain map[string]int
		}
		if b, err := os.ReadFile(metrics); err != nil || json.Unmarshal(b, &m) != nil {
			t.Fatalf("metrics: %v", err)
		}
		if w.Size() != want || m.MapSize != want || m.Terrain["grass"]+m.Terrain["tree"]+m.Terrain["water"] != want*want {
			t.Errorf("--map-size %d: the save says %d, the metrics %d with terrain %v", size, w.Size(), m.MapSize, m.Terrain)
		}
		var out bytes.Buffer
		if code := replay([]string{save}, &out); code != 0 || !strings.Contains(out.String(), "replay ok") {
			t.Errorf("--map-size %d: replay exited %d: %s", size, code, out.String())
		}
	}
}

func TestMapSizeRefused(t *testing.T) {
	vary := writeVary(t, `[{"name":"a"}]`)
	for _, bad := range []string{"0", "65", "256", "-64"} {
		if code := run([]string{"--ticks", "1", "--map-size", bad}); code != 2 {
			t.Errorf("run --map-size %s exited %d, want 2", bad, code)
		}
		if code := serve([]string{"--port", "0", "--map-size", bad}); code != 2 {
			t.Errorf("serve --map-size %s exited %d, want 2", bad, code)
		}
		var out, errs bytes.Buffer
		if code := sweepTo(&out, &errs, []string{"--vary", vary, "--ticks", "1", "--map-size", bad}); code != 2 || !strings.Contains(errs.String(), "64, 96 or 128") {
			t.Errorf("sweep --map-size %s exited %d and says %q", bad, code, errs.String())
		}
	}
}

func TestMapSizeSweep(t *testing.T) {
	vary := writeVary(t, `[{"name":"a"}]`)
	var out, errs bytes.Buffer
	if code := sweepTo(&out, &errs, []string{"--vary", vary, "--seeds", "1", "--ticks", "1440", "--map-size", "96"}); code != 0 {
		t.Fatalf("sweep exited %d: %s", code, errs.String())
	}
	w := sizedWorld(96, 1440)
	if want := fmt.Sprintf("a seed 1: alive=%d ", w.Survivors()); !strings.Contains(errs.String(), want) || !strings.Contains(errs.String(), fmt.Sprintf(" births=%d ", w.Births())) {
		t.Errorf("the sweep says %q, a run on 96 has %d alive and %d births", errs.String(), w.Survivors(), w.Births())
	}
}

// The tiles never change while a world lives, so the page asks for them once:
// ?map= names the map it has.
func TestMapSizeStateSendsTilesWhenNeeded(t *testing.T) {
	srv := newM2cHandler(t, sizedWorld(128, 0))
	defer srv.Close()
	full := getState(t, srv.URL+"/api/state")
	if full.Size != 128 || len(full.Tiles) != 128*128 || full.Map == "" {
		t.Fatalf("the full answer has size %d, %d tiles, map %q", full.Size, len(full.Tiles), full.Map)
	}
	if st := getState(t, srv.URL+"/api/state?map="+full.Map); len(st.Tiles) != 0 || st.Map != full.Map || st.Size != 128 {
		t.Errorf("a page that has the map gets %d tiles, map %q, size %d", len(st.Tiles), st.Map, st.Size)
	}
	for _, other := range []string{"", "x"} {
		if st := getState(t, srv.URL+"/api/state?map="+other); len(st.Tiles) != 128*128 {
			t.Errorf("a page with map %q gets %d tiles", other, len(st.Tiles))
		}
	}
	// another world: the page's map is out of date
	for _, c := range []struct {
		body string
		size int
	}{{`{"seed":1,"villagers":20,"size":96}`, 96}, {`{"seed":1,"villagers":20}`, 64}, {`{"seed":2,"villagers":20,"size":64}`, 64}} {
		before := getState(t, srv.URL+"/api/state").Map
		if code, text := adminPost(t, srv, "/api/admin/world", c.body); code != 200 {
			t.Fatalf("new world %s: %d %s", c.body, code, text)
		}
		if st := getState(t, srv.URL+"/api/state?map="+before); st.Size != c.size || len(st.Tiles) != c.size*c.size || st.Map == before {
			t.Errorf("after new world %s the page gets size %d, %d tiles, map %q (had %q)", c.body, st.Size, len(st.Tiles), st.Map, before)
		}
	}
	if code, text := adminPost(t, srv, "/api/admin/world", `{"seed":1,"villagers":20,"size":100}`); code != 400 || !strings.Contains(text, "64, 96 or 128") {
		t.Errorf("a new world of size 100 answers %d %q", code, text)
	}
	if st := getState(t, srv.URL+"/api/state"); st.Size != 64 {
		t.Errorf("a refused new world replaced the map: size %d", st.Size)
	}
}

// The page draws and selects on a map of every size; it takes the size from
// the tiles it gets.
func TestMapSizePage(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available")
	}
	root := filepath.Join("..", "..")
	for _, size := range sim.MapSizes {
		w := sizedWorld(size, 0)
		st := stateOf(w, nil)
		v := &st.Villagers[0]
		v.X, v.Y = size-2, size-2 // the far corner, off a smaller map
		for i := range st.Villagers[1:] {
			st.Villagers[i+1].X, st.Villagers[i+1].Y = 1, 1
		}
		b, err := json.Marshal(st)
		if err != nil {
			t.Fatal(err)
		}
		state := filepath.Join(t.TempDir(), "state.json")
		if err := os.WriteFile(state, b, 0o644); err != nil {
			t.Fatal(err)
		}
		for _, win := range [][2]int{{1280, 800}, {390, 844}} {
			draw := func(taps ...string) (sum struct {
				Sprites    map[string]int
				Texts      map[string]string
				Canvas     struct{ W, H int }
				StageScale float64
			}) {
				args := append([]string{filepath.Join(root, "tools", "oe-mapshot"), filepath.Join(root, "web", "app.js"), state, "--width", fmt.Sprint(win[0]), "--height", fmt.Sprint(win[1])}, taps...)
				out, err := exec.Command(node, args...).CombinedOutput()
				if err == nil {
					err = json.Unmarshal(out, &sum)
				}
				if err != nil {
					t.Fatalf("%v\n%s", err, out)
				}
				return sum
			}
			at := []string{"--tap", fmt.Sprint(v.X*8 + 4), fmt.Sprint(v.Y*8 + 4)} // the tool counts 8 a square
			sum := draw(at...)
			land := w.TerrainCounts()
			for label, n := range map[string]int{"grass": land["grass"], "tree": land["tree"], "river": land["water"]} {
				if sum.Sprites[label] != n {
					t.Errorf("%d in %v: %d %s sprites, want %d", size, win, sum.Sprites[label], label, n)
				}
			}
			if !strings.Contains(sum.Texts["sel"], v.Name) {
				t.Errorf("%d in %v: a tap on %s in the far corner selects %q", size, win, v.Name, sum.Texts["sel"])
			}
			ground := append(at, "--tap", fmt.Sprint((size-1)*8+4), fmt.Sprint(4*8)) // the edge of the ground is ground too
			if got := draw(ground...).Texts["sel"]; got != "" {
				t.Errorf("%d in %v: %q is still selected after a tap on the ground at the edge", size, win, got)
			}
			fit := draw("--click", "fit")
			if want := float64(min(fit.Canvas.W, fit.Canvas.H)) / float64(size*16); fit.StageScale != want {
				t.Errorf("%d in %v: the whole map shows at scale %v, want %v", size, win, fit.StageScale, want)
			}
		}
	}
}

// No fixed 64 is left in what runs: the size of a map is a property of a world.
func TestMapSizeNoFixedSize(t *testing.T) {
	number := regexp.MustCompile(`\b(63|64|4095|4096|1024)\b`)
	allowed := regexp.MustCompile(`DefaultMapSize += 64|, 10, 64\)|1-64 letters|\{0,63\}|attempt < (64|4096)|64, 96 or 128|64\|96\|128|<option value="64"|width:64px|characters: \[`)
	files := []string{filepath.Join("..", "..", "web", "app.js"), filepath.Join("..", "..", "web", "index.html"), filepath.Join("..", "..", "web", "art", "manifest.js")}
	for _, dir := range []string{".", filepath.Join("..", "..", "internal", "sim"), filepath.Join("..", "..", "internal", "llm")} {
		more, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, more...)
	}
	comment := regexp.MustCompile(`^\s*(//|\*|<!--)`)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		r, err := os.Open(f)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			line, _, _ = strings.Cut(line, " // ")
			if number.MatchString(line) && !allowed.MatchString(line) && !comment.MatchString(line) {
				t.Errorf("%s:%d: a fixed size? %s", f, i+1, strings.TrimSpace(line))
			}
		}
	}
}

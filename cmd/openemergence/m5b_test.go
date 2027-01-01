package main

// M5b (GOAL.md L10/L12/L32): POST /api/save writes the world (seed, tick,
// decisions, god actions) to a JSON file and reports its path; serve --load
// continues that world where it stopped; run --save writes a save; the
// page's Save button posts /api/save and shows the file's path in the panel.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestM5bSaveEndpoint: POST /api/save writes the save file and answers
// {"path": ...} (the PLAN contract); the file itself is read back here as
// the contract JSON: seed, tick, rng, tiles, villagers, decisions[{tick,
// villager, ...}] and god (GOAL.md L10/L32).
func TestM5bSaveEndpoint(t *testing.T) {
	w := sim.NewWorld(5)
	pinOldWorld(t, w) // T3a: the decisions golden measures the ask-driven world (the rules-less world lives by thriving)
	w.SetBrain(llm.NewStub(5))
	for i := 0; i < 20; i++ {
		w.Tick()
	}
	p := filepath.Join(t.TempDir(), "save.json")
	srv := httptest.NewServer(newHandlerLocked(w, nil, &paceCtrl{speed: 1}, p, nil))
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/api/save", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/save: want 200, got %d", resp.StatusCode)
	}
	var out struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.Path != p {
		t.Fatalf("response path %q != saved file %q", out.Path, p)
	}
	b, err := os.ReadFile(p) // the raw file, not the handler's reply
	if err != nil {
		t.Fatalf("save file: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("save file is not JSON: %v", err)
	}
	if doc["seed"] != float64(5) {
		t.Errorf("save seed: %v, want 5", doc["seed"])
	}
	if doc["tick"] != float64(20) {
		t.Errorf("save tick: %v, want 20", doc["tick"])
	}
	if _, ok := doc["rng"]; !ok {
		t.Error("save must carry the rng")
	}
	tiles, _ := doc["tiles"].([]any)
	if len(tiles) != 4096 {
		t.Errorf("save tiles: %d, want 4096", len(tiles))
	}
	vs, _ := doc["villagers"].([]any)
	if len(vs) != 20 {
		t.Errorf("save villagers: %d, want 20", len(vs))
	}
	dec, _ := doc["decisions"].([]any)
	if len(dec) == 0 {
		t.Fatal("save must carry the decisions (GOAL.md L32)")
	}
	for i, d := range dec {
		m, ok := d.(map[string]any)
		if !ok || m["tick"] == nil || m["villager"] == nil || m["action"] == nil {
			t.Fatalf("decision %d must carry tick, villager and action: %v", i, d)
		}
	}
	if _, ok := doc["god"]; !ok {
		t.Error("save must carry the god actions")
	}
}

// TestM5bLoadContinuesSavedWorld: loadSaveFile restores the world exactly
// (hash, tick, rain) and it continues from there (GOAL.md: serve --load
// continues a saved world where it stopped).
func TestM5bLoadContinuesSavedWorld(t *testing.T) {
	w := sim.NewWorld(5)
	w.SetBrain(llm.NewStub(5))
	for i := 0; i < 50; i++ {
		w.Tick()
	}
	w.Rain()
	p := filepath.Join(t.TempDir(), "save.json")
	if err := writeSaveFile(p, w); err != nil {
		t.Fatal(err)
	}
	w2, err := loadSaveFile(p)
	if err != nil {
		t.Fatalf("loadSaveFile: %v", err)
	}
	if w2.Seed() != 5 {
		t.Fatalf("loaded seed %d, want 5", w2.Seed())
	}
	if w2.CurrentTick() != 50 {
		t.Fatalf("loaded tick %d, want 50", w2.CurrentTick())
	}
	if w2.StateHash() != w.StateHash() {
		t.Fatalf("loaded hash %016x != saved %016x", w2.StateHash(), w.StateHash())
	}
	if !w2.IsRaining() {
		t.Error("the loaded world must still be raining where it stopped")
	}
	w2.Tick()
	if w2.CurrentTick() != 51 {
		t.Fatalf("loaded world must continue: tick %d, want 51", w2.CurrentTick())
	}
}

// TestM5bRunSaveFlag: run --save FILE writes a save whose state hash equals
// the run's own state line (GOAL.md L12/L32).
func TestM5bRunSaveFlag(t *testing.T) {
	p := filepath.Join(t.TempDir(), "save.json")
	out, code := captureRun(t, "--seed", "1", "--ticks", "30", "--rules", oldWorldRules(t), "--save", p)
	if code != 0 {
		t.Fatalf("run --save exited %d: %s", code, out)
	}
	w, err := loadSaveFile(p)
	if err != nil {
		t.Fatalf("loadSaveFile: %v", err)
	}
	if w.Seed() != 1 || w.CurrentTick() != 30 {
		t.Fatalf("save seed/tick %d/%d, want 1/30", w.Seed(), w.CurrentTick())
	}
	line := stateLine(out)
	h, err := strconv.ParseUint(strings.TrimPrefix(line, "state: "), 16, 64)
	if err != nil {
		t.Fatalf("no state line in run output %q", out)
	}
	if w.StateHash() != h {
		t.Fatalf("save hash %016x != run hash %016x", w.StateHash(), h)
	}
	if len(w.Decisions()) == 0 {
		t.Fatal("run --save must record the decisions")
	}
}

// TestM5bPageSaveHeadless: the real web/app.js driven headlessly via
// oe-mapshot — the Save button POSTs /api/save and the panel shows the
// file's path (GOAL.md L10: "shows the file's path in the panel"); the
// served page carries the button and the path element.
func TestM5bPageSaveHeadless(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless page drive needs it")
	}
	root := filepath.Join("..", "..")
	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")
	b, err := json.Marshal(map[string]any{
		"tick": 5, "day": 0, "time": "00:50",
		"tiles": make([]int, 4096), "bushes": []any{}, "rain": false,
		"field": []any{}, "villagers": []any{}, "feed": []any{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, b, 0o644); err != nil {
		t.Fatal(err)
	}
	reply := `{"path":"/tmp/opencode/oe-mapshot-save.json"}`
	out, err := exec.Command(node,
		filepath.Join(root, "tools", "oe-mapshot"),
		filepath.Join(root, "web", "app.js"), statePath,
		"--click", "save", "--reply", "/api/save", reply,
	).CombinedOutput()
	if err != nil {
		t.Fatalf("oe-mapshot: %v\n%s", err, out)
	}
	var sum struct {
		Texts map[string]string `json:"texts"`
		Posts []map[string]any  `json:"posts"`
	}
	if err := json.Unmarshal(out, &sum); err != nil {
		t.Fatalf("bad oe-mapshot output %q: %v", out, err)
	}
	savePost := false
	for _, p := range sum.Posts {
		if p["url"] == "/api/save" && p["method"] == "POST" {
			savePost = true
		}
	}
	if !savePost {
		t.Errorf("the Save button must POST /api/save; posts: %v", sum.Posts)
	}
	if got, want := sum.Texts["saved"], "saved: /tmp/opencode/oe-mapshot-save.json"; got != want {
		t.Errorf("panel must show the save path: %q, want %q", got, want)
	}
	// The served page carries the Save button and the path element.
	srv := httptest.NewServer(newHandler(sim.NewWorld(1)))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/classic")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := os.ReadFile(filepath.Join(root, "web", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `id="save"`) || !strings.Contains(string(body), `id="saved"`) {
		t.Error(`index.html must carry the Save button (id="save") and the path element (id="saved")`)
	}
}

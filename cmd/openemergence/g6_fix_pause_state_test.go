package main

// TestG6FixPauseStateCarried: the goal-6 pause-sync fix. /api/state must
// carry the server's paused flag (the item's check greps `"paused": true`
// after POST /api/pause), so a freshly loaded page can start synced and one
// click resumes. Red on the old tree: stateJSON had no paused field.
import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestG6FixPauseStateCarried(t *testing.T) {
	w := sim.NewWorld(42)
	w.SetBrain(llm.NewStub(42))
	mu := &sync.Mutex{}
	stop := make(chan struct{})
	defer close(stop)
	ctrl := &paceCtrl{speed: 1}
	go stepWorldPaced(mu, newWorldBox(w), 500*time.Millisecond, stop, ctrl, nil)
	srv := httptest.NewServer(newHandlerLocked(w, mu, ctrl, "", nil))
	defer srv.Close()

	get := func() bool {
		resp, err := http.Get(srv.URL + "/api/state")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var st struct {
			Paused *bool `json:"paused"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
			t.Fatal(err)
		}
		if st.Paused == nil {
			t.Fatal("/api/state carries no paused field")
		}
		return *st.Paused
	}

	if get() {
		t.Fatal("fresh world reports paused")
	}
	if code := postM3(t, srv, "/api/pause", ""); code != 200 {
		t.Fatalf("POST /api/pause: %d", code)
	}
	if !get() {
		t.Fatal("/api/state does not report paused after POST /api/pause")
	}
	if code := postM3(t, srv, "/api/play", ""); code != 200 {
		t.Fatalf("POST /api/play: %d", code)
	}
	if get() {
		t.Fatal("/api/state still reports paused after POST /api/play")
	}
}

// TestG6FixPausePageStartsSynced drives the real web/app.js through
// tools/oe-mapshot against a /api/state capture carrying paused:true: the
// fresh page must render #pause as "Play" (one click then resumes), and a
// running world must render "Pause". The fixture is the g4-m4 capture with
// the paused flag injected — test data, never a golden. Red on the old tree:
// app.js never set the label from the state, so texts have no "pause".
func TestG6FixPausePageStartsSynced(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the headless page drive needs it")
	}
	root := filepath.Join("..", "..")
	raw, err := os.ReadFile(filepath.Join(root, "checks", "fixtures", "g4-m4.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	run := func(paused bool) string {
		doc["paused"] = paused
		statePath := filepath.Join(t.TempDir(), "state.json")
		out, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(statePath, out, 0o644); err != nil {
			t.Fatal(err)
		}
		cmdOut, err := exec.Command(node, filepath.Join(root, "tools", "oe-mapshot"),
			filepath.Join(root, "web", "app.js"), statePath).CombinedOutput()
		if err != nil {
			t.Fatalf("oe-mapshot: %v\n%s", err, cmdOut)
		}
		var sum struct {
			Texts map[string]string `json:"texts"`
		}
		if err := json.Unmarshal(cmdOut, &sum); err != nil {
			t.Fatalf("bad oe-mapshot output %q: %v", cmdOut, err)
		}
		return sum.Texts["pause"]
	}
	if got := run(true); got != "Play" {
		t.Fatalf("fresh page over a paused world renders #pause %q, want Play", got)
	}
	if got := run(false); got != "Pause" {
		t.Fatalf("fresh page over a running world renders #pause %q, want Pause", got)
	}
}

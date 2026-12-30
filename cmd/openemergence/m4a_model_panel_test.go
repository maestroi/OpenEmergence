package main

// M4a (GOAL "The model panel is honest", ACCEPTANCE M4): the panel shows
// requests open and waiting, the average reply time and the last game day's
// shares (`model 82% · routine 12% · fallback 6%`), updates with the rest
// of the page and works in the phone layout. The fake is an in-process
// httptest server; never a real model.
//
// Reference data: GOAL.md "The model panel is honest" and "Model requests"
// (requests open at the model vs waiting for a free slot), the PLAN contract
// model fields, and GOAL.md L24-25 for the day length (144 ticks).

import (
	"encoding/json"
	"io"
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

// panelFake is a blocking OpenAI-compatible fake: it holds every request
// open until release is closed, so open vs waiting at the slot gate is
// observable. It ignores /props (the client's Parallel is set directly).
type panelFake struct {
	srv     *httptest.Server
	release chan struct{}
	once    sync.Once
	mu      sync.Mutex
	n       int
}

func newPanelFake(t *testing.T) *panelFake {
	t.Helper()
	f := &panelFake{release: make(chan struct{})}
	f.srv = httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		f.mu.Lock()
		f.n++
		f.mu.Unlock()
		<-f.release
		out, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{
			"message": map[string]any{"content": `{"action":"idle","target":"","say":"","reason":"model said so"}`},
		}}})
		rw.Header().Set("Content-Type", "application/json")
		rw.Write(out)
	}))
	t.Cleanup(func() {
		f.unlock()
		f.srv.Close()
	})
	return f
}

func (f *panelFake) unlock() { f.once.Do(func() { close(f.release) }) }

func (f *panelFake) seen() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.n
}

// TestModelPanel: the model panel's unit gate (PLAN M4a rung 1). With one
// slot and one plan ask per villager, exactly one request is open at the fake
// and the rest wait for the slot; after the replies land the open/waiting
// counts clear and the average reply time is measured. The page renders
// the GOAL shape (`model 82% · routine 12% · fallback 6%`) plus the live
// counts and updates on poll, readable at 390x844.
func TestModelPanel(t *testing.T) {
	t.Run("requests open and waiting are honest at the slot gate", func(t *testing.T) {
		f := newPanelFake(t)
		c := llm.NewHTTP(f.srv.URL+"/v1", "fake")
		c.Parallel = 1 // one slot: the other asks wait for it
		tracker := newAskTracker()
		tracker.setModel()
		b := newAsyncBrain(c, tracker)
		w := sim.NewWorld(1)
		w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
		w.SetBrain(b)
		n := len(w.Villagers()) // one backgrounded plan ask per villager

		w.Tick() // spawn: n backgrounded day-plan asks
		deadline := time.Now().Add(5 * time.Second)
		var open, waiting int
		for time.Now().Before(deadline) {
			open, waiting, _ = tracker.snapshot()
			if f.seen() == 1 && open == 1 && waiting == n-1 {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		if open != 1 || waiting != n-1 {
			t.Fatalf("model panel while the fake holds the one slot: open=%d waiting=%d, want open=1 waiting=%d (the fake saw %d)", open, waiting, n-1, f.seen())
		}
		st := stateOf(w, tracker)
		if st.Model.Mode != "model" || st.Model.Open != 1 || st.Model.Waiting != n-1 {
			t.Fatalf("/api/state model panel: %+v, want mode model open 1 waiting %d", st.Model, n-1)
		}

		f.unlock() // the single slot's reply lands; the queued asks drain
		deadline = time.Now().Add(5 * time.Second)
		var avg float64
		for time.Now().Before(deadline) {
			w.Tick()
			open, waiting, avg = tracker.snapshot()
			if w.SourceCounts()["model"] >= n && open == 0 && waiting == 0 && avg > 0 {
				break
			}
			time.Sleep(2 * time.Millisecond)
		}
		if open != 0 || waiting != 0 {
			t.Fatalf("after the replies landed: open=%d waiting=%d, want 0/0", open, waiting)
		}
		if n2 := w.SourceCounts()["model"]; n2 < n {
			t.Fatalf("the model's %d plans must be applied: got %d model-sourced decisions", n, n2)
		}
		if avg <= 0 {
			t.Fatalf("average reply time must be measured: got %v ms", avg)
		}
	})

	t.Run("page shows shares and live counts, updates on poll at 390x844", func(t *testing.T) {
		node, err := exec.LookPath("node")
		if err != nil {
			t.Skip("node not available; the headless panel drive needs it")
		}
		// The page's renderModel with the reference values GOAL quotes
		// (`model 82% · routine 12% · fallback 6%`) and the live counts.
		statePath := filepath.Join(t.TempDir(), "state.json")
		b, err := json.Marshal(map[string]any{
			"tick": 500, "day": 3, "time": "14:20", "rain": false,
			"tiles": make([]int, 4096), "bushes": []any{}, "field": []any{},
			"villagers": []any{}, "feed": []any{},
			"model": map[string]any{
				"mode": "model", "open": 3, "waiting": 2, "avg_reply_ms": 250,
				"shares": map[string]any{"model": 82, "routine": 12, "fallback": 6},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(statePath, b, 0o644); err != nil {
			t.Fatal(err)
		}
		root := filepath.Join("..", "..")
		out, err := exec.Command(node, filepath.Join(root, "tools", "oe-mapshot"),
			filepath.Join(root, "web", "app.js"), statePath,
			"--width", "390", "--height", "844", "--page-width", "390").CombinedOutput()
		if err != nil {
			t.Fatalf("oe-mapshot: %v\n%s", err, out)
		}
		var sum struct {
			Texts  map[string]string `json:"texts"`
			Canvas *struct {
				W int `json:"w"`
				H int `json:"h"`
			} `json:"canvas"`
		}
		if err := json.Unmarshal(out, &sum); err != nil {
			t.Fatalf("bad oe-mapshot output %q: %v", out, err)
		}
		want := "AI working · 250 ms avg · model 82%"
		if got := sum.Texts["model"]; got != want {
			t.Fatalf("model summary: got %q, want %q", got, want)
		}
		want = "3 open · 2 waiting · 12% routine · 6% fallback"
		if got := sum.Texts["model-breakdown"]; got != want {
			t.Fatalf("model breakdown: got %q, want %q", got, want)
		}
		for _, stat := range []string{"requests", "failed", "prompt_tokens", "completion_tokens"} {
			for _, period := range []string{"total", "today"} {
				if got := sum.Texts["model-"+stat+"-"+period]; got != "0" {
					t.Errorf("model %s %s: got %q, want zero", stat, period, got)
				}
			}
		}

		if !headlessChrome() {
			t.Skip("dev-box headless Chrome absent; the live poll update check needs it")
		}
		// Live: `/api/state`'s model panel updates on the page's poll like
		// the rest of the page, and stays inside the 390x844 viewport.
		tracker := newAskTracker()
		tracker.setModel()
		tracker.useReporter() // the live check drives the gate's counts directly
		next := newHandlerLocked(sim.NewWorld(1), nil, &paceCtrl{speed: 1}, "", tracker)
		srv := httptest.NewServer(modelPanelTestHandler(next, tracker))
		defer srv.Close()
		const chrome = "/home/openloop/.local/bin/chrome-headless-shell"
		script := `
import {spawn} from "node:child_process";
const [url, chrome, udd] = process.argv.slice(1);
const sleep = ms => new Promise(r => setTimeout(r, ms));
const cport = 13000 + Math.floor(Math.random() * 2000);
const ch = spawn(chrome, ["--headless", "--disable-gpu", "--no-sandbox",
  "--remote-debugging-port=" + cport, "--user-data-dir=" + udd,
  "--window-size=390,844", "about:blank"], {stdio: "ignore"});
let ok = 1;
try {
  for (let i = 0; i < 60; i++) {
    try { if ((await fetch("http://localhost:" + cport + "/json/version")).ok) break } catch {}
    await sleep(250);
  }
  const list = await (await fetch("http://localhost:" + cport + "/json/list")).json();
  const page = list.find(t => t.type === "page");
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  let id = 0; const pend = new Map();
  ws.addEventListener("message", ev => {
    const m = JSON.parse(ev.data);
    if (m.id && pend.has(m.id)) { pend.get(m.id)(m); pend.delete(m.id); }
  });
  await new Promise(r => ws.addEventListener("open", r));
  const send = (method, params = {}) => new Promise(res => {
    const i = ++id; pend.set(i, res); ws.send(JSON.stringify({id: i, method, params}));
  });
  const evalv = async expr => {
    const r = await send("Runtime.evaluate", {expression: expr, returnByValue: true});
    return r.result && r.result.result ? r.result.result.value : undefined;
  };
  await send("Emulation.setDeviceMetricsOverride",
    {width: 390, height: 844, deviceScaleFactor: 1, mobile: true});
  await send("Page.navigate", {url});
  const modelText = () => evalv("document.querySelector('#model').textContent");
  const breakdown = () => evalv("document.querySelector('#model-breakdown').textContent");
  for (let i = 0; i < 60; i++) {
    if (await modelText()) break;
    await sleep(100);
  }
  const first = String(await modelText() || "");
  if (first !== "AI awaiting replies · model 0%" ||
      await breakdown() !== "0 open · 0 waiting · 0% routine · 0% fallback") {
    console.error("fresh page model panel: " + first); ok = 1;
  } else {
    ok = 0;
  }
  await fetch(url + "/__test_wait?n=1", {method: "POST"});
  for (let i = 0; i < 40; i++) {
    if (String(await breakdown() || "").includes("1 waiting")) break;
    await sleep(100);
  }
  const second = String(await modelText() || "");
  if (!second.includes("AI waiting") || !String(await breakdown()).includes("1 waiting")) {
    console.error("panel did not update on poll: " + second); ok = 1;
  }
  // The model summary stays at the bottom with the inspector closed.
  await evalv("document.querySelector('#model-details').shadowRoot.querySelector('summary').click()");
  await sleep(300);
  const geo = await evalv(` + "`" + `(() => {
    const r = document.querySelector('#model').getBoundingClientRect();
    return JSON.stringify({sw: document.documentElement.scrollWidth, iw: innerWidth,
      r: Math.round(r.right), w: Math.round(r.width),
      fs: parseFloat(getComputedStyle(document.querySelector('#model')).fontSize)});
  })()` + "`" + `);
  const g = JSON.parse(geo || "{}");
  if (!(g.sw <= g.iw && g.r <= g.iw && g.w > 0 && g.fs >= 10)) {
    console.error("phone layout model panel: " + geo); ok = 1;
  }
  ws.close();
} catch (e) {
  console.error("err " + (e && e.message)); ok = 1;
} finally {
  ch.kill("SIGKILL");
  if (ch.exitCode === null) await new Promise(r => ch.once("exit", r));
}
process.exit(ok);
`
		cmd := exec.Command(node, "--input-type=module", "-e", script, srv.URL, chrome, t.TempDir())
		out, err = cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("live model panel update: %v\n%s", err, out)
		}
	})
}

func modelPanelTestHandler(next http.Handler, tracker *askTracker) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/__test_wait" {
			tracker.Waiting(1) // one request waits for a slot
			rw.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(rw, r)
	})
}

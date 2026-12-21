package main

import (
	"encoding/json"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

// TestFixPanelControlsStayPut: the fix item "keep the panel's Pause/Play,
// speed, Rain and Save controls in one place". The panel width must not
// follow its longest feed or `saved: <path>` line: measured fresh page
// Pause x=1102 -> after Save x=873 (229 px), because #panel sized to its
// max-content line and squeezed #mapwrap. Expected values come from the
// item's measurement (the check's real output): the button may move at most
// 1 CSS px when a long save path or feed line appears, and the long lines
// wrap inside the panel instead of widening it. Runs the real page in the
// dev-box headless Chrome; skips where node or Chrome is absent (CI).
func TestFixPanelControlsStayPut(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; the panel geometry check needs it")
	}
	if !headlessChrome() {
		t.Skip("dev-box headless Chrome absent; the panel geometry check needs it")
	}
	const chrome = "/home/openloop/.local/bin/chrome-headless-shell"
	savePath := filepath.Join(t.TempDir(), "world-save.json")
	srv := httptest.NewServer(newHandlerLocked(sim.NewWorld(1), nil, &paceCtrl{speed: 1}, savePath, nil))
	defer srv.Close()

	script := `
import {spawn} from "node:child_process";
const [url, chrome, udd] = process.argv.slice(1);
const sleep = ms => new Promise(r => setTimeout(r, ms));
const cport = 13000 + Math.floor(Math.random() * 2000);
const ch = spawn(chrome, ["--headless", "--disable-gpu", "--no-sandbox",
  "--remote-debugging-port=" + cport, "--user-data-dir=" + udd,
  "--window-size=1280,900", "about:blank"], {stdio: "ignore"});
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
  await send("Page.navigate", {url});
  for (let i = 0; i < 40; i++) {
    if (await evalv("!!document.querySelector('#mapwrap canvas')")) break;
    await sleep(100);
  }
  await sleep(600);
  await evalv("document.querySelector('#pause').click()");
  await sleep(300);
  const pauseX = () => evalv("Math.round(document.querySelector('#pause').getBoundingClientRect().x)");
  const before = await pauseX();
  await evalv("document.querySelector('#save').click()");
  for (let i = 0; i < 30; i++) {
    if (String(await evalv("document.querySelector('#saved').textContent")).startsWith("saved: ")) break;
    await sleep(100);
  }
  const saved = await evalv("document.querySelector('#saved').textContent");
  const afterSave = await pauseX();
  // A long feed line (the same shape the sim's feed prints) must wrap
  // inside the panel, not widen it and move the controls.
  const afterFeed = await evalv(` + "`" + `
    document.querySelector('#feed').textContent =
      "Mira: gather — picking berries from bush 31,18 (routine)";
    Math.round(document.querySelector('#pause').getBoundingClientRect().x)
  ` + "`" + `);
  const feedOverflow = await evalv(
    "document.querySelector('#feed').scrollWidth > document.querySelector('#feed').clientWidth");
  const savedOverflow = await evalv(
    "document.querySelector('#saved').scrollWidth > document.querySelector('#saved').clientWidth");
  console.log(JSON.stringify({before, afterSave, afterFeed, saved, feedOverflow, savedOverflow}));
  ws.close();
} finally {
  ch.kill("SIGKILL");
}
`
	cmd := exec.Command(node, "--input-type=module", "-e", script, srv.URL, chrome, t.TempDir())
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("headless page geometry: %v\n%s", err, out)
	}
	var got struct {
		Before        int    `json:"before"`
		AfterSave     int    `json:"afterSave"`
		AfterFeed     int    `json:"afterFeed"`
		Saved         string `json:"saved"`
		FeedOverflow  bool   `json:"feedOverflow"`
		SavedOverflow bool   `json:"savedOverflow"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("bad geometry output %q: %v", out, err)
	}
	if !strings.Contains(got.Saved, "saved: ") || !strings.Contains(got.Saved, "world-save.json") {
		t.Errorf("Save must show the saved path in the panel, got %q", got.Saved)
	}
	if got.Before == 0 || got.AfterSave == 0 || got.AfterFeed == 0 {
		t.Fatalf("could not read the Pause button position: %+v", got)
	}
	if d := got.AfterSave - got.Before; d < -1 || d > 1 {
		t.Errorf("Pause button jumped after Save: x %d -> %d (%d px); the panel width must not follow `saved:`)",
			got.Before, got.AfterSave, d)
	}
	if d := got.AfterFeed - got.Before; d < -1 || d > 1 {
		t.Errorf("Pause button jumped after a long feed line: x %d -> %d (%d px); feed lines must wrap",
			got.Before, got.AfterFeed, d)
	}
	if got.FeedOverflow {
		t.Error("long feed line overflows the panel horizontally (must wrap)")
	}
	if got.SavedOverflow {
		t.Error("`saved:` path overflows the panel horizontally (must wrap)")
	}
}

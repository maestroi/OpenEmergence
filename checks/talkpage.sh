#!/bin/sh
# checks/talkpage.sh — conversations on the page. A village is played to the
# evening and drawn in a real browser at 1280x800 and 390x844: two who talk have
# a sign, a real click on it opens 3 to 6 lines with names, following somebody
# who talks opens theirs, no page errors. Saves pictures of each size.
# TALK_LLM=URL TALK_MODEL=NAME has the model write them (at most 2 at once).
set -u
cd "$(dirname "$0")/.." || exit 1
EV="$(git rev-parse --git-dir)/openloop-evidence"; mkdir -p "$EV"
T=$(mktemp -d); PORT=8937; PID=
trap 'exit 1' INT TERM
trap 'kill $PID 2>/dev/null; sleep 1; rm -rf "$T"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
go build -o "$T/oe" ./cmd/openemergence || die "go build failed"
"$T/oe" run --seed 7 --ticks "${TALK_TICKS:-3000}" --llm stub --save "$T/save.json" >/dev/null 2>&1 || die "no village"
set --; [ -n "${TALK_LLM:-}" ] && set -- --llm "$TALK_LLM" --model "$TALK_MODEL" --llm-parallel 2
"$T/oe" serve --load "$T/save.json" --port $PORT --autosave "$T/auto" "$@" >"$T/log" 2>&1 & PID=$!
i=0; until curl -sf "http://localhost:$PORT/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || { cat "$T/log"; die "no server"; }; sleep 0.2; done
i=0; until curl -s "http://localhost:$PORT/api/state" | grep -q '"talks":\[{.*},{.*}\]'; do i=$((i+1)); [ $i -lt 200 ] || die "nobody talks"; sleep 0.3; done
curl -sf -X POST "http://localhost:$PORT/api/pause" >/dev/null || die "no pause" # they go on talking, nothing moves
cat > "$T/drive.js" <<'EOF'
const { spawn } = require("child_process"), fs = require("fs");
const [shell, url, dir, ev] = process.argv.slice(2);
const ch = spawn(shell, ["--no-sandbox", "--remote-debugging-port=9337", "--user-data-dir=" + dir + "/profile", "about:blank"], { stdio: "ignore" });
const sleep = ms => new Promise(x => setTimeout(x, ms));
const need = (ok, what) => { if (!ok) throw new Error(what); };
(async () => {
  let tab;
  for (let t = 0; t < 40 && !tab; t++) { await sleep(250); tab = await fetch("http://127.0.0.1:9337/json").then(r => r.json()).then(l => l.find(x => x.type === "page")).catch(() => null); }
  const ws = new WebSocket(tab.webSocketDebuggerUrl);
  await new Promise((ok, no) => { ws.onopen = ok; ws.onerror = no; });
  let n = 0; const open = new Map(), errors = [];
  ws.onmessage = e => {
    const m = JSON.parse(e.data);
    if (m.id) { const [ok, no] = open.get(m.id); m.error ? no(new Error(m.error.message)) : ok(m.result); }
    if (m.method === "Runtime.exceptionThrown") errors.push(m.params.exceptionDetails.exception?.description);
    if (m.method === "Runtime.consoleAPICalled" && m.params.type === "error") errors.push("console.error");
    if (m.method === "Log.entryAdded" && m.params.entry.level === "error") errors.push(m.params.entry.text + " " + m.params.entry.url);
  };
  const send = (method, params = {}) => new Promise((ok, no) => { open.set(++n, [ok, no]); ws.send(JSON.stringify({ id: n, method, params })); });
  const js = async expression => { const r = await send("Runtime.evaluate", { expression, returnByValue: true, awaitPromise: true }); need(!r.exceptionDetails, expression + ": " + r.exceptionDetails?.exception?.description); return r.result.value; };
  const until = async (expression, what, s = 30) => { for (let t = 0; t < s*4; t++) { if (await js(expression).catch(() => false)) return; await sleep(250); } throw new Error(what); };
  const click = async ([x, y]) => { for (const type of ["mousePressed", "mouseReleased"]) await send("Input.dispatchMouseEvent", { type, x, y, button: "left", clickCount: 1 }); };
  const middle = q => js(`(() => { const r = document.querySelector(${JSON.stringify(q)}).getBoundingClientRect(); return [r.x+r.width/2, r.y+r.height/2]; })()`);
  const shot = async name => fs.writeFileSync(ev + "/talkpage-" + name + ".png", Buffer.from((await send("Page.captureScreenshot")).data, "base64"));
  const spoken = () => js(`[...document.querySelectorAll("#talk .lines p:not(.note)")].map(p => p.innerText.replace(/\\s+/g, " "))`);
  const whole = async () => { let last = -1, l; for (;;) { l = await spoken(); if (l.length && l.length === last) return l; last = l.length; await sleep(l.length ? 1500 : 250); } };
  for (const m of ["Runtime", "Log", "Page"]) await send(m + ".enable");
  await send("Page.addScriptToEvaluateOnNewDocument", { source: "{ const wait = setTimeout; window.setTimeout = (f, ms) => wait(f, ms/6); }" }); // nobody reads along
  for (const [name, width, height, mobile] of [["desktop", 1280, 800, false], ["phone", 390, 844, true]]) {
    await send("Emulation.setDeviceMetricsOverride", { width, height, deviceScaleFactor: 1, mobile });
    await send("Page.navigate", { url });
    await until(`!!state && views.size > 0 && talkSigns.size > 1`, name + ": no signs");
    await js(`(() => { const c = views.get(state.talks[0].a).c; centerX = c.x; centerY = c.y; positionCamera(); })()`);
    await sleep(800);
    await shot(name + "-signs");
    // a click on a sign that nothing covers
    const at = await js(`(() => { for (const s of document.querySelectorAll(".talk-sign:not([hidden])")) { const r = s.getBoundingClientRect(), p = [r.x+r.width/2, r.y+r.height/2]; if (s.contains(document.elementFromPoint(...p))) return p; } })()`);
    need(at, name + ": no sign can be tapped");
    await click(at);
    await until(`document.querySelectorAll("#talk .lines p:not(.note)").length > 1`, name + ": the sign opens no words");
    const lines = await whole();
    need(lines.length >= 3 && lines.length <= 6, name + ": " + lines.length + " lines");
    await shot(name + "-open");
    console.log(name + ", tapped:\n  " + lines.join("\n  "));
    await click(await middle("#talk .head button"));
    need(await js(`talkBox.hidden`), name + ": it doesn't close");
    // follow somebody of another pair, by the page's own button
    await js(`select(state.talks.find(t => !talksSeen.has(talkKey(t))).a)`);
    await sleep(300);
    await js(`document.querySelector("#follow").scrollIntoView({ block: "center" })`); // below the screen on a phone
    await click(await middle("#follow"));
    await until(`!talkBox.hidden && document.querySelectorAll("#talk .lines p:not(.note)").length > 2`, name + ": following opens no words");
    console.log(name + ", followed:\n  " + (await whole()).join("\n  "));
    await shot(name + "-follow");
    need(await js(`document.documentElement.scrollWidth <= innerWidth && (r => r.x >= 0 && r.right <= innerWidth && r.bottom <= innerHeight)(talkBox.getBoundingClientRect())`), name + ": it sticks out of the page");
    console.log("PASS " + name);
  }
  need(!errors.length, "page errors: " + errors.join("; "));
  console.log("PASS no page errors");
})().catch(e => { console.log("FAIL " + e.message); process.exitCode = 1; }).finally(() => { ch.kill(); setTimeout(() => process.exit(), 300); });
EOF
node "$T/drive.js" "$CHROME" "http://localhost:$PORT" "$T" "$EV"

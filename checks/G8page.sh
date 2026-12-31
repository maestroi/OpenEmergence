#!/bin/sh
# checks/G8page.sh — goal-8 M7: the page shows nature. A saved winter village
# (seed 612, day 115 — winter of year 3, after the henhouses land) is loaded in
# a real browser at 1280x800 and 390x844 (chrome-headless-shell over CDP, the
# G6M11/G7page pattern: real mouse clicks, never synthetic el.click() for the
# tapped things). The state must carry the saplings, the field squares with
# roots and the henhouse with hens; the map must draw the saplings and the
# roots (never as resting grain) and name the henhouse with its own name; a
# real tap on the henhouse must say "Henhouse. N hens, M eggs ready. Hens eat
# from the store." and why it stands there; no two building names may overlap;
# no page errors. Saves a picture of each size.
# Red until M7 (the atlas frames, the /api/state fields and the page lines do
# not exist before it).
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G8page.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PORT=8935
BIN=/tmp/opencode/oe-g8page
SAVE=/tmp/opencode/g8page-save.json
PID=/tmp/opencode/g8page-serve.pid
LOG=/tmp/opencode/g8page-serve.log
S="http://localhost:$PORT"
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
<<<<<<< HEAD
# A new world runs with nature 1 (goal-8 M5): seed 512, 70 days — winter of
# year 2, the henhouses (day ~47) and the winter roots stand.
printf '{"rules": [{"name": "people", "value": 0}, {"name": "disasters", "value": 0}, {"name": "tidy", "value": 0}, {"name": "care", "value": 0}, {"name": "go_home", "value": 0}, {"name": "life_days", "value": 120}, {"name": "child_days", "value": 12}, {"name": "real_names", "value": 0}, {"name": "spread_day", "value": 0}, {"name": "day_talk", "value": 0}, {"name": "own_plans", "value": 0}]}\n' > /tmp/opencode/g8page-people0.json # the village from before the rules people, disasters, tidy and spread_day
"$BIN" run --seed 512 --ticks 10080 --llm stub --rules /tmp/opencode/g8page-people0.json --save "$SAVE" >/dev/null 2>&1 \
	|| die "the saved winter village could not be played (seed 512, day 70)"
=======
# Seed 612, 115 days — winter of year 3, the henhouses and the winter roots
# stand.
printf '{"rules": [{"name": "disasters", "value": 0}]}\n' > /tmp/opencode/g8page-rules.json # no fires
"$BIN" run --seed 612 --ticks 16560 --llm stub --rules /tmp/opencode/g8page-rules.json --save "$SAVE" >/dev/null 2>&1 \
	|| die "the saved winter village could not be played (seed 612, day 115)"
>>>>>>> 7b7b607fac81acae01a79a122693e299141ebd4e
( "$BIN" serve --load "$SAVE" --port "$PORT" >"$LOG" 2>&1 & echo $! > "$PID" )
# Every exit path releases the port, or a failed run squats it.
trap '[ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null' EXIT
i=0
until curl -sf "$S/api/state" >/dev/null 2>&1; do
	i=$((i+1))
	if [ "$i" -ge 50 ]; then kill "$(cat "$PID")" 2>/dev/null; tail -3 "$LOG" >> "$R"; die "the server did not come up (see $LOG)"; fi
	kill -0 "$(cat "$PID")" 2>/dev/null || { tail -3 "$LOG" >> "$R"; die "the server died before it answered (see $LOG)"; }
	sleep 0.2
done
# The world is winter and shows what the page must draw (PLAN M7).
curl -sf "$S/api/state" | python3 -c '
import json, sys
s = json.load(sys.stdin)
assert (s.get("season") or {}).get("name") == "winter", "not winter"
assert s.get("saplings"), "no saplings in the state"
assert any(f.get("roots") for f in s.get("field", [])), "no field square holds roots"
hh = [b for b in s.get("buildings", []) if b.get("kind") == "henhouse" and b.get("hens", 0) > 0]
assert hh, "no henhouse with hens"
assert all("hens" in b.get("gives", "") for b in hh), "the henhouse gives no line about hens"
' >> "$R" 2>&1 || die "the saved world does not show nature (see $R)"
# Freeze the world so the clicks and the texts are the only things moving.
curl -sf -X POST "$S/api/pause" >/dev/null || die "the world could not be paused"

NODE=$(command -v node) || die "node not available; the real-click drive needs it"
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
DRIVER=/tmp/opencode/g8page-driver.js
cat > "$DRIVER" <<'EOF'
// Real CDP drive: two viewports, the M7 texts, real taps, a picture each.
const { spawn } = require("child_process");
const fs = require("fs");
const [shell, cdpPort, url, ev] = process.argv.slice(2);
const ch = spawn(shell, ["--no-sandbox", "--remote-debugging-port=" + cdpPort,
  "--user-data-dir=/tmp/opencode/g8page-profile", "about:blank"], { stdio: "ignore" });
const cleanup = () => { try { ch.kill(); } catch {} ch.once("exit", () => process.exit(process.exitCode || 0)); setTimeout(() => process.exit(process.exitCode || 0), 3000); };
const sleep = ms => new Promise(x => setTimeout(x, ms));
const fail = m => { console.log("FAIL " + m); process.exitCode = 1; cleanup(); };
setTimeout(async () => {
  try {
    const r = await (await fetch("http://127.0.0.1:" + cdpPort + "/json")).json();
    const ws = new WebSocket(r.find(t => t.type === "page").webSocketDebuggerUrl);
    await new Promise((ok, no) => { ws.onopen = ok; ws.onerror = no; });
    let i = 0; const p = new Map();
    const send = (m, q) => new Promise((ok, no) => { const k = ++i; p.set(k, [ok, no]); ws.send(JSON.stringify({ id: k, method: m, params: q || {} })); });
    ws.onmessage = e => { const m = JSON.parse(e.data); if (p.has(m.id)) { const [a, b] = p.get(m.id); p.delete(m.id); m.error ? b(m.error) : a(m.result); } };
    const errors = [];
    await send("Runtime.enable");
    await send("Log.enable");
    await send("Page.enable");
    ws.addEventListener("message", e => {
      const m = JSON.parse(e.data);
      if (m.method === "Runtime.exceptionThrown") errors.push(m.params.exceptionDetails?.text || "exception");
      if (m.method === "Runtime.consoleAPICalled" && m.params.type === "error") errors.push("console: " + (m.params.args || []).map(a => a.value).join(" "));
      if (m.method === "Log.entryAdded" && m.params.entry.level === "error") errors.push("log: " + m.params.entry.text);
    });
    const evalv = (expr, awaitPromise) => send("Runtime.evaluate", { expression: expr, returnByValue: true, awaitPromise: !!awaitPromise }).then(v => {
      if (v.exceptionDetails) throw new Error(v.exceptionDetails.text);
      return v.result.value;
    });
    const click = async (x, y) => {
      await send("Input.dispatchMouseEvent", { type: "mousePressed", x, y, button: "left", clickCount: 1 });
      await send("Input.dispatchMouseEvent", { type: "mouseReleased", x, y, button: "left", clickCount: 1 });
    };
    // The page's own globals (classic script): app (the Pixi app), and the
    // buildings live in the stage under buildL.
    const stageTexts = () => evalv(`(() => { const out = []; const walk = o => { if (o.text) out.push(o.text); (o.children || []).forEach(walk); }; walk(app.stage); return out; })()`);
    for (const [name, w, h, mobile] of [["desktop", 1280, 800, false], ["phone", 390, 844, true]]) {
      await send("Emulation.setDeviceMetricsOverride", { width: w, height: h, deviceScaleFactor: 1, mobile });
      await send("Page.navigate", { url });
      // Wait for the pixi init and the first state draw.
      let ready = false;
      for (let t = 0; t < 40 && !ready; t++) {
        await sleep(500);
        ready = await evalv(`typeof app !== "undefined" && !!app.stage && !!document.querySelector("canvas") && (document.getElementById("village-panel") || {}).textContent.includes("population")`).catch(() => false);
      }
      if (!ready) return fail(name + ": the page never drew the village");
      // The camera starts zoomed in; fit the whole map so every building is
      // on screen (a real click on the page's own fit button).
      const fit = await evalv(`(() => { const r = document.getElementById("fit").getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`);
      await click(fit[0], fit[1]);
      await sleep(500);
      // 1. the map uses the henhouse's own name and draws the saplings
      const texts = await stageTexts();
      if (!texts.includes("henhouse")) return fail(name + ": the map never says \"henhouse\" (texts: " + texts.join(", ") + ")");
      const saplings = await evalv(`(() => { let n = 0; const walk = o => { if (o.label === "sapling") n++; (o.children || []).forEach(walk); }; walk(app.stage); return n; })()`);
      if (saplings < 1) return fail(name + ": the map draws no sapling");
      // 2. the winter field with roots is drawn as roots, never as resting grain
      const rootFrames = await evalv(`fieldL.children.filter(o => o.label && o.label.startsWith("roots_")).length`);
      if (rootFrames < 1) return fail(name + ": no field square is drawn as roots (labels: " +
        await evalv(`fieldL.children.map(o => o.label).join(",")`) + ")");
      // 3. no two building names overlap (the M8a layout must hold)
      const clash = await evalv(`(() => {
        const boxes = []; const walk = o => { if (o.kind && o.text) boxes.push(o.getBounds()); (o.children || []).forEach(walk); };
        walk(app.stage);
        for (let a = 0; a < boxes.length; a++) for (let b = a + 1; b < boxes.length; b++) {
          const A = boxes[a], B = boxes[b];
          if (A.minX < B.maxX && B.minX < A.maxX && A.minY < B.maxY && B.minY < A.maxY)
            return boxes[a].minX + "," + a + " overlaps " + b;
        }
        return "";
      })()`);
      if (clash) return fail(name + ": two building names overlap (" + clash + ")");
      // 4. a real tap on the henhouse says what it is, the hens and the eggs,
      // that hens eat from the store, and why it stands there
      const pts = await evalv(`(() => {
        let sp = null; const walk = o => { if (o.label === "henhouse") sp = sp || o; (o.children || []).forEach(walk); };
        walk(app.stage); if (!sp) return null;
        const rect = app.canvas.getBoundingClientRect();
        return [[0, -24], [0, -16], [0, -8], [-8, -16], [8, -16], [0, -32]].map(([x, y]) => {
          const g = sp.toGlobal({ x, y });
          return [rect.left + g.x, rect.top + g.y];
        });
      })()`);
      if (!pts) return fail(name + ": no henhouse sprite on the map");
      let said = "";
      for (const pt of pts) {
        await click(pt[0], pt[1]);
        await sleep(300);
        said = await evalv(`document.getElementById("why").textContent`);
        if (/Henhouse\./.test(said)) break;
      }
      if (!/Henhouse\. \d+ hens, \d+ eggs ready\. Hens eat from the store\..+/.test(said))
        return fail(name + ": the tap on the henhouse says: " + said);
      // 5. a picture of this size
      const shot = await send("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(ev + "/G8page." + name + ".png", Buffer.from(shot.data, "base64"));
      console.log("PASS " + name);
    }
    if (errors.length) return fail("page errors: " + errors.join(" | "));
    process.exitCode = 0;
    cleanup();
  } catch (e) { fail(String(e && e.stack || e)); }
}, 1500);
EOF
CDP=9335
node "$DRIVER" "$CHROME" "$CDP" "$S" "$EV" >> "$R" 2>&1 || die "the page drive failed (see $R)"
grep -q "^PASS desktop" "$R" && grep -q "^PASS phone" "$R" || die "a viewport leg did not pass"
[ -s "$EV/G8page.desktop.png" ] && [ -s "$EV/G8page.phone.png" ] || die "a picture is missing"
# The pictures are read back by an independent reader (python, not this project's code).
python3 - "$EV" <<'PYEOF' || die "a picture is not a real image"
import struct, sys
for name in ("desktop", "phone"):
    d = open(f"{sys.argv[1]}/G8page.{name}.png", "rb").read()
    assert d[:8] == b"\x89PNG\r\n\x1a\n", name + ": not a PNG"
    w, h = struct.unpack(">II", d[16:24])
    assert (w, h) == ((1280, 800) if name == "desktop" else (390, 844)), f"{name}: {w}x{h}"
print("pictures read back:", w, h)
PYEOF
ok "G8page.sh: PASS (all checks)"
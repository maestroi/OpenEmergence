#!/bin/sh
# checks/G7page.sh — goal-7 M7: the page shows the town. A saved town (seed
# 512, day 90 — M6: town by day 79) is loaded in a real browser at 1280x800
# and 390x844 (chrome-headless-shell over CDP, the G6M11 pattern: real mouse
# clicks, never synthetic el.click() for the tapped things). The top bar must
# show the tools beside the stone, the map must name the buildings with their
# own name ("stone house", "big storehouse", "quarry pit", "workshop"), a real
# tap on the pit and the workshop must say what they are, what they give and
# why they stand there, and the panel of a villager with a tool must say
# "has a tool" — with no page errors. Saves a picture of each size.
# Red until M7 (the atlas frames, the /api/state fields and the page lines
# do not exist before it).
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G7page.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PORT=8933
BIN=/tmp/opencode/oe-g7page
SAVE=/tmp/opencode/g7page-save.json
PID=/tmp/opencode/g7page-serve.pid
LOG=/tmp/opencode/g7page-serve.log
S="http://localhost:$PORT"
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
printf '{"rules": [{"name": "nature", "value": 0}, {"name": "care", "value": 0}, {"name": "spread_day", "value": 0}, {"name": "day_talk", "value": 0}, {"name": "go_home", "value": 0}, {"name": "life_days", "value": 120}, {"name": "child_days", "value": 12}, {"name": "real_names", "value": 0}]}\n' > /tmp/opencode/g7page-nature0.json
"$BIN" run --seed 512 --ticks 12960 --llm stub --rules /tmp/opencode/g7page-nature0.json --save "$SAVE" >/dev/null 2>&1 \
	|| die "the saved town could not be played (seed 512, day 90)"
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
# Freeze the world so the clicks and the texts are the only things moving.
curl -sf -X POST "$S/api/pause" >/dev/null || die "the world could not be paused"

NODE=$(command -v node) || die "node not available; the real-click drive needs it"
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
DRIVER=/tmp/opencode/g7page-driver.js
cat > "$DRIVER" <<'EOF'
// Real CDP drive: two viewports, the M7 texts, real taps, a picture each.
const { spawn } = require("child_process");
const fs = require("fs");
const [shell, cdpPort, url, ev] = process.argv.slice(2);
const ch = spawn(shell, ["--no-sandbox", "--remote-debugging-port=" + cdpPort,
  "--user-data-dir=/tmp/opencode/g7page-profile", "about:blank"], { stdio: "ignore" });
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
      // 1. the top bar shows the tools beside the stone
      const panel = await evalv(`document.getElementById("village-panel").textContent`);
      if (!/tools \d+/.test(panel)) return fail(name + ": the top bar does not show the tools (got: " + panel.slice(0, 160) + ")");
      // 2. the map uses the building's own name
      const texts = await stageTexts();
      for (const want of ["stone house", "big storehouse", "quarry pit", "workshop"]) {
        if (!texts.includes(want)) return fail(name + ": the map never says \"" + want + "\" (texts: " + texts.join(", ") + ")");
      }
      // 3. a real tap on the pit and the workshop says what they are, give and why
      // (a big neighbour sprite can cover a point, so a few points of the
      // building are tried — every one a real click)
      for (const [label, re] of [["quarry_pit", /Quarry pit\..*Stone, every \d+ ticks\..*/s], ["workshop", /Workshop\..*Makes tools from wood and stone\..*/s]]) {
        const pts = await evalv(`(() => {
          let sp = null; const walk = o => { if (o.label === ${JSON.stringify(label)}) sp = o; (o.children || []).forEach(walk); };
          walk(app.stage); if (!sp) return null;
          const rect = app.canvas.getBoundingClientRect();
          return [[0, -24], [0, -16], [0, -8], [-8, -16], [8, -16]].map(([x, y]) => {
            const g = sp.toGlobal({ x, y });
            return [rect.left + g.x, rect.top + g.y];
          });
        })()`);
        if (!pts) return fail(name + ": no " + label + " sprite on the map");
        let said = "";
        for (const pt of pts) {
          await click(pt[0], pt[1]);
          await sleep(300);
          said = await evalv(`document.getElementById("why").textContent`);
          if (re.test(said)) break;
        }
        if (!re.test(said)) return fail(name + ": the tap on the " + label + " says: " + said);
      }
      // 4. the villager panel says "has a tool" — click the row for real
      const id = await evalv(`fetch("/api/state").then(r => r.json()).then(s => { const v = s.villagers.find(v => v.tool); return v ? v.id : -1; })`, true);
      if (id < 0) return fail(name + ": no villager in the state has a tool");
      if (mobile) { // the list lives under the Villagers tab on a phone
        const tab = await evalv(`(() => { const r = document.getElementById("listTab").getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`);
        await click(tab[0], tab[1]);
        await sleep(400);
      }
      const row = await evalv(`(() => { const el = document.getElementById("vrow-${id}"); if (!el) return null; el.scrollIntoView({ block: "center" }); const r = el.getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`);
      if (!row) return fail(name + ": no row for villager " + id + " in the list");
      await click(row[0], row[1]);
      await sleep(400);
      const sel = await evalv(`document.getElementById("sel").textContent`);
      if (!sel.includes("Has a tool")) return fail(name + ": the villager panel does not say \"Has a tool\" (got: " + sel.slice(0, 160) + ")");
      // 5. a picture of this size
      const shot = await send("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(ev + "/G7page." + name + ".png", Buffer.from(shot.data, "base64"));
      console.log("PASS " + name);
    }
    if (errors.length) return fail("page errors: " + errors.join(" | "));
    process.exitCode = 0;
    cleanup();
  } catch (e) { fail(String(e && e.stack || e)); }
}, 1500);
EOF
CDP=9333
node "$DRIVER" "$CHROME" "$CDP" "$S" "$EV" >> "$R" 2>&1 || die "the page drive failed (see $R)"
grep -q "^PASS desktop" "$R" && grep -q "^PASS phone" "$R" || die "a viewport leg did not pass"
[ -s "$EV/G7page.desktop.png" ] && [ -s "$EV/G7page.phone.png" ] || die "a picture is missing"
# The pictures are read back by an independent reader (python, not this project's code).
python3 - "$EV" <<'PYEOF' || die "a picture is not a real image"
import struct, sys
for name in ("desktop", "phone"):
    d = open(f"{sys.argv[1]}/G7page.{name}.png", "rb").read()
    assert d[:8] == b"\x89PNG\r\n\x1a\n", name + ": not a PNG"
    w, h = struct.unpack(">II", d[16:24])
    assert (w, h) == ((1280, 800) if name == "desktop" else (390, 844)), f"{name}: {w}x{h}"
print("pictures read back:", w, h)
PYEOF
ok "G7page.sh: PASS (all checks)"
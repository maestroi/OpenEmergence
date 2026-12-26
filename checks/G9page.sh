#!/bin/sh
# checks/G9page.sh — goal-9 M2: fire on the map. The check's own world (seed 1,
# 30 days with `disasters` 0, `fire_burn` 30 and `fire_buckets` 200 — so later
# items cannot save the house — ending at midnight) is served afresh for each
# size and driven in a real browser (chrome-headless-shell over CDP, the
# G8page pattern: real mouse clicks). The admin-fire button really starts the
# fire; /api/state is polled every 100 ms and the world paused over /api/pause
# as soon as a building says smoke, then flames, then ruin, played on over
# /api/play in between. Each of smoke, flames and ruin must be drawn by its
# sprite label while the hour is before 6 (the ruin again by day, at 16x), no
# two building names may overlap, a second click on the button while it burns
# must show the refusal in #admin-world-note, and there must be no page errors.
# Saves a picture of each phase to the evidence folder.
# Red until M2 (the burning/ruin fields, the fire.png frames and the button do
# not exist before it).
set -u
cd "$(dirname "$0")/.." || exit 1
[ "${1:-}" = fire ] || { echo "usage: sh checks/G9page.sh fire" >&2; exit 1; }
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G9page.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PORT=8936
CDP=9336
BIN=/tmp/opencode/oe-g9page
SAVE=/tmp/opencode/g9page-save.json
PID=/tmp/opencode/g9page-serve.pid
LOG=/tmp/opencode/g9page-serve.log
S="http://localhost:$PORT"
# Every exit path releases the port, or a failed run squats it.
trap '[ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null' EXIT
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
printf '{"rules": [{"name": "disasters", "value": 0}, {"name": "fire_burn", "value": 30}, {"name": "fire_buckets", "value": 200}]}\n' > /tmp/opencode/g9page-rules.json
# 30 days = 4320 ticks, a whole number of days: the save ends at midnight.
"$BIN" run --seed 1 --ticks 4320 --llm stub --rules /tmp/opencode/g9page-rules.json --save "$SAVE" >/dev/null 2>&1 \
	|| die "the saved village could not be played (seed 1, 30 days)"

NODE=$(command -v node) || die "node not available; the real-click drive needs it"
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
DRIVER=/tmp/opencode/g9page-driver.js
cat > "$DRIVER" <<'EOF'
// Real CDP drive: one size per run — the fire button, the three phases, the
// refusal and the pictures. The world is polled over HTTP every 100 ms.
const { spawn } = require("child_process");
const fs = require("fs");
const [shell, cdpPort, url, ev, size, W, H, mobile] = process.argv.slice(2);
const ch = spawn(shell, ["--no-sandbox", "--remote-debugging-port=" + cdpPort,
  "--user-data-dir=/tmp/opencode/g9page-profile", "about:blank"], { stdio: "ignore" });
const cleanup = () => { try { ch.kill(); } catch {} ch.once("exit", () => process.exit(process.exitCode || 0)); setTimeout(() => process.exit(process.exitCode || 0), 3000); };
const sleep = ms => new Promise(x => setTimeout(x, ms));
const fail = m => { console.log("FAIL " + m); process.exitCode = 1; cleanup(); };
const post = (path, body) => fetch(url + path, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body || {}) });
setTimeout(async () => {
  try {
    const r = await (await fetch("http://127.0.0.1:" + cdpPort + "/json")).json();
    const ws = new WebSocket(r.find(t => t.type === "page").webSocketDebuggerUrl);
    await new Promise((ok, no) => { ws.onopen = ok; ws.onerror = no; });
    let i = 0; const p = new Map();
    const send = (m, q) => new Promise((ok, no) => { const k = ++i; p.set(k, [ok, no]); ws.send(JSON.stringify({ id: k, method: m, params: q || {} })); });
    ws.onmessage = e => { const m = JSON.parse(e.data); if (p.has(m.id)) { const [a, b] = p.get(m.id); p.delete(m.id); m.error ? b(m.error) : a(m.result); } };
    const errors = [];
    await send("Runtime.enable"); await send("Log.enable"); await send("Page.enable");
    ws.addEventListener("message", e => {
      const m = JSON.parse(e.data);
      if (m.method === "Runtime.exceptionThrown") errors.push(m.params.exceptionDetails?.text || "exception");
      if (m.method === "Runtime.consoleAPICalled" && m.params.type === "error") errors.push("console: " + (m.params.args || []).map(a => a.value).join(" "));
      if (m.method === "Log.entryAdded" && m.params.entry.level === "error" && !/status of 400/.test(m.params.entry.text)) errors.push("log: " + m.params.entry.text); // the one 400 is the refusal this check asks for
    });
    const evalv = (expr, awaitPromise) => send("Runtime.evaluate", { expression: expr, returnByValue: true, awaitPromise: !!awaitPromise }).then(v => {
      if (v.exceptionDetails) throw new Error(v.exceptionDetails.text);
      return v.result.value;
    });
    const click = async (x, y) => {
      await send("Input.dispatchMouseEvent", { type: "mousePressed", x, y, button: "left", clickCount: 1 });
      await send("Input.dispatchMouseEvent", { type: "mouseReleased", x, y, button: "left", clickCount: 1 });
    };
    const clickId = async id => {
      let c = null;
      for (let t = 0; t < 6; t++) { // the panel animates and scrolls: click only when the point is the button
        await evalv(`document.getElementById(${JSON.stringify(id)}).scrollIntoView({ block: "center" })`);
        await sleep(250);
        c = await evalv(`(() => { const r = document.getElementById(${JSON.stringify(id)}).getBoundingClientRect(); const x = r.left + r.width / 2, y = r.top + r.height / 2; return [x, y, document.elementFromPoint(x, y)?.closest('#${id}') ? 1 : 0]; })()`);
        if (c[2]) break;
      }
      await click(c[0], c[1]);
    };
    const state = async () => (await fetch(url + "/api/state")).json();
    const setPanel = async open => { // the panel covers the phone map: hide it for the pictures, no toggle animation
      const shown = await evalv(`document.getElementById("admin").style.display !== "none"`);
      if (shown !== open) {
        await evalv(`document.getElementById("admin").style.display = ${open ? '""' : '"none"'}`);
        await sleep(200);
      }
    };
    const labels = () => evalv(`(() => { const out = []; const walk = o => { if (o.label) out.push(o.label); (o.children || []).forEach(walk); }; walk(app.stage); return out; })()`);
    const shot = async phase => {
      const s = await send("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(ev + "/G9page.fire." + size + "." + phase + ".png", Buffer.from(s.data, "base64"));
    };
    await send("Emulation.setDeviceMetricsOverride", { width: +W, height: +H, deviceScaleFactor: 1, mobile: mobile === "1" });
    await send("Page.navigate", { url });
    let ready = false;
    for (let t = 0; t < 40 && !ready; t++) {
      await sleep(500);
      ready = await evalv(`typeof app !== "undefined" && !!app.stage && !!document.querySelector("canvas")`).catch(() => false);
    }
    if (!ready) return fail(size + ": the page never drew the village");
    await clickId("fit"); // the camera starts zoomed in
    await sleep(500);
    await clickId("adminToggle"); // the admin panel starts closed
    await sleep(400);
    await clickId("admin-fire"); // the real button starts the fire (the world is frozen at midnight by the script)
    await sleep(800);
    const first = await evalv(`document.getElementById("admin-world-note").textContent`);
    if (!/done/.test(first)) return fail(size + ": the fire button answered: " + first);
    await post("/api/play");
    await setPanel(false); // the pictures show the map, not the panel
    // Poll every 100 ms; pause over the phase, assert by sprite label.
    const hourOf = s => parseInt(String(s.time).slice(0, 2), 10);
    const burningOf = s => (s.buildings || []).find(b => b.burning);
    const ruinedOf = s => (s.buildings || []).find(b => b.ruin);
    let phase = "smoke", refusing = false, ruinPolls = 0;
    const t0 = Date.now();
    while (Date.now() - t0 < 240000) {
      const s = await state();
      if (phase === "smoke") {
        const b = burningOf(s);
        if (b && b.burning === "smoke") {
          console.log(size + ": smoke at " + s.time);
          if (hourOf(s) >= 6) return fail(size + ": the smoke came at hour " + hourOf(s));
          await post("/api/pause");
          await sleep(900); // the page polls every 500 ms
          const ls = await labels();
          if (!ls.includes("smoke")) return fail(size + ": no sprite labelled smoke is drawn (" + ls.join(",") + ")");
          await shot("smoke");
          await post("/api/play");
          phase = "flames";
        }
      } else if (phase === "flames") {
        const b = burningOf(s);
        if (b && b.burning === "flames") {
          console.log(size + ": flames at " + s.time);
          if (hourOf(s) >= 6) return fail(size + ": the flames came at hour " + hourOf(s));
          await post("/api/pause");
          await sleep(900);
          const ls = await labels();
          if (!ls.includes("flames")) return fail(size + ": no sprite labelled flames is drawn (" + ls.join(",") + ")");
          await setPanel(true); // the refusal needs the button
          if (!refusing) { // a second click while it burns must be refused
            refusing = true;
            const before = await evalv(`document.getElementById("admin-world-note").textContent`);
            await clickId("admin-fire");
            for (let t = 0; t < 30; t++) { // the note answers the click; don't read the old one
              await sleep(100);
              const note = await evalv(`document.getElementById("admin-world-note").textContent`);
              if (note !== before) {
                if (!/refused/.test(note)) return fail(size + ": the second click showed no refusal: " + note);
                console.log(size + ": refused, now " + (await state()).time);
                break;
              }
            }
            const note = await evalv(`document.getElementById("admin-world-note").textContent`);
            if (note === before) return fail(size + ": the second click never answered: " + note);
          }
          await setPanel(false);
          await shot("flames");
          await post("/api/play");
          console.log(size + ": played on at " + (await state()).time);
          phase = "ruin";
        }
      } else if (phase === "ruin") {
        if ((ruinPolls = (ruinPolls || 0) + 1) % 20 === 1) console.log(size + ": ruin poll " + s.time + " " + (burningOf(s) || {}).burning);
        const b = ruinedOf(s);
        if (b) {
          console.log(size + ": ruin at " + s.time);
          if (hourOf(s) >= 6) return fail(size + ": the ruin came at hour " + hourOf(s));
          await post("/api/pause");
          await sleep(900);
          const ls = await labels();
          if (!ls.includes("ruin")) return fail(size + ": no sprite labelled ruin is drawn (" + ls.join(",") + ")");
          await shot("ruin");
          await post("/api/play");
          await post("/api/speed", { speed: 16 }); // on to the day
          phase = "day";
        }
      } else if (phase === "day") {
        if (hourOf(s) >= 6) {
          await post("/api/pause");
          await sleep(900);
          const ls = await labels();
          if (!ls.includes("ruin")) return fail(size + ": the ruin is gone by day (" + ls.join(",") + ")");
          // no two building names overlap (the G8page layout check)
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
          if (clash) return fail(size + ": two building names overlap (" + clash + ")");
          await shot("day");
          console.log("PASS " + size);
          if (errors.length) return fail("page errors: " + errors.join(" | "));
          process.exitCode = 0;
          return cleanup();
        }
      }
      await sleep(100);
    }
    return fail(size + ": the fire never reached the " + phase + " phase");
  } catch (e) { fail(String(e && e.stack || e)); }
}, 1500);
EOF
for size in "desktop 1280 800 0" "phone 390 844 1"; do
	set -- $size
	cp "$SAVE" "/tmp/opencode/g9page-save-$1.json"
	( "$BIN" serve --load "/tmp/opencode/g9page-save-$1.json" --port "$PORT" >"$LOG" 2>&1 & echo $! > "$PID" )
	i=0
	until curl -sf "$S/api/state" >/dev/null 2>&1; do
		i=$((i+1))
		if [ "$i" -ge 50 ]; then kill "$(cat "$PID")" 2>/dev/null; tail -3 "$LOG" >> "$R"; die "the server did not come up (see $LOG)"; fi
		kill -0 "$(cat "$PID")" 2>/dev/null || { tail -3 "$LOG" >> "$R"; die "the server died before it answered (see $LOG)"; }
		sleep 0.2
	done
	# Frozen at midnight before the page even loads: the fire begins on the
	# button's click, so smoke, flames and ruin all land before hour 6.
	curl -sf -X POST "$S/api/pause" >/dev/null || die "the world could not be paused"
	node "$DRIVER" "$CHROME" "$CDP" "$S" "$EV" "$1" "$2" "$3" "$4" >> "$R" 2>&1 || die "the page drive failed for $1 (see $R)"
	kill "$(cat "$PID")" 2>/dev/null
	rm -f "$PID"
done
grep -q "^PASS desktop" "$R" && grep -q "^PASS phone" "$R" || die "a viewport leg did not pass"
for f in smoke flames ruin day; do
	[ -s "$EV/G9page.fire.desktop.$f.png" ] && [ -s "$EV/G9page.fire.phone.$f.png" ] || die "a picture is missing ($f)"
done
# The pictures are read back by an independent reader (python, not this project's code).
python3 - "$EV" <<'PYEOF' || die "a picture is not a real image"
import struct, sys
for size, (w, h) in {"desktop": (1280, 800), "phone": (390, 844)}.items():
    for phase in ("smoke", "flames", "ruin", "day"):
        d = open(f"{sys.argv[1]}/G9page.fire.{size}.{phase}.png", "rb").read()
        assert d[:8] == b"\x89PNG\r\n\x1a\n", f"{size}.{phase}: not a PNG"
        pw, ph = struct.unpack(">II", d[16:24])
        assert (pw, ph) == (w, h), f"{size}.{phase}: {pw}x{ph}"
print("pictures read back:", w, h)
PYEOF
ok "the fire is drawn, refused and read well at both sizes"

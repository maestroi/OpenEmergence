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
mode="${1:-}"
case "$mode" in
fire|well) ;;
*) echo "usage: sh checks/G9page.sh fire|well" >&2; exit 1 ;;
esac
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
if [ "$mode" = fire ]; then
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
      if (v.exceptionDetails) throw new Error((v.exceptionDetails.text || "") + " " + (v.exceptionDetails.exception?.description || ""));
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
    await evalv(`document.getElementById("fit").click()`); // the camera starts zoomed in
    await sleep(500);
    await evalv(`(() => { const m = document.getElementById("more"); if (m.contains(document.getElementById("adminToggle"))) m.open = true; })()`); // on a phone it is in the menu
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
else
# checks/G9page.sh well — goal-9 M13: wells on the page. The save recipe is
# GOAL outcome 4's calibration: seed 1, a rules file setting only `disasters` 2
# (200, then 300, then 400 days; only if none has both a finished well and a
# knower does `idea_chance` rise to 200). The mature village never opens a
# building site of its own, so the house_site crop comes from the same seed and
# rules at the newest day (14, searched downward) that still stands a house
# site. Per size: the 200-day world is
# served afresh (paused), fires are really started until one view holds a ruin
# and a burning building together by day and at night (well, ruin and smoke or
# flames all drawn by label), the well and a knower are really tapped and both
# texts read, the panel fits and the names do not overlap; then the 14-day world
# is served for the house_site picture. Any two of the five sprite crops must
# differ in at least a quarter of their pixels (python reads the pictures).
PORT=8937
CDP=9337
BIN=/tmp/opencode/oe-g9page
SAVE=/tmp/opencode/g9well-save.json
SITE=/tmp/opencode/g9well-site.json
PID=/tmp/opencode/g9well-serve.pid
LOG=/tmp/opencode/g9well-serve.log
S="http://localhost:$PORT"
trap '[ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null' EXIT
R="$EV/G9page.well.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
RULES=/tmp/opencode/g9well-rules.json
have_both() {
	python3 -c '
import json, sys
d = json.load(open(sys.argv[1]))
wells = [b for b in d["buildings"] if b.get("kind") == "well" and b.get("done")]
knowers = [v for v in d["villagers"] if v.get("knows") and not v.get("dead")]
sys.exit(0 if wells and knowers else 1)
' "$1"
}
found=""
for idea in "" 200; do
	if [ -n "$idea" ]; then
		printf '{"rules": [{"name": "land", "value": 0}, {"name": "care", "value": 0}, {"name": "go_home", "value": 0}, {"name": "life_days", "value": 120}, {"name": "child_days", "value": 12}, {"name": "real_names", "value": 0}, {"name": "stone_paths", "value": 0}, {"name": "bridges", "value": 0}, {"name": "spread_day", "value": 0}, {"name": "day_talk", "value": 0}, {"name": "disasters", "value": 2}, {"name": "idea_chance", "value": %s}]}\n' "$idea" > "$RULES"
	else
		printf '{"rules": [{"name": "land", "value": 0}, {"name": "care", "value": 0}, {"name": "go_home", "value": 0}, {"name": "life_days", "value": 120}, {"name": "child_days", "value": 12}, {"name": "real_names", "value": 0}, {"name": "stone_paths", "value": 0}, {"name": "bridges", "value": 0}, {"name": "spread_day", "value": 0}, {"name": "day_talk", "value": 0}, {"name": "disasters", "value": 2}]}\n' > "$RULES"
	fi
	for days in 200 300 400; do
		"$BIN" run --seed 1 --ticks "$((days * 144))" --llm stub --rules "$RULES" --save "$SAVE" >/dev/null 2>&1 || continue
		if have_both "$SAVE"; then found="$days days, idea_chance ${idea:-default}"; break; fi
	done
	[ -n "$found" ] && break
done
[ -n "$found" ] || die "no seed-1 save (disasters 2, idea_chance up to 200) has both a finished well and a knower at 200/300/400 days"
ok "the save recipe found a finished well and a knower ($found)"
# The T3 merge's jobs engine builds faster: at 14 days every site is done
# (measured 2026-12-27), so the site day is searched downward from 14 and the
# first day that still stands a house site is served (deterministic: same
# seed, same rules, same build).
has_site() {
	python3 -c '
import json, sys
d = json.load(open(sys.argv[1]))
sys.exit(0 if [b for b in d["buildings"] if not b.get("done") and not b.get("task") and b.get("kind") == "house"] else 1)
' "$1"
}
SITE_DAYS=""
for days in 14 12 10 8 6 4 2; do
	"$BIN" run --seed 1 --ticks "$((days * 144))" --llm stub --rules "$RULES" --save "$SITE" >/dev/null 2>&1 || die "the ${days}-day village could not be played"
	if has_site "$SITE"; then SITE_DAYS="$days"; break; fi
done
[ -n "$SITE_DAYS" ] || die "no seed-1 village (disasters 2) stands a house site at 14/12/10/8/6/4/2 days"
ok "the site world is the ${SITE_DAYS}-day village with a house site to crop"
NODE=$(command -v node) || die "node not available; the real-click drive needs it"
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
serve_up() {
	cp "$1" /tmp/opencode/g9well-world.json
	rm -f "$PID"
	( "$BIN" serve --load /tmp/opencode/g9well-world.json --port "$PORT" >"$LOG" 2>&1 & echo $! > "$PID" )
	i=0
	until curl -sf "$S/api/state" >/dev/null 2>&1; do
		i=$((i+1))
		if [ "$i" -ge 50 ]; then kill "$(cat "$PID")" 2>/dev/null; tail -3 "$LOG" >> "$R"; die "the server did not come up (see $LOG)"; fi
		kill -0 "$(cat "$PID")" 2>/dev/null || { tail -3 "$LOG" >> "$R"; die "the server died before it answered (see $LOG)"; }
		sleep 0.2
	done
	curl -sf -X POST "$S/api/pause" >/dev/null || die "the world could not be paused"
}
DRIVER=/tmp/opencode/g9well-driver.js
cat > "$DRIVER" <<'EOF'
// Real CDP drive of one size of the well world: keep starting fires until a
// view holds a ruin and a burning building together, by day and at night; tap
// the well and a knower; check the panel fits and the names do not overlap.
const { spawn } = require("child_process");
const fs = require("fs");
const [shell, cdpPort, url, ev, size, W, H, mobile, rectsOut] = process.argv.slice(2);
const ch = spawn(shell, ["--no-sandbox", "--remote-debugging-port=" + cdpPort,
  "--user-data-dir=/tmp/opencode/g9well-profile", "about:blank"], { stdio: "ignore" });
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
      if (m.method === "Log.entryAdded" && m.params.entry.level === "error" && !/status of 400/.test(m.params.entry.text)) errors.push("log: " + m.params.entry.text); // a 400 is the button's refusal when a fire burns already
    });
    const evalv = (expr, awaitPromise) => send("Runtime.evaluate", { expression: expr, returnByValue: true, awaitPromise: !!awaitPromise }).then(v => {
      if (v.exceptionDetails) throw new Error((v.exceptionDetails.text || "") + " " + (v.exceptionDetails.exception?.description || ""));
      return v.result.value;
    });
    const click = async (x, y) => {
      await send("Input.dispatchMouseEvent", { type: "mousePressed", x, y, button: "left", clickCount: 1 });
      await send("Input.dispatchMouseEvent", { type: "mouseReleased", x, y, button: "left", clickCount: 1 });
    };
    const clickId = async id => {
      let c = null;
      for (let t = 0; t < 6; t++) {
        await evalv(`document.getElementById(${JSON.stringify(id)}).scrollIntoView({ block: "center" })`);
        await sleep(250);
        c = await evalv(`(() => { const r = document.getElementById(${JSON.stringify(id)}).getBoundingClientRect(); const x = r.left + r.width / 2, y = r.top + r.height / 2; return [x, y, document.elementFromPoint(x, y)?.closest('#${id}') ? 1 : 0]; })()`);
        if (c[2]) break;
      }
      await click(c[0], c[1]);
    };
    const state = async () => (await fetch(url + "/api/state")).json();
    const setPanel = async open => {
      const shown = await evalv(`document.getElementById("admin").style.display !== "none"`);
      if (shown !== open) { await evalv(`document.getElementById("admin").style.display = ${open ? '""' : '"none"'}`); await sleep(200); }
    };
    const labels = () => evalv(`(() => { const out = []; const walk = o => { if (o.label) out.push(o.label); (o.children || []).forEach(walk); }; walk(app.stage); return out; })()`);
    const shot = async phase => {
      const s = await send("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(ev + "/G9page.well." + size + "." + phase + ".png", Buffer.from(s.data, "base64"));
    };
    const rects = [];
    const grabRects = async phase => {
      for (const l of ["well", "ruin", "smoke", "flames", "house_site"]) {
        const pt = await evalv(`(() => {
          let sp = null; const walk = o => { if (o.label === ${JSON.stringify(l)}) sp = sp || o; (o.children || []).forEach(walk); };
          walk(app.stage); if (!sp) return null;
          const b = sp.getBounds(); const r = app.canvas.getBoundingClientRect();
          return [r.left + b.minX, r.top + b.minY, b.maxX - b.minX, b.maxY - b.minY];
        })()`);
        if (pt) rects.push({ size, phase, label: l, x: pt[0], y: pt[1], w: pt[2], h: pt[3] });
      }
    };
    await send("Emulation.setDeviceMetricsOverride", { width: +W, height: +H, deviceScaleFactor: 1, mobile: mobile === "1" });
    await send("Page.navigate", { url });
    let ready = false;
    for (let t = 0; t < 40 && !ready; t++) {
      await sleep(500);
      ready = await evalv(`typeof app !== "undefined" && !!app.stage && !!document.querySelector("canvas")`).catch(() => false);
    }
    if (!ready) return fail(size + ": the page never drew the village");
    await evalv(`document.getElementById("fit").click()`);
    await sleep(500);
    await evalv(`(() => { const m = document.getElementById("more"); if (m.contains(document.getElementById("adminToggle"))) m.open = true; })()`); // on a phone it is in the menu
    await clickId("adminToggle"); // the admin panel starts closed; the fire button lives in it
    await sleep(400);
    await post("/api/speed", { speed: 16 });
    const hourOf = s => parseInt(String(s.time).slice(0, 2), 10);
    let dayShot = false, nightShot = false;
    const got = {};
    const t0 = Date.now();
    while (Date.now() - t0 < 150000 && !(dayShot && nightShot)) {
      const s = await state();
      const burn = (s.buildings || []).find(b => b.burning);
      const ruin = (s.buildings || []).find(b => b.ruin);
      const hour = hourOf(s);
      if (burn) {
        if (!got[burn.burning]) {
          got[burn.burning] = true;
          await post("/api/pause"); await sleep(800);
          const ls = await labels();
          if (!ls.includes(burn.burning)) { await post("/api/play"); return fail(size + ": the " + burn.burning + " sprite is not drawn (" + ls.join(",") + ")"); }
          await shot(burn.burning); await grabRects(burn.burning);
          await post("/api/play");
        }
        if (ruin) {
          const phase = hour >= 6 && hour < 22 ? "day" : "night";
          if ((phase === "day" && !dayShot) || (phase === "night" && !nightShot)) {
            await post("/api/pause"); await sleep(900);
            const ls = await labels();
            for (const l of ["well", "ruin", burn.burning]) {
              if (!ls.includes(l)) { await post("/api/play"); return fail(size + ": the " + phase + " view lacks the " + l + " sprite (" + ls.join(",") + ")"); }
            }
            await shot(phase); await grabRects(phase);
            await post("/api/play");
            if (phase === "day") dayShot = true; else nightShot = true;
            console.log(size + ": " + phase + " view at " + s.time + " with " + burn.burning);
          }
        }
      } else {
        await setPanel(true);
        await clickId("admin-fire");
        await sleep(250);
        await setPanel(false);
      }
      await sleep(120);
    }
    if (!dayShot || !nightShot) return fail(size + ": no day and night view with ruin and fire (day=" + dayShot + ", night=" + nightShot + ")");
    await post("/api/pause");
    await sleep(600);
    // The taps: the well says what it is for; the knower's panel says what he
    // knows and the one who does not know has no such line.
    // The paused moment can cover the well's face — a firefighter standing on
    // it, a neighbour's hit area over it, sprites mid-rebuild (seen 2026-12-27:
    // the phone taps read the farm plot's line, and empty ground between
    // clicks) — so tap points are chosen where no other interactive object
    // stands, nearest the well's face first, and a failed round moves the
    // world a moment (the cover moves) and tries again.
    const wpts = () => evalv(`(() => {
      let sp = null; const walk = o => { if (o.label === "well") sp = sp || o; (o.children || []).forEach(walk); };
      walk(app.stage); if (!sp) return null;
      const r = app.canvas.getBoundingClientRect();
      const rects = [];
      const walk2 = o => {
        if (o !== sp && o.eventMode === "static" && o.hitArea) {
          const ha = o.hitArea;
          const cs = [[ha.x, ha.y], [ha.x + ha.width, ha.y], [ha.x, ha.y + ha.height], [ha.x + ha.width, ha.y + ha.height]]
            .map(([x, y]) => o.toGlobal({ x, y }));
          rects.push([Math.min(...cs.map(c => c.x)) + r.left, Math.min(...cs.map(c => c.y)) + r.top,
                      Math.max(...cs.map(c => c.x)) + r.left, Math.max(...cs.map(c => c.y)) + r.top]);
        }
        (o.children || []).forEach(walk2);
      };
      walk2(app.stage);
      const vils = [];
      try { for (const [, v] of views) if (v.c.visible) { const g = v.c.toGlobal({ x: 0, y: 0 }); vils.push([g.x + r.left, g.y + r.top]); } } catch {}
      const ha = sp.hitArea;
      const pts = [];
      for (let x = ha.x + 3; x <= ha.x + ha.width - 3; x += 3)
        for (let y = ha.y + 3; y <= ha.y + ha.height - 3; y += 3) {
          const g = sp.toGlobal({ x, y }); const px = r.left + g.x, py = r.top + g.y;
          if (rects.some(([a, b, c, d]) => px >= a && px <= c && py >= b && py <= d)) continue;
          if (vils.some(([vx, vy]) => Math.abs(vx - px) < 6 && Math.abs(vy - py) < 6)) continue;
          pts.push([px, py, Math.hypot(x, y + 16)]);
        }
      pts.sort((a, b) => a[2] - b[2]);
      return pts.slice(0, 40).map(p => [p[0], p[1]]);
    })()`);
    let said = "";
    for (let round = 0; round < 4 && !/^Well\./.test(said); round++) {
      const pts = await wpts();
      if (!pts) return fail(size + ": no well sprite on the map");
      if (!pts.length) { // fully covered: move the world a moment so the cover moves
        await post("/api/play"); await sleep(1500); await post("/api/pause"); await sleep(600);
        continue;
      }
      for (const pt of pts) {
        await click(pt[0], pt[1]);
        await sleep(250);
        said = await evalv(`document.getElementById("why").textContent`);
        if (/^Well\./.test(said)) break;
      }
      if (!/^Well\./.test(said)) { await post("/api/play"); await sleep(1500); await post("/api/pause"); await sleep(600); }
    }
    if (!/^Well\..*Water to put out fires/.test(said)) return fail(size + ": the tap on the well says: " + said);
    // The well toast (#why, bottom-centre, z-index above the canvas) still
    // covers the map when the villager taps land — on the phone the knower's
    // sprite sits under it, so every tap hits the toast and selects nothing.
    // Its text is already asserted above; hide it for the rest of the drive.
    await evalv('document.getElementById("why").style.display = "none"');
    // So does a conversation: a tap on its sign opens a box over the village,
    // and whether somebody talks just then is chance.
    await evalv('document.head.insertAdjacentHTML("beforeend", "<style>#talk, .talk-sign { display: none !important }</style>")');
    // People in bed are not drawn, so the taps need the day: play to it, then
    // pick a knower and a plain villager whose sprite is actually visible.
    if (!(h => h >= 7 && h < 21)(hourOf(await state()))) {
      await post("/api/play");
      for (let t = 0; t < 300; t++) {
        await sleep(200);
        const h = hourOf(await state());
        if (h >= 7 && h < 21) break;
      }
      await post("/api/pause");
    }
    await sleep(600);
    const pickAll = async pred => {
      const st = await state();
      // A villager alone on his tile cannot be covered by a neighbour's hit box.
      const count = {};
      for (const v of st.villagers || []) if (v.x != null) count[v.x + "," + v.y] = (count[v.x + "," + v.y] || 0) + 1;
      const cands = (st.villagers || []).filter(pred)
        .sort((a, b) => (count[a.x + "," + a.y] || 9) - (count[b.x + "," + b.y] || 9));
      const out = [];
      for (const v of cands) {
        let vis = false;
        try { vis = await evalv(`(() => { const vw = views.get(${v.id}); return !!vw && vw.c.visible; })()`); } catch {}
        // visible is not enough: a villager drawn under a building's hit area
        // cannot be tapped (the tap selects the building, `selected` stays null),
        // so gather a few candidates and tap the first that selects.
        if (vis) out.push(v);
        if (out.length >= 6) break;
      }
      return out;
    };
    const tapV = async v => {
      for (let t = 0; t < 12; t++) {
        let pt = null;
        try {
          pt = await evalv(`(() => {
            const vw = views.get(${v.id}); if (!vw) return null;
            const r = app.canvas.getBoundingClientRect(); const g = vw.c.toGlobal({ x: 0, y: 0 });
            return [r.left + g.x + ${(t % 3 - 1) * 4}, r.top + g.y - ${6 + (t % 4) * 3}];
          })()`);
        } catch (e) { console.log(size + ": tapV eval err t" + t + ": " + String(e).slice(0, 140)); }
        if (!pt) return false;
        await click(pt[0], pt[1]);
        await sleep(250);
        const sel = await evalv(`document.getElementById("sel").textContent`);
        const id = await evalv(`selected`).catch(() => null); // the selected villager's id: a neighbour's panel can name the tapped one ("Family · Ftupu (partner"), so a name substring is no proof
        console.log(size + ": tapV " + v.name + " t" + t + " at " + pt.map(Math.round) + " selId:" + id + " sel:" + sel.slice(0, 24));
        if (id === v.id && sel.startsWith(v.name)) return true; // his own panel starts with his name; a neighbour's does not
      }
      return false;
    };
    const knowerCands = await pickAll(v => (v.knows || []).length && !v.is_child && v.action !== "grave");
    const plainCands = await pickAll(v => !(v.knows || []).length && !v.is_child && v.action !== "grave");
    if (!knowerCands.length || !plainCands.length) return fail(size + ": no visible knower and villager who does not know");
    let knower = null;
    for (const v of knowerCands) { if (await tapV(v)) { knower = v; break; } }
    if (!knower) return fail(size + ": could not select a knower among " + knowerCands.length + " visible candidates");
    let sel = await evalv(`document.getElementById("sel").textContent`);
    if (!sel.includes("Knows · how to build a well")) return fail(size + ": the knower's panel has no Knows line: " + sel.slice(0, 160));
    let plain = null;
    for (const v of plainCands) { if (await tapV(v)) { plain = v; break; } }
    if (!plain) return fail(size + ": could not select a villager who does not know among " + plainCands.length + " candidates");
    sel = await evalv(`document.getElementById("sel").textContent`);
    if (sel.includes("Knows · how to build a well")) return fail(size + ": " + plain.name + " does not know, yet the panel says so");
    const over = await evalv(`(() => {
      const out = [];
      for (const id of ["person", "why"]) { const e = document.getElementById(id); if (e.scrollWidth > e.clientWidth) out.push(id + " " + e.scrollWidth + ">" + e.clientWidth); }
      return out.join(",");
    })()`);
    if (over) return fail(size + ": text runs out of its panel: " + over);
    const clash = await evalv(`(() => {
      const boxes = []; const walk = o => { if (o.kind && o.text) boxes.push(o.getBounds()); (o.children || []).forEach(walk); };
      walk(app.stage);
      for (let a = 0; a < boxes.length; a++) for (let b = a + 1; b < boxes.length; b++) {
        const A = boxes[a], B = boxes[b];
        if (A.minX < B.maxX && B.minX < A.maxX && A.minY < B.maxY && B.minY < A.maxY) return boxes[a].minX + "," + a + " overlaps " + b;
      }
      return "";
    })()`);
    if (clash) return fail(size + ": two building names overlap (" + clash + ")");
    fs.writeFileSync(rectsOut, JSON.stringify(rects));
    if (errors.length) return fail("page errors: " + errors.join(" | "));
    console.log("PASS " + size);
    process.exitCode = 0;
    return cleanup();
  } catch (e) { fail(String(e && e.stack || e)); }
}, 1500);
EOF
SDRIVER=/tmp/opencode/g9well-sitedriver.js
cat > "$SDRIVER" <<'EOF'
// One size of the 14-day site world: find the house site, save its picture.
const { spawn } = require("child_process");
const fs = require("fs");
const [shell, cdpPort, url, ev, size, W, H, mobile, rectsOut] = process.argv.slice(2);
const ch = spawn(shell, ["--no-sandbox", "--remote-debugging-port=" + cdpPort,
  "--user-data-dir=/tmp/opencode/g9well-profile", "about:blank"], { stdio: "ignore" });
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
    await send("Runtime.enable"); await send("Log.enable"); await send("Page.enable");
    ws.addEventListener("message", e => {
      const m = JSON.parse(e.data);
      if (m.method === "Runtime.exceptionThrown") errors.push(m.params.exceptionDetails?.text || "exception");
      if (m.method === "Runtime.consoleAPICalled" && m.params.type === "error") errors.push("console: " + (m.params.args || []).map(a => a.value).join(" "));
      if (m.method === "Log.entryAdded" && m.params.entry.level === "error") errors.push("log: " + m.params.entry.text);
    });
    const evalv = (expr, awaitPromise) => send("Runtime.evaluate", { expression: expr, returnByValue: true, awaitPromise: !!awaitPromise }).then(v => {
      if (v.exceptionDetails) throw new Error((v.exceptionDetails.text || "") + " " + (v.exceptionDetails.exception?.description || ""));
      return v.result.value;
    });
    const click = async (x, y) => {
      await send("Input.dispatchMouseEvent", { type: "mousePressed", x, y, button: "left", clickCount: 1 });
      await send("Input.dispatchMouseEvent", { type: "mouseReleased", x, y, button: "left", clickCount: 1 });
    };
    const clickId = async id => {
      let c = null;
      for (let t = 0; t < 6; t++) {
        await evalv(`document.getElementById(${JSON.stringify(id)}).scrollIntoView({ block: "center" })`);
        await sleep(250);
        c = await evalv(`(() => { const r = document.getElementById(${JSON.stringify(id)}).getBoundingClientRect(); const x = r.left + r.width / 2, y = r.top + r.height / 2; return [x, y, document.elementFromPoint(x, y)?.closest('#${id}') ? 1 : 0]; })()`);
        if (c[2]) break;
      }
      await click(c[0], c[1]);
    };
    const labels = () => evalv(`(() => { const out = []; const walk = o => { if (o.label) out.push(o.label); (o.children || []).forEach(walk); }; walk(app.stage); return out; })()`);
    await send("Emulation.setDeviceMetricsOverride", { width: +W, height: +H, deviceScaleFactor: 1, mobile: mobile === "1" });
    await send("Page.navigate", { url });
    let ready = false;
    for (let t = 0; t < 40 && !ready; t++) {
      await sleep(500);
      ready = await evalv(`typeof app !== "undefined" && !!app.stage && !!document.querySelector("canvas")`).catch(() => false);
    }
    if (!ready) return fail(size + ": the page never drew the village");
    await evalv(`document.getElementById("fit").click()`);
    await sleep(600);
    let okSite = false;
    for (let t = 0; t < 20 && !okSite; t++) {
      okSite = (await labels()).includes("house_site");
      if (!okSite) await sleep(400);
    }
    if (!okSite) return fail(size + ": the site world draws no house_site");
    const s = await send("Page.captureScreenshot", { format: "png" });
    fs.writeFileSync(ev + "/G9page.well." + size + ".site.png", Buffer.from(s.data, "base64"));
    const pt = await evalv(`(() => {
      let sp = null; const walk = o => { if (o.label === "house_site") sp = sp || o; (o.children || []).forEach(walk); };
      walk(app.stage); if (!sp) return null;
      const b = sp.getBounds(); const r = app.canvas.getBoundingClientRect();
      return [r.left + b.minX, r.top + b.minY, b.maxX - b.minX, b.maxY - b.minY];
    })()`);
    fs.writeFileSync(rectsOut, JSON.stringify([{ size, phase: "site", label: "house_site", x: pt[0], y: pt[1], w: pt[2], h: pt[3] }]));
    if (errors.length) return fail("page errors: " + errors.join(" | "));
    console.log("PASS " + size);
    process.exitCode = 0;
    return cleanup();
  } catch (e) { fail(String(e && e.stack || e)); }
}, 1500);
EOF
for size in "desktop 1280 800 0" "phone 390 844 1"; do
	set -- $size
	serve_up "$SAVE"
	node "$DRIVER" "$CHROME" "$CDP" "$S" "$EV" "$1" "$2" "$3" "$4" "/tmp/opencode/g9well-rects-$1.json" >> "$R" 2>&1 || die "the page drive failed for $1 (see $R)"
	kill "$(cat "$PID")" 2>/dev/null
	rm -f "$PID"
	serve_up "$SITE"
	node "$SDRIVER" "$CHROME" "$CDP" "$S" "$EV" "$1" "$2" "$3" "$4" "/tmp/opencode/g9well-sitrects-$1.json" >> "$R" 2>&1 || die "the site drive failed for $1 (see $R)"
	kill "$(cat "$PID")" 2>/dev/null
	rm -f "$PID"
done
grep -q "^PASS desktop" "$R" && grep -q "^PASS phone" "$R" || die "a viewport leg did not pass"
for size in desktop phone; do
	for ph in day night site; do
		[ -s "$EV/G9page.well.$size.$ph.png" ] || die "a picture is missing ($size $ph)"
	done
	[ -s "$EV/G9page.well.$size.smoke.png" ] || [ -s "$EV/G9page.well.$size.flames.png" ] || die "a fire picture is missing ($size)"
done
# The pictures are read back by an independent reader (python + PIL, not this
# project's code): any two of the five sprite crops must differ in at least a
# quarter of their pixels, at both sizes.
python3 - "$EV" <<'PYEOF' || die "the sprites cannot be told apart"
import json, sys
from PIL import Image
ev = sys.argv[1]
dims = {"desktop": (1280, 800), "phone": (390, 844)}
crops = {}
for size in dims:
    rects = []
    for kind in ("rects", "sitrects"):
        rects += json.load(open(f"/tmp/opencode/g9well-{kind}-{size}.json"))
    for r in rects:
        img = Image.open(f"{ev}/G9page.well.{size}.{r['phase']}.png").convert("RGB")
        assert img.size == dims[size], f"{size}.{r['phase']}: {img.size}"
        x0, y0 = max(0, int(r["x"])), max(0, int(r["y"]))
        x1, y1 = min(img.width, int(r["x"] + r["w"])), min(img.height, int(r["y"] + r["h"]))
        if x1 - x0 < 4 or y1 - y0 < 4:
            continue
        c = img.crop((x0, y0, x1, y1)).resize((32, 32))
        crops[(size, r["label"])] = c
        c.save(f"{ev}/G9page.well.crop.{size}.{r['label']}.png")
bad = 0
for size in dims:
    labs = sorted(l for (s, l) in crops if s == size)
    need = {"well", "ruin", "house_site"}
    fire = {"smoke", "flames"} & set(labs)
    if not need <= set(labs) or not fire:
        print(f"{size}: missing sprites: {sorted((need | fire) - set(labs))}, have {labs}")
        bad = 1
        continue
    for i in range(len(labs)):
        for j in range(i + 1, len(labs)):
            a, b = crops[(size, labs[i])], crops[(size, labs[j])]
            pa, pb = a.load(), b.load()
            diff = sum(1 for x in range(32) for y in range(32)
                       if max(abs(pa[x, y][k] - pb[x, y][k]) for k in range(3)) > 24)
            frac = diff / 1024
            print(f"{size}: {labs[i]} vs {labs[j]}: {frac:.2f}")
            if frac < 0.25:
                print(f"{size}: {labs[i]} and {labs[j]} cannot be told apart")
                bad = 1
sys.exit(bad)
PYEOF
ok "the well, the ruin, the fire and a building site are told apart at both sizes"
fi

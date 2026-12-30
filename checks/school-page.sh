#!/bin/sh
# checks/school-page.sh — the page shows the school in a real browser.
# World A only (M8 extends this script with World B, it does not
# recreate it): seed 1 with default rules, played to the ticks
# TRY-IT.md names (read as checks/school-tryit-day180.sh does) and
# served paused. At 1280x800 and 390x844 a sprite labelled `school`
# must be drawn, at least one child with action "school" must stand
# in the school's door row, the pupil panel must show `At school · `,
# the teacher panel `Job · teacher` and `Teaches · `, the feed must
# render with no page errors, and after noon the teacher and pupils
# must be back at work (no `school`/`teach`); nothing may overflow
# the viewport sideways. A picture of each step is saved in the
# evidence directory, never in the repo.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/school-page.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

SAVE_LINE=$(sed -n '/run --seed 1 --ticks.*--save/ { p; q; }' TRY-IT.md)
TICKS=$(printf '%s\n' "$SAVE_LINE" | sed -n 's/.*--ticks \([0-9][0-9]*\).*/\1/p')
SAVE_FILE=$(printf '%s\n' "$SAVE_LINE" | sed -n 's/.*--save \([^ ]*\).*/\1/p')
[ -n "$TICKS" ] || die "TRY-IT.md has no --ticks on its run --seed 1 --save line"
[ -n "$SAVE_FILE" ] || die "TRY-IT.md has no --save file on its run --seed 1 --ticks line"
echo "school-page: ticks=$TICKS save=$SAVE_FILE"

PORT=8952
BIN=/tmp/opencode/oe-school-page
SAVE=/tmp/opencode/school-page-$SAVE_FILE
PID=/tmp/opencode/school-page-serve.pid
LOG=/tmp/opencode/school-page-serve.log
S="http://localhost:$PORT"
trap '[ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null' EXIT
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" run --seed 1 --ticks "$TICKS" --llm stub --save "$SAVE" >/dev/null 2>&1 \
	|| die "the saved village could not be played (seed 1, $TICKS ticks)"
start_serve() {
	"$BIN" serve --load "$SAVE" --port "$PORT" --llm stub >"$LOG" 2>&1 &
	echo $! > "$PID"
	for _ in 1 2 3 4 5 6 7 8 9 10; do
		if curl -s -o /dev/null "$S/api/state"; then
			curl -s -X POST "$S/api/pause" >/dev/null
			break
		fi
		sleep 1
	done
	curl -s "$S/api/state" | grep -q '"kind":"school"' || die "the served village has no school"
	STATE_TICK=$(curl -s "$S/api/state" | jq -r '.tick')
	[ "$STATE_TICK" -ge "$TICKS" ] && [ $((STATE_TICK % 144)) -lt 72 ] \
		|| die "the served village is not paused in the morning at tick $TICKS (tick $STATE_TICK)"
}
stop_serve() { [ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null; rm -f "$PID"; sleep 1; }

NODE=$(command -v node) || die "node not available; the real-click drive needs it"
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
DRIVER=/tmp/opencode/school-page-driver.js
cat > "$DRIVER" <<'EOF'
// Real CDP drive for one viewport: the school sprite and door row,
// the pupil and teacher panels, then past noon.
const { spawn } = require("child_process");
const fs = require("fs");
const [shell, cdpPort, url, ev, size, W, H, mobile] = process.argv.slice(2);
const ch = spawn(shell, ["--no-sandbox", "--remote-debugging-port=" + cdpPort,
  "--user-data-dir=/tmp/opencode/school-page-profile", "about:blank"], { stdio: "ignore" });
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
      if (m.method === "Log.entryAdded" && m.params.entry.level === "error" && !/status of 400/.test(m.params.entry.text)) errors.push("log: " + m.params.entry.text);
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
    const labels = () => evalv(`(() => { const out = []; const walk = o => { if (o.label) out.push(o.label); (o.children || []).forEach(walk); }; walk(app.stage); return out; })()`);
    const shot = async phase => {
      const s = await send("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(ev + "/school-page." + size + "." + phase + ".png", Buffer.from(s.data, "base64"));
    };
    const noOverflow = async where => {
      const ow = await evalv(`(() => [document.documentElement.scrollWidth, document.body.scrollWidth, window.innerWidth])()`);
      if (ow[0] > ow[2] || ow[1] > ow[2]) return fail(size + ": horizontal overflow " + where + ": " + ow.join(","));
      const sel = await evalv(`(() => { const el = document.getElementById("sel"); return el ? [el.scrollWidth, el.clientWidth] : null; })()`);
      if (sel && sel[0] > sel[1]) return fail(size + ": the panel overflows sideways " + where + ": " + sel.join(","));
    };
    await send("Emulation.setDeviceMetricsOverride", { width: +W, height: +H, deviceScaleFactor: 1, mobile: mobile === "1" });
    await send("Page.navigate", { url });
    let ready = false;
    for (let t = 0; t < 40 && !ready; t++) {
      await sleep(500);
      ready = await evalv(`typeof app !== "undefined" && !!app.stage && !!document.querySelector("canvas")`).catch(() => false);
    }
    if (!ready) return fail(size + ": the page never drew the village");
    await clickId("fit");
    await sleep(500);
    await post("/api/pause");
    await sleep(900); // the page polls every 500 ms
    const s = await state();
    const school = (s.buildings || []).find(b => b.kind === "school" && b.done);
    if (!school) return fail(size + ": no finished school in the state");
    const doorY = Math.max(...(school.doors || []).map(d => Math.floor(d / s.size)));
    const pupils = (s.villagers || []).filter(v => v.is_child && v.action === "school" && v.y === doorY && v.x >= school.x && v.x < school.x + (school.w || 4));
    if (!pupils.length) return fail(size + ": no child with action school stands in the door row y=" + doorY + " at tick " + s.tick);
    const teacher = (s.villagers || []).find(v => v.job === "teacher");
    if (!teacher) return fail(size + ": no teacher in the state");
    const ls = await labels();
    if (!ls.includes("school")) return fail(size + ": no sprite labelled school is drawn (" + ls.join(",") + ")");
    if (!(await evalv(`!!document.getElementById("feed")`))) return fail(size + ": the feed does not render");
    await shot("morning");
    await noOverflow("in the morning");
    // The pupil panel.
    await evalv(`select(${pupils[0].id})`);
    await sleep(800);
    const pupilPanel = await evalv(`document.getElementById("sel").textContent`);
    if (!/At school · /.test(pupilPanel)) return fail(size + ": " + pupils[0].name + "'s panel never shows At school: " + pupilPanel.slice(0, 200));
    await shot("pupil");
    await noOverflow("on the pupil panel");
    // The teacher panel.
    await evalv(`select(${teacher.id})`);
    await sleep(800);
    const teacherPanel = await evalv(`document.getElementById("sel").textContent`);
    if (!/Job · teacher/.test(teacherPanel)) return fail(size + ": the teacher panel never shows Job · teacher: " + teacherPanel.slice(0, 200));
    if (!/Teaches · /.test(teacherPanel)) return fail(size + ": the teacher panel never shows Teaches ·: " + teacherPanel.slice(0, 200));
    console.log(size + ": pupil " + pupils[0].name + " at the door, teacher " + teacher.name + " with pupils");
    await shot("teacher");
    await noOverflow("on the teacher panel");
    if (errors.length) return fail(size + ": page errors before noon: " + errors.join(" ; "));
    // Past noon (tick target: 13:00, tod 78): the teacher and pupils are
    // back at work, and the feed has lines to render.
    const startTick = s.tick, target = startTick - (startTick % 144) + 78;
    await post("/api/speed", { speed: 16 });
    await post("/api/play");
    let after = null;
    for (let t = 0; t < 100 && (!after || after.tick < target); t++) {
      await sleep(300);
      after = await state();
    }
    if (!after || after.tick < target) return fail(size + ": never reached after noon (tick " + (after && after.tick) + ", want >= " + target + ")");
    await post("/api/pause");
    await sleep(900);
    const morningIds = new Set([...pupils.map(v => v.id), teacher.id]);
    const still = (after.villagers || []).filter(v => morningIds.has(v.id) && (v.action === "school" || v.action === "teach"));
    if (still.length) return fail(size + ": after noon, " + still.map(v => v.name + " " + v.action).join(", ") + " still at school");
    const feedText = await evalv(`document.getElementById("feed").textContent || ""`);
    if (!feedText.trim()) return fail(size + ": the feed renders no lines after noon");
    await shot("afternoon");
    await noOverflow("after noon");
    if (errors.length) return fail(size + ": page errors: " + errors.join(" ; "));
    console.log(size + ": OK");
    cleanup();
  } catch (e) { fail(size + ": " + (e && e.message || e)); }
}, 500);
EOF
for spec in "desktop 9351 1280 800 0" "phone 9352 390 844 1"; do
	set -- $spec
	# Each viewport gets a fresh paused morning: the drive plays past
	# noon, so a second viewport on the same server would see 13:00.
	start_serve
	"$NODE" "$DRIVER" "$CHROME" "$2" "$S" "$EV" "$1" "$3" "$4" "$5" || { stop_serve; die "school-page $1 drive failed"; }
	stop_serve
done
ok "school sprite, door-row pupil, pupil and teacher panels, after-noon work, feed, no overflow at 1280x800 and 390x844"

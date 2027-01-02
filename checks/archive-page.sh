#!/bin/sh
# checks/archive-page.sh — writing outcome 5: the page shows the archive.
# The check's own world (seed 8, 180 days with the built-in brain: an
# archive stands by day 118 with four books) is saved, served and driven in
# a real browser (chrome-headless-shell over CDP, the G9page pattern: real
# mouse clicks). At 1280x800 and 390x844 the archive must draw by its
# sprite label, a real click on it must list its books (what each is about,
# who wrote it and on which day, whether anybody living still knows it),
# a villager who can write must say so in its panel, nothing may overflow
# the viewport, and there must be no page errors.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/archive-page.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PORT=8944
BIN=/tmp/opencode/oe-archive-page
SAVE=/tmp/opencode/archive-page-save.json
PID=/tmp/opencode/archive-page-serve.pid
LOG=/tmp/opencode/archive-page-serve.log
S="http://localhost:$PORT"
trap '[ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null' EXIT
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
# The seed-8 village is the world from before own plans: pin
# own_plans 0 (GOAL.md "Done means" for older fixed-seed checks;
# own_plans 1 leaves only two books by day 160 then).
printf '{"rules":[{"name":"own_plans","value":0}]}\n' > /tmp/opencode/archive-page-own0.json
"$BIN" run --seed 8 --ticks 25920 --llm stub --rules /tmp/opencode/archive-page-own0.json --save "$SAVE" >/dev/null 2>&1 \
	|| die "the saved village could not be played (seed 8, 180 days)"
"$BIN" serve --load "$SAVE" --port "$PORT" --llm stub >"$LOG" 2>&1 &
echo $! > "$PID"
for _ in 1 2 3 4 5 6 7 8 9 10; do
	curl -s -o /dev/null "$S/api/state" && break
	sleep 1
done
curl -s "$S/api/state" | grep -q '"kind":"archive"' || die "the served village has no archive"
curl -s "$S/api/state" | grep -q '"can_write":true' || die "the served village has nobody who can write"

NODE=$(command -v node) || die "node not available; the real-click drive needs it"
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
DRIVER=/tmp/opencode/archive-page-driver.js
cat > "$DRIVER" <<'EOF'
// Real CDP drive for one viewport: the archive sprite, a real click on it,
// the books list, and a can-write villager's panel.
const { spawn } = require("child_process");
const fs = require("fs");
const [shell, cdpPort, url, ev, size, W, H, mobile] = process.argv.slice(2);
const ch = spawn(shell, ["--no-sandbox", "--remote-debugging-port=" + cdpPort,
  "--user-data-dir=/tmp/opencode/archive-page-profile", "about:blank"], { stdio: "ignore" });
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
      fs.writeFileSync(ev + "/archive-page." + size + "." + phase + ".png", Buffer.from(s.data, "base64"));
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
    await post("/api/pause");
    await sleep(900); // the page polls every 500 ms
    const s = await state();
    const archive = (s.buildings || []).find(b => b.kind === "archive" && b.done);
    if (!archive) return fail(size + ": no finished archive in the state");
    if ((archive.books || []).length < 4) return fail(size + ": the archive has " + (archive.books || []).length + " books, want at least 4");
    const writer = (s.villagers || []).find(v => v.can_write);
    if (!writer) return fail(size + ": no villager with can_write in the state");
    const ls = await labels();
    if (!ls.includes("archive")) return fail(size + ": no sprite labelled archive is drawn (" + ls.join(",") + ")");
    // A real click on the archive sprite itself.
    const pt = await evalv(`(() => {
      let found = null;
      const walk = o => { if (o.label === "archive") found = o; (o.children || []).forEach(walk); };
      walk(app.stage);
      if (!found) return null;
      const b = found.getBounds();
      const r = document.querySelector("canvas").getBoundingClientRect();
      return [r.left + (b.x + b.width / 2), r.top + (b.y + b.height / 2)];
    })()`);
    if (!pt) return fail(size + ": the archive sprite could not be located");
    await click(pt[0], pt[1]);
    await sleep(600);
    const why = await evalv(`document.getElementById("why").textContent`);
    if (!/Archive/.test(why)) return fail(size + ": tapping the archive shows no archive line: " + why);
    const lines = why.match(/A book about .+?, written by .+? on day \d+, (still known|only the books know it)\./g) || [];
    if (lines.length < 4) return fail(size + ": the tap lists " + lines.length + " books, want at least 4: " + why);
    if (!lines.every(l => /on day \d+/.test(l))) return fail(size + ": a book line lacks its day: " + lines.join(" | "));
    const rect = await evalv(`(() => { const r = document.getElementById("why").getBoundingClientRect(); return [r.left, r.right, r.bottom, window.innerWidth, window.innerHeight]; })()`);
    if (rect[0] < 0 || rect[1] > rect[3] || rect[2] > rect[4]) return fail(size + ": the books line overflows the viewport: " + rect.join(","));
    if (lines.some(l => /A book about (farmer|forager|fisher|woodcutter|quarrier|builder|hauler|toolmaker|well),/.test(l))) return fail(size + ": a book line names a job title, not the work: " + lines.join(" | "));
    // The opened list must not cover the archive that was just tapped,
    // nor cut through its "archive" label: both stay visible beside or
    // above the list.
    const cover = await evalv(`(() => {
      const why = document.getElementById("why").getBoundingClientRect();
      const cr = document.querySelector("canvas").getBoundingClientRect();
      let arch = null, label = null;
      const walk = o => { if (o.label === "archive") arch = o; if (o.kind === "archive") label = o; (o.children || []).forEach(walk); };
      walk(app.stage);
      const box = o => { const b = o.getBounds(); return {left: cr.left + b.x, top: cr.top + b.y, right: cr.left + b.x + b.width, bottom: cr.top + b.y + b.height}; };
      return {why: {left: why.left, top: why.top, right: why.right, bottom: why.bottom}, arch: arch && box(arch), label: label && box(label)};
    })()`);
    const hits = (a, b) => a && b && a.top < b.bottom && a.bottom > b.top && a.left < b.right && a.right > b.left;
    if (hits(cover.why, cover.arch)) return fail(size + ": the books list covers the archive: why " + JSON.stringify(cover.why) + " archive " + JSON.stringify(cover.arch));
    if (hits(cover.why, cover.label)) return fail(size + ": the books list cuts through the archive label: why " + JSON.stringify(cover.why) + " label " + JSON.stringify(cover.label));
    console.log(size + ": archive tap lists " + lines.length + " books, archive and label clear of the list");
    await shot("tap");
    // The villager who can write says so in its panel.
    await evalv(`select(${writer.id})`);
    await sleep(800);
    const panel = await evalv(`document.getElementById("sel").textContent`);
    if (!/can write/i.test(panel)) return fail(size + ": " + writer.name + "'s panel never says it can write: " + panel.slice(0, 200));
    console.log(size + ": " + writer.name + " can write");
    await shot("person");
    if (errors.length) return fail(size + ": page errors: " + errors.join(" ; "));
    console.log(size + ": OK");
    cleanup();
  } catch (e) { fail(size + ": " + (e && e.message || e)); }
}, 500);
EOF
for spec in "desktop 9337 1280 800 0" "phone 9338 390 844 1"; do
  set -- $spec
  "$NODE" "$DRIVER" "$CHROME" "$2" "$S" "$EV" "$1" "$3" "$4" "$5" || die "archive-page $1 drive failed"
done
ok "archive draws, tap lists books, can-write panel at 1280x800 and 390x844"

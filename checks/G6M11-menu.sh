#!/bin/sh
# checks/G6M11-menu.sh — the ••• menu's Rain and Save act on REAL mouse clicks
# (M11 play: "menu buttons dead on real clicks"). Drives chrome-headless-shell
# over CDP with Input.dispatchMouseEvent: open the menu on the summary, click
# Rain (the world's rain must turn on), click Save (#saved must show the path
# and the file must exist). Synthetic el.click() is not enough: the page's own
# tests click that way and stayed green while the play reported dead clicks.
# Red if the menu stops acting on a real click or the save path stays hidden.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G6M11-menu.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PORT=8917
BIN=/tmp/opencode/oe-g6m11-menu
PID=/tmp/opencode/oe-g6m11-menu.pid
LOG=/tmp/opencode/oe-g6m11-menu.log
S="http://localhost:$PORT"
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
( "$BIN" serve --seed 1 --port "$PORT" >"$LOG" 2>&1 & echo $! > "$PID" )
# Every exit path (including the die legs below) must release the port, or a
# failed run squats it and the next run's serve silently answers from the squat.
trap '[ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null' EXIT
i=0
until curl -sf "$S/api/state" >/dev/null 2>&1; do
	i=$((i+1))
	if [ "$i" -ge 50 ]; then kill "$(cat "$PID")" 2>/dev/null; tail -3 "$LOG" >> "$R"; die "the server did not come up (see $LOG)"; fi
	kill -0 "$(cat "$PID")" 2>/dev/null || { tail -3 "$LOG" >> "$R"; die "the server died before it answered (see $LOG)"; }
	sleep 0.2
done

NODE=$(command -v node) || die "node not available; the real-click drive needs it"
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
DRIVER=/tmp/opencode/g6m11-menu-driver.js
cat > "$DRIVER" <<'EOF'
// Real CDP mouse clicks on the ••• menu: summary → Rain → Save.
const { spawn } = require("child_process");
const [shell, cdpPort, url] = process.argv.slice(2);
const ch = spawn(shell, ["--no-sandbox", "--remote-debugging-port=" + cdpPort,
  "--user-data-dir=/tmp/opencode/g6m11-menu-profile", "about:blank"], { stdio: "ignore" });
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
    await send("Page.enable");
    await send("Emulation.setDeviceMetricsOverride", { width: 1376, height: 864, deviceScaleFactor: 1, mobile: false });
    await send("Page.navigate", { url });
    await sleep(2500);
    const evalv = expr => send("Runtime.evaluate", { expression: expr, returnByValue: true }).then(v => v.result.value);
    const rect = sel => evalv(`(()=>{const e=document.querySelector(${JSON.stringify(sel)});if(!e)return null;const r=e.getBoundingClientRect();return{x:r.x,y:r.y,w:r.width,h:r.height}})()`);
    const click = async sel => {
      const b = await rect(sel);
      if (!b || b.w <= 0) { fail("no visible rect for " + sel + " — the menu is not there to click"); return false; }
      const x = b.x + b.w / 2, y = b.y + b.h / 2;
      await send("Input.dispatchMouseEvent", { type: "mousePressed", x, y, button: "left", clickCount: 1 });
      await send("Input.dispatchMouseEvent", { type: "mouseReleased", x, y, button: "left", clickCount: 1 });
      return true;
    };
    const open = () => evalv(`document.getElementById("more").open === true`);
    // 1) a real click on ••• opens the menu.
    if (!await click("#more summary")) return;
    await sleep(400);
    if (!await open()) { fail("a real click on the ••• summary did not open the menu"); return; }
    // 2) a real click on Rain turns the world's rain on.
    if (!await click("#rain")) return;
    for (let t = 0; t < 40; t++) {
      const st = await (await fetch(url + "api/state")).json();
      if (st.rain) break;
      await sleep(200);
    }
    if (!(await (await fetch(url + "api/state")).json()).rain) { fail("a real click on Rain left state.rain false"); return; }
    console.log("PASS rain: a real click turned rain on");
    // 3) reopen (Rain closes the menu) and real-click Save: #saved shows the path.
    if (!await open()) { if (!await click("#more summary")) return; await sleep(400); }
    if (!await open()) { fail("the menu did not reopen for Save"); return; }
    if (!await click("#save")) return;
    let txt = "";
    for (let t = 0; t < 40; t++) {
      txt = (await evalv(`(document.getElementById("saved").innerText || "")`)).trim();
      if (txt) break;
      await sleep(200);
    }
    if (!txt) { fail("#saved innerText stayed empty 8 s after a real click on Save"); return; }
    console.log("PASS saved: " + txt);
    cleanup();
  } catch (e) { fail(String(e)); }
}, 1500);
EOF
OUT=/tmp/opencode/g6m11-menu.out
rm -rf /tmp/opencode/g6m11-menu-profile
node "$DRIVER" "$CHROME" 9317 "$S/" > "$OUT" 2>&1
DRIVER_RC=$?
cat "$OUT" >> "$R"
[ "$DRIVER_RC" -eq 0 ] || die "the real-click drive failed (see $R)"
grep -q '^PASS rain:' "$OUT" || die "the rain leg did not pass"
ok "a real click on ••• opens the menu and a real click on Rain turns rain on"
SAVED_PATH=$(sed -n 's/^PASS saved: saved: //p' "$OUT")
[ -n "$SAVED_PATH" ] || die "#saved showed no path after the real Save click"
[ -f "$SAVED_PATH" ] || die "#saved named a path that does not exist: $SAVED_PATH"
ok "Save shows the path in the panel and the file exists: $SAVED_PATH"
kill "$(cat "$PID")" 2>/dev/null
printf 'G6M11-menu.sh: PASS (the menu acts on real clicks)\n' | tee -a "$R"

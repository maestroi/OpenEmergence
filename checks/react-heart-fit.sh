#!/bin/sh
# checks/react-heart-fit.sh — fault 7: at Fit zoom a birth picture must be
# recognisable as a heart, not a small red square: it must be at least
# 12 screen pixels across, with a notch between its two lobes and a
# point at its bottom. Measured on the rendered screenshot itself
# (heart-red pixels in the picture's own bounds), at 1280x800 and
# 390x844, on seed 1 tick 2400 (birth) with the built-in brain.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
TMP=$(mktemp -d) || exit 1
R="$EV/react-heart-fit.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PORT=8967
BIN="$TMP/oe-react-heart-fit"
PID="$TMP/react-heart-fit-serve.pid"
LOG="$TMP/react-heart-fit-serve.log"
S="http://localhost:$PORT"
trap '[ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null; rm -rf "$TMP"' EXIT
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
# The birth save is the world from before own plans: pin own_plans 0
# (GOAL.md "Done means" for older fixed-seed checks).
printf '{"rules":[{"name":"own_plans","value":0}]}' > "$TMP/own-plans-off.json"
"$BIN" run --seed 1 --ticks 2400 --llm stub --rules "$TMP/own-plans-off.json" --save "$TMP/birth-2400.json" >/dev/null 2>&1 \
	|| die "seed 1 to tick 2400 could not be played"

start_serve() {
	"$BIN" serve --load "$TMP/birth-2400.json" --port "$PORT" --llm stub >"$LOG" 2>&1 &
	echo $! > "$PID"
	for _ in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26 27 28 29 30 31 32 33 34 35 36 37 38 39 40; do
		tick=$(curl -s "$S/api/state" | jq -r '.tick // -1' 2>/dev/null)
		case "$tick" in ''|*[!0-9-]*) tick=-1 ;; esac
		if [ "$tick" -ge 2400 ] 2>/dev/null; then
			curl -s -X POST "$S/api/pause" >/dev/null
			break
		fi
		sleep 0.2
	done
	good=$(curl -s "$S/api/state" | jq -e '.paused and .tick >= 2400 and .tick <= 2404' >/dev/null 2>&1 && echo yes || echo no)
	[ "$good" = yes ] || die "served village is not paused at tick 2400-2404 (tick $(curl -s "$S/api/state" | jq -r .tick))"
}
stop_serve() { [ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null; rm -f "$PID"; sleep 1; }

NODE=$(command -v node) || die "node not available"
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell not found at $CHROME"
DRIVER="$TMP/react-heart-fit-driver.js"
cat > "$DRIVER" <<'EOF'
// One viewport: Fit zoom, a birth picture's rendered bounds, screenshot.
const { spawn } = require("child_process");
const fs = require("fs");
const [shell, cdpPort, url, ev, size, W, H, mobile] = process.argv.slice(2);
const ch = spawn(shell, ["--headless", "--no-sandbox", "--remote-debugging-port=" + cdpPort,
  "--user-data-dir=" + require("path").join(__dirname, "profile-" + cdpPort), "about:blank"], { stdio: "ignore" });
const sleep = ms => new Promise(x => setTimeout(x, ms));
const fail = m => { console.log("FAIL " + m); try { ch.kill(); } catch {} process.exit(1); };
setTimeout(async () => {
  try {
    let r = null;
    for (let t = 0; t < 40 && !r; t++) { try { r = await (await fetch("http://127.0.0.1:" + cdpPort + "/json")).json(); } catch { await sleep(500); } }
    if (!r) throw new Error("chrome never opened CDP");
    const ws = new WebSocket(r.find(t => t.type === "page").webSocketDebuggerUrl);
    await new Promise((ok, no) => { ws.onopen = ok; ws.onerror = no; });
    let i = 0; const p = new Map();
    const send = (m, q) => new Promise((ok, no) => { const k = ++i; p.set(k, [ok, no]); ws.send(JSON.stringify({ id: k, method: m, params: q || {} })); });
    ws.onmessage = e => { const m = JSON.parse(e.data); if (p.has(m.id)) { const [a, b] = p.get(m.id); p.delete(m.id); m.error ? b(m.error) : a(m.result); } };
    const evalv = expr => send("Runtime.evaluate", { expression: expr, returnByValue: true }).then(v => {
      if (v.exceptionDetails) throw new Error(v.exceptionDetails.text || "eval failed");
      return v.result.value;
    });
    const click = async (x, y) => {
      await send("Input.dispatchMouseEvent", { type: "mousePressed", x, y, button: "left", clickCount: 1 });
      await send("Input.dispatchMouseEvent", { type: "mouseReleased", x, y, button: "left", clickCount: 1 });
    };
    const clickId = id => evalv(`(() => { const r = document.getElementById(${JSON.stringify(id)}).getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`).then(c => click(c[0], c[1]));
    await send("Emulation.setDeviceMetricsOverride", { width: +W, height: +H, deviceScaleFactor: 1, mobile: mobile === "1" });
    await send("Page.navigate", { url });
    let ready = false;
    for (let t = 0; t < 40 && !ready; t++) { await sleep(500); ready = await evalv(`typeof app !== "undefined" && !!app.stage && !!document.querySelector("canvas")`).catch(() => false); }
    if (!ready) throw new Error("the page never drew the village");
    await evalv(`document.getElementById("fit").click()`); await sleep(400);
    await fetch(url + "/api/pause", { method: "POST" }); await sleep(900);
    const meta = await evalv(`(() => {
      const v = state.villagers.find(v => v.react === "birth" && views.get(v.id)?.reactIcon?.visible && views.get(v.id)?.c.visible);
      if (!v) return null;
      const b = views.get(v.id).reactIcon.getBounds();
      const cr = document.querySelector("canvas").getBoundingClientRect();
      return { name: v.name, id: v.id, bounds: [cr.left + b.x, cr.top + b.y, b.width, b.height], mapScale };
    })()`);
    if (!meta) return fail(size + ": no visible birth picture at Fit");
    console.log(size + ": heart over " + meta.name + " bounds " + JSON.stringify(meta.bounds) + " mapScale " + meta.mapScale);
    const s = await send("Page.captureScreenshot", { format: "png" });
    fs.writeFileSync(ev + "/react-heart-fit." + size + ".png", Buffer.from(s.data, "base64"));
    fs.writeFileSync(ev + "/react-heart-fit." + size + ".json", JSON.stringify(meta));
    ch.kill(); setTimeout(() => process.exit(0), 500);
  } catch (e) { fail(size + ": " + (e && e.message || e)); }
}, 500);
EOF

check_view() { # $1 = label, $2 = cdp port, $3 = W, $4 = H, $5 = mobile
	start_serve
	"$NODE" "$DRIVER" "$CHROME" "$2" "$S" "$EV" "$1" "$3" "$4" "$5" || { stop_serve; die "react-heart-fit $1 drive failed"; }
	stop_serve
}
check_view desktop 9501 1280 800 0
check_view phone 9502 390 844 1

python3 - "$EV" <<'PY' || die "heart shape at Fit is not recognisable as a heart"
import json, sys
from PIL import Image
ev = sys.argv[1]
for size in ("desktop", "phone"):
    meta = json.load(open(f"{ev}/react-heart-fit.{size}.json"))
    x, y, w, h = meta["bounds"]
    assert w >= 12 and h >= 12, f"{size}: heart bounds {w}x{h}px, want at least 12x12 at Fit ({meta['name']})"
    img = Image.open(f"{ev}/react-heart-fit.{size}.png").convert("RGB")
    x0, y0, x1, y1 = int(x) - 1, int(y) - 1, int(x + w) + 1, int(y + h) + 1
    def is_heart(px):
        return abs(px[0] - 232) <= 22 and abs(px[1] - 74) <= 22 and abs(px[2] - 95) <= 22
    rows = {}
    for yy in range(max(0, y0), min(img.height, y1)):
        xs = [xx for xx in range(max(0, x0), min(img.width, x1)) if is_heart(img.getpixel((xx, yy)))]
        if xs: rows[yy] = xs
    assert len(rows) >= 12, f"{size}: heart-red rows {len(rows)}, want at least 12"
    top, bottom = min(rows), max(rows)
    count = sum(len(v) for v in rows.values())
    assert count >= 40, f"{size}: heart-red pixels {count}, want at least 40"
    widest = max(len(v) for v in rows.values())
    bottom_n = len(rows[bottom])
    assert bottom_n <= 2 and bottom_n * 3 <= widest, f"{size}: bottom row has {bottom_n} heart-red pixels (widest row {widest}) — flat bottom, no point"
    def has_notch(yy):
        xs = rows.get(yy, [])
        if len(xs) < 4: return False
        # two groups with at least one empty column between them
        groups, start, prev = 1, xs[0], xs[0]
        for xx in xs[1:]:
            if xx > prev + 1: groups += 1
            prev = xx
        return groups >= 2
    assert has_notch(top + 2) or has_notch(top + 3), f"{size}: no notch between the lobes near the top (rows {top+2}={rows.get(top+2)}, {top+3}={rows.get(top+3)})"
    print(f"PASS: {size} heart over {meta['name']} is {w:.0f}x{h:.0f}px, {count} red pixels, pointed, notched")
PY
ok "birth pictures are recognisable hearts at Fit, at 1280x800 and 390x844"
echo "react-heart-fit: PASS"

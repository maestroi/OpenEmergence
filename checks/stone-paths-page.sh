#!/bin/sh
# checks/stone-paths-page.sh — stone paths look like stone, not sand.
# Seed 1 played to day 200 (spring) and day 190 (winter), served paused
# at noon: the night light turns sand grey too.
# At Fit zoom, 1280x800 and 390x844: a drawn `stone` sprite is mostly
# grey pixels and a drawn `path` sprite is mostly sand pixels, in the
# screenshot itself. Doorsteps keep their gravel look. Edges have no
# seasonal variant, so the two seasons cover the year.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
TMP=$(mktemp -d) || exit 1
R="$EV/stone-paths-page.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PORT=8961
BIN="$TMP/oe-stone-paths-page"
PID="$TMP/stone-paths-page-serve.pid"
LOG="$TMP/stone-paths-page-serve.log"
S="http://localhost:$PORT"
trap '[ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null; rm -rf "$TMP"' EXIT
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" run --seed 1 --ticks 28872 --llm stub --save "$TMP/stone-page-200.json" >/dev/null 2>&1 \
	|| die "day-200 village could not be played"
"$BIN" run --seed 1 --ticks 27432 --llm stub --save "$TMP/stone-page-190.json" >/dev/null 2>&1 \
	|| die "day-190 village could not be played"

start_serve() {
	"$BIN" serve --load "$1" --port "$PORT" --llm stub >"$LOG" 2>&1 &
	echo $! > "$PID"
	for _ in 1 2 3 4 5 6 7 8 9 10; do
		if curl -s -o /dev/null "$S/api/state"; then
			curl -s -X POST "$S/api/pause" >/dev/null
			break
		fi
		sleep 1
	done
	curl -s "$S/api/state" | jq -e '.stone_paths | length >= 5' >/dev/null \
		|| die "served village has fewer than 5 stone paths"
}
stop_serve() { [ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null; rm -f "$PID"; sleep 1; }

NODE=$(command -v node) || die "node not available"
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell not found at $CHROME"
DRIVER="$TMP/stone-paths-page-driver.js"
cat > "$DRIVER" <<'EOF'
// One viewport: Fit, pause, screenshot, and report the page
// coordinates of the centres of one `stone`, one `path` and one
// `door` sprite, as JSON on stdout.
const { spawn } = require("child_process");
const fs = require("fs");
const [shell, cdpPort, url, ev, size, W, H, mobile] = process.argv.slice(2);
const ch = spawn(shell, ["--no-sandbox", "--remote-debugging-port=" + cdpPort,
  "--user-data-dir=" + require("path").join(__dirname, "profile-" + cdpPort), "about:blank"], { stdio: "ignore" });
const sleep = ms => new Promise(x => setTimeout(x, ms));
setTimeout(async () => {
  try {
    const r = await (await fetch("http://127.0.0.1:" + cdpPort + "/json")).json();
    const ws = new WebSocket(r.find(t => t.type === "page").webSocketDebuggerUrl);
    await new Promise((ok, no) => { ws.onopen = ok; ws.onerror = no; });
    let i = 0; const p = new Map();
    const send = (m, q) => new Promise((ok, no) => { const k = ++i; p.set(k, [ok, no]); ws.send(JSON.stringify({ id: k, method: m, params: q || {} })); });
    ws.onmessage = e => { const m = JSON.parse(e.data); if (p.has(m.id)) { const [a, b] = p.get(m.id); p.delete(m.id); m.error ? b(m.error) : a(m.result); } };
    const evalv = expr => send("Runtime.evaluate", { expression: expr, returnByValue: true }).then(v => {
      if (v.exceptionDetails) throw new Error(v.exceptionDetails.text || "eval failed");
      return v.result.value;
    });
    const clickId = async id => {
      const c = await evalv(`(() => { const r = document.getElementById(${JSON.stringify(id)}).getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`);
      await send("Input.dispatchMouseEvent", { type: "mousePressed", x: c[0], y: c[1], button: "left", clickCount: 1 });
      await send("Input.dispatchMouseEvent", { type: "mouseReleased", x: c[0], y: c[1], button: "left", clickCount: 1 });
    };
    await send("Page.enable");
    await send("Emulation.setDeviceMetricsOverride", { width: +W, height: +H, deviceScaleFactor: 1, mobile: mobile === "1" });
    await send("Page.navigate", { url });
    let ready = false;
    for (let t = 0; t < 40 && !ready; t++) {
      await sleep(500);
      ready = await evalv(`typeof app !== "undefined" && !!app.stage && !!document.querySelector("canvas")`).catch(() => false);
    }
    if (!ready) throw new Error("the page never drew the village");
    await evalv(`document.getElementById("fit").click()`);
    await sleep(600);
    await fetch(url + "/api/pause", { method: "POST" });
    await sleep(900);
    const centres = await evalv(`(() => {
      const cr = document.querySelector("canvas").getBoundingClientRect();
      const out = { stone: [], path: [], door: [] };
      const walk = o => {
        if (out[o.label] && out[o.label].length < 300) {
          const b = o.getBounds();
          // A corner-quarter sprite paints only its quarter(s) of the
          // rect; the rest is transparent and shows whatever lies
          // beneath. Record the texture frame so the sampler can
          // judge only the painted quarters (mask bits NW=1 NE=2
          // SW=4 SE=8 in the row's frame index).
          const f = o.texture && o.texture.frame;
          out[o.label].push([cr.left + b.x, cr.top + b.y, b.width, b.height,
            f ? f.x / 16 : -1, f ? f.y / 16 : -1]);
        }
        (o.children || []).forEach(walk);
      };
      walk(app.stage);
      return out;
    })()`);
    if (!centres.stone.length || !centres.path.length) throw new Error("no stone/path sprite drawn: " + JSON.stringify(centres));
    const s = await send("Page.captureScreenshot", { format: "png" });
    fs.writeFileSync(ev + "/stone-paths-page." + size + ".png", Buffer.from(s.data, "base64"));
    console.log(JSON.stringify(centres));
    ch.kill(); setTimeout(() => process.exit(0), 500);
  } catch (e) { console.log("FAIL " + (e && e.message || e)); ch.kill(); process.exit(1); }
}, 500);
EOF

# Sample every sprite rect in the screenshot PNG, once decoded.
# $1 = png, $2 = centres JSON file; prints "kind idx grey sand other".
cat > "$TMP/stone-paths-sample.py" <<'PY'
import zlib, struct, sys, json
d = open(sys.argv[1], 'rb').read(); pos = 8; idat = b''; w = h = None; ct = None
while pos < len(d):
    ln, typ = struct.unpack('>I4s', d[pos:pos+8]); pos += 8
    data = d[pos:pos+ln]; pos += 4 + ln
    if typ == b'IHDR': w, h, bd, ct = struct.unpack('>IIBB', data[:10])
    elif typ == b'IDAT': idat += data
    elif typ == b'IEND': break
raw = zlib.decompress(idat); ch = {0:1, 2:3, 3:1, 4:2, 6:4}[ct]; stride = w*ch
out = bytearray(); prev = bytearray(stride); i = 0
for y in range(h):
    f = raw[i]; i += 1; line = bytearray(raw[i:i+stride]); i += stride
    for x in range(stride):
        a = line[x-ch] if x >= ch else 0; b = prev[x]; c = prev[x-ch] if x >= ch else 0
        if f == 1: line[x] = (line[x]+a) & 255
        elif f == 2: line[x] = (line[x]+b) & 255
        elif f == 3: line[x] = (line[x]+(a+b)//2) & 255
        elif f == 4:
            p = a+b-c; pa, pb, pc = abs(p-a), abs(p-b), abs(p-c)
            line[x] = (line[x] + (a if pa <= pb and pa <= pc else (b if pb <= pc else c))) & 255
    out += line; prev = line
def px(x, y):
    o = (y*w + x)*ch
    return tuple(out[o:o+ch]) + (255,) if ch < 4 else tuple(out[o:o+4])
centres = json.load(open(sys.argv[2]))
# Corner-quarter sprites (path, stone) paint only their quarter(s);
# judge only those sub-rects, else the transparent rest measures
# whatever lies beneath. Mask bits (app.js drawCorners, art row):
# NW=1 NE=2 SW=4 SE=8, frame index = row base (path 0, stone 32) + mask.
QUARTERS = [(1, 0, 0), (2, 1, 0), (4, 0, 1), (8, 1, 1)]
# Stone quarters are drawn over the path quarter at the same corner:
# a path rect with a stone twin measures the stone, not the path.
stone_keys = {tuple(int(round(v)) for v in r[:4]) for r in centres.get("stone", [])}
# Doorsteps (gravel) are mostly transparent too: a door rect over a
# path or stone quarter measures the quarter beneath, not the
# doorstep. Skip door rects that overlap any path or stone rect.
under = []
for k in ("path", "stone"):
    for r in centres.get(k, []):
        under.append((int(round(r[0])), int(round(r[1])), int(round(r[2])), int(round(r[3]))))
def overlaps(r):
    x, y, rw, rh = (int(round(v)) for v in r[:4])
    return any(x < ux+uw and ux < x+rw and y < uy+uh and uy < y+rh for ux, uy, uw, uh in under)
for kind, rects in centres.items():
    for idx, rect in enumerate(rects):
        if kind == "path" and tuple(int(round(v)) for v in rect[:4]) in stone_keys:
            continue
        if kind == "door" and overlaps(rect):
            continue
        x, y, rw, rh = rect[:4]
        x0, y0 = int(round(x)), int(round(y))
        x1, y1 = x0 + max(1, int(round(rw))), y0 + max(1, int(round(rh)))
        boxes = [(x0, y0, x1, y1)]
        if kind in ("path", "stone") and len(rect) >= 6 and rect[4] >= 0:
            base = 0 if kind == "path" else 32
            mask = int(round(rect[4])) - base
            hx, hy = (x1 - x0) // 2, (y1 - y0) // 2
            boxes = [(x0 + qx*hx, y0 + qy*hy, x0 + qx*hx + max(1, hx), y0 + qy*hy + max(1, hy))
                     for bit, qx, qy in QUARTERS if mask & bit]
            if not boxes: boxes = [(x0, y0, x1, y1)]
        grey = sand = other = 0
        for bx0, by0, bx1, by1 in boxes:
            for cy in range(max(0, by0), min(h, by1)):
                for cx in range(max(0, bx0), min(w, bx1)):
                    r, g, b, a = px(cx, cy)
                    if a < 128: other += 1
                    elif max(r, g, b) - min(r, g, b) <= 25 and 90 <= r <= 200: grey += 1
                    elif r > g + 25 and r > b + 25: sand += 1
                    else: other += 1
        print(kind, idx, grey, sand, other)
PY

check_view() { # $1 = save, $2 = label, $3 = cdp port, $4 = W, $5 = H, $6 = mobile
	start_serve "$1"
	centres=$("$NODE" "$DRIVER" "$CHROME" "$3" "$S" "$EV" "$2" "$4" "$5" "$6") || { stop_serve; die "stone-paths-page $2 drive failed"; }
	stop_serve
	shot="$EV/stone-paths-page.$2.png"
	[ -s "$shot" ] || die "no screenshot for $2"
	label=$2
	printf '%s' "$centres" > "$TMP/stone-paths-centres.json"
	sampled=$(python3 -I "$TMP/stone-paths-sample.py" "$shot" "$TMP/stone-paths-centres.json") || die "$label: sampling failed"
	# Corner quarters are mostly transparent by design, so judge the
	# whole street: all stone rects together vs all worn-path rects.
	for kind in stone path door; do
		set -- $(printf '%s\n' "$sampled" | awk -v k="$kind" '$1 == k { g += $3; s += $4; o += $5 } END { print g+0, s+0, o+0 }')
		echo "$label $kind total: grey=$1 sand=$2 other=$3"
		case $kind in
			stone) [ "$1" -gt "$2" ] || die "$label: stone sprites are not grey (grey=$1 sand=$2 other=$3)";;
			path)  [ "$2" -gt "$1" ] || die "$label: worn path sprites are not sand (grey=$1 sand=$2 other=$3)";;
			door)  [ "$1" -lt "$2" ] || die "$label: doorsteps turned grey (grey=$1 sand=$2 other=$3)";;
		esac
	done
}

check_view "$TMP/stone-page-200.json" desktop-200 9361 1280 800 0
check_view "$TMP/stone-page-200.json" phone-200 9362 390 844 1
check_view "$TMP/stone-page-190.json" desktop-190 9363 1280 800 0
check_view "$TMP/stone-page-190.json" phone-190 9364 390 844 1
ok "stone sprites mostly grey and worn path sprites mostly sand in real screenshots at Fit zoom, desktop and phone, spring (day 200) and winter (day 190); doorsteps not grey"

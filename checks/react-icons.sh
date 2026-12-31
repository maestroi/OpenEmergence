#!/bin/sh
# checks/react-icons.sh — GOAL outcome 6, the reaction pictures: a heart,
# tear or flame above a reacting villager must be fully visible above its
# own head, covering neither a work badge (icon or name pill) nor any
# other villager's body, at 1280x800 and at 390x844, fitted, with a
# villager selected and zoomed in. Saves are seed 1 with the built-in
# brain: tick 1389 (birth), 10535 (fire) and 14828 (death).
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
TMP=$(mktemp -d) || exit 1
R="$EV/react-icons.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PORT=8965
BIN="$TMP/oe-react-icons"
PID="$TMP/react-icons-serve.pid"
LOG="$TMP/react-icons-serve.log"
S="http://localhost:$PORT"
trap '[ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null; rm -rf "$TMP"' EXIT
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

make_save() { # $1 = tick, $2 = file
	"$BIN" run --seed 1 --ticks "$1" --llm stub --save "$2" >/dev/null 2>&1 \
		|| die "seed 1 to tick $1 could not be played"
}

start_serve() { # $1 = save, $2 = first good tick, $3 = last good tick
	"$BIN" serve --load "$1" --port "$PORT" --llm stub >"$LOG" 2>&1 &
	echo $! > "$PID"
	for _ in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26 27 28 29 30 31 32 33 34 35 36 37 38 39 40; do
		tick=$(curl -s "$S/api/state" | jq -r '.tick // -1' 2>/dev/null)
		case "$tick" in ''|*[!0-9-]*) tick=-1 ;; esac
		if [ "$tick" -ge "$2" ] 2>/dev/null; then
			curl -s -X POST "$S/api/pause" >/dev/null
			break
		fi
		sleep 0.2
	done
	good=$(curl -s "$S/api/state" | jq -e --argjson lo "$2" --argjson hi "$3" \
		'.paused and .tick >= $lo and .tick <= $hi' >/dev/null 2>&1 && echo yes || echo no)
	[ "$good" = yes ] || die "served village is not paused at tick $2-$3 (tick $(curl -s "$S/api/state" | jq -r .tick))"
}
stop_serve() { [ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null; rm -f "$PID"; sleep 1; }

NODE=$(command -v node) || die "node not available"
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell not found at $CHROME"
DRIVER="$TMP/react-icons-driver.js"
cat > "$DRIVER" <<'EOF'
// One viewport, one leg: geometry of the reaction pictures in three
// phases — fitted, a reactor selected, zoomed in on a reactor.
const { spawn } = require("child_process");
const [shell, cdpPort, url, size, W, H, mobile, leg, lo, hi] = process.argv.slice(2);
const ch = spawn(shell, ["--headless", "--no-sandbox", "--remote-debugging-port=" + cdpPort,
  "--user-data-dir=" + require("path").join(__dirname, "profile-" + cdpPort), "about:blank"], { stdio: "ignore" });
const sleep = ms => new Promise(x => setTimeout(x, ms));
const fail = m => { console.log("FAIL " + m); try { ch.kill(); } catch {} process.exit(1); };
setTimeout(async () => {
  try {
    let r = null;
    for (let t = 0; t < 40 && !r; t++) {
      try { r = await (await fetch("http://127.0.0.1:" + cdpPort + "/json")).json(); } catch { await sleep(500); }
    }
    if (!r) throw new Error("chrome never opened CDP");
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
    const evalv = expr => send("Runtime.evaluate", { expression: expr, returnByValue: true }).then(v => {
      if (v.exceptionDetails) throw new Error(v.exceptionDetails.text || "eval failed");
      return v.result.value;
    });
    const click = async (x, y) => {
      await send("Input.dispatchMouseEvent", { type: "mousePressed", x, y, button: "left", clickCount: 1 });
      await send("Input.dispatchMouseEvent", { type: "mouseReleased", x, y, button: "left", clickCount: 1 });
    };
    const clickId = id => evalv(`(() => { const r = document.getElementById(${JSON.stringify(id)}).getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`).then(c => click(c[0], c[1]));
    const state = async () => (await fetch(url + "/api/state")).json();

    // Stage-space bounds for every sign, from the scene graph itself:
    // a reaction picture, a work badge's icon and pill, and a body.
    const GEOMETRY = `(() => {
      const EXT = { birth: [-8, -9, 8, 8], death: [-6, -11, 6, 7], fire: [-9.6, -11.2, 9.6, 8] };
      const pos = obj => { // stage-space origin and the scale of the whole chain
        const chain = [];
        for (let o = obj; o && o !== app.stage; o = o.parent) chain.push(o);
        let x = 0, y = 0, s = 1;
        for (let k = chain.length - 1; k >= 0; k--) { x += chain[k].x * s; y += chain[k].y * s; s *= chain[k].scale.x; }
        return [x, y, s];
      };
      const rect = (p, e) => [p[0] + e[0] * p[2], p[1] + e[1] * p[2], p[0] + e[2] * p[2], p[1] + e[3] * p[2]];
      const overlap = (a, b) => (Math.min(a[2], b[2]) - Math.max(a[0], b[0]) > 0) && (Math.min(a[3], b[3]) - Math.max(a[1], b[1]) > 0);
      const problems = [];
      const reacting = state.villagers.filter(v => {
        const vw = views.get(v.id);
        if (!v.react || !vw || !vw.c.visible) return false;
        const sx = app.stage.x + vw.c.x * mapScale, sy = app.stage.y + vw.c.y * mapScale;
        return sx >= 0 && sx <= width && sy >= 0 && sy <= height + TILE * mapScale;
      });
      if (!reacting.length) return { problems: ["no visible reacting villager"] };
      for (const v of reacting) {
        const view = views.get(v.id);
        if (!view.reactIcon) { problems.push(v.name + " (" + v.react + "): no reaction picture"); continue; }
        if (!view.reactIcon.visible) { problems.push(v.name + " (" + v.react + "): reaction picture hidden"); continue; }
        const rb = rect(pos(view.reactIcon), EXT[v.react]);
        if (rb[3] > view.c.y - 24 + 1) problems.push(v.name + " (" + v.react + "): picture bottom " + rb[3].toFixed(1) + " is not above the head (top " + (view.c.y - 24).toFixed(1) + ")");
        const scr = [app.stage.x + rb[0] * mapScale, app.stage.y + rb[1] * mapScale, app.stage.x + rb[2] * mapScale, app.stage.y + rb[3] * mapScale];
        if (scr[0] < 0 || scr[1] < 0 || scr[2] > width || scr[3] > height) problems.push(v.name + " (" + v.react + "): picture outside the window: " + JSON.stringify(scr));
        const badgeParts = wv => {
          const out = [];
          if (!wv.badge.visible) return out;
          if (wv.icon.visible) out.push(["work badge icon", rect(pos(wv.icon), [-8, -16, 8, 0])]);
          const pill = wv.badge.children[0];
          if (pill.visible) out.push(["name pill", rect(pos(pill), [-wv.labelWidth / 2, -24, wv.labelWidth / 2, 0])]);
          return out;
        };
        for (const [what, b] of badgeParts(view)) if (overlap(rb, b)) problems.push(v.name + " (" + v.react + "): picture covered by its own " + what);
        for (const o of state.villagers) {
          if (o.id === v.id) continue;
          const ov = views.get(o.id); if (!ov || !ov.c.visible) continue;
          if (overlap(rb, rect(pos(ov.c), [-8, -24, 8, 0]))) problems.push(v.name + " (" + v.react + "): picture covers " + o.name + "'s body");
          for (const [what, b] of badgeParts(ov)) if (overlap(rb, b)) problems.push(v.name + " (" + v.react + "): picture covered by " + o.name + "'s " + what);
        }
      }
      return { problems, checked: reacting.map(v => v.id) };
    })()`;
    const checkGeometry = async phase => {
      const g = await evalv(GEOMETRY);
      if (g.problems.length) return fail(size + " " + leg + " " + phase + ": " + g.problems.join(" ; "));
      console.log(size + " " + leg + " " + phase + ": pictures clear of badges and bodies (" + (g.checked || []).join(",") + ")");
      return g.checked;
    };

    await send("Emulation.setDeviceMetricsOverride", { width: +W, height: +H, deviceScaleFactor: 1, mobile: mobile === "1" });
    await send("Page.navigate", { url });
    let ready = false;
    for (let t = 0; t < 40 && !ready; t++) {
      await sleep(500);
      ready = await evalv(`typeof app !== "undefined" && !!app.stage && !!document.querySelector("canvas")`).catch(() => false);
    }
    if (!ready) throw new Error("the page never drew the village");
    await clickId("fit"); await sleep(400);
    await fetch(url + "/api/pause", { method: "POST" }); await sleep(900);
    const s = await state();
    if (s.tick < +lo || s.tick > +hi) return fail(size + " " + leg + ": paused tick " + s.tick + " is not " + lo + "-" + hi);
    const kind = leg === "birth" ? "birth" : leg === "fire" ? "fire" : "death";
    const reacting = (s.villagers || []).filter(v => v.react === kind);
    if (!reacting.length) return fail(size + " " + leg + ": nobody with react=" + kind + " at tick " + s.tick);
    const checked = await checkGeometry("fitted");
    // A selected reactor carries its name pill and work badge.
    await evalv(`select(${reacting[0].id})`); await sleep(800);
    await checkGeometry("selected");
    // Zoomed in on a reactor, badges are drawn for everyone.
    await clickId("zoomIn");
    await evalv(`(() => { const v = views.get(${reacting[0].id}); centerX = v.c.x; centerY = v.c.y - TILE / 2; positionCamera(); return true; })()`);
    await sleep(900);
    const zoomed = await checkGeometry("zoomed");
    if (!zoomed || !zoomed.length) return fail(size + " " + leg + ": no reacting villager in view after zooming");
    if (errors.length) return fail(size + " " + leg + ": page errors: " + errors.join(" ; "));
    console.log(size + " " + leg + ": OK");
    ch.kill(); setTimeout(() => process.exit(0), 500);
  } catch (e) { fail(size + " " + leg + ": " + (e && e.message || e)); }
}, 500);
EOF

make_save 1389 "$TMP/birth-1389.json"
make_save 10535 "$TMP/fire-10535.json"
make_save 14828 "$TMP/death-14828.json"

check_view() { # $1 = label, $2 = cdp port, $3 = W, $4 = H, $5 = mobile, $6 = leg, $7 = save, $8 = lo, $9 = hi
	start_serve "$7" "$8" "$9"
	"$NODE" "$DRIVER" "$CHROME" "$2" "$S" "$1" "$3" "$4" "$5" "$6" "$8" "$9" || { stop_serve; die "react-icons $1 $6 drive failed"; }
	stop_serve
}

for leg in birth fire death; do
	case "$leg" in
	birth) save="$TMP/birth-1389.json"; lo=1389; hi=1393 ;;
	fire)  save="$TMP/fire-10535.json"; lo=10535; hi=10540 ;;
	death) save="$TMP/death-14828.json"; lo=14828; hi=14833 ;;
	esac
	check_view desktop 9393 1280 800 0 "$leg" "$save" "$lo" "$hi"
	check_view phone 9394 390 844 1 "$leg" "$save" "$lo" "$hi"
done
ok "heart, tear and flame pictures clear of work badges and other bodies, fitted, selected and zoomed, at 1280x800 and 390x844"
echo "react-icons: PASS"

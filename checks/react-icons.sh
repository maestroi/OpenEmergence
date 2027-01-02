#!/bin/sh
# checks/react-icons.sh: GOAL outcome 6, the reaction pictures. A heart, tear
# or flame sits right above its owner's head (at most half its width aside,
# 1 to 6 px up) and is covered by no work
# badge (icon or name pill, its own or a neighbour's), at 1280x800 and
# at 390x844, fitted, with a villager selected and zoomed in. Saves are
# seed 1 with the built-in brain: tick 1389 (birth), 10535 (fire) and
# 14828 (death).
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

moment() { # $1 = birth, fire or death: a save of people at one, and its tick in $at
	at=$(go run ./tools/moment -kind "$1" -save "$TMP/$1.json") || die "no village with people at a $1"
}

make_save() { # $1 = tick, $2 = file
	# The reaction saves are the world from before own plans: pin
	# own_plans 0 (GOAL.md "Done means" for older fixed-seed checks;
	# own_plans 1 moves the fire, so tick 10535 has no fire reactor).
	printf '{"rules":[{"name":"own_plans","value":0}]}' > "$TMP/own-plans-off.json"
	"$BIN" run --seed 1 --ticks "$1" --llm stub --rules "$TMP/own-plans-off.json" --save "$2" >/dev/null 2>&1 \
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

    // Rendered bounds from getBounds: a picture must be over its own
    // head, inside the map area, and covered by no badge.
    const GEOMETRY = `(() => {
      const overlap = (a, b) => (Math.min(a.x + a.width, b.x + b.width) - Math.max(a.x, b.x) > 0) && (Math.min(a.y + a.height, b.y + b.height) - Math.max(a.y, b.y) > 0);
      const problems = [];
      const reacting = state.villagers.filter(v => {
        const vw = views.get(v.id);
        if (!v.react || !vw || !vw.c.visible) return false;
        const sx = app.stage.x + vw.c.x * mapScale, sy = app.stage.y + vw.c.y * mapScale;
        return sx >= 0 && sx <= width && sy >= 24 * mapScale + 32 && sy <= height; // room for a picture above the head
      });
      if (!reacting.length) return { problems: ["no visible reacting villager"] };
      const badgeParts = wv => {
        const out = [];
        if (!wv.badge.visible) return out;
        try { if (wv.icon.visible) out.push(["work badge icon", wv.icon.getBounds()]); } catch {}
        const pill = wv.badge.children[0];
        try { if (pill && pill.visible) out.push(["name pill", pill.getBounds()]); } catch {}
        return out;
      };
      for (const v of reacting) {
        const view = views.get(v.id);
        if (!view.reactIcon) { problems.push(v.name + " (" + v.react + "): no reaction picture"); continue; }
        if (!view.reactIcon.visible) { problems.push(v.name + " (" + v.react + "): reaction picture hidden"); continue; }
        let rb; try { rb = view.reactIcon.getBounds(); } catch (e) { problems.push(v.name + ": getBounds failed: " + e.message); continue; }
        const centreX = rb.x + rb.width / 2, bodyX = app.stage.x + view.c.x * mapScale;
        const headTop = app.stage.y + (view.c.y - 24) * mapScale;
        const gap = headTop - (rb.y + rb.height);
        if (Math.abs(centreX - bodyX) > rb.width / 2 + 1) problems.push(v.name + " (" + v.react + "): picture centre x " + centreX.toFixed(1) + " is not over its owner (body x " + bodyX.toFixed(1) + ")");
        if (gap < 1 || gap > 6) problems.push(v.name + " (" + v.react + "): picture bottom is " + gap.toFixed(1) + "px above its owner's head top (want 1..6px)");
        if (rb.x < 0 || rb.y < 0 || rb.x + rb.width > width || rb.y + rb.height > height) problems.push(v.name + " (" + v.react + "): picture outside the map area: " + JSON.stringify([rb.x, rb.y, rb.width, rb.height]));
        for (const [what, b] of badgeParts(view)) if (overlap(rb, b)) problems.push(v.name + " (" + v.react + "): picture covered by its own " + what);
        for (const o of state.villagers) {
          if (o.id === v.id) continue;
          const ov = views.get(o.id); if (!ov || !ov.c.visible) continue;
          for (const [what, b] of badgeParts(ov)) if (overlap(rb, b)) problems.push(v.name + " (" + v.react + "): picture covered by " + o.name + "'s " + what);
        }
      }
      return { problems, checked: reacting.map(v => v.id) };
    })()`;
    const checkGeometry = async phase => {
      const g = await evalv(GEOMETRY);
      if (g.problems.length) return fail(size + " " + leg + " " + phase + ": " + g.problems.join(" ; "));
      console.log(size + " " + leg + " " + phase + ": pictures over their owners' heads, clear of badges (" + (g.checked || []).join(",") + ")");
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
    await evalv(`document.getElementById("fit").click()`); await sleep(400);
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
    await evalv(`document.getElementById("zoomIn").click()`);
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


check_view() { # $1 = label, $2 = cdp port, $3 = W, $4 = H, $5 = mobile, $6 = leg, $7 = save, $8 = lo, $9 = hi
	start_serve "$7" "$8" "$9"
	"$NODE" "$DRIVER" "$CHROME" "$2" "$S" "$1" "$3" "$4" "$5" "$6" "$8" "$9" || { stop_serve; die "react-icons $1 $6 drive failed"; }
	stop_serve
}

for leg in birth fire death; do
	case "$leg" in
	birth) moment birth; save="$TMP/birth.json"; lo=$at; hi=$((at + 5)) ;;
	fire)  moment fire; save="$TMP/fire.json"; lo=$at; hi=$((at + 5)) ;;
	death) moment death; save="$TMP/death.json"; lo=$at; hi=$((at + 5)) ;;
	esac
	check_view desktop 9393 1280 800 0 "$leg" "$save" "$lo" "$hi"
	check_view phone 9394 390 844 1 "$leg" "$save" "$lo" "$hi"
done
ok "heart, tear and flame over their owner's head, clear of work badges, fitted, selected and zoomed, at 1280x800 and 390x844"
echo "react-icons: PASS"

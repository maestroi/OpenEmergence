#!/bin/sh
# checks/react-clear.sh — faults 8, 9 and 10: a reaction picture must sit
# above its owner's head without covering another villager or a house's
# sleepers ("Zzz 3") sign, and a selected person's name pill must sit
# directly at their head or on top of their reaction picture — not
# climb two squares away past flames, work badges and roofs.
# Reproduced at 1280x800 on seed 1, tick 10535 (fire): Nila's flame
# covered Ana's legs and selection ring, Ana's pill stood 131px above
# her head, and Kaya's / Hugo's flames cut the left side of a "3"
# sleepers sign. The check measures rendered bounds (getBounds) against
# every other visible body's head-to-feet proxy and every visible
# sleepers sign, fitted, with Ana selected, and zoomed in on Ana.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
TMP=$(mktemp -d) || exit 1
R="$EV/react-clear.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PORT=8968
BIN="$TMP/oe-react-clear"
PID="$TMP/react-clear-serve.pid"
LOG="$TMP/react-clear-serve.log"
S="http://localhost:$PORT"
trap '[ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null; rm -rf "$TMP"' EXIT
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" run --seed 1 --ticks 10535 --llm stub --save "$TMP/fire-10535.json" >/dev/null 2>&1 \
	|| die "seed 1 to tick 10535 could not be played"

start_serve() {
	"$BIN" serve --load "$TMP/fire-10535.json" --port "$PORT" --llm stub >"$LOG" 2>&1 &
	echo $! > "$PID"
	for _ in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26 27 28 29 30 31 32 33 34 35 36 37 38 39 40; do
		tick=$(curl -s "$S/api/state" | jq -r '.tick // -1' 2>/dev/null)
		case "$tick" in ''|*[!0-9-]*) tick=-1 ;; esac
		if [ "$tick" -ge 10535 ] 2>/dev/null; then
			curl -s -X POST "$S/api/pause" >/dev/null
			break
		fi
		sleep 0.2
	done
	good=$(curl -s "$S/api/state" | jq -e '.paused and .tick >= 10535 and .tick <= 10540' >/dev/null 2>&1 && echo yes || echo no)
	[ "$good" = yes ] || die "served village is not paused at tick 10535-10540 (tick $(curl -s "$S/api/state" | jq -r .tick))"
}
stop_serve() { [ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null; rm -f "$PID"; sleep 1; }

NODE=$(command -v node) || die "node not available"
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell not found at $CHROME"
DRIVER="$TMP/react-clear-driver.js"
cat > "$DRIVER" <<'EOF'
// One viewport, fire tick 10535: reaction pictures clear of bodies and
// sleepers signs; Ana's name pill directly on her head or flame.
const { spawn } = require("child_process");
const [shell, cdpPort, url, size, W, H, mobile] = process.argv.slice(2);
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
      if (m.method === "Log.entryAdded" && m.params.entry.level === "error" && !/status of 400/.test(m.params.entry.text)) errors.push("log: " + (m.params.entry.text || ""));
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

    const GEOMETRY = `(() => {
      const overlap = (a, b) => (Math.min(a.x + a.width, b.x + b.width) - Math.max(a.x, b.x) > 0) &&
        (Math.min(a.y + a.height, b.y + b.height) - Math.max(a.y, b.y) > 0);
      const problems = [];
      const reacting = state.villagers.filter(v => {
        const vw = views.get(v.id);
        if (!v.react || !vw || !vw.c.visible) return false;
        const sx = app.stage.x + vw.c.x * mapScale, sy = app.stage.y + vw.c.y * mapScale;
        return sx >= 0 && sx <= width && sy >= 0 && sy <= height + TILE * mapScale;
      });
      if (reacting.length < 3) return { problems: ["only " + reacting.length + " visible reactors, want at least 3"], checked: reacting.map(v => v.id) };
      // Sleepers signs: every visible house count sign, and at least one "3".
      const zzz = [];
      for (const [key, house] of houses) {
        if (!house.count || !house.zzz || !house.zzz.visible) continue;
        try { zzz.push({ key, text: house.zzz.text, bounds: house.zzz.getBounds() }); } catch {}
      }
      if (!zzz.length) return { problems: ["no visible sleepers sign"], checked: reacting.map(v => v.id) };
      if (!zzz.some(z => z.text.includes("3"))) return { problems: ["no visible sleepers sign with a 3: " + JSON.stringify(zzz.map(z => z.text))], checked: reacting.map(v => v.id) };
      const bodies = state.villagers.map(v => {
        const vw = views.get(v.id);
        if (!vw || !vw.c.visible) return null;
        const cx = app.stage.x + vw.c.x * mapScale;
        return { id: v.id, name: v.name, rect: { x: cx - 8 * mapScale, y: app.stage.y + (vw.c.y - 24) * mapScale, width: 16 * mapScale, height: 24 * mapScale } };
      }).filter(Boolean);
      const icons = [];
      for (const v of reacting) {
        const view = views.get(v.id);
        if (!view.reactIcon) { problems.push(v.name + " (" + v.react + "): no reaction picture"); continue; }
        if (!view.reactIcon.visible) { problems.push(v.name + " (" + v.react + "): reaction picture hidden"); continue; }
        let b; try { b = view.reactIcon.getBounds(); } catch (e) { problems.push(v.name + ": getBounds failed: " + e.message); continue; }
        icons.push({ name: v.name, bounds: b });
        const headTop = app.stage.y + (view.c.y - 24) * mapScale;
        const gap = headTop - (b.y + b.height);
        if (gap < 1) problems.push(v.name + ": picture bottom is not above its owner's head top (gap " + gap.toFixed(1) + "px)");
        if (b.x < 0 || b.y < 0 || b.x + b.width > width || b.y + b.height > height)
          problems.push(v.name + ": picture outside the map area: " + JSON.stringify([b.x, b.y, b.width, b.height]));
        for (const other of bodies) {
          if (other.id === v.id) continue;
          if (overlap(b, other.rect)) problems.push(v.name + "'s picture covers " + other.name + "'s body");
        }
        for (const z of zzz) {
          if (overlap(b, z.bounds)) problems.push(v.name + "'s picture covers the sleepers sign " + JSON.stringify(z.text) + " at " + z.key);
        }
      }
      for (let a = 0; a < icons.length; a++) for (let c = a + 1; c < icons.length; c++)
        if (overlap(icons[a].bounds, icons[c].bounds)) problems.push("pictures of " + icons[a].name + " and " + icons[c].name + " overlap each other");
      return { problems, checked: reacting.map(v => v.id), zzz: zzz.length };
    })()`;
    const checkGeometry = async phase => {
      const g = await evalv(GEOMETRY);
      if (g.problems.length) return fail(size + " " + phase + ": " + g.problems.join(" ; "));
      console.log(size + " " + phase + ": pictures above their owners, clear of bodies and " + g.zzz + " sleepers signs (" + (g.checked || []).join(",") + ")");
      return g.checked;
    };
    // Ana's name pill: directly on her head, or on top of her flame.
    const checkAna = async phase => {
      const a = await evalv(`(() => {
        const v = state.villagers.find(v => v.name === "Ana");
        if (!v) return { error: "no Ana in state" };
        const view = views.get(v.id);
        if (!view) return { error: "no view for Ana" };
        if (!view.badge.visible) return { error: "Ana's badge is hidden" };
        const pill = view.badge.children[0];
        if (!pill || !pill.visible) return { error: "Ana's name pill is hidden" };
        const pb = pill.getBounds();
        const bb = view.badge.getBounds();
        const headTop = app.stage.y + (view.c.y - 24) * mapScale;
        const bodyX = app.stage.x + view.c.x * mapScale;
        let iconTop = null, iconBounds = null;
        try { if (view.reactIcon && view.reactIcon.visible) { const ib = view.reactIcon.getBounds(); iconTop = ib.y; iconBounds = [ib.x, ib.y, ib.width, ib.height]; } } catch {}
        // The pill sits to the right of the work icon inside the badge,
        // so the badge as a whole is what must stay near Ana.
        return { pillBottom: pb.y + pb.height, pill: [pb.x, pb.y, pb.width, pb.height], badgeCentreX: bb.x + bb.width / 2, headTop, bodyX, iconTop, iconBounds };
      })()`);
      if (a.error) return fail(size + " " + phase + ": " + a.error);
      // A sideways dodge to clear a sleepers sign is allowed, but
      // the pill must stay on the sign itself (gap and horizontal
      // overlap below), not float away: 48px is a dodge, 131px was
      // the fault.
      if (Math.abs(a.badgeCentreX - a.bodyX) > 48)
        return fail(size + " " + phase + ": Ana's badge centre x " + a.badgeCentreX.toFixed(1) + " is not near Ana (body x " + a.bodyX.toFixed(1) + ")");
      if (a.iconTop !== null) {
        const gap = a.iconTop - a.pillBottom;
        if (gap < 0 || gap > 8) return fail(size + " " + phase + ": Ana's name pill bottom is " + gap.toFixed(1) + "px from her flame's top (want 0..8px, pill bottom " + a.pillBottom.toFixed(1) + ", flame top " + a.iconTop.toFixed(1) + ")");
        if (a.pill[0] + a.pill[2] <= a.iconBounds[0] || a.pill[0] >= a.iconBounds[0] + a.iconBounds[2])
          return fail(size + " " + phase + ": Ana's name pill " + JSON.stringify(a.pill) + " does not sit over her flame " + JSON.stringify(a.iconBounds));
      } else {
        const gap = a.headTop - a.pillBottom;
        if (gap < 0 || gap > 8) return fail(size + " " + phase + ": Ana's name pill bottom is " + gap.toFixed(1) + "px above her head top (want 0..8px)");
      }
      console.log(size + " " + phase + ": Ana's name pill directly on her flame/head (pill bottom " + a.pillBottom.toFixed(1) + ", flame top " + a.iconTop + ", head top " + a.headTop.toFixed(1) + ")");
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
    if (s.tick < 10535 || s.tick > 10540) return fail(size + ": paused tick " + s.tick + " is not 10535-10540");
    const ana = (s.villagers || []).find(v => v.name === "Ana");
    if (!ana || ana.react !== "fire") return fail(size + ": Ana is not a fire reactor at tick " + s.tick + " (react=" + (ana && ana.react) + ")");
    await checkGeometry("fitted");
    await evalv(`select(${ana.id})`); await sleep(800);
    await checkGeometry("Ana selected");
    await checkAna("Ana selected");
    await clickId("zoomIn");
    await evalv(`(() => { const v = views.get(${ana.id}); centerX = v.c.x; centerY = v.c.y - TILE / 2; positionCamera(); return true; })()`);
    await sleep(900);
    await checkGeometry("zoomed on Ana");
    await checkAna("zoomed on Ana");
    if (errors.length) return fail(size + ": page errors: " + errors.join(" ; "));
    console.log(size + ": OK");
    ch.kill(); setTimeout(() => process.exit(0), 500);
  } catch (e) { fail(size + ": " + (e && e.message || e)); }
}, 500);
EOF

check_view() { # $1 = label, $2 = cdp port, $3 = W, $4 = H, $5 = mobile
	start_serve
	"$NODE" "$DRIVER" "$CHROME" "$2" "$S" "$1" "$3" "$4" "$5" || { stop_serve; die "react-clear $1 drive failed"; }
	stop_serve
}

check_view desktop 9521 1280 800 0
check_view phone 9522 390 844 1
ok "reaction pictures clear of bodies and sleepers signs; Ana's name pill on her flame, fitted, selected and zoomed, at 1280x800 and 390x844"
echo "react-clear: PASS"

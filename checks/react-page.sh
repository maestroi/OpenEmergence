#!/bin/sh
# checks/react-page.sh — GOAL outcome 6 in a real browser: a day-talk
# sign at noon and its conversation readable to the last line after
# the two part, a heart above visitors at a new child's home, a flame
# above a fire visitor, tears above visitors at a grave, people
# together at the home and at the grave, and the panel line
# ("Happy · … had a child today", "Sad · … died …") — at 1280x800
# and at 390x844, with nothing cut off or covering something else.
# Saves are seed 1 played with the built-in brain: tick 1490 (Isla
# and Tomas talk a few ticks after the load), 1389 (two visitors stand at a new child's home),
# 10535 (a visitor walks to a burned house) and 14828 (two visitors
# stand at a grave). Pictures go to the evidence directory, never
# into the repo.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
TMP=$(mktemp -d) || exit 1
R="$EV/react-page.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PORT=8964
BIN="$TMP/oe-react-page"
PID="$TMP/react-page-serve.pid"
LOG="$TMP/react-page-serve.log"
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
DRIVER="$TMP/react-page-driver.js"
cat > "$DRIVER" <<'EOF'
// One viewport, one leg: talk, birth, fire or death.
const { spawn } = require("child_process");
const fs = require("fs");
const [shell, cdpPort, url, ev, size, W, H, mobile, leg, lo, hi] = process.argv.slice(2);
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
    const clickAt = async expr => {
      const c = await evalv(expr);
      if (!c) return false;
      await click(c[0], c[1]);
      return true;
    };
    const clickId = id => clickAt(`(() => { const r = document.getElementById(${JSON.stringify(id)}).getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`);
    const state = async () => (await fetch(url + "/api/state")).json();
    const shot = async phase => {
      const s = await send("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(ev + "/react-page." + size + "." + leg + "." + phase + ".png", Buffer.from(s.data, "base64"));
    };
    const noOverflow = async where => {
      const ow = await evalv(`(() => [document.documentElement.scrollWidth, document.body.scrollWidth, window.innerWidth])()`);
      if (ow[0] > ow[2] || ow[1] > ow[2]) return fail(size + " " + leg + ": horizontal overflow " + where + ": " + ow.join(","));
    };
    // A text must lie inside the window and inside its panel.
    const assertTextInPanel = async (pattern, what) => {
      const found = await evalv(`(() => {
        const c = document.querySelector("#person");
        if (!c) return null;
        const hit = [...c.querySelectorAll('.person-mind')].find(e => new RegExp(${JSON.stringify(pattern)}).test(e.textContent));
        if (!hit) return null;
        hit.scrollIntoView({ block: "center" });
        return true;
      })()`);
      if (!found) return fail(size + " " + leg + ": no panel line " + what);
      await sleep(300);
      const m = await evalv(`(() => {
        const hit = [...document.querySelector("#person").querySelectorAll('.person-mind')].find(e => new RegExp(${JSON.stringify(pattern)}).test(e.textContent));
        const q = document.querySelector("#person").getBoundingClientRect(), r = hit.getBoundingClientRect();
        return { r: [r.left, r.top, r.right, r.bottom], q: [q.left, q.top, q.right, q.bottom], iw: window.innerWidth, ih: window.innerHeight, text: hit.textContent };
      })()`);
      if (m.r[0] < 0 || m.r[1] < 0 || m.r[2] > m.iw || m.r[3] > m.ih) return fail(size + " " + leg + ": panel line " + what + " outside the window: " + JSON.stringify(m));
      if (m.r[0] < m.q[0] - 1 || m.r[1] < m.q[1] - 1 || m.r[2] > m.q[2] + 1 || m.r[3] > m.q[3] + 1) return fail(size + " " + leg + ": panel line " + what + " outside its panel: " + JSON.stringify(m));
      console.log(size + " " + leg + ": panel line: " + m.text);
    };
    const iconsFor = ids => evalv(`(${JSON.stringify(ids)}).filter(id => { const v = views.get(id); return v && v.reactIcon && v.reactIcon.visible && v.c.visible; })`);

    await send("Emulation.setDeviceMetricsOverride", { width: +W, height: +H, deviceScaleFactor: 1, mobile: mobile === "1" });
    await send("Page.navigate", { url });
    let ready = false;
    for (let t = 0; t < 40 && !ready; t++) {
      await sleep(500);
      ready = await evalv(`typeof app !== "undefined" && !!app.stage && !!document.querySelector("canvas")`).catch(() => false);
    }
    if (!ready) throw new Error("the page never drew the village");
    await evalv(`document.getElementById("fit").click()`);
    await sleep(400);
    if (leg === "talk") {
      // Talks are not in a save: the pair talks again a few ticks
      // after the load, so let it run until a day talk is going, then pause.
      await fetch(url + "/api/play", { method: "POST" });
      let s = await state();
      for (let w = 0; w < 60 && !(s.talks || []).some(t => t.day); w++) {
        await sleep(600);
        s = await state();
      }
      if (!(s.talks || []).some(t => t.day)) return fail(size + ": no day talk after the load");
      await fetch(url + "/api/pause", { method: "POST" });
      await sleep(900);
      s = await state();
    } else {
      await fetch(url + "/api/pause", { method: "POST" });
      await sleep(900);
      const s = await state();
      if (s.tick < +lo || s.tick > +hi) return fail(size + " " + leg + ": paused tick " + s.tick + " is not " + lo + "-" + hi);
      var s0 = s;
    }
    const s = (typeof s0 !== "undefined" && leg !== "talk") ? s0 : await state();

    if (leg === "talk") {
      const talks = (s.talks || []).filter(t => t.day);
      if (!talks.length) return fail(size + ": no day talk at noon (tick " + s.tick + ")");
      const t = talks[0];
      const names = [t.a, t.b].map(id => (s.villagers || []).find(v => v.id === id)?.name);
      // The … sign stands above the two, inside the window.
      const sign = await evalv(`(() => {
        const el = [...document.querySelectorAll('.talk-sign')].find(e => (e.getAttribute('aria-label') || '').includes(${JSON.stringify(names[0])}) && (e.getAttribute('aria-label') || '').includes(${JSON.stringify(names[1])}));
        if (!el) return null;
        const r = el.getBoundingClientRect();
        return { r: [r.left, r.top, r.right, r.bottom], iw: window.innerWidth, ih: window.innerHeight, text: el.textContent };
      })()`);
      if (!sign) return fail(size + ": no talk sign for " + names.join(" and "));
      if (sign.r[0] < 0 || sign.r[1] < 0 || sign.r[2] > sign.iw || sign.r[3] > sign.ih) return fail(size + ": talk sign outside the window: " + JSON.stringify(sign));
      await clickAt(`(() => { const el = [...document.querySelectorAll('.talk-sign')].find(e => (e.getAttribute('aria-label') || '').includes(${JSON.stringify(names[0])})); const r = el.getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`);
      // Lines arrive one after another; wait until they stop coming.
      let domLines = [], lastCount = -1, stable = 0;
      for (let w = 0; w < 40; w++) {
        await sleep(1200);
        domLines = await evalv(`[...document.querySelectorAll('#talk .lines p')].filter(p => !p.classList.contains('note')).map(p => p.textContent)`);
        if (domLines.length >= 3 && domLines.length === lastCount) { if (++stable >= 2) break; } else stable = 0;
        lastCount = domLines.length;
      }
      if (domLines.length < 3) return fail(size + ": conversation has only " + domLines.length + " lines");
      await shot("talk");
      // Let them part, then ask the page again: the same lines come back.
      await fetch(url + "/api/play", { method: "POST" });
      let parted = false;
      for (let w = 0; w < 60; w++) {
        await sleep(1000);
        const now = await state();
        if (!(now.talks || []).some(x => x.a === t.a && x.b === t.b && x.since === t.since)) { parted = true; break; }
      }
      if (!parted) return fail(size + ": the pair never parted");
      await fetch(url + "/api/pause", { method: "POST" });
      const again = await (await fetch(url + "/api/talk?a=" + t.a + "&b=" + t.b)).json();
      const want = (again.lines || []).map(l => l.who + " " + l.words);
      if (JSON.stringify(want) !== JSON.stringify(domLines)) return fail(size + ": after parting, /api/talk gives " + JSON.stringify(want) + ", not the " + JSON.stringify(domLines) + " read before");
      await shot("parted");
      console.log(size + ": day talk at noon, " + domLines.length + " lines, same after parting: " + names.join(" and "));
    } else {
      const kind = leg === "birth" ? "birth" : leg === "fire" ? "fire" : "death";
      const reacting = (s.villagers || []).filter(v => v.react === kind);
      if (!reacting.length) return fail(size + " " + leg + ": nobody with react=" + kind + " at tick " + s.tick);
      const stood = reacting.filter(v => v.action !== "move_to");
      if (leg !== "fire") {
        if (stood.length < 2) return fail(size + " " + leg + ": only " + stood.length + " visitors stand (actions " + reacting.map(v => v.action).join(",") + ")");
        const close = stood.some((a, i) => stood.slice(i + 1).some(b => Math.abs(a.x - b.x) <= 3 && Math.abs(a.y - b.y) <= 3));
        if (!close) return fail(size + " " + leg + ": standing visitors are not together: " + JSON.stringify(stood.map(v => [v.id, v.x, v.y])));
      }
      const withIcons = await iconsFor(reacting.map(v => v.id));
      const need = leg === "fire" ? 1 : 2;
      if (withIcons.length < need) return fail(size + " " + leg + ": " + withIcons.length + " reaction pictures drawn, want " + need);
      await shot("reacting");
      const who = leg === "fire" ? reacting[0] : stood[0];
      await evalv(`select(${who.id})`);
      await sleep(800);
      const pattern = kind === "birth" ? "^Happy · .* had a child" : kind === "death" ? "^Sad · .* died" : "^Sad · .* burned down";
      await assertTextInPanel(pattern, kind);
      await shot("panel");
      console.log(size + " " + leg + ": " + reacting.length + " reacting (" + kind + "), " + stood.length + " standing, " + withIcons.length + " pictures");
    }
    await noOverflow(leg);
    if (errors.length) return fail(size + " " + leg + ": page errors: " + errors.join(" ; "));
    console.log(size + " " + leg + ": OK");
    ch.kill(); setTimeout(() => process.exit(0), 500);
  } catch (e) { fail(size + " " + leg + ": " + (e && e.message || e)); }
}, 500);
EOF

make_save 1490 "$TMP/talk-1490.json"

check_view() { # $1 = label, $2 = cdp port, $3 = W, $4 = H, $5 = mobile, $6 = leg, $7 = save, $8 = lo, $9 = hi
	start_serve "$7" "$8" "$9"
	"$NODE" "$DRIVER" "$CHROME" "$2" "$S" "$EV" "$1" "$3" "$4" "$5" "$6" "$8" "$9" || { stop_serve; die "react-page $1 $6 drive failed"; }
	stop_serve
}

for leg in talk birth fire death; do
	case "$leg" in
	talk)  save="$TMP/talk-1490.json";  lo=1490; hi=1490 ;;
	birth) moment birth; save="$TMP/birth.json"; lo=$at; hi=$((at + 5)) ;;
	fire)  moment fire; save="$TMP/fire.json"; lo=$at; hi=$((at + 5)) ;;
	death) moment death; save="$TMP/death.json"; lo=$at; hi=$((at + 5)) ;;
	esac
	check_view desktop 9381 1280 800 0 "$leg" "$save" "$lo" "$hi"
	check_view phone 9382 390 844 1 "$leg" "$save" "$lo" "$hi"
done
ok "a noon day-talk sign and its lines after parting, heart/flame/tear pictures, people together at a home and a grave, and the panel line, at 1280x800 and 390x844"
echo "react-page: PASS"

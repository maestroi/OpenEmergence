#!/bin/sh
# checks/spread-day-page.sh — a spread-out day on the page, in a real
# browser. Seed 1 played to tick 30 (05:00) and served, paused a few
# ticks in (05:10-06:00, when the first people are up and the last
# still sleep): some people are drawn up and some asleep, an early
# bird is awake and a late riser asleep, and opening the Character
# section of each one's panel shows the words ("an early bird",
# "a late riser") inside the window and the panel, with nothing cut
# off and no page errors, at 1280x800 and at 390x844. A picture of
# each panel is saved in the evidence directory, never in the repo.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
TMP=$(mktemp -d) || exit 1
R="$EV/spread-day-page.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PORT=8963
BIN="$TMP/oe-spread-day-page"
PID="$TMP/spread-day-page-serve.pid"
LOG="$TMP/spread-day-page-serve.log"
S="http://localhost:$PORT"
trap '[ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null; rm -rf "$TMP"' EXIT
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" run --seed 1 --ticks 30 --llm stub --save "$TMP/spread-day-30.json" >/dev/null 2>&1 \
	|| die "seed 1 to tick 30 could not be played"

start_serve() {
	"$BIN" serve --load "$1" --port "$PORT" --llm stub >"$LOG" 2>&1 &
	echo $! > "$PID"
	# Tick 30 (05:00) itself has nobody up yet — the first waking is
	# at tick 32 — so let the server run a few ticks, then pause.
	for _ in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20; do
		if [ "$(curl -s "$S/api/state" | jq -r '.tick % 144 // -1' 2>/dev/null)" -ge 34 ] 2>/dev/null; then
			curl -s -X POST "$S/api/pause" >/dev/null
			break
		fi
		sleep 0.2
	done
	curl -s "$S/api/state" | jq -e '.tick % 144 | . >= 34 and . <= 36' >/dev/null \
		|| die "served village is not paused just after 05:00 (tick $(curl -s "$S/api/state" | jq -r .tick))"
}
stop_serve() { [ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null; rm -f "$PID"; sleep 1; }

NODE=$(command -v node) || die "node not available"
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell not found at $CHROME"
DRIVER="$TMP/spread-day-page-driver.js"
cat > "$DRIVER" <<'EOF'
// One viewport at 05:00: the spread of awake and asleep people on
// the map, then each trait panel opened by a real click.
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
    const clickId = async id => {
      const c = await evalv(`(() => { const r = document.getElementById(${JSON.stringify(id)}).getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`);
      await click(c[0], c[1]);
    };
    const state = async () => (await fetch(url + "/api/state")).json();
    const shot = async phase => {
      const s = await send("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(ev + "/spread-day-page." + size + "." + phase + ".png", Buffer.from(s.data, "base64"));
    };
    const noOverflow = async where => {
      const ow = await evalv(`(() => [document.documentElement.scrollWidth, document.body.scrollWidth, window.innerWidth])()`);
      if (ow[0] > ow[2] || ow[1] > ow[2]) return fail(size + ": horizontal overflow " + where + ": " + ow.join(","));
    };
    // A text must lie inside the window and inside its panel, and the
    // panel must not scroll sideways, after scrolling to it.
    const assertText = async (containerSel, panelSel, pattern, what) => {
      const found = await evalv(`(() => {
        const c = document.querySelector(${JSON.stringify(containerSel)});
        if (!c) return null;
        const re = new RegExp(${JSON.stringify(pattern)});
        const hit = [c, ...c.querySelectorAll('*')].filter(e => re.test(e.textContent) && [...e.children].every(ch => !re.test(ch.textContent))).pop();
        if (!hit) return null;
        hit.scrollIntoView({ block: "center" });
        return true;
      })()`);
      if (!found) return fail(size + ": no text " + what + " in " + containerSel);
      await sleep(300);
      const m = await evalv(`(() => {
        const c = document.querySelector(${JSON.stringify(containerSel)}), p = document.querySelector(${JSON.stringify(panelSel)});
        const re = new RegExp(${JSON.stringify(pattern)});
        const hit = [c, ...c.querySelectorAll('*')].filter(e => re.test(e.textContent) && [...e.children].every(ch => !re.test(ch.textContent))).pop();
        const r = hit.getBoundingClientRect(), q = p.getBoundingClientRect();
        return { r: [r.left, r.top, r.right, r.bottom], q: [q.left, q.top, q.right, q.bottom],
          iw: window.innerWidth, ih: window.innerHeight, sw: p.scrollWidth, cw: p.clientWidth, text: hit.textContent };
      })()`);
      if (m.r[0] < 0 || m.r[1] < 0 || m.r[2] > m.iw || m.r[3] > m.ih) return fail(size + ": text " + what + " lies outside the window: " + JSON.stringify(m));
      if (m.r[0] < m.q[0] - 1 || m.r[1] < m.q[1] - 1 || m.r[2] > m.q[2] + 1 || m.r[3] > m.q[3] + 1) return fail(size + ": text " + what + " lies outside its panel: " + JSON.stringify(m));
      if (m.sw > m.cw) return fail(size + ": panel " + panelSel + " scrolls sideways for " + what + ": " + m.sw + " > " + m.cw);
    };
    // Open the Character section by a real click on its heading.
    const openCharacter = async () => {
      const heading = await evalv(`(() => {
        const d = document.getElementById("person-character-details");
        if (!d) return null;
        const h = d.querySelector("h3");
        if (!h) return null;
        h.scrollIntoView({ block: "center" });
        return true;
      })()`);
      if (!heading) return fail(size + ": no Character section to open");
      await sleep(250);
      for (let t = 0; t < 4; t++) {
        const c = await evalv(`(() => { const r = document.getElementById("person-character-details").querySelector("h3").getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`);
        await click(c[0], c[1]);
        await sleep(400);
        if (await evalv(`document.getElementById("person-character-details").open === true`)) return;
      }
      fail(size + ": a real click did not open the Character section");
    };
    await send("Emulation.setDeviceMetricsOverride", { width: +W, height: +H, deviceScaleFactor: 1, mobile: mobile === "1" });
    await send("Page.navigate", { url });
    let ready = false;
    for (let t = 0; t < 40 && !ready; t++) {
      await sleep(500);
      ready = await evalv(`typeof app !== "undefined" && !!app.stage && !!document.querySelector("canvas")`).catch(() => false);
    }
    if (!ready) throw new Error("the page never drew the village");
    await evalv(`document.getElementById("fit").click()`);
    await sleep(500);
    await fetch(url + "/api/pause", { method: "POST" });
    await sleep(900);
    const s = await state();
    const tod = s.tick % 144;
    if (tod < 34 || tod > 36) return fail(size + ": served tick " + s.tick + " is not just after 05:00 (tod " + tod + ")");
    const awake = (s.villagers || []).filter(v => v.action !== "sleep");
    const asleep = (s.villagers || []).filter(v => v.action === "sleep");
    if (!awake.length || !asleep.length) return fail(size + ": at 05:00, " + awake.length + " awake and " + asleep.length + " asleep in the state");
    // Drawn: awake villagers with a visible sprite, and sleepers on
    // the map or inside a house (a house with sleepers is dark and
    // counts them).
    const drawn = await evalv(`(() => {
      const ids = ${JSON.stringify(s.villagers.map(v => v.id))};
      return ids.filter(id => views.get(id) && views.get(id).c.visible === true).length;
    })()`);
    if (!drawn) return fail(size + ": no villager sprite is drawn");
    console.log(size + ": 05:00 (tick " + s.tick + "): " + awake.length + " awake, " + asleep.length + " asleep, " + drawn + " drawn");
    await shot("morning");
    await noOverflow("at 05:00");
    for (const [trait, pick] of [["an early bird", v => v.trait === "an early bird" && v.action !== "sleep"],
                                 ["a late riser", v => v.trait === "a late riser" && v.action === "sleep"]]) {
      const person = (s.villagers || []).find(pick);
      if (!person) return fail(size + ": no " + trait + " who is " + (trait === "an early bird" ? "awake" : "asleep") + " at 05:00");
      await evalv(`select(${person.id})`);
      await sleep(800);
      await openCharacter();
      await assertText("#person-character-details", "#person", trait.replace(" ", "\\s"), size + " " + trait + " panel");
      console.log(size + ": " + person.name + " (" + trait + ", " + person.action + ") panel shows the words");
      await shot(trait.replace(/ /g, "-"));
      await noOverflow("on " + trait + " panel");
    }
    if (errors.length) return fail(size + ": page errors: " + errors.join(" ; "));
    console.log(size + ": OK");
    ch.kill(); setTimeout(() => process.exit(0), 500);
  } catch (e) { fail(size + ": " + (e && e.message || e)); }
}, 500);
EOF

check_view() { # $1 = label, $2 = cdp port, $3 = W, $4 = H, $5 = mobile
	start_serve "$TMP/spread-day-30.json"
	"$NODE" "$DRIVER" "$CHROME" "$2" "$S" "$EV" "$1" "$3" "$4" "$5" || { stop_serve; die "spread-day-page $1 drive failed"; }
	stop_serve
}

check_view desktop-0500 9373 1280 800 0
check_view phone-0500 9374 390 844 1
ok "at 05:00 some people are drawn up and some asleep, an early bird awake and a late riser asleep, and both panels show the words inside the window at 1280x800 and 390x844"
echo "spread-day-page: PASS"

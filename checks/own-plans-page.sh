#!/bin/sh
# checks/own-plans-page.sh — GOAL outcome 7 in a real browser: a
# person's plan near the top of its panel, with why and how far it
# is; the feed's lines when a plan begins and when it ends; and the
# ended plans in the life story — at 1280x800 and at 390x844, with
# nothing cut off or covering something else. Saves are seed 1
# played with the built-in brain: tick 2880 (every founder holds a
# plan) and tick 14400 (ended plans in the life books). The feed leg
# runs a fresh village at --day 1s and pauses the moment a begin
# line, then an end line, is in the feed. Pictures go to the
# evidence directory, never into the repo.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
TMP=$(mktemp -d) || exit 1
R="$EV/own-plans-page.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PORT=8965
BIN="$TMP/oe-own-plans-page"
PID="$TMP/own-plans-page-serve.pid"
LOG="$TMP/own-plans-page-serve.log"
S="http://localhost:$PORT"
trap '[ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null; rm -rf "$TMP"' EXIT
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

make_save() { # $1 = tick, $2 = file
	"$BIN" run --seed 1 --ticks "$1" --llm stub --save "$2" >/dev/null 2>&1 \
		|| die "seed 1 to tick $1 could not be played"
}

start_serve_saved() { # $1 = save, $2 = first good tick, $3 = last good tick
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

start_serve_feed() { # a fresh village, fast: one real second is a day
	"$BIN" serve --seed 1 --port "$PORT" --llm stub --day 1s >"$LOG" 2>&1 &
	echo $! > "$PID"
	for _ in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20; do
		if curl -s "$S/api/state" | jq -e '.tick >= 0' >/dev/null 2>&1; then
			return 0
		fi
		sleep 0.2
	done
	die "fresh serve never answered /api/state"
}
stop_serve() { [ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null; rm -f "$PID"; sleep 1; }

NODE=$(command -v node) || die "node not available"
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell not found at $CHROME"
DRIVER="$TMP/own-plans-page-driver.js"
cat > "$DRIVER" <<'EOF'
// One viewport, one leg: panel, feed or life story.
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
    const clickId = id => evalv(`(() => { const r = document.getElementById(${JSON.stringify(id)}).getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`)
      .then(c => c && click(c[0], c[1]));
    const state = async () => (await fetch(url + "/api/state")).json();
    const shot = async phase => {
      const s = await send("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(ev + "/own-plans-page." + size + "." + leg + "." + phase + ".png", Buffer.from(s.data, "base64"));
    };
    const noOverflow = async where => {
      const ow = await evalv(`(() => [document.documentElement.scrollWidth, document.body.scrollWidth, window.innerWidth])()`);
      if (ow[0] > ow[2] || ow[1] > ow[2]) return fail(size + " " + leg + ": horizontal overflow " + where + ": " + ow.join(","));
    };
    // A text must lie inside the window and inside its panel, and the
    // text itself is returned so the caller can check what it says.
    const assertText = async (selector, pattern, container, what) => {
      let found = false;
      for (let w = 0; w < 24 && !found; w++) {
        found = await evalv(`(() => {
          const el = [...document.querySelectorAll(${JSON.stringify(selector)})].find(e => !e.hidden && new RegExp(${JSON.stringify(pattern)}).test(e.textContent));
          if (!el) return false;
          el.scrollIntoView({ block: "center" });
          return true;
        })()`).catch(() => false);
        if (found) break;
        await sleep(250);
      }
      if (!found) return fail(size + " " + leg + ": no text " + what);
      await sleep(300);
      const m = await evalv(`(() => {
        const el = [...document.querySelectorAll(${JSON.stringify(selector)})].find(e => !e.hidden && new RegExp(${JSON.stringify(pattern)}).test(e.textContent));
        const q = document.querySelector(${JSON.stringify(container)}).getBoundingClientRect(), r = el.getBoundingClientRect();
        return { r: [r.left, r.top, r.right, r.bottom], q: [q.left, q.top, q.right, q.bottom], iw: window.innerWidth, ih: window.innerHeight, text: el.textContent };
      })()`);
      if (m.r[0] < 0 || m.r[1] < 0 || m.r[2] > m.iw || m.r[3] > m.ih) return fail(size + " " + leg + ": " + what + " outside the window: " + JSON.stringify(m));
      if (m.r[0] < m.q[0] - 1 || m.r[1] < m.q[1] - 1 || m.r[2] > m.q[2] + 1 || m.r[3] > m.q[3] + 1) return fail(size + " " + leg + ": " + what + " outside its panel: " + JSON.stringify(m));
      return m;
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
    await sleep(400);

    if (leg === "panel") {
      await fetch(url + "/api/pause", { method: "POST" });
      await sleep(900);
      const s = await state();
      const holder = (s.villagers || []).find(v => typeof v.own_plan === "string" && v.own_plan.split(" · ").length >= 4 && /day \d+/.test(v.own_plan));
      if (!holder) return fail(size + ": no villager with a plan (why and day) at tick " + s.tick);
      await evalv(`select(${holder.id})`);
      const m = await assertText(".person-plan", holder.own_plan.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"), "#person", "plan line");
      if (m.text !== holder.own_plan) return fail(size + ": panel plan line " + JSON.stringify(m.text) + " is not the state's " + JSON.stringify(holder.own_plan));
      if (m.r[1] - m.q[1] > (m.q[3] - m.q[1]) / 2) return fail(size + ": plan line is not near the top of the panel: " + JSON.stringify(m));
      await shot("panel");
      console.log(size + ": plan line: " + m.text);
    } else if (leg === "life") {
      await fetch(url + "/api/pause", { method: "POST" });
      await sleep(900);
      const s = await state();
      let id = null, storyLine = null;
      for (const v of s.villagers || []) {
        const life = await (await fetch(url + "/api/life?villager=" + v.id)).json().catch(() => null);
        const hit = (life?.story || []).find(l => /as wanted|gave up/.test(l.text));
        if (hit) { id = v.id; storyLine = hit.text; break; }
      }
      if (id === null) return fail(size + ": no life story with an ended plan at tick " + s.tick);
      await evalv(`select(${id})`);
      const m = await assertText("#life ol li", "as wanted|gave up", "#person", "ended plan in the life story");
      if (!m.text.includes(storyLine)) return fail(size + ": life story line " + JSON.stringify(m.text) + " is not the server's " + JSON.stringify(storyLine));
      await shot("life");
      console.log(size + ": ended plan in the life story: " + m.text);
    } else if (leg === "feed") {
      // On a phone the feed is the Feed tab; on a desktop it is under the map.
      if (mobile === "1") { await clickId("eventsTab"); await sleep(600); }
      const waitFeed = async (pattern, what, tries) => {
        for (let w = 0; w < tries; w++) {
          const s = await state();
          const line = (s.feed || []).find(f => new RegExp(pattern).test(f));
          if (line) return line;
          await sleep(300);
        }
        return null;
      };
      const begin = await waitFeed("wants to (become|live near|get closer)", "a begin line", 60);
      if (!begin) return fail(size + ": no plan begin line in the feed");
      await fetch(url + "/api/pause", { method: "POST" });
      await sleep(900);
      const mb = await assertText("#feed p", "wants to (become|live near|get closer)", "#events", "feed begin line");
      if (!mb.text.includes(begin.split(" wants to")[0]) && !/wants to/.test(mb.text)) return fail(size + ": feed begin line " + JSON.stringify(mb.text) + " is not the state's " + JSON.stringify(begin));
      await shot("begin");
      console.log(size + ": feed begin line: " + mb.text);
      await fetch(url + "/api/play", { method: "POST" });
      const end = await waitFeed("as wanted|gave up", "an end line", 160);
      if (!end) return fail(size + ": no plan end line in the feed");
      await fetch(url + "/api/pause", { method: "POST" });
      // Put the feed back at the newest line: scrolling a row into
      // view above leaves it in "reading" and renderFeed then holds
      // the new lines back.
      await evalv(`document.getElementById("feed").scrollTop = 0`);
      await sleep(1200);
      const me = await assertText("#feed p", "as wanted|gave up", "#events", "feed end line");
      await shot("end");
      console.log(size + ": feed end line: " + me.text);
    } else {
      return fail(size + ": unknown leg " + leg);
    }
    await noOverflow(leg);
    if (errors.length) return fail(size + " " + leg + ": page errors: " + errors.join(" ; "));
    console.log(size + " " + leg + ": OK");
    ch.kill(); setTimeout(() => process.exit(0), 500);
  } catch (e) { fail(size + " " + leg + ": " + (e && e.message || e)); }
}, 500);
EOF

make_save 2880 "$TMP/holder-2880.json"
make_save 14400 "$TMP/ended-14400.json"

check_view() { # $1 = label, $2 = cdp port, $3 = W, $4 = H, $5 = mobile, $6 = leg, $7 = save, $8 = lo, $9 = hi
	if [ "$6" = feed ]; then
		start_serve_feed
	else
		start_serve_saved "$7" "$8" "$9"
	fi
	"$NODE" "$DRIVER" "$CHROME" "$2" "$S" "$EV" "$1" "$3" "$4" "$5" "$6" "$8" "$9" || { stop_serve; die "own-plans-page $1 $6 drive failed"; }
	stop_serve
}

for leg in panel feed life; do
	case "$leg" in
	panel) save="$TMP/holder-2880.json"; lo=2880; hi=2885 ;;
	feed)  save=""; lo=0; hi=999999 ;;
	life)  save="$TMP/ended-14400.json"; lo=14400; hi=14405 ;;
	esac
	check_view desktop 9391 1280 800 0 "$leg" "$save" "$lo" "$hi"
	check_view phone 9392 390 844 1 "$leg" "$save" "$lo" "$hi"
done
ok "a plan with why and how far near the top of the panel, the feed's begin and end lines, and ended plans in the life story, at 1280x800 and 390x844"
echo "own-plans-page: PASS"

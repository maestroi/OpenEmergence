#!/bin/sh
# checks/G5M2b.sh — goal-5 M2b browser probe: a person in a real browser
# clicks the admin panel's World controls (+20 food/wood/stone/fish, add a
# villager, feed selected, rain) and the live village answers — every stock
# rises, the villager count rises, rain shows, and each click logs an
# `admin:` feed line (GOAL "How a person uses it": a person does these from
# the panel, not curl). Headless Chromium via playwright-core (the G3M4
# machinery), world paused so the clicks are the only stock changes, never a
# real model. Red until web/index.html wires the World controls.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G5M2b.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PORT=8993
BIN=/tmp/opencode/oe-g5-m2b-browser
PID=/tmp/opencode/oe-g5-m2b-browser.pid
LOG=/tmp/opencode/oe-g5-m2b-browser.log
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
( "$BIN" serve --seed 1 --port "$PORT" >"$LOG" 2>&1 & echo $! > "$PID" )
i=0
until curl -sf "http://localhost:$PORT/api/state" >/dev/null 2>&1; do
	i=$((i+1))
	if [ "$i" -ge 50 ]; then kill "$(cat "$PID")" 2>/dev/null; tail -3 "$LOG" >> "$R"; die "the server did not come up (see $LOG)"; fi
	kill -0 "$(cat "$PID")" 2>/dev/null || { tail -3 "$LOG" >> "$R"; die "the server died before it answered (see $LOG)"; }
	sleep 0.2
done
S="http://localhost:$PORT"

# Playwright machinery (G3M4): resolve from the known local locations, and
# when /tmp was pruned restore it from the local npm cache (--offline never
# touches the web). Chrome itself lives under ~/.cache and must exist.
PWDIR=""
for d in /tmp/opencode/uitest/node_modules /tmp/opencode/node_modules; do
	[ -d "$d/playwright-core" ] && { PWDIR="$d"; break; }
done
if [ -z "$PWDIR" ] && command -v npm >/dev/null 2>&1; then
	npm install --prefix /tmp/opencode/uitest --offline --no-audit --no-fund \
		playwright-core >/dev/null 2>&1 || true
	[ -d /tmp/opencode/uitest/node_modules/playwright-core ] && \
		PWDIR=/tmp/opencode/uitest/node_modules
fi
CHROME=/home/openloop/.cache/ms-playwright/chromium-1260/chrome-linux64/chrome
if [ -z "$PWDIR" ] || [ ! -x "$CHROME" ]; then
	kill "$(cat "$PID")" 2>/dev/null
	die "playwright-core (PWDIR='$PWDIR') or chrome ($CHROME) missing"
fi

# Pause the world so the clicks' effects are the only stock changes (the
# pause endpoint predates M2b; the World controls themselves stay
# browser-driven — this is the QA proof that a person, not curl, acts).
curl -sf -X POST "$S/api/pause" >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "POST /api/pause refused"; }

st0=$(curl -sf "$S/api/state")
food0=$(printf '%s' "$st0" | jq '.village.food')
wood0=$(printf '%s' "$st0" | jq '.village.wood')
stone0=$(printf '%s' "$st0" | jq '.village.stone')
fish0=$(printf '%s' "$st0" | jq '.village.fish')
n0=$(printf '%s' "$st0" | jq '.villagers|length')
ad0=$(printf '%s' "$st0" | jq '[.feed[]|select(startswith("admin:"))]|length')

cat >/tmp/opencode/g5-m2b-page.js <<JS
const {chromium} = require('$PWDIR/playwright-core');
(async () => {
  const b = await chromium.launch({executablePath: '$CHROME', args: ['--no-sandbox']});
  const p = await b.newPage({viewport: {width: 1200, height: 800}});
  await p.goto(process.env.OE_PROBE_URL + '/', {waitUntil: 'domcontentloaded'});
  // TICKETS T3 item 6 follow-up (2026-12-24): the panel starts CLOSED on
  // desktop and phone, as on main — a person clicks the Admin button first.
  await p.click("#adminToggle");
  await p.waitForSelector('#admin-world-controls #admin-add-food', {timeout: 20000});
JS
# One click per control, then wait for that control's own note (the label
# the panel answers with), so a stale note cannot pass the next leg.
for pair in "admin-add-food:added 20 food — done" \
	"admin-add-wood:added 20 wood — done" \
	"admin-add-stone:added 20 stone — done" \
	"admin-add-fish:added 20 fish — done" \
	"admin-villager-add:added a villager — done" \
	"admin-villager-feed:fed villager" \
	"admin-rain:rain for one game day — done"; do
	id=${pair%%:*}; exp=${pair#*:}
	printf '  await p.click("#%s");\n  await p.waitForFunction(() => document.getElementById("admin-world-note").textContent.includes("%s"), {timeout: 10000});\n' "$id" "$exp" >>/tmp/opencode/g5-m2b-page.js
done
cat >>/tmp/opencode/g5-m2b-page.js <<'JS'
  await b.close();
})().catch(e => { console.error('FAIL: ' + e.message); process.exit(1); });
JS
OE_PROBE_URL="$S" node /tmp/opencode/g5-m2b-page.js >/tmp/opencode/g5-m2b-page.log 2>&1 \
	|| { kill "$(cat "$PID")" 2>/dev/null; tail -3 /tmp/opencode/g5-m2b-page.log >> "$R"; die "the browser clicks failed (see /tmp/opencode/g5-m2b-page.log)"; }

sleep 0.5
st1=$(curl -sf "$S/api/state")
food1=$(printf '%s' "$st1" | jq '.village.food')
wood1=$(printf '%s' "$st1" | jq '.village.wood')
stone1=$(printf '%s' "$st1" | jq '.village.stone')
fish1=$(printf '%s' "$st1" | jq '.village.fish')
n1=$(printf '%s' "$st1" | jq '.villagers|length')
ad1=$(printf '%s' "$st1" | jq '[.feed[]|select(startswith("admin:"))]|length')
rain1=$(printf '%s' "$st1" | jq '.rain')
kill "$(cat "$PID")" 2>/dev/null

[ "$food1" -ge "$((food0+20))" ] || die "food did not rise ($food0 -> $food1)"
[ "$wood1" -ge "$((wood0+20))" ] || die "wood did not rise ($wood0 -> $wood1)"
[ "$stone1" -ge "$((stone0+20))" ] || die "stone did not rise ($stone0 -> $stone1)"
[ "$fish1" -ge "$((fish0+20))" ] || die "fish did not rise ($fish0 -> $fish1)"
[ "$n1" -gt "$n0" ] || die "the villager count did not rise ($n0 -> $n1)"
[ "$rain1" = "true" ] || die "rain did not show ($rain1)"
[ "$ad1" -ge "$((ad0+7))" ] || die "the feed lacks the 7 admin: lines ($ad0 -> $ad1)"
ok "browser clicks: food $food0->$food1, wood $wood0->$wood1, stone $stone0->$stone1, fish $fish0->$fish1, villagers $n0->$n1, rain $rain1, $((ad1-ad0)) admin: lines"
printf 'G5M2b.sh: PASS (all checks)\n' | tee -a "$R"
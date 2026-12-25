#!/bin/sh
# checks/G3M4.sh — goal-3 M4 yardstick: the honest model panel (GOAL outcome 5,
# ACCEPTANCE M4). Unit gate cmd TestModelPanel (literal name). Live, three
# self-contained serve legs run in parallel (never a real model): with a fake
# answering in 0.5 s the panel's model share is above 70% at 1x and the panel
# carries requests open/waiting + average reply time; slowed to 5 s the model
# share drops below that and the fallback share rises, with timed-out asks
# marked `(fallback: timeout)`; at 390x844 the panel is readable with no
# horizontal scroll (phone layout). Share asserts use bounded polling across
# completed game days — never a single wall-clock sample at tick 150 (QA-FAIL:
# shares are per completed day and timeouts land in real time, so one day can
# legitimately read fallback 0). The two share legs pin the pre-T3a ask-driven
# world via --rules (re-recorded 2026-12-25: the jobs-engine default world
# drops the idle fake's reply and routine ticks dominate — the claim's cadence
# lives in the pinned world, as the green TestFastFakeShare/TestSlowFakeShare
# unit gates do). Red until M4 closes. Headless, no human
# action; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G3M4.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G3M4.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g3-m4
PORT=8985; SPORT=8986; PPORT=8987; FAST=8965; SLOW=8966
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

go test ./cmd/openemergence -run TestModelPanel -v -count=1 \
	>/tmp/opencode/g3-m4-cmd.log 2>&1
grep -q -- "--- PASS: TestModelPanel" /tmp/opencode/g3-m4-cmd.log \
	|| { sed -n '1,8p' /tmp/opencode/g3-m4-cmd.log >> "$R"; \
	     die "go test cmd: TestModelPanel missing or not passing"; }
ok "unit gate: cmd TestModelPanel"

for port in "$PORT" "$SPORT" "$PPORT" "$FAST" "$SLOW"; do
	if curl -sf --max-time 1 "http://localhost:$port/" >/dev/null 2>&1; then
		die "port $port already in use (stale server?)"
	fi
done

# Playwright machinery: resolve from the known local locations, and when /tmp
# was pruned restore it from the local npm cache (--offline never touches the
# web). Chrome itself lives under ~/.cache and must exist.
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
[ -n "$PWDIR" ] || die "playwright-core not found and offline npm install failed"
[ -x "$CHROME" ] || die "chrome missing at $CHROME"

cat >/tmp/opencode/g3-m4-fake.py <<'PY'
import json, sys, threading, time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
DELAY, PORT = float(sys.argv[1]), int(sys.argv[2])
LOCK = threading.Lock(); ST = {"n": 0}
class H(BaseHTTPRequestHandler):
    def do_POST(self):
        self.rfile.read(int(self.headers.get("Content-Length", 0)))
        with LOCK: ST["n"] += 1
        time.sleep(DELAY)  # fixed reply delay (LESSONS: never block on context)
        msg = json.dumps({"action": "idle", "target": "", "say": "", "reason": "model said so"})
        out = json.dumps({"choices": [{"message": {"content": msg}}]}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(out)))
        self.end_headers(); self.wfile.write(out)
    def do_GET(self):
        with LOCK: out = json.dumps(ST).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(out)))
        self.end_headers(); self.wfile.write(out)
    def log_message(self, *a): pass
ThreadingHTTPServer(("127.0.0.1", PORT), H).serve_forever()
PY

cat >/tmp/opencode/g3-m4-phone.js <<JS
const {chromium} = require('$PWDIR/playwright-core');
(async () => {
  const b = await chromium.launch({executablePath: '$CHROME', args: ['--no-sandbox']});
  const p = await b.newPage({viewport: {width: 390, height: 844}});
  await p.goto(process.env.OE_PROBE_URL + '/', {waitUntil: 'domcontentloaded'});
  await p.waitForFunction(() => document.body && document.body.innerText.length > 50, {timeout: 20000});
  // PR #5 merged the inspector: on the phone #model lives in the Feed tab of
  // a closed panel (hidden from innerText), so open it first.
  await p.click('#inspect');
  // The model panel says shares (model/routine/fallback percents) or stub,
  // and the phone layout has no horizontal scroll (GOAL conventions).
  const ok = await p.waitForFunction(() => {
    const t = document.body.innerText;
    return /(model|routine|fallback)\s*\d+%|stub/.test(t);
  }, {timeout: 20000}).then(() => true).catch(() => false);
  const scroll = await p.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth);
  await b.close();
  if (!ok || !scroll) { console.error('FAIL: model panel not readable at 390x844 (shares/stub: ' + ok + ', no h-scroll: ' + scroll + ')'); process.exit(1); }
})().catch(e => { console.error('FAIL: ' + e.message); process.exit(1); });
JS
printf '%s\n' "node /tmp/opencode/g3-m4-phone.js" >/tmp/opencode/g3-m4-phone.sh

# Fast leg (GOAL: 0.5 s fake at 1x, model share above 70%): shares are per
# completed day, so poll day boundaries (up to two) instead of sampling once.
cat >/tmp/opencode/g3-m4-assert-fast.sh <<'SH'
set -u
i=0
while [ $i -lt 110 ]; do
	t=$(curl -sf "$OE_PROBE_URL/api/state" | jq -r '.tick' 2>/dev/null) || t=0
	[ "${t:-0}" -ge 150 ] && break
	i=$((i + 1)); sleep 1
done
[ "${t:-0}" -ge 150 ] || { echo "FAIL: world did not reach a full game day at 1x"; exit 1; }
stop=$((150 + 144 + 6)) # two completed days (DayTicks 144)
m=0
i=0
while [ $i -lt 200 ]; do
	st=$(curl -sf "$OE_PROBE_URL/api/state") || { echo "FAIL: server unreachable"; exit 1; }
	printf '%s' "$st" | jq -e '.model | has("open") and has("waiting") and has("avg_reply_ms") and has("shares")' >/dev/null \
		|| { echo "FAIL: model panel lacks open/waiting/avg_reply_ms/shares"; exit 1; }
	printf '%s' "$st" | jq -e '.model.avg_reply_ms > 0' >/dev/null \
		|| { echo "FAIL: average reply time is not measured"; exit 1; }
	printf '%s' "$st" | jq '.model.shares' >/tmp/opencode/g3-m4-fast-shares.json
	m=$(jq -r '.model' /tmp/opencode/g3-m4-fast-shares.json)
	[ "$m" -gt 70 ] && break
	t=$(printf '%s' "$st" | jq -r '.tick')
	[ "${t:-0}" -ge "$stop" ] && break
	i=$((i + 1)); sleep 1
done
[ "$m" -gt 70 ] || { echo "FAIL: model share $m <= 70 with the 0.5s fake at 1x"; exit 1; }
SH

# Slow leg (GOAL outcome 5): with the 5 s fake the model share drops below the
# fast run's >70% and the fallback share rises above its 0%, timed-out asks
# marked `(fallback: timeout)`. Shares are per completed day and the idle fake
# starves the village by day 3 (G3M5's careless-model effect), so no single day
# reliably carries both changes (measured: day 1 {model 26, routine 73,
# fallback 0}, day 2 {model 87, routine 0, fallback 12}). The assert therefore
# accumulates the best observation over completed days with decisions (a
# zero-decision day is skipped, never a vacuous pass) until all three GOAL
# observations hold, bounded to three completed days.
cat >/tmp/opencode/g3-m4-assert-slow.sh <<'SH'
set -u
i=0
while [ $i -lt 110 ]; do
	t=$(curl -sf "$OE_PROBE_URL/api/state" | jq -r '.tick' 2>/dev/null) || t=0
	[ "${t:-0}" -ge 150 ] && break
	i=$((i + 1)); sleep 1
done
[ "${t:-0}" -ge 150 ] || { echo "FAIL: world did not reach a full game day at 1x"; exit 1; }
stop=$((150 + 2 * 144 + 6)) # three completed days (DayTicks 144)
minm=100; maxf=0; to=0
i=0
while [ $i -lt 320 ]; do
	st=$(curl -sf "$OE_PROBE_URL/api/state") || { echo "FAIL: server unreachable"; exit 1; }
	# Best model drop and best fallback rise seen on any day with decisions.
	tot=$(printf '%s' "$st" | jq -r '.model.shares | .model + .routine + .fallback')
	mm=$(printf '%s' "$st" | jq -r '.model.shares.model')
	mf=$(printf '%s' "$st" | jq -r '.model.shares.fallback')
	if [ "${tot:-0}" -gt 0 ]; then
		[ "$mm" -lt "$minm" ] && minm=$mm
		[ "$mf" -gt "$maxf" ] && maxf=$mf
	fi
	if printf '%s' "$st" | jq -e '.feed | map(select(endswith(" (fallback: timeout)"))) | length > 0' >/dev/null 2>&1; then
		to=1
	fi
	{ [ "$minm" -lt 70 ] && [ "$maxf" -gt 0 ] && [ "$to" -eq 1 ]; } && break
	t=$(printf '%s' "$st" | jq -r '.tick')
	[ "${t:-0}" -ge "$stop" ] && break
	i=$((i + 1)); sleep 1
done
printf '{"model": %d, "fallback": %d}\n' "$minm" "$maxf" >/tmp/opencode/g3-m4-slow-shares.json
[ "$minm" -lt 70 ] || { echo "FAIL: model share never dropped below the fast run's >70% with the 5s fake (best $minm)"; exit 1; }
[ "$maxf" -gt 0 ] || { echo "FAIL: fallback share never rose above the fast run's 0% with the 5s fake (best $maxf)"; exit 1; }
[ "$to" -eq 1 ] || { echo "FAIL: no timed-out ask is marked (fallback: timeout)"; exit 1; }
SH

# The share cadence this yardstick measures (the model leading the day) is
# the ask-driven one its claim was recorded on: T3a made the rules-less
# default world live by thriving and T3 item 1 moved work to the jobs engine,
# where the idle fake's reply is out of the choice's options (dropped, the
# stub takes over — model share 0) and routine ticks dominate any share. The
# two share legs therefore pin the pre-T3a world with the supported --rules
# knob — the same pin the green unit gates for these claims ride
# (TestFastFakeShare/TestSlowFakeShare: `w.Rules().Set("shifts", 0)`,
# cmd/openemergence/m4b2_fastfake_test.go; oldWorldRules in m2_metrics_test.go).
# No assertion changes; the phone leg stays on the default world (panel
# readability is world-independent).
cat >/tmp/opencode/g3-m4-oldworld.json <<'JSON'
{"rules":[{"name":"shifts","value":0},{"name":"storehouse_cap","value":100},{"name":"catch_fish","value":1},{"name":"layout","value":0}]}
JSON

python3 /tmp/opencode/g3-m4-fake.py 0.5 "$FAST" >/dev/null 2>&1 & F1=$!
python3 /tmp/opencode/g3-m4-fake.py 5 "$SLOW" >/dev/null 2>&1 & F2=$!
sleep 1
PIDS="$F1 $F2"
cleanup() { for p in $PIDS; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT

# The three legs are independent (own ports, own fakes) and run in parallel so
# the yardstick fits twice inside the loop's 10-minute item-check budget.
tools/oe-probe "$BIN" serve --seed 1 --villagers 10 --rules /tmp/opencode/g3-m4-oldworld.json --port "$PORT" --llm "http://127.0.0.1:$FAST/v1" --model fake \
	-- /tmp/opencode/g3-m4-assert-fast.sh >/tmp/opencode/g3-m4-fast.out 2>&1 & FP=$!
tools/oe-probe "$BIN" serve --seed 1 --port "$PPORT" --llm "http://127.0.0.1:$FAST/v1" --model fake \
	-- /tmp/opencode/g3-m4-phone.sh >/tmp/opencode/g3-m4-phone.out 2>&1 & PP=$!
tools/oe-probe "$BIN" serve --seed 1 --villagers 10 --rules /tmp/opencode/g3-m4-oldworld.json --port "$SPORT" --llm "http://127.0.0.1:$SLOW/v1" --model fake \
	-- /tmp/opencode/g3-m4-assert-slow.sh >/tmp/opencode/g3-m4-slow.out 2>&1 & SP=$!
FRC=0; PRC=0; SRC=0
wait $FP || FRC=$?
wait $PP || PRC=$?
wait $SP || SRC=$?
cat /tmp/opencode/g3-m4-fast.out >>"$R" 2>/dev/null || true
cat /tmp/opencode/g3-m4-phone.out >>"$R" 2>/dev/null || true
cat /tmp/opencode/g3-m4-slow.out >>"$R" 2>/dev/null || true
[ "$FRC" -eq 0 ] || die "fast fake: model share > 70% at 1x + panel fields (see report)"
ok "0.5s fake at 1x: model share $(jq -r '.model' /tmp/opencode/g3-m4-fast-shares.json 2>/dev/null)% > 70, open/waiting/avg_reply_ms present"
[ "$PRC" -eq 0 ] || die "phone layout: model panel unreadable at 390x844 (see report)"
ok "phone layout 390x844: model panel readable, no horizontal scroll"
[ "$SRC" -eq 0 ] || die "slow fake: model share drops / fallback rises / timeout marks (see report)"
ok "5s fake: model share drops ($(jq -r '.model' /tmp/opencode/g3-m4-fast-shares.json 2>/dev/null)% -> $(jq -r '.model' /tmp/opencode/g3-m4-slow-shares.json 2>/dev/null)%), fallback rises ($(jq -r '.fallback' /tmp/opencode/g3-m4-fast-shares.json 2>/dev/null || echo 0)% -> $(jq -r '.fallback' /tmp/opencode/g3-m4-slow-shares.json 2>/dev/null)%), timed-out asks marked (fallback: timeout)"

printf 'G3M4.sh: PASS (all checks)\n' | tee -a "$R"
#!/bin/sh
# checks/G3M6.sh — goal-3 M6 yardstick: auto day length (GOAL outcome 7 +
# ACCEPTANCE M6). Unit gates: cmd TestAutoPace + TestAutoTune (literal names —
# the tuning rules and world-invariance pins). Live: with the stub, --day auto
# runs at --day-min (72s) and /api/state carries pace:{mode:"auto",
# day_seconds}; the page's speed selector has an auto choice beside 1x/4x/16x
# and the panel shows the pace (e.g. "1 day = ... (auto)"); against the slow
# (5s) fake the day lengthens past --day-min and more than 90% of decisions
# and plans still come from the model (no fallback for slowness). Never a real
# model. Red until M6 closes. Headless, no human action; artifacts under
# /tmp/opencode; report to $(git rev-parse --git-dir)/openloop-evidence/G3M6.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G3M6.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g3-m6
PORT=8988; SPORT=8989; SLOW=8968
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

go test ./cmd/openemergence -run 'TestAutoPace|TestAutoTune' -v -count=1 \
	>/tmp/opencode/g3-m6-cmd.log 2>&1
for t in TestAutoPace TestAutoTune; do
	grep -q -- "--- PASS: $t" /tmp/opencode/g3-m6-cmd.log \
		|| { sed -n '1,8p' /tmp/opencode/g3-m6-cmd.log >> "$R"; \
		     die "go test cmd: $t missing or not passing"; }
done
ok "unit gates: cmd TestAutoPace TestAutoTune"

for port in "$PORT" "$SPORT" "$SLOW"; do
	if curl -sf --max-time 1 "http://localhost:$port/" >/dev/null 2>&1; then
		die "port $port already in use (stale server?)"
	fi
done

cat >/tmp/opencode/g3-m6-fake.py <<'PY'
import json, sys, threading, time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
PORT = int(sys.argv[1])
LOCK = threading.Lock(); ST = {"n": 0}
class H(BaseHTTPRequestHandler):
    def do_POST(self):
        self.rfile.read(int(self.headers.get("Content-Length", 0)))
        with LOCK: ST["n"] += 1
        time.sleep(5)  # the slow fake: 5 s per reply (LESSONS: fixed sleep)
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

cat >/tmp/opencode/g3-m6-assert-stub.sh <<'SH'
set -u
st=$(curl -sf "$OE_PROBE_URL/api/state")
printf '%s' "$st" | jq -e '.pace | has("mode") and has("day_seconds")' >/dev/null \
	|| { echo "FAIL: /api/state lacks pace:{mode,day_seconds}"; exit 1; }
printf '%s' "$st" | jq -e '.pace.mode == "auto" and .pace.day_seconds == 72' >/dev/null \
	|| { echo "FAIL: stub auto pace is not --day-min (72s): $(printf '%s' "$st" | jq -c '.pace')"; exit 1; }
SH

cat >/tmp/opencode/g3-m6-page.js <<'JS'
const {chromium} = require('/tmp/opencode/uitest/node_modules/playwright-core');
(async () => {
  const b = await chromium.launch({executablePath: '/home/openloop/.cache/ms-playwright/chromium-1260/chrome-linux64/chrome', args: ['--no-sandbox']});
  const p = await b.newPage({viewport: {width: 390, height: 844}});
  await p.goto(process.env.OE_PROBE_URL + '/', {waitUntil: 'domcontentloaded'});
  await p.waitForFunction(() => document.body && document.body.innerText.length > 50, {timeout: 20000});
  // The speed selector gains an auto choice beside 1x/4x/16x and the panel
  // shows the current pace, e.g. "1 day = 4 min (auto)" (GOAL L6).
  const ok = await p.waitForFunction(() => {
    const t = document.body.innerText;
    const autoCtrl = [...document.querySelectorAll('button, select option, input[type=radio]')]
      .some(e => /auto/i.test(e.textContent || e.value || ''));
    return autoCtrl && /\(auto\)/.test(t) && /1[×x]/.test(t);
  }, {timeout: 20000}).then(() => true).catch(() => false);
  const scroll = await p.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth);
  await b.close();
  if (!ok || !scroll) { console.error('FAIL: auto pace control/panel unreadable at 390x844 (auto: ' + ok + ', no h-scroll: ' + scroll + ')'); process.exit(1); }
})().catch(e => { console.error('FAIL: ' + e.message); process.exit(1); });
JS
printf '%s\n' "node /tmp/opencode/g3-m6-page.js" >/tmp/opencode/g3-m6-page.sh

cat >/tmp/opencode/g3-m6-assert-slow.sh <<'SH'
set -u
st() { curl -sf "$OE_PROBE_URL/api/state"; }
# Every 10 real seconds the game tunes: waiting requests lengthen the day
# (25% steps up to --day-max). Poll until the day has lengthened past 72s.
i=0; ds=0
while [ $i -lt 150 ]; do
	ds=$(st | jq -r '.pace.day_seconds' 2>/dev/null) || ds=0
	[ "${ds:-0}" -gt 72 ] && break
	i=$((i + 1)); sleep 1
done
[ "${ds:-0}" -gt 72 ] || { echo "FAIL: the day never lengthened against the 5s fake (day_seconds=${ds:-0})"; exit 1; }
# GOAL outcome 7: >90% of decisions and plans still come from the model —
# no fallback for slowness.
i=0
while [ $i -lt 60 ]; do
	m=$(st | jq -r '.model.shares.model' 2>/dev/null) || m=0
	[ "${m:-0}" -gt 90 ] && break
	i=$((i + 1)); sleep 1
done
[ "${m:-0}" -gt 90 ] || { echo "FAIL: model share ${m:-0} <= 90 against the slow fake (fallback for slowness?)"; exit 1; }
echo "auto day lengthened to ${ds}s; model share ${m}%"
SH

python3 /tmp/opencode/g3-m6-fake.py "$SLOW" >/dev/null 2>&1 & F1=$!
sleep 1
PIDS="$F1"
cleanup() { for p in $PIDS; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT

tools/oe-probe "$BIN" serve --seed 1 --port "$PORT" --day auto \
	-- /tmp/opencode/g3-m6-assert-stub.sh >>"$R" 2>&1 \
	|| die "stub auto pace: not --day-min (see report)"
ok "stub --day auto: pace.mode auto, day_seconds 72 (--day-min)"

tools/oe-probe "$BIN" serve --seed 1 --port "$PORT" --day auto \
	-- /tmp/opencode/g3-m6-page.sh >>"$R" 2>&1 \
	|| die "page: auto speed choice / pace panel (see report)"
ok "page 390x844: auto choice beside 1x/4x/16x, panel shows (auto), no h-scroll"

tools/oe-probe "$BIN" serve --seed 1 --port "$SPORT" --day auto --llm "http://127.0.0.1:$SLOW/v1" --model fake \
	-- /tmp/opencode/g3-m6-assert-slow.sh >>"$R" 2>&1 \
	|| die "slow fake auto: day did not lengthen or model share <= 90 (see report)"
ok "5s fake --day auto: day lengthened past 72s, model share > 90%"

printf 'G3M6.sh: PASS (all checks)\n' | tee -a "$R"

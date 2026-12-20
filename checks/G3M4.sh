#!/bin/sh
# checks/G3M4.sh — goal-3 M4 yardstick: the honest model panel (GOAL outcome 5,
# ACCEPTANCE M4). Unit gate cmd TestModelPanel (literal name). Live: with a
# fake answering in 0.5 s the panel's model share is above 70% at 1x and the
# panel carries requests open/waiting + average reply time; slowed to 5 s the
# model share drops and the fallback share rises; at 390x844 the panel is
# readable with no horizontal scroll (phone layout). Never a real model. Red
# until M4 closes. Headless, no human action; artifacts under /tmp/opencode;
# report to $(git rev-parse --git-dir)/openloop-evidence/G3M4.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G3M4.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g3-m4
PORT=8985; SPORT=8986; FAST=8965; SLOW=8966
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

go test ./cmd/openemergence -run TestModelPanel -v -count=1 \
	>/tmp/opencode/g3-m4-cmd.log 2>&1
grep -q -- "--- PASS: TestModelPanel" /tmp/opencode/g3-m4-cmd.log \
	|| { sed -n '1,8p' /tmp/opencode/g3-m4-cmd.log >> "$R"; \
	     die "go test cmd: TestModelPanel missing or not passing"; }
ok "unit gate: cmd TestModelPanel"

for port in "$PORT" "$SPORT" "$FAST" "$SLOW"; do
	if curl -sf --max-time 1 "http://localhost:$port/" >/dev/null 2>&1; then
		die "port $port already in use (stale server?)"
	fi
done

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

cat >/tmp/opencode/g3-m4-phone.js <<'JS'
const {chromium} = require('/tmp/opencode/uitest/node_modules/playwright-core');
(async () => {
  const b = await chromium.launch({executablePath: '/home/openloop/.cache/ms-playwright/chromium-1260/chrome-linux64/chrome', args: ['--no-sandbox']});
  const p = await b.newPage({viewport: {width: 390, height: 844}});
  await p.goto(process.env.OE_PROBE_URL + '/', {waitUntil: 'domcontentloaded'});
  await p.waitForFunction(() => document.body && document.body.innerText.length > 50, {timeout: 20000});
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

cat >/tmp/opencode/g3-m4-assert-fast.sh <<'SH'
set -u
i=0
while [ $i -lt 110 ]; do
	t=$(curl -sf "$OE_PROBE_URL/api/state" | jq -r '.tick' 2>/dev/null) || t=0
	[ "${t:-0}" -ge 150 ] && break
	i=$((i + 1)); sleep 1
done
[ "${t:-0}" -ge 150 ] || { echo "FAIL: world did not reach a full game day at 1x"; exit 1; }
st=$(curl -sf "$OE_PROBE_URL/api/state")
printf '%s' "$st" | jq -e '.model | has("open") and has("waiting") and has("avg_reply_ms") and has("shares")' >/dev/null \
	|| { echo "FAIL: model panel lacks open/waiting/avg_reply_ms/shares"; exit 1; }
printf '%s' "$st" | jq -e '.model.avg_reply_ms > 0' >/dev/null \
	|| { echo "FAIL: average reply time is not measured"; exit 1; }
printf '%s' "$st" | jq '.model.shares' >/tmp/opencode/g3-m4-fast-shares.json
m=$(jq -r '.model' /tmp/opencode/g3-m4-fast-shares.json)
[ "$m" -gt 70 ] || { echo "FAIL: model share $m <= 70 with the 0.5s fake at 1x"; exit 1; }
SH

cat >/tmp/opencode/g3-m4-assert-slow.sh <<'SH'
set -u
# GOAL outcome 5: with the 5 s fake the model share drops and the fallback
# share rises. Shares are per completed game day and timeouts land in real
# time, so one day can legitimately show 0 fallbacks (QA-FAIL flake): poll
# the panel at each day boundary until the condition holds, up to four days.
fm=$(jq -r '.model' /tmp/opencode/g3-m4-fast-shares.json 2>/dev/null || echo 0)
ff=$(jq -r '.fallback' /tmp/opencode/g3-m4-fast-shares.json 2>/dev/null || echo 0)
i=0
t=0
while [ $i -lt 110 ]; do
	t=$(curl -sf "$OE_PROBE_URL/api/state" | jq -r '.tick' 2>/dev/null) || t=0
	[ "${t:-0}" -ge 150 ] && break
	i=$((i + 1)); sleep 1
done
[ "${t:-0}" -ge 150 ] || { echo "FAIL: world did not reach a full game day at 1x"; exit 1; }
stop=$((150 + 3 * 144 + 6)) # four completed days (DayTicks 144)
sm=0; sf=0
i=0
while [ $i -lt 200 ]; do
	st=$(curl -sf "$OE_PROBE_URL/api/state") || { echo "FAIL: server unreachable"; exit 1; }
	printf '%s' "$st" | jq '.model.shares' >/tmp/opencode/g3-m4-slow-shares.json
	sm=$(jq -r '.model' /tmp/opencode/g3-m4-slow-shares.json)
	sf=$(jq -r '.fallback' /tmp/opencode/g3-m4-slow-shares.json)
	{ [ "$sm" -lt "$fm" ] && [ "$sf" -gt "$ff" ]; } && break
	t=$(printf '%s' "$st" | jq -r '.tick')
	[ "${t:-0}" -ge "$stop" ] && break
	i=$((i + 1)); sleep 2
done
[ "$sm" -lt "$fm" ] || { echo "FAIL: model share did not drop slowed to 5s ($fm -> $sm)"; exit 1; }
[ "$sf" -gt "$ff" ] || { echo "FAIL: fallback share did not rise slowed to 5s ($ff -> $sf)"; exit 1; }
SH

python3 /tmp/opencode/g3-m4-fake.py 0.5 "$FAST" >/dev/null 2>&1 & F1=$!
python3 /tmp/opencode/g3-m4-fake.py 5 "$SLOW" >/dev/null 2>&1 & F2=$!
sleep 1
PIDS="$F1 $F2"
cleanup() { for p in $PIDS; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT

tools/oe-probe "$BIN" serve --seed 1 --port "$PORT" --llm "http://127.0.0.1:$FAST/v1" --model fake \
	-- /tmp/opencode/g3-m4-assert-fast.sh >>"$R" 2>&1 \
	|| die "fast fake: model share > 70% at 1x + panel fields (see report)"
ok "0.5s fake at 1x: model share $(jq -r '.model' /tmp/opencode/g3-m4-fast-shares.json 2>/dev/null)% > 70, open/waiting/avg_reply_ms present"

# Phone layout: the panel is readable at 390x844 with no horizontal scroll.
tools/oe-probe "$BIN" serve --seed 1 --port "$PORT" --llm "http://127.0.0.1:$FAST/v1" --model fake \
	-- /tmp/opencode/g3-m4-phone.sh >>"$R" 2>&1 \
	|| die "phone layout: model panel unreadable at 390x844 (see report)"
ok "phone layout 390x844: model panel readable, no horizontal scroll"

tools/oe-probe "$BIN" serve --seed 1 --port "$SPORT" --llm "http://127.0.0.1:$SLOW/v1" --model fake \
	-- /tmp/opencode/g3-m4-assert-slow.sh >>"$R" 2>&1 \
	|| die "slow fake: model share drops / fallback rises (see report)"
ok "5s fake: model share drops ($(jq -r '.model' /tmp/opencode/g3-m4-fast-shares.json 2>/dev/null)% -> $(jq -r '.model' /tmp/opencode/g3-m4-slow-shares.json 2>/dev/null)%), fallback rises"

printf 'G3M4.sh: PASS (all checks)\n' | tee -a "$R"

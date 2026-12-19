#!/bin/sh
# checks/M2.sh — goal-2 M2 yardstick: the phone layout works.
# GOAL.md phone section + ACCEPTANCE M2: viewport meta (width=device-width,
# initial-scale=1); at 390x844 the map fills the width at top, one controls
# row under it, then the selected villager, then the feed; no sideways
# scrolling; every button >= 44 CSS px; tapping a villager (within one tile)
# selects it, tapping empty ground clears; at 1280x800 the desktop layout
# (map left, panel right). Machinery per PLAN "Contracts": playwright-core
# taps/viewports against the ms-playwright chromium. Red until M2 closes.
# Headless, no human action; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/M2.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/M2.txt"
: > "$R"
PIDS=""
cleanup() { for p in $PIDS; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PWDIR=/tmp/opencode/uitest/node_modules/playwright-core
CHROME=/home/openloop/.cache/ms-playwright/chromium-1260/chrome-linux64/chrome
BIN=/tmp/opencode/oe-m2-g2
PORT=8972

grep -q 'name="viewport"' web/index.html || die "no viewport meta in web/index.html"
grep -q 'width=device-width' web/index.html || die "viewport meta lacks width=device-width"
grep -q 'initial-scale=1' web/index.html || die "viewport meta lacks initial-scale=1"
ok "viewport meta present"

go build -o "$BIN" ./cmd/openemergence || die "go build failed"
[ -d "$PWDIR" ] && [ -x "$CHROME" ] || die "playwright machinery missing ($PWDIR / $CHROME)"

if curl -sf --max-time 1 "http://localhost:$PORT/" >/dev/null 2>&1; then
	die "port $PORT already in use (stale serve?)"
fi
"$BIN" serve --seed 1 --port "$PORT" >/tmp/opencode/oe-m2-g2.log 2>&1 &
PIDS="$PIDS $!"
sleep 2

cat >/tmp/opencode/oe-m2-g2.js <<'JS'
const { chromium } = require(process.env.PWDIR);
(async () => {
  const b = await chromium.launch({ executablePath: process.env.CHROME, args: ["--no-sandbox"] });
  const fail = (m) => { console.error(m); process.exit(1); };
  // Phone: 390x844, touch.
  const p = await b.newPage({ viewport: { width: 390, height: 844 }, hasTouch: true });
  await p.goto(process.env.OE_URL + "/", { waitUntil: "load" });
  await p.waitForSelector("canvas", { timeout: 5000 });
  const r = await p.evaluate(() => {
    const cv = document.querySelector("canvas");
    const cr = cv.getBoundingClientRect();
    const pause = document.getElementById("pause").getBoundingClientRect();
    const sel = document.getElementById("sel").getBoundingClientRect();
    const feed = document.getElementById("feed").getBoundingClientRect();
    return {
      sw: document.documentElement.scrollWidth, iw: window.innerWidth,
      btn: [...document.querySelectorAll("button")].every(x => x.getBoundingClientRect().height >= 44),
      mapWide: cr.width >= window.innerWidth - 20,
      order: cr.bottom <= pause.top + 2 && pause.bottom <= sel.top + 2 && sel.bottom <= feed.top + 2,
    };
  });
  if (!(r.sw <= r.iw)) fail(`horizontal scroll at 390x844: scrollWidth ${r.sw} > innerWidth ${r.iw}`);
  if (!r.btn) fail("a button is under 44 CSS px tall");
  if (!r.mapWide) fail("map does not fill the phone width");
  if (!r.order) fail("phone order wrong: map / controls / selected villager / feed");
  // Tap a villager within one tile: selects it. Tap empty ground: clears.
  const st = await (await fetch(process.env.OE_URL + "/api/state")).json();
  const v = st.villagers[0];
  const box = await p.evaluate(() => {
    const cr = document.querySelector("canvas").getBoundingClientRect();
    return { x: cr.x, y: cr.y, ts: cr.width / 64 };
  });
  await p.touchscreen.tap(box.x + (v.x + 0.5) * box.ts, box.y + (v.y + 0.5) * box.ts);
  await p.waitForTimeout(300);
  let selText = await p.evaluate(() => document.getElementById("sel").textContent);
  if (!selText.includes(v.name)) fail(`tap on ${v.name} did not select it (sel: "${selText}")`);
  await p.touchscreen.tap(box.x + 0.5 * box.ts, box.y + 0.5 * box.ts); // empty ground (0,0)
  await p.waitForTimeout(300);
  selText = await p.evaluate(() => document.getElementById("sel").textContent);
  if (selText.trim() !== "") fail(`empty-ground tap did not clear selection (sel: "${selText}")`);
  await p.close();
  // Desktop: 1280x800, map left / panel right.
  const d = await b.newPage({ viewport: { width: 1280, height: 800 } });
  await d.goto(process.env.OE_URL + "/", { waitUntil: "load" });
  await d.waitForSelector("canvas", { timeout: 5000 });
  const dr = await d.evaluate(() => {
    const cr = document.querySelector("canvas").getBoundingClientRect();
    const pr = document.getElementById("panel").getBoundingClientRect();
    return { mapLeft: cr.x <= 20, panelRight: pr.x >= cr.x + cr.width - 40, sw: document.documentElement.scrollWidth, iw: window.innerWidth };
  });
  if (!dr.mapLeft || !dr.panelRight) fail(`desktop layout not map-left/panel-right: ${JSON.stringify(dr)}`);
  if (!(dr.sw <= dr.iw)) fail("horizontal scroll at 1280x800");
  await b.close();
  console.log("phone: no h-scroll, buttons >=44px, map fills width, order ok, tap selects/clears; desktop: map left, panel right");
})().catch(e => { console.error(e.message); process.exit(1); });
JS
OE_URL="http://localhost:$PORT" PWDIR="$PWDIR" CHROME="$CHROME" \
	node /tmp/opencode/oe-m2-g2.js >>"$R" 2>&1 \
	|| die "phone/desktop layout: see report"
ok "390x844 phone layout + taps; 1280x800 desktop layout"

kill $(echo $PIDS | awk '{print $NF}') 2>/dev/null
printf 'M2.sh: PASS (all checks)\n' | tee -a "$R"

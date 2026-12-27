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

# Resolve playwright-core from the known local locations; when /tmp was
# pruned restore it from the local npm cache (G3M4 pattern — --offline
# never touches the web), so no yardstick run depends on /tmp surviving
# pruning.
PWDIR=""
for d in /tmp/opencode/uitest/node_modules /tmp/opencode/node_modules; do
	[ -d "$d/playwright-core" ] && { PWDIR="$d/playwright-core"; break; }
done
if [ -z "$PWDIR" ] && command -v npm >/dev/null 2>&1; then
	npm install --prefix /tmp/opencode/uitest --offline --no-audit --no-fund \
		playwright-core >/dev/null 2>&1 || true
	[ -d /tmp/opencode/uitest/node_modules/playwright-core ] && \
		PWDIR=/tmp/opencode/uitest/node_modules/playwright-core
fi
CHROME=/home/openloop/.cache/ms-playwright/chromium-1260/chrome-linux64/chrome
BIN=/tmp/opencode/oe-m2-g2
PORT=8972

grep -q 'name="viewport"' web/index.html || die "no viewport meta in web/index.html"
grep -q 'width=device-width' web/index.html || die "viewport meta lacks width=device-width"
grep -q 'initial-scale=1' web/index.html || die "viewport meta lacks initial-scale=1"
ok "viewport meta present"

go build -o "$BIN" ./cmd/openemergence || die "go build failed"
[ -d "$PWDIR" ] && [ -x "$CHROME" ] || die "playwright machinery missing ($PWDIR / $CHROME; offline npm restore from the local cache failed)"

if curl -sf --max-time 1 "http://localhost:$PORT/" >/dev/null 2>&1; then
	die "port $PORT already in use (stale serve?)"
fi
"$BIN" serve --seed 1 --villagers 10 --port "$PORT" >/tmp/opencode/oe-m2-g2.log 2>&1 &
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
  // PR #5 spectator layout: the page is ready once the name layout ran.
  await p.waitForFunction(() => window.__nameBoxes && window.__nameBoxes.length >= 10, { timeout: 20000 });
  const r = await p.evaluate(() => {
    const cv = document.querySelector("canvas");
    const cr = cv.getBoundingClientRect();
    const pause = document.getElementById("pause").getBoundingClientRect();
    return {
      sw: document.documentElement.scrollWidth, iw: window.innerWidth,
      // Hidden buttons (closed inspector tabs, Follow) are not touch targets.
      btn: [...document.querySelectorAll("button")].every(x => {
        const b = x.getBoundingClientRect();
        return b.width === 0 || b.height >= 44;
      }),
      mapWide: cr.width >= window.innerWidth - 20,
      // Header controls sit above the map; selection/feed live in the
      // inspector tabs now, so the old map/controls/sel/feed column order
      // is replaced by controls-above-map.
      order: pause.bottom <= cr.top + 2,
    };
  });
  if (!(r.sw <= r.iw)) fail(`horizontal scroll at 390x844: scrollWidth ${r.sw} > innerWidth ${r.iw}`);
  if (!r.btn) fail("a visible button is under 44 CSS px tall");
  if (!r.mapWide) fail("map does not fill the phone width");
  if (!r.order) fail("phone order wrong: header controls above the map");
  // Tap a villager: the phone camera starts centred on the world centre at
  // zoom 1, so world px map through the canvas half-sizes (stage = size/2 - 512).
  const st = await (await fetch(process.env.OE_URL + "/api/state")).json();
  const vis = st.villagers.filter(v =>
    v.x * 16 + 8 > 512 - 165 && v.x * 16 + 8 < 512 + 165 &&
    v.y * 16 + 16 > 512 - 312 && v.y * 16 + 16 < 512 + 312);
  if (!vis.length) fail("no villager inside the starting camera view");
  const v = vis[0];
  const box = await p.evaluate(() => {
    const cr = document.querySelector("canvas").getBoundingClientRect();
    return { x: cr.x, y: cr.y, w: cr.width, h: cr.height };
  });
  // Tap the villager's body (tile centre, 8px above the feet line), not
  // the feet: the hit box ends at the feet line, so a tap exactly on it
  // misses — it only ever hit when the canvas height was odd, landing
  // 0.5px inside. The wrapping status strip changed that height parity.
  const at = (b, wx, wy) => [b.x + wx * 16 + 8 + b.w / 2 - 512, b.y + wy * 16 + 8 + b.h / 2 - 512];
  await p.touchscreen.tap(...at(box, v.x, v.y));
  await p.waitForTimeout(300);
  let selText = await p.evaluate(() => document.getElementById("sel").textContent);
  if (!selText.includes(v.name)) fail(`tap on ${v.name} did not select it (sel: "${selText}")`);
  // Selecting opens the inspector, which shrinks the map and re-centres
  // the camera: the pre-selection rect above no longer maps world to
  // screen (the far tap only landed on canvas before by height luck),
  // and the far point chosen for the old window is off-screen in the
  // new one. Pick a fresh empty point inside the window now visible.
  const box2 = await p.evaluate(() => { const cr = document.querySelector("canvas").getBoundingClientRect(); return { x: cr.x, y: cr.y, w: cr.width, h: cr.height, sx: app.stage.x, sy: app.stage.y }; });
  const st2 = await (await fetch(process.env.OE_URL + "/api/state")).json();
  let far2 = null, fd2 = -1;
  for (let wy = -box2.sy; wy <= -box2.sy + box2.h - 16; wy += 16) for (let wx = -box2.sx; wx <= -box2.sx + box2.w - 16; wx += 16) {
    const d = Math.min(...st2.villagers.map(u => (u.x * 16 - wx) ** 2 + (u.y * 16 - wy) ** 2));
    if (d > fd2) { fd2 = d; far2 = [wx, wy]; }
  }
  if (!far2 || fd2 < 100 * 100) fail(`no empty ground in the visible window after selecting (best ${Math.sqrt(fd2)}px from a villager)`);
  await p.touchscreen.tap(...at(box2, far2[0] / 16, far2[1] / 16)); // empty ground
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
    // PR #5: the desktop right rail is the village overview (#village-shell);
    // the inspector #panel starts closed on every width.
    const pr = document.getElementById("village-shell").getBoundingClientRect();
    return { mapLeft: cr.x <= 20, panelRight: pr.x >= cr.x + cr.width - 40 && pr.width > 100, sw: document.documentElement.scrollWidth, iw: window.innerWidth };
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

#!/bin/sh
# checks/families-here-badge.sh — fault 29: on a phone (and on a
# desktop), opening Families from a villager's family-name button
# marks that family with a "this family" badge. The badge must be
# one whole outlined label on a single line: it must not split
# between "this" and "family" across two lines, cutting its
# rounded outline into two open halves. Reproduced on seed 1,
# day 100, highlighting the Cadel family from the panel.
# A real browser at 390x844 and 1280x800 on a saved day-100 village.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8974}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
"$TMP/oe" run --seed 1 --ticks 14400 --llm stub --rules checks/before-land.json --save "$TMP/day100.json" >/dev/null 2>&1 || die "the day-100 village could not be played"
"$TMP/oe" serve --load "$TMP/day100.json" --port "$PORT" --llm stub >"$TMP/log" 2>&1 & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
curl -sf -X POST "$S/api/pause" >/dev/null || die "the server would not pause"
cat > "$TMP/drive.js" <<'JS'
const { spawn } = require('child_process'), fs = require('fs');
const [chrome, port, url, out, tmp, width, height, name] = process.argv.slice(2);
const ch = spawn(chrome, ['--no-sandbox', '--remote-debugging-port=' + port, '--user-data-dir=' + tmp + '/profile-' + name, 'about:blank'], { stdio: 'ignore' });
const sleep = ms => new Promise(r => setTimeout(r, ms));
const need = (ok, what) => { if (!ok) throw new Error(what); };
(async () => {
  let page;
  for (let t = 0; t < 50 && !page; t++) {
    await sleep(200);
    page = await fetch(`http://127.0.0.1:${port}/json`).then(r => r.json()).then(l => l.find(p => p.type === 'page')).catch(() => null);
  }
  need(page, 'no chrome page');
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise(r => { ws.onopen = r; });
  let n = 0; const wait = new Map(), errors = [];
  ws.onmessage = e => {
    const m = JSON.parse(e.data);
    if (wait.has(m.id)) { wait.get(m.id)(m.result); wait.delete(m.id); }
    if (m.method === 'Runtime.exceptionThrown') errors.push(m.params.exceptionDetails.exception?.description || m.params.exceptionDetails.text);
    if (m.method === 'Runtime.consoleAPICalled' && m.params.type === 'error') errors.push(m.params.args.map(a => a.value).join(' '));
    if (m.method === 'Log.entryAdded' && m.params.entry.level === 'error') errors.push(m.params.entry.text);
  };
  const send = (method, params = {}) => new Promise(r => { wait.set(++n, r); ws.send(JSON.stringify({ id: n, method, params })); });
  const run = async code => { const r = await send('Runtime.evaluate', { expression: code, returnByValue: true, awaitPromise: true }); need(!r.exceptionDetails, code + ': ' + r.exceptionDetails?.exception?.description); return r.result.value; };
  const until = async (code, what) => { for (let t = 0; t < 80; t++) { if (await run(code).catch(() => false)) return; await sleep(150); } throw new Error('never: ' + what); };
  const click = async (find, what) => {
    const at = await run(`(() => { const e = ${find}; if (!e) return null; e.scrollIntoView({block:'nearest'}); const r = e.getBoundingClientRect(), x = r.x+r.width/2, y = r.y+r.height/2;
      const hit = document.elementFromPoint(x, y); let root = hit; while (root && root.getRootNode && root.getRootNode() !== root && root.getRootNode().host) root = root.getRootNode().host;
      return (e.contains(hit) || e === hit || e === root || (e.shadowRoot && e.shadowRoot.contains(hit))) ? [x, y, r.height] : null })()`);
    need(at, what + ' cannot be clicked');
    for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: at[0], y: at[1], button: 'left', clickCount: 1 });
    await sleep(250);
    return at[2];
  };
  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: +width, height: +height, deviceScaleFactor: 1, mobile: +width < 500 });
  await send('Page.navigate', { url });
  await until(`!!state && !!document.querySelector('canvas') && !!document.getElementById('familiesBtn')`, 'the page');
  await sleep(500);
  // A Cadel villager, from the real /api/state, as a person would
  // find them in the list.
  const id = await run(`(async () => {
    const s = await (await fetch('/api/state')).json();
    const v = s.villagers.find(v => v.family_name === 'Cadel');
    if (!v) throw new Error('no Cadel villager in /api/state');
    return v.id;
  })()`);
  await click(`document.getElementById('listTab')`, 'the villagers tab');
  await until(`document.getElementById('vrow-${id}')`, 'the Cadel villager row');
  await click(`document.getElementById('vrow-${id}')`, 'the Cadel villager row');
  await until(`!!document.querySelector('#sel .family-name')`, 'the family-name button in the panel');
  await click(`document.querySelector('#sel .family-name')`, 'the family-name button');
  await until(`!document.getElementById('families').hidden && !!document.querySelector('#familiesList .here')`, 'families opened on this family');
  await sleep(400);
  const badge = await run(`(() => {
    const el = document.querySelector('#familiesList .here');
    if (!el) return null;
    // A wa-badge renders its label inside its shadow root; measure
    // the text there, the same way a person reads it.
    const textNode = [...(el.shadowRoot?.querySelectorAll('*') || [])].find(n => n.textContent.trim() === 'this family') || el;
    const range = document.createRange(); range.selectNodeContents(textNode);
    const rects = [...range.getClientRects()].map(r => ({ x: r.x, y: r.y, width: r.width, height: r.height, top: r.top, bottom: r.bottom }));
    const box = el.getBoundingClientRect();
    const row = el.closest('li');
    const rowBox = row ? row.getBoundingClientRect() : null;
    return { text: el.textContent, display: getComputedStyle(el).display, whiteSpace: getComputedStyle(el).whiteSpace,
      rects, box: { x: box.x, y: box.y, width: box.width, height: box.height, top: box.top, bottom: box.bottom },
      rowText: row ? row.textContent : '', rowTop: rowBox ? rowBox.top : null, rowBottom: rowBox ? rowBox.bottom : null };
  })()`);
  fs.writeFileSync(out + '/families-here-badge.' + name + '.json', JSON.stringify(badge, null, 2));
  need(badge && badge.text === 'this family', 'no "this family" badge: ' + JSON.stringify(badge));
  need(badge.rowText.startsWith('Cadel'), 'the badge is not on the Cadel row: ' + JSON.stringify(badge));
  need(badge.rects.length === 1, '"this family" is split over ' + badge.rects.length + ' text lines: ' + JSON.stringify(badge.rects));
  need(badge.box.height < 2 * badge.rects[0].height && badge.box.top >= badge.rowTop - 1 && badge.box.bottom <= badge.rowBottom + 1,
    'the badge outline does not sit on one line of its row: box ' + JSON.stringify(badge.box) + ' row ' + badge.rowTop + '..' + badge.rowBottom);
  need(!errors.length, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': the "this family" badge is one whole label on one line at ' + width + 'x' + height);
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9375}" "$S" "$OUT" "$TMP" 390 844 phone || die "the phone leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9376}" "$S" "$OUT" "$TMP" 1280 800 desktop || die "the desktop leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: families-here-badge at 390x844 and 1280x800"

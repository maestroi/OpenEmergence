#!/bin/sh
# checks/wa-families.sh — GOAL.md outcomes 3, 4 and 5 for Families.
# On a paused day-400 seed-1 village (--llm stub): outcome 3, focus on
# a middle family row and a list scrolled halfway stay put through 30
# refreshes (counted through OEList.sync, with the row's node kept,
# not rebuilt) while an admin-added villager changes the numbers
# halfway through; outcome 4, 60 Tabs in the list reach every
# row and never fall to the page body, Escape in the tree goes back
# to the list and focuses the row, and Escape in the list closes and
# returns focus to the Families button; outcome 5, with the network
# watched the page asks only its own server, the vendored parts are
# at most 600 KB uncompressed, and the page is usable within one
# second of loading. Placement: a sheet from below on a phone, at
# the side on a wide window, starting below the header. At 1280x800
# and 390x844.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8951}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
# Outcome 5, part one: what was added is at most 600 KB uncompressed,
# and the licence travels with it.
VENDOR_BYTES=$(du -sb web/vendor/webawesome | cut -f1)
[ "$VENDOR_BYTES" -le 614400 ] || die "web/vendor/webawesome is $VENDOR_BYTES bytes, over 600 KB uncompressed"
[ -f web/vendor/webawesome/LICENSE ] || die "web/vendor/webawesome has no LICENSE"
echo "vendor: $VENDOR_BYTES bytes (at most 600 KB), LICENSE present"
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
"$TMP/oe" run --seed 1 --ticks 57600 --llm stub --rules checks/before-land.json --save "$TMP/day400.json" >/dev/null 2>&1 || die "the day-400 village could not be played"
"$TMP/oe" serve --load "$TMP/day400.json" --port "$PORT" --llm stub >"$TMP/log" 2>&1 & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
curl -sf -X POST "$S/api/pause" >/dev/null || die "the server would not pause"
cat > "$TMP/drive.js" <<'JS'
const { spawn } = require('child_process');
const [chrome, port, url, tmp, width, height, name] = process.argv.slice(2);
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
  let n = 0; const wait = new Map(), errors = [], requests = [];
  ws.onmessage = e => {
    const m = JSON.parse(e.data);
    if (wait.has(m.id)) { wait.get(m.id)(m.result); wait.delete(m.id); }
    if (m.method === 'Runtime.exceptionThrown') errors.push(m.params.exceptionDetails.exception?.description || m.params.exceptionDetails.text);
    if (m.method === 'Log.entryAdded' && m.params.entry.level === 'error') errors.push(m.params.entry.text);
    if (m.method === 'Network.requestWillBeSent') requests.push(m.params.request.url);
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
  };
  const key = async (name2, code2, vk) => { await send('Input.dispatchKeyEvent', { type: 'keyDown', key: name2, code: code2, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk }); await send('Input.dispatchKeyEvent', { type: 'keyUp', key: name2, code: code2, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk }); };
  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  await send('Network.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: +width, height: +height, deviceScaleFactor: 1, mobile: +width < 500 });
  // Outcome 5, part two: usable within one second of loading.
  const t0 = Date.now();
  await send('Page.navigate', { url });
  await until(`!!state && !!document.querySelector('canvas') && !!document.getElementById('familiesBtn') && !!customElements.get('wa-drawer')`, 'the page with its parts');
  const usableMs = Date.now() - t0;
  need(usableMs < 1000, 'the page is not usable within one second: ' + usableMs + 'ms');
  // Count real refreshes through the list helper, so "30 refreshes"
  // below means 30 runs of OEList.sync, not 30 seconds of hope.
  await run(`window.__syncCalls = 0; const origSync = window.OEList.sync; window.OEList.sync = function(...a) { window.__syncCalls++; return origSync.apply(this, a); }`);
  await click(`document.getElementById('familiesBtn')`, 'the Families button');
  await until(`!document.getElementById('families').hidden && document.querySelectorAll('#familiesList .family-row').length > 0`, 'the families list');
  // Placement: the dialog, not the host rect.
  const geom = await run(`(()=>{ const d = document.getElementById('families').shadowRoot.querySelector('dialog'); const r = d.getBoundingClientRect(); return { left: r.left, top: r.top, right: r.right, bottom: r.bottom, width: r.width, height: r.height }; })()`);
  if (+width < 700) {
    need(Math.abs(geom.bottom - (+height)) <= 2 && geom.left <= 9 && geom.right >= +width - 9, 'the Families sheet is not at the bottom of the phone: ' + JSON.stringify(geom));
  } else {
    need(geom.top >= 64 && geom.right <= +width && geom.left >= 0, 'the Families drawer does not stand at the side below the header: ' + JSON.stringify(geom));
  }
  // Outcome 3: focus on a middle row, list scrolled halfway.
  const before = await run(`(async () => { const s = await (await fetch('/api/families')).json(); return JSON.stringify(s.families.map(f => f.id + ':' + f.alive + ':' + f.ever)); })()`);
  const focusId = await run(`(()=>{ const rows = [...document.querySelectorAll('#familiesList .family-row')]; const mid = rows[Math.floor(rows.length / 2)]; mid.focus(); const panel = document.getElementById('familiesPanel'); panel.scrollTop = Math.round((panel.scrollHeight - panel.clientHeight) / 2); return { id: mid.id, scrollTop: panel.scrollTop }; })()`);
  need(await run(`document.activeElement.id === '${focusId.id}'`), 'the middle row did not take focus');
  await run(`document.getElementById('${focusId.id}').__marker = 42`);
  const syncStart = await run(`window.__syncCalls`);
  for (let i = 0; i < 30; i++) {
    await sleep(1000);
    // Ten seconds in, add a villager: a new family appears on the
    // next poll, so the numbers really change under the focus.
    if (i === 9) await run(`fetch('/api/admin/villager', { method: 'POST', body: JSON.stringify({ action: 'add' }) })`);
    const now = await run(`({ focus: document.activeElement.id, scrollTop: document.getElementById('familiesPanel').scrollTop })`);
    need(now.focus === focusId.id, 'focus left the row during refresh ' + (i + 1) + ': now ' + now.focus + ', want ' + focusId.id);
    need(Math.abs(now.scrollTop - focusId.scrollTop) <= 2, 'the list moved during refresh ' + (i + 1) + ': scrollTop ' + now.scrollTop + ', want ' + focusId.scrollTop);
  }
  const syncCalls = (await run(`window.__syncCalls`)) - syncStart;
  need(syncCalls >= 30, 'only ' + syncCalls + ' list refreshes in 30 seconds, want at least 30');
  need(await run(`document.getElementById('${focusId.id}').__marker === 42`), 'the row was rebuilt during the refreshes instead of kept');
  const after = await run(`(async () => { const s = await (await fetch('/api/families')).json(); return JSON.stringify(s.families.map(f => f.id + ':' + f.alive + ':' + f.ever)); })()`);
  need(before !== after, 'the numbers did not change during the 30 refreshes');
  console.log('  numbers changed during the 30 refreshes (a new family appeared)');
  // Outcome 4: 60 Tabs in the list reach every row, never the body.
  const want = await run(`[...document.querySelectorAll('#familiesList .family-row')].map(e => e.id)`);
  const seen = new Set();
  for (let i = 0; i < 60; i++) {
    await key('Tab', 'Tab', 9);
    await sleep(100);
    const now = await run(`document.activeElement.id || document.activeElement.tagName`);
    need(now !== 'BODY' && now !== 'HTML', 'Tab ' + (i + 1) + ' fell back to the page body');
    need(await run(`document.getElementById('families').contains(document.activeElement)`), 'Tab ' + (i + 1) + ' left the drawer: ' + now);
    seen.add(now);
  }
  for (const id of want) need(seen.has(id), '60 Tabs never reached ' + id);
  // Escape in the list closes and returns focus to the Families button.
  await key('Escape', 'Escape', 27);
  await until(`document.getElementById('families').hidden`, 'Escape closed the list');
  need(await run(`document.activeElement.id === 'familiesBtn'`), 'Escape did not return focus to the Families button: ' + await run(`document.activeElement.id`));
  // Escape in the tree goes back to the list and focuses the row.
  await click(`document.getElementById('familiesBtn')`, 'the Families button again');
  await until(`!document.getElementById('families').hidden && document.querySelectorAll('#familiesList .family-row').length > 0`, 'the families list again');
  await click(`document.querySelector('#familiesList li.alive .family-row')`, 'the biggest family');
  await until(`!document.getElementById('familyTree').hidden && document.querySelectorAll('#familyTreeInner .tree-node').length > 0`, 'the family tree');
  const treeId = await run(`document.querySelector('#familiesList li.alive .family-row').id.replace('family-row-', '')`);
  await key('Escape', 'Escape', 27);
  await until(`document.getElementById('familyTree').hidden && !document.getElementById('familiesList').hidden`, 'Escape back to the list');
  need(await run(`document.activeElement.id === 'family-row-${treeId}'`), 'Escape from the tree did not focus the family row: ' + await run(`document.activeElement.id`));
  await key('Escape', 'Escape', 27);
  await until(`document.getElementById('families').hidden`, 'Escape closed the list after the tree step');
  need(await run(`document.activeElement.id === 'familiesBtn'`), 'Escape after the tree did not return focus to the Families button');
  // Outcome 5, part three: every request went to this server.
  const foreign = requests.filter(u => !u.startsWith(url) && !u.startsWith('data:') && !u.startsWith('blob:' + url));
  need(foreign.length === 0, 'the page asked another site: ' + JSON.stringify(foreign));
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': 30 refreshes held focus/scroll (' + syncCalls + ' syncs), 60 Tabs held, Escape steps and focus return, ' + requests.length + ' requests all to this server, usable in ' + usableMs + 'ms at ' + width + 'x' + height);
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9351}" "$S" "$TMP" 1280 800 desktop || die "the desktop leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9352}" "$S" "$TMP" 390 844 phone || die "the phone leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: wa-families (outcomes 3, 4 and 5 for Families at 1280x800 and 390x844)"

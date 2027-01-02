#!/bin/sh
# checks/discoveries-page.sh — the Discoveries page in a real browser:
# a finding that arrives while the page is open, the day-100 list at
# 1280x800 and 390x844, the ??? hint, new marks remembered in this
# browser, closing with the keyboard, and a new world starting empty.
# Pictures: OUT (or the evidence directory).
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8939}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
# These villages are the worlds from before own plans: pin
# own_plans 0 (GOAL.md "Done means" for older fixed-seed checks;
# own_plans 1 moves the discovery days).
printf '{"rules":[{"name":"own_plans","value":0}]}\n' > "$TMP/own-plans-off.json"
# Day 3 minus 33 ticks: the first house has not finished yet.
"$TMP/oe" run --seed 1 --ticks 200 --llm stub --rules "$TMP/own-plans-off.json" --save "$TMP/early.json" >/dev/null 2>&1 || die "the early village could not be played"
# The village of TestDiscoveriesSeed6Day100: ten found, and not the fishing hut, the archive and the school.
printf '{"rules":[{"name":"own_plans","value":0},{"name":"spread_day","value":0},{"name":"day_talk","value":0}]}\n' > "$TMP/day100-rules.json"
"$TMP/oe" run --seed 6 --ticks 14400 --llm stub --rules "$TMP/day100-rules.json" --save "$TMP/day100.json" >/dev/null 2>&1 || die "the day-100 village could not be played"
start() { # $1 = save file
  "$TMP/oe" serve --load "$1" --port "$PORT" --llm stub >"$TMP/log" 2>&1 & SERVE=$!
  i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
  curl -sf -X POST "$S/api/pause" >/dev/null
}
stop() { [ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; SERVE=; i=0; until ! curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 25 ] || die "server did not stop"; sleep 0.2; done; }
start "$TMP/early.json"
cat > "$TMP/drive.js" <<'JS'
const { spawn } = require('child_process'), fs = require('fs');
const [chrome, port, url, out, tmp] = process.argv.slice(2);
const ch = spawn(chrome, ['--no-sandbox', '--remote-debugging-port=' + port, '--user-data-dir=' + tmp + '/profile', 'about:blank'], { stdio: 'ignore' });
const sleep = ms => new Promise(r => setTimeout(r, ms));
const need = (ok, what) => { if (!ok) throw new Error(what); };
(async () => {
  let page;
  for (let t = 0; t < 50 && !page; t++) {
    await sleep(200);
    page = await fetch(`http://127.0.0.1:${port}/json`).then(r => r.json()).then(l => l.find(p => p.type === 'page')).catch(() => null);
  }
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
  const until = async (code, what) => { for (let t = 0; t < 80; t++) { if (await run(code).catch(() => false)) return; await sleep(150); } throw new Error('never: ' + what + ' | list: ' + await run(`document.getElementById('discoveriesList')?.textContent || ''`).catch(() => '')); };
  const text = sel => run(`document.querySelector(${JSON.stringify(sel)})?.textContent || ''`);
  const click = async (find, what) => {
    const at = await run(`(() => { const e = ${find}; if (!e) return null; e.scrollIntoView({block:'nearest'}); const r = e.getBoundingClientRect(), x = r.x+r.width/2, y = r.y+r.height/2;
      return e.contains(document.elementFromPoint(x, y)) ? [x, y, r.height] : null })()`);
    need(at, what + ' cannot be clicked');
    for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: at[0], y: at[1], button: 'left', clickCount: 1 });
    await sleep(250);
    return at[2];
  };
  const picture = async name => fs.writeFileSync(`${out}/discoveries.${name}.png`, Buffer.from((await send('Page.captureScreenshot', { format: 'png' })).data, 'base64'));
  const open = async () => {
    await send('Page.navigate', { url });
    await until(`!!state && !!document.querySelector('canvas') && !!document.getElementById('discoveriesBtn')`, 'the page');
    await sleep(500);
  };
  const blank = async () => { await send('Page.navigate', { url: url + '/healthz' }); await until(`location.pathname === '/healthz' && document.readyState === 'complete'`, 'the blank page'); };

  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: 1280, height: 800, deviceScaleFactor: 1, mobile: false });
  await blank(); await run('localStorage.clear()'); await open();
  need(await run(`document.getElementById('discoveries').hidden`), 'the list is open on arrival');
  // Live: open the list on a paused village, then let it play. The first
  // house finishes 33 ticks on, and the entry changes by itself.
  need(await click(`document.getElementById('discoveriesBtn')`, 'the Discoveries button') >= 30, 'the Discoveries button is too small');
  await until(`document.getElementById('discoveriesCount').textContent === '0 of 11'`, '0 of 11 before the house');
  await run(`fetch('/api/speed', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({speed:16})}).then(r=>r.json())`);
  await run(`fetch('/api/play', {method:'POST'}).then(r=>r.json())`);
  await until(`document.getElementById('discoveriesList').textContent.includes('House')`, 'the house arriving');
  await until(`document.getElementById('discoveriesCount').textContent === '1 of 11'`, '1 of 11 after the house');
  need(await run(`document.querySelectorAll('#discoveriesList .new').length === 1`), 'the arrival is not marked new');
  await picture('live');
  await run(`fetch('/api/pause', {method:'POST'})`);
  console.log('PASS live: the house arrived while the list was open, marked new');
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9339}" "$S" "$OUT" "$TMP" || die "the live leg failed"
stop
start "$TMP/day100.json"
cat > "$TMP/drive2.js" <<'JS'
const { spawn } = require('child_process'), fs = require('fs');
const [chrome, port, url, out, tmp] = process.argv.slice(2);
const ch = spawn(chrome, ['--no-sandbox', '--remote-debugging-port=' + port, '--user-data-dir=' + tmp + '/profile2', 'about:blank'], { stdio: 'ignore' });
const sleep = ms => new Promise(r => setTimeout(r, ms));
const need = (ok, what) => { if (!ok) throw new Error(what); };
(async () => {
  let page;
  for (let t = 0; t < 50 && !page; t++) {
    await sleep(200);
    page = await fetch(`http://127.0.0.1:${port}/json`).then(r => r.json()).then(l => l.find(p => p.type === 'page')).catch(() => null);
  }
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
  const until = async (code, what) => { for (let t = 0; t < 80; t++) { if (await run(code).catch(() => false)) return; await sleep(150); } throw new Error('never: ' + what + ' | count: ' + await run(`document.getElementById('discoveriesCount')?.textContent || ''`).catch(() => '')); };
  const text = sel => run(`document.querySelector(${JSON.stringify(sel)})?.textContent || ''`);
  const click = async (find, what) => {
    const at = await run(`(() => { const e = ${find}; if (!e) return null; e.scrollIntoView({block:'nearest'}); const r = e.getBoundingClientRect(), x = r.x+r.width/2, y = r.y+r.height/2;
      return e.contains(document.elementFromPoint(x, y)) ? [x, y, r.height] : null })()`);
    need(at, what + ' cannot be clicked');
    for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: at[0], y: at[1], button: 'left', clickCount: 1 });
    await sleep(250);
    return at[2];
  };
  const picture = async name => fs.writeFileSync(`${out}/discoveries.${name}.png`, Buffer.from((await send('Page.captureScreenshot', { format: 'png' })).data, 'base64'));
  const open = async () => {
    await send('Page.navigate', { url });
    await until(`!!state && !!document.querySelector('canvas') && !!document.getElementById('discoveriesBtn')`, 'the page');
    await sleep(500);
  };
  const blank = async () => { await send('Page.navigate', { url: url + '/healthz' }); await until(`location.pathname === '/healthz' && document.readyState === 'complete'`, 'the blank page'); };
  const escape = async () => { for (const type of ['keyDown', 'keyUp']) await send('Input.dispatchKeyEvent', { type, key: 'Escape', code: 'Escape', windowsVirtualKeyCode: 27 }); await sleep(250); };

  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  for (const [size, width, height, mobile] of [['desktop', 1280, 800, false], ['phone', 390, 844, true]]) {
    await send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile });
    await blank(); await run('localStorage.clear()'); await open();
    await until(`document.getElementById('discoveriesCount').textContent === '10 of 13'`, '10 of 13 on arrival');
    need(await click(`document.getElementById('discoveriesBtn')`, 'the Discoveries button') >= (mobile ? 44 : 30), 'the Discoveries button is too small');
    await until(`!document.getElementById('discoveries').hidden`, 'the list');
    const list = await text('#discoveriesList');
    for (const want of ['House', 'Farm plot', 'Quarry pit', 'Well', 'Stone village', 'Town', 'Stone paths', 'Henhouse', 'Workshop', 'Bridges', '???']) need(list.includes(want), size + ': the list lacks ' + want + ': ' + list);
    for (const d of (await run(`fetch('/api/discoveries').then(r => r.json())`)).discoveries.filter(d => d.found)) need(list.includes(d.when), size + ': the list lacks ' + d.when + ' of ' + d.name + ': ' + list);
    need(!/fishing hut|archive|school/i.test(list), size + ': the list names an unfound one: ' + list);
    need((await run(`document.querySelectorAll('#discoveriesList li.unfound').length`)) === 3, size + ': not three ???');
    need(await run(`document.querySelectorAll('#discoveriesList .new').length === 0`), size + ': a first look marks things new');
    const inside = await run(`(() => { const r = document.getElementById('discoveries').getBoundingClientRect(); return r.left >= 0 && r.top >= 0 && r.right <= innerWidth && r.bottom <= innerHeight; })()`);
    need(inside, size + ': the list is cut off');
    need(await run(`document.documentElement.scrollWidth <= innerWidth`), size + ': the page scrolls sideways');
    need(await click(`document.getElementById('discoveriesClose')`, 'the close button') >= (mobile ? 44 : 30), size + ': the close button is too small');
    need(await run(`document.getElementById('discoveries').hidden`), size + ': the close button did not close');
    await click(`document.getElementById('discoveriesBtn')`, 'the Discoveries button again');
    await until(`!document.getElementById('discoveries').hidden`, size + ': the list again');
    await picture(size + '.list');
    await escape();
    need(await run(`document.getElementById('discoveries').hidden`), size + ': Escape did not close');
    need(await run(`document.activeElement.id === 'discoveriesBtn'`), size + ': Escape did not bring the focus back');
    // New marks: somebody who last saw all but the house.
    await blank();
    const saved = await run(`fetch('/api/discoveries').then(r => r.json())`);
    const seen = saved.discoveries.filter(d => d.found && d.key !== 'house').map(d => d.key);
    await run(`localStorage.setItem('oe-discoveries', ${JSON.stringify(JSON.stringify({ village: saved.village, seen }))})`);
    await open();
    await click(`document.getElementById('discoveriesBtn')`, 'the Discoveries button for new marks');
    await until(`document.querySelectorAll('#discoveriesList .new').length === 1`, size + ': one new mark');
    need((await run(`document.querySelector('#discoveriesList li.found')?.textContent || ''`)).includes('New'), size + ': the house is not the new one');
    await picture(size + '.new');
    await click(`document.getElementById('discoveriesClose')`, 'the close button for new marks');
    await open();
    await click(`document.getElementById('discoveriesBtn')`, 'the Discoveries button after closing');
    await until(`!document.getElementById('discoveries').hidden`, size + ': the list after closing');
    need(await run(`document.querySelectorAll('#discoveriesList .new').length === 0`), size + ': the new mark came back after closing');
    await click(`document.getElementById('discoveriesClose')`, 'the close button last');
  }
  // A new world starts empty, in the count, the list and the new marks.
  await run(`fetch('/api/admin/world', { method: 'POST', headers: {'Content-Type':'application/json'}, body: JSON.stringify({ seed: 1, villagers: 20 }) })`);
  await until(`document.getElementById('discoveriesCount').textContent === '0 of 11'`, '0 of 11 in the new world');
  await click(`document.getElementById('discoveriesBtn')`, 'the Discoveries button in the new world');
  await until(`document.querySelectorAll('#discoveriesList li.unfound').length === 11`, 'eleven ??? in the new world');
  need(await run(`document.querySelectorAll('#discoveriesList .new').length === 0`), 'new marks from the old village');
  await picture('new-world');
  need(!errors.length, 'page errors: ' + errors.join(' | '));
  console.log('PASS: discoveries-page.sh, pictures in ' + out);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive2.js" "$CHROME" "${CDP:-9339}" "$S" "$OUT" "$TMP" || die "the day-100 leg failed"
stop
echo "PASS: discoveries-page.sh"

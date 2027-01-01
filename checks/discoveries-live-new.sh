#!/bin/sh
# checks/discoveries-live-new.sh — a finding that arrives soon after the
# Discoveries list is opened is marked New. The list is opened on a paused
# village (0 of 11, 33 ticks before the first house finishes at tick 106)
# and the village is played at 16x at once; no discoveries response is
# allowed to reach the server until the first house has finished, so the
# first response after opening already includes it. A snapshot taken from
# that first response swallows the New mark; a snapshot taken when the
# list opens does not.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8941}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
"$TMP/oe" run --seed 1 --ticks 73 --llm stub --save "$TMP/early.json" >/dev/null 2>&1 || die "the early village could not be played"
"$TMP/oe" serve --load "$TMP/early.json" --port "$PORT" --llm stub >"$TMP/log" 2>&1 & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
curl -sf -X POST "$S/api/pause" >/dev/null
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
  let n = 0; const wait = new Map(), errors = [], paused = [];
  let releasing = false;
  const send = (method, params = {}) => new Promise(r => { wait.set(++n, r); ws.send(JSON.stringify({ id: n, method, params })); });
  ws.onmessage = e => {
    const m = JSON.parse(e.data);
    if (wait.has(m.id)) { wait.get(m.id)(m.result); wait.delete(m.id); }
    if (m.method === 'Fetch.requestPaused') {
      if (releasing) send('Fetch.continueRequest', { requestId: m.params.requestId });
      else paused.push(m.params.requestId);
    }
    if (m.method === 'Runtime.exceptionThrown') errors.push(m.params.exceptionDetails.exception?.description || m.params.exceptionDetails.text);
    if (m.method === 'Runtime.consoleAPICalled' && m.params.type === 'error') errors.push(m.params.args.map(a => a.value).join(' '));
    if (m.method === 'Log.entryAdded' && m.params.entry.level === 'error') errors.push(m.params.entry.text);
  };
  const run = async code => { const r = await send('Runtime.evaluate', { expression: code, returnByValue: true, awaitPromise: true }); need(!r.exceptionDetails, code + ': ' + r.exceptionDetails?.exception?.description); return r.result.value; };
  const until = async (code, what) => { for (let t = 0; t < 100; t++) { if (await run(code).catch(() => false)) return; await sleep(150); } throw new Error('never: ' + what + ' | list: ' + await run(`document.getElementById('discoveriesList')?.textContent || ''`).catch(() => '')); };
  const click = async (find, what) => {
    const at = await run(`(() => { const e = ${find}; if (!e) return null; e.scrollIntoView({block:'nearest'}); const r = e.getBoundingClientRect(), x = r.x+r.width/2, y = r.y+r.height/2;
      return e.contains(document.elementFromPoint(x, y)) ? [x, y, r.height] : null })()`);
    need(at, what + ' cannot be clicked');
    for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: at[0], y: at[1], button: 'left', clickCount: 1 });
    await sleep(250);
    return at[2];
  };
  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: 1280, height: 800, deviceScaleFactor: 1, mobile: false });
  await send('Page.navigate', { url: url + '/healthz' });
  await until(`location.pathname === '/healthz' && document.readyState === 'complete'`, 'the blank page');
  await run('localStorage.clear()');
  await send('Page.navigate', { url });
  await until(`!!state && !!document.querySelector('canvas') && /of 11/.test(document.getElementById('discoveriesCount').textContent)`, 'the page with its count');
  await sleep(300);
  // Pause every discoveries response at the browser: nothing reaches the
  // server until the house has finished, however the polls line up.
  await send('Fetch.enable', { patterns: [{ urlPattern: '*/api/discoveries' }] });
  await sleep(1200); // a poll that was already in flight completes; the next one pauses
  await click(`document.getElementById('discoveriesBtn')`, 'the Discoveries button');
  await run(`fetch('/api/speed', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({speed:16})}).then(r=>r.json())`);
  await run(`fetch('/api/play', {method:'POST'}).then(r=>r.json())`);
  await until(`fetch('/api/state').then(r=>r.json()).then(s=>s.tick>=139)`, 'the house finishing (tick 106)');
  releasing = true;
  for (const requestId of paused) await send('Fetch.continueRequest', { requestId });
  paused.length = 0;
  await until(`document.getElementById('discoveriesList').textContent.includes('House')`, 'the house arriving');
  await until(`document.getElementById('discoveriesCount').textContent === '1 of 11'`, '1 of 11 after the house');
  need(await run(`document.querySelectorAll('#discoveriesList .new').length === 1`), 'the arrival soon after opening is not marked new');
  need((await run(`document.querySelector('#discoveriesList li.found')?.textContent || ''`)).includes('New'), 'the house entry has no New mark');
  fs.writeFileSync(`${out}/discoveries.live-new.png`, Buffer.from((await send('Page.captureScreenshot', { format: 'png' })).data, 'base64'));
  await run(`fetch('/api/pause', {method:'POST'})`);
  need(!errors.length, 'page errors: ' + errors.join(' | '));
  console.log('PASS live-new: the house arrived soon after opening, marked new');
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9341}" "$S" "$OUT" "$TMP" || die "the live-new leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: discoveries-live-new.sh"

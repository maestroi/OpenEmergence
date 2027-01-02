#!/bin/sh
# checks/families-page.sh — the Families list in a real browser, part 1:
# the header button opens the living/died-out list at 1280x800 and
# 390x844, the panel shows "First Family" with the family name as a
# button, that button opens the list on the family, and Escape closes
# it. Pictures: OUT (or the evidence directory).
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
"$TMP/oe" run --seed 1 --ticks 14400 --llm stub --save "$TMP/day100.json" >/dev/null 2>&1 || die "the day-100 village could not be played"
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
  const picture = async n => fs.writeFileSync(`${out}/families.${name}.${n}.png`, Buffer.from((await send('Page.captureScreenshot', { format: 'png' })).data, 'base64'));
  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: +width, height: +height, deviceScaleFactor: 1, mobile: +width < 500 });
  await send('Page.navigate', { url });
  await until(`!!state && !!document.querySelector('canvas') && !!document.getElementById('familiesBtn')`, 'the page');
  await sleep(500);
  need(await run(`document.getElementById('families').hidden`), 'the list is open on arrival');
  need(await click(`document.getElementById('familiesBtn')`, 'the Families button') >= (width < 500 ? 44 : 30), 'the Families button is too small');
  await until(`!document.getElementById('families').hidden && document.querySelectorAll('#familiesList li').length > 0`, 'the families list');
  need(await run(`document.getElementById('familiesHeadingCount').textContent === '10 alive · 10 died out'`), 'the heading count is not 10 alive · 10 died out: ' + await run(`document.getElementById('familiesHeadingCount').textContent`));
  need(await run(`document.querySelectorAll('#familiesList li.alive').length === 10 && document.querySelectorAll('#familiesList li.died-out').length === 10`), 'the list is not 10 alive and 10 died out');
  need(await run(`document.querySelectorAll('#familiesList li.alive')[0].innerText`).then(async t => t.includes(Math.max(...(await run(`fetch('/api/families').then(r => r.json())`)).families.map(f => f.alive)) + ' alive')), 'the biggest family is not on top');
  need(await run(`document.querySelector('#familiesList li.died-out p')?.textContent.includes('last was')`), 'a died-out family does not say who was last');
  need(await run(`document.documentElement.scrollWidth <= ${width}`), 'the page scrolls sideways');
  need(await run(`(()=>{const b=document.getElementById('families').getBoundingClientRect(); return b.left >= 0 && b.right <= ${width} && b.top >= 0 && b.bottom <= ${height}})()`), 'the list is cut off');
  need(await run(`(()=>{const r=document.getElementById('familiesClose').getBoundingClientRect(); return r.height >= ${width < 500 ? 44 : 30}})()`), 'the close button is too small');
  await picture('list');
  await click(`document.getElementById('familiesClose')`, 'close families');
  await click(`document.getElementById('listTab')`, 'villagers tab');
  await until(`document.querySelector('#villager-list .villager-row')`, 'villager rows');
  await click(`document.querySelector('#villager-list .villager-row')`, 'first villager row');
  await until(`!!document.querySelector('#sel .family-name')`, 'the family-name button in the panel');
  need(await run(`document.querySelector('#sel .title').innerText.includes(document.querySelector('#sel .family-name').textContent)`), 'the panel does not show the full name');
  await picture('panel');
  await click(`document.querySelector('#sel .family-name')`, 'the family-name button');
  await until(`!document.getElementById('families').hidden && !!document.querySelector('#familiesList .here')`, 'families opened on this family');
  need(await run(`document.querySelectorAll('#familiesList .here').length === 1`), 'more than one family is marked');
  await picture('from-panel');
  await run(`document.dispatchEvent(new KeyboardEvent('keydown', {key:'Escape'}))`);
  await sleep(300);
  need(await run(`document.getElementById('families').hidden`), 'Escape did not close the list');
  // Focus returns to the opener: the family-name button that opened
  // the drawer, which now survives a state poll (the poll rebuild
  // used to destroy it, leaving the drawer's own Families button).
  need(await run(`['familiesBtn','familyNameBtn'].includes(document.activeElement.id)`), 'focus did not return to the opener: ' + await run(`document.activeElement.id`));
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': the Families list, the full name and the family button at ' + width + 'x' + height);
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9341}" "$S" "$OUT" "$TMP" 1280 800 desktop || die "the desktop leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9342}" "$S" "$OUT" "$TMP" 390 844 phone || die "the phone leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: families page at 1280x800 and 390x844"

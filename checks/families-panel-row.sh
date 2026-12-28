#!/bin/sh
# checks/families-panel-row.sh — fault 28: in the row at the top of
# a villager's panel, now holding "☆ My family" beside Follow and
# "☆ My person", each label must be whole and sit inside its 30px
# (desktop) or 44px (phone) button. A real browser at 1280x800 and
# 390x844, measuring the text rects against the button rects.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8967}; S="http://localhost:$PORT"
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
const { spawn } = require('child_process');
const [chrome, port, url, width, height, name] = process.argv.slice(2);
const ch = spawn(chrome, ['--no-sandbox', '--remote-debugging-port=' + port, '--user-data-dir=' + '/tmp/opencode/families-panel-row-' + name + '-' + process.pid, 'about:blank'], { stdio: 'ignore' });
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
    const at = await run(`(() => { const e = ${find}; if (!e) return null; e.scrollIntoView({block:'nearest'}); const r = e.getBoundingClientRect(); return [r.x+r.width/2, r.y+r.height/2, r.height]; })()`);
    need(at, what + ' cannot be clicked');
    for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: at[0], y: at[1], button: 'left', clickCount: 1 });
    await sleep(300);
    return at[2];
  };
  const measure = async what => {
    const got = await run(`(()=>{const out={}; for(const id of ['follow','mine','myFamily']){ const b=document.getElementById(id); const r=b.getBoundingClientRect(); const range=document.createRange(); range.selectNodeContents(b); out[id]={text:b.textContent, h:r.height, top:r.top, bottom:r.bottom, rects:[...range.getClientRects()].map(x=>({top:x.top,bottom:x.bottom}))}; } return out; })()`);
    for (const [id, b] of Object.entries(got)) {
      need(b.rects.length === 1, what + ': ' + id + ' label "' + b.text + '" is on ' + b.rects.length + ' lines, not one');
      need(b.rects[0].top >= b.top - 0.5 && b.rects[0].bottom <= b.bottom + 0.5, what + ': ' + id + ' label "' + b.text + '" runs outside its button (text ' + b.rects[0].top + '..' + b.rects[0].bottom + ', button ' + b.top + '..' + b.bottom + ')');
      need(b.h >= (+width < 500 ? 44 : 30), what + ': ' + id + ' is ' + b.h + 'px high');
    }
    return got;
  };
  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: +width, height: +height, deviceScaleFactor: 1, mobile: +width < 500 });
  await send('Page.navigate', { url });
  await until(`!!state && !!document.querySelector('canvas')`, 'the page');
  await sleep(500);
  await click(`document.getElementById('listTab')`, 'villagers tab');
  await until(`document.querySelector('#villager-list .villager-row')`, 'villager rows');
  await click(`document.querySelector('#villager-list .villager-row')`, 'first villager row');
  await until(`!!document.querySelector('#sel .family-name') && !!document.getElementById('mine') && !!document.getElementById('myFamily')`, 'the panel row');
  const before = await measure('before choosing a family');
  // The chosen label is longer ("★ My family — Name"): it must fit too.
  await click(`document.getElementById('myFamily')`, 'My family');
  await until(`!document.getElementById('familyPicker').hidden && document.querySelectorAll('#familyPicker .family-pick wa-button').length > 0`, 'the family chooser');
  await click(`document.querySelectorAll('#familyPicker .family-pick wa-button')[0]`, 'the first family');
  await until(`!document.getElementById('myFamilyChip').hidden`, 'the family chip');
  const after = await measure('after choosing a family');
  need(!errors.length, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': panel row labels fit before ("' + before.myFamily.text + '") and after ("' + after.myFamily.text + '") at ' + width + 'x' + height);
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9367}" "$S" 1280 800 desktop || die "the desktop leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9368}" "$S" 390 844 phone || die "the phone leg failed"
echo "PASS: the panel row labels fit their buttons at 1280x800 and 390x844"

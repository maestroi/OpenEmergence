#!/bin/sh
# checks/families-keyboard.sh — Tab moves through every family row.
# Opens Families from the header on a day-400 seed-1 village and presses
# Tab once per row, pausing between presses so the list's one-second
# poll redraws several times while tabbing. Every row, living and
# died-out, must take focus in list order, and focus must never drop
# to the page body. At 1280x800 and 390x844.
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
# The short-lived day-400 village: life_days 120, child_days 12,
# spread_day 0 and own_plans 0 — all four pins, or the list is not
# 7 alive / 13 died out then (own_plans 0 alone gave 10 died out).
printf '{"rules":[{"name":"life_days","value":120},{"name":"child_days","value":12},{"name":"spread_day","value":0},{"name":"own_plans","value":0}]}\n' > "$TMP/day400-families.json"
"$TMP/oe" run --seed 1 --ticks 57600 --llm stub --rules "$TMP/day400-families.json" --save "$TMP/day400.json" >/dev/null 2>&1 || die "the day-400 village could not be played"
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
  need(await run(`document.getElementById('families').hidden`), 'the list is open on arrival');
  await click(`document.getElementById('familiesBtn')`, 'the Families button');
  await until(`!document.getElementById('families').hidden && document.querySelectorAll('#familiesList .family-row').length > 0`, 'the families list');
  const want = await run(`[...document.querySelectorAll('#familiesList .family-row')].map(e => e.id)`);
  need(want.length === 20, 'the list does not have 20 family rows: ' + JSON.stringify(want));
  need(await run(`document.querySelectorAll('#familiesList li.died-out').length`) === (await run(`fetch('/api/families').then(r => r.json())`)).families.filter(f => f.died_out).length, 'the list does not have all died-out families');
  need(await run(`document.activeElement.id === 'familiesClose'`), 'opening the list did not focus the close button');
  const got = [];
  for (let i = 0; i < want.length; i++) {
    await send('Input.dispatchKeyEvent', { type: 'keyDown', key: 'Tab', code: 'Tab', windowsVirtualKeyCode: 9, nativeVirtualKeyCode: 9 });
    await send('Input.dispatchKeyEvent', { type: 'keyUp', key: 'Tab', code: 'Tab', windowsVirtualKeyCode: 9, nativeVirtualKeyCode: 9 });
    await sleep(150);
    got.push(await run(`document.activeElement.id || document.activeElement.tagName`));
  }
  need(JSON.stringify(got) === JSON.stringify(want), 'Tab did not move through every family row in order: got ' + JSON.stringify(got) + ', want ' + JSON.stringify(want));
  // The same poll-rebuild cause in the villager panel: the family-name
  // button is rebuilt with the panel on every state poll, so focus on
  // it must survive a poll, or a keyboard user tabbing there loses it.
  await click(`document.getElementById('familiesClose')`, 'close families');
  await click(`document.getElementById('listTab')`, 'villagers tab');
  await until(`document.querySelector('#villager-list .villager-row')`, 'villager rows');
  await click(`document.querySelector('#villager-list .villager-row')`, 'first villager row');
  await until(`!!document.querySelector('#sel .family-name')`, 'the family-name button in the panel');
  need(await run(`(()=>{const e=document.querySelector('#sel .family-name'); e.focus(); return document.activeElement === e})()`), 'the family-name button cannot be focused');
  await sleep(1300);
  need(await run(`document.activeElement.className === 'family-name'`), 'focus on the family-name button did not survive a state poll: ' + await run(`document.activeElement.tagName + ' ' + (document.activeElement.className || '')`));
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': Tab moved through all 20 family rows at ' + width + 'x' + height);
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9341}" "$S" "$TMP" 1280 800 desktop || die "the desktop leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9342}" "$S" "$TMP" 390 844 phone || die "the phone leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: families keyboard at 1280x800 and 390x844"

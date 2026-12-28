#!/bin/sh
# checks/families-tree.sh — the family tree in a real browser, part 2:
# from the Families list, choosing the biggest family shows its tree
# (at least 4 generations and 25 people) in its own scrolling box at
# 1280x800 and 390x844, choosing somebody in the tree shows their life
# story and the way back, and all of it works by keyboard and on a
# watch-only server. Pictures: OUT (or the evidence directory).
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8941}; PORT2=${PORT2:-8943}; S="http://localhost:$PORT"; S2="http://localhost:$PORT2"
SERVE=; SERVE2=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; [ -n "$SERVE2" ] && kill "$SERVE2" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
"$TMP/oe" run --seed 1 --ticks 57600 --llm stub --rules checks/before-land.json --save "$TMP/day400.json" >/dev/null 2>&1 || die "the day-400 village could not be played"
"$TMP/oe" serve --load "$TMP/day400.json" --port "$PORT" --llm stub >"$TMP/log" 2>&1 & SERVE=$!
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
  const until = async (code, what) => { for (let t = 0; t < 100; t++) { if (await run(code).catch(() => false)) return; await sleep(150); } throw new Error('never: ' + what); };
  const click = async (find, what) => {
    const at = await run(`(() => { const e = ${find}; if (!e) return null; e.scrollIntoView({block:'nearest'}); const r = e.getBoundingClientRect(), x = r.x+r.width/2, y = r.y+r.height/2;
      const hit = document.elementFromPoint(x, y); let root = hit; while (root && root.getRootNode && root.getRootNode() !== root && root.getRootNode().host) root = root.getRootNode().host;
      return (e.contains(hit) || e === hit || e === root || (e.shadowRoot && e.shadowRoot.contains(hit))) ? [x, y, r.height] : null })()`);
    need(at, what + ' cannot be clicked');
    for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: at[0], y: at[1], button: 'left', clickCount: 1 });
    await sleep(300);
    return at[2];
  };
  const picture = async n => fs.writeFileSync(`${out}/families-tree.${name}.${n}.png`, Buffer.from((await send('Page.captureScreenshot', { format: 'png' })).data, 'base64'));
  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: +width, height: +height, deviceScaleFactor: 1, mobile: +width < 500 });
  await send('Page.navigate', { url });
  await until(`!!state && !!document.querySelector('canvas') && !!document.getElementById('familiesBtn')`, 'the page');
  await sleep(500);
  need(await click(`document.getElementById('familiesBtn')`, 'the Families button') >= (width < 500 ? 44 : 30), 'the Families button is too small');
  await until(`!document.getElementById('families').hidden && document.querySelectorAll('#familiesList li.alive').length > 0`, 'the families list');
  need(await click(`document.querySelector('#familiesList li.alive .family-row')`, 'the biggest family'), 'the biggest family row is not a button');
  await until(`!document.getElementById('familyTree').hidden && document.querySelectorAll('#familyTreeInner .tree-node').length >= 25`, 'the family tree');
  need(await run(`document.querySelectorAll('#familyTreeInner .gen').length >= 4`), 'the tree has fewer than 4 generations: ' + await run(`document.querySelectorAll('#familyTreeInner .gen').length`));
  need(await run(`document.querySelectorAll('#familyTreeInner .tree-node').length >= 25`), 'the tree has fewer than 25 people');
  await until(`document.querySelectorAll('#familyTreeInner svg.links path').length > 0`, 'the tree links');
  need(await run(`document.querySelectorAll('#familyTreeInner .tree-node.dead').length > 0 && document.querySelectorAll('#familyTreeInner .tree-node:not(.dead)').length > 0`), 'the tree does not show both dead and living people');
  need(await run(`document.getElementById('familyTreeScroll').scrollWidth > document.getElementById('familyTreeScroll').clientWidth`), 'the tree does not scroll inside its own box');
  need(await run(`document.documentElement.scrollWidth <= ${width}`), 'the page scrolls sideways');
  need(await run(`(()=>{const b=document.getElementById('families').getBoundingClientRect(); return b.left >= 0 && b.right <= ${width} && b.top >= 0 && b.bottom <= ${height}})()`), 'the tree box is cut off');
  need(await run(`document.querySelectorAll('#familyTreeInner .tree-node')[0].getBoundingClientRect().height >= 44`), 'a tree person is smaller than 44px high');
  await picture('tree');
  // A mouse click on somebody in the tree shows their life story.
  need(await click(`document.querySelectorAll('#familyTreeInner .tree-node')[0]`, 'the first person in the tree'), 'the first tree person cannot be clicked');
  await until(`!!document.getElementById('treeBack') && !!document.querySelector('#life h3')`, 'the life story from the tree');
  await picture('life');
  need(await click(`document.getElementById('treeBack')`, 'back to the family tree'), 'the way back to the tree cannot be clicked');
  await until(`!document.getElementById('familyTree').hidden && document.querySelectorAll('#familyTreeInner .tree-node').length >= 25`, 'the tree after going back');
  // By keyboard: focus a person and press Enter. The dispatch needs
  // text:'\r' to activate a button in chrome-headless-shell, and the
  // story must be that person's — a stale treeBack from the first
  // life would pass a mere existence wait without Enter doing
  // anything.
  need(await run(`(()=>{const e=document.querySelectorAll('#familyTreeInner .tree-node')[1]; e.focus(); return document.activeElement === e})()`), 'a tree person cannot be focused');
  const byKeyboard = await run(`document.querySelectorAll('#familyTreeInner .tree-node')[1].querySelector('.who').textContent`);
  for (const type of ['keyDown', 'keyUp']) await send('Input.dispatchKeyEvent', { type, key: 'Enter', code: 'Enter', text: '\r', unmodifiedText: '\r', windowsVirtualKeyCode: 13, nativeVirtualKeyCode: 13 });
  await until(`document.querySelector('#life h3')?.textContent.includes(${JSON.stringify(byKeyboard)})`, 'the life story by keyboard for ' + byKeyboard);
  need(await click(`document.getElementById('treeBack')`, 'back to the family tree again'), 'the way back by keyboard cannot be clicked');
  await until(`!document.getElementById('familyTree').hidden`, 'the tree again');
  // Escape goes back to the list, then closes.
  await run(`document.dispatchEvent(new KeyboardEvent('keydown', {key:'Escape'}))`);
  await sleep(300);
  need(await run(`!document.getElementById('familyTree').hidden === false && !document.getElementById('familiesList').hidden`), 'Escape did not return to the list');
  await run(`document.dispatchEvent(new KeyboardEvent('keydown', {key:'Escape'}))`);
  await sleep(300);
  need(await run(`document.getElementById('families').hidden`), 'Escape did not close the list');
  need(await run(`document.activeElement.id === 'familiesBtn'`), 'focus did not return to the Families button');
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': the family tree at ' + width + 'x' + height);
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9341}" "$S" "$OUT" "$TMP" 1280 800 desktop || die "the desktop leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9342}" "$S" "$OUT" "$TMP" 390 844 phone || die "the phone leg failed"
# Watch-only: a non-loopback serve without a password refuses
# mutations but the list and the tree are watching, so they open.
"$TMP/oe" serve --load "$TMP/day400.json" --port "$PORT2" --addr 0.0.0.0 --llm stub >"$TMP/log2" 2>&1 & SERVE2=$!
i=0; until curl -sf "$S2/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no watch-only server: $(tail -3 "$TMP/log2")"; sleep 0.2; done
[ "$(curl -s -o /dev/null -w '%{http_code}' -X POST "$S2/api/pause")" = 403 ] || die "the watch-only serve would pause"
grep -qi "watch-only" "$TMP/log2" || die "the watch-only serve does not say watch-only"
curl -sf "$S2/api/family-tree?family=1" >/dev/null || die "the watch-only serve refuses the family tree"
node "$TMP/drive.js" "$CHROME" "${CDP3:-9343}" "$S2" "$OUT" "$TMP" 1280 800 watch || die "the watch-only leg failed"
kill "$SERVE" 2>/dev/null; SERVE=; kill "$SERVE2" 2>/dev/null; SERVE2=
echo "PASS: family tree at 1280x800 and 390x844, and on a watch-only server"

#!/bin/sh
# checks/families-phone-panel-height.sh — fault 15, at 390x844 on a
# seed-1 day-100 save: opening Families from the family-name button
# in a selected villager's panel must give the same usable list and
# tree height as opening it from the header, and scrolling the list
# to the bottom must stay at the bottom (the poll redraw must not
# snap it back to the highlighted family).
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8973}; S="http://localhost:$PORT"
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
  // The Families panel is a <wa-drawer> now: its host rect is not the
  // panel, so measure the dialog and scroll the panel inside it.
  const heights = () => run(`(() => {
    const fam = document.getElementById('families');
    const panel = document.getElementById('familiesPanel');
    const sc = document.getElementById('familyTreeScroll');
    return { famH: fam.shadowRoot.querySelector('dialog').getBoundingClientRect().height, famClient: panel.clientHeight,
      treeH: !document.getElementById('familyTree').hidden ? sc.getBoundingClientRect().height : 0,
      treeClient: !document.getElementById('familyTree').hidden ? sc.clientHeight : 0 };
  })()`);
  await send('Runtime.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: +width, height: +height, deviceScaleFactor: 1, mobile: +width < 500 });
  await send('Page.navigate', { url });
  await until(`!!state && !!document.querySelector('canvas') && !!document.getElementById('familiesBtn')`, 'the page');
  await sleep(500);
  // From the header, with no villager selected.
  await click(`document.getElementById('familiesBtn')`, 'the Families button');
  await until(`!document.getElementById('families').hidden && document.querySelectorAll('#familiesList li.alive').length > 0`, 'the families list from the header');
  const fromHeader = await heights();
  console.log('header: ' + JSON.stringify(fromHeader));
  await click(`document.querySelector('#familiesList li.alive .family-row')`, 'the biggest family from the header');
  await until(`!document.getElementById('familyTree').hidden && document.querySelectorAll('#familyTreeInner .tree-node').length > 0`, 'the tree from the header');
  const headerTree = await heights();
  console.log('header tree: ' + JSON.stringify(headerTree));
  await run(`document.dispatchEvent(new KeyboardEvent('keydown', {key:'Escape'}))`); await sleep(300);
  await run(`document.dispatchEvent(new KeyboardEvent('keydown', {key:'Escape'}))`); await sleep(300);
  need(await run(`document.getElementById('families').hidden`), 'Escape did not close the list from the header');
  // Select a villager first, then open Families from its panel.
  await click(`document.getElementById('listTab')`, 'the villagers tab');
  await until(`document.querySelector('#villager-list .villager-row')`, 'villager rows');
  await click(`document.querySelector('#villager-list .villager-row')`, 'the first villager row');
  await until(`!!document.querySelector('#sel .family-name')`, 'the family-name button in the panel');
  await click(`document.querySelector('#sel .family-name')`, 'the family-name button');
  await until(`!document.getElementById('families').hidden && !!document.querySelector('#familiesList .here')`, 'the families list from the panel');
  const fromPanel = await heights();
  console.log('panel: ' + JSON.stringify(fromPanel));
  need(Math.abs(fromPanel.famH - fromHeader.famH) <= 2,
    `the Families section is ${fromPanel.famH}px high from the panel but ${fromHeader.famH}px from the header at ${width}x${height}`);
  // Scrolling the list to the bottom must stay there through a poll.
  const scroll = await run(`(() => {
    const f = document.getElementById('familiesPanel');
    f.scrollTop = f.scrollHeight;
    return f.scrollTop;
  })()`);
  await sleep(1500);
  const stayed = await run(`(() => {
    const f = document.getElementById('familiesPanel');
    const last = [...document.querySelectorAll('#familiesList li')].pop().getBoundingClientRect();
    const fr = f.getBoundingClientRect();
    return { top: f.scrollTop, max: f.scrollHeight - f.clientHeight, lastTop: last.top, lastBottom: last.bottom, famTop: fr.top, famBottom: fr.bottom };
    // fr is the panel inside the drawer; the drawer dialog is the
    // visible box, but the panel fills it, so the same bounds hold.
  })()`);
  console.log('panel scroll: set ' + scroll + ' -> ' + JSON.stringify(stayed));
  need(stayed.top >= stayed.max - 2, `scrolling the Families list to the bottom snapped back to ${stayed.top} (max ${stayed.max})`);
  need(stayed.lastBottom <= stayed.famBottom + 1 && stayed.lastTop >= stayed.famTop - 1,
    `the last family row is at ${stayed.lastTop}..${stayed.lastBottom} in a Families box at ${stayed.famTop}..${stayed.famBottom} after scrolling to the bottom`);
  // Choosing a family from the panel gives the same tree height.
  await click(`document.querySelector('#familiesList li.alive .family-row')`, 'the biggest family from the panel');
  await until(`!document.getElementById('familyTree').hidden && document.querySelectorAll('#familyTreeInner .tree-node').length > 0`, 'the tree from the panel');
  const panelTree = await heights();
  console.log('panel tree: ' + JSON.stringify(panelTree));
  need(Math.abs(panelTree.treeH - headerTree.treeH) <= 2,
    `the tree box is ${panelTree.treeH}px high from the panel but ${headerTree.treeH}px from the header at ${width}x${height}`);
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': the same Families list and tree height from the header and from the panel at ' + width + 'x' + height);
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9371}" "$S" "$TMP" 390 844 phone || die "the phone leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: families-phone-panel-height (list and tree height the same from the header and from the panel, and the list stays scrolled to the bottom)"

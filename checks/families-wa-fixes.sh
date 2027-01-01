#!/bin/sh
# checks/families-wa-fixes.sh — the eight faults found after part 2 of
# the panels goal, each legged here so it fails until its fault is
# fixed. Seed 1, 57600 ticks (--llm stub), served paused, in a real
# headless browser at 1280x800 and 390x844:
#   1. Escape in a tree goes back to the list and focuses the family
#      row (focus on the back button and on a person), closing only
#      on a second Escape.
#   2/8. The side panel does not cover or dim the header: every header
#      button answers elementFromPoint and a real click on Pause
#      toggles it.
#   3. The heading count matches /api/families for the day-400
#      village, and TRY-IT says the same numbers.
#   4/6. The close button and the "All families" button are dark with
#      light text, not near-white boxes.
#   5. A tree node's name, "died"/"alive" and "child of …" sit on
#      separate lines.
#   7. The dashed lines between couples are drawn below the person
#      boxes, not hidden behind them.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8977}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
# The short-lived day-400 village: life_days 120, child_days 12,
# spread_day 0 and own_plans 0 (own_plans alone gives 10/10, the
# life pins alone 8/12 — all four give 7 alive / 13 died out).
printf '{"rules":[{"name":"life_days","value":120},{"name":"child_days","value":12},{"name":"spread_day","value":0},{"name":"own_plans","value":0}]}\n' > "$TMP/day400-families.json"
"$TMP/oe" run --seed 1 --ticks 57600 --llm stub --rules "$TMP/day400-families.json" --save "$TMP/day400.json" >/dev/null 2>&1 || die "the day-400 village could not be played"
"$TMP/oe" serve --load "$TMP/day400.json" --port "$PORT" --llm stub >"$TMP/log" 2>&1 & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
curl -sf -X POST "$S/api/pause" >/dev/null || die "the server would not pause"
# Fault 3, server side: the day-400 village has 7 alive and 13 died
# out families (20 in all), and the heading must say exactly that.
COUNTS=$(curl -sf "$S/api/families" | python3 -c "import json,sys; d=json.load(sys.stdin); print(len(d['families']), sum(1 for f in d['families'] if not f['died_out']), sum(1 for f in d['families'] if f['died_out']))") || die "no /api/families"
[ "$COUNTS" = "20 7 13" ] || die "the day-400 families are not 20 total / 7 alive / 13 died out: $COUNTS"
grep -q '7 alive · 13 died out' TRY-IT.md || die "TRY-IT does not say the day-400 village shows '7 alive · 13 died out'"
grep -q '9 alive · 11 died out' TRY-IT.md && die "TRY-IT still says '9 alive · 11 died out' for the day-400 village"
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
  };
  const send = (method, params = {}) => new Promise(r => { wait.set(++n, r); ws.send(JSON.stringify({ id: n, method, params })); });
  const run = async code => { const r = await send('Runtime.evaluate', { expression: code, returnByValue: true, awaitPromise: true }); need(!r.exceptionDetails, code + ': ' + r.exceptionDetails?.exception?.description); return r.result.value; };
  const until = async (code, what) => { for (let t = 0; t < 80; t++) { if (await run(code).catch(() => false)) return; await sleep(150); } throw new Error('never: ' + what); };
  const click = async (find, what) => {
    const at = await run(`(() => { const e = ${find}; if (!e) return null; e.scrollIntoView({block:'nearest'}); const r = e.getBoundingClientRect(), x = r.x+r.width/2, y = r.y+r.height/2;
      const hit = document.elementFromPoint(x, y); let root = hit; while (root && root.getRootNode && root.getRootNode() !== root && root.getRootNode().host) root = root.getRootNode().host;
      return (e.contains(hit) || e === hit || e === root || (e.shadowRoot && e.shadowRoot.contains(hit))) ? [x, y] : null })()`);
    need(at, what + ' cannot be clicked');
    for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: at[0], y: at[1], button: 'left', clickCount: 1 });
    await sleep(300);
  };
  const key = async (name2, code2, vk) => { await send('Input.dispatchKeyEvent', { type: 'keyDown', key: name2, code: code2, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk }); await send('Input.dispatchKeyEvent', { type: 'keyUp', key: name2, code: code2, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk }); await sleep(450); };
  await send('Runtime.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: +width, height: +height, deviceScaleFactor: 1, mobile: +width < 500 });
  await send('Page.navigate', { url });
  await until(`!!state && !!document.querySelector('canvas') && !!document.getElementById('familiesBtn') && !!customElements.get('wa-drawer')`, 'the page');
  await sleep(400);
  await click(`document.getElementById('familiesBtn')`, 'the Families button');
  await until(`!document.getElementById('families').hidden && document.querySelectorAll('#familiesList .family-row').length > 0`, 'the families list');
  // Fault 3, page side: the heading says what /api/families says.
  const heading = await run(`(async () => { const d = await (await fetch('/api/families')).json(); const alive = d.families.filter(f => !f.died_out).length;
    return { shown: document.getElementById('familiesHeadingCount').textContent, want: alive + ' alive · ' + (d.families.length - alive) + ' died out' }; })()`);
  need(heading.shown === heading.want, 'the heading shows "' + heading.shown + '", /api/families says "' + heading.want + '"');
  // Faults 4 and 6: the close button (and, below, the back button) is
  // dark with light text.
  const darkButton = async (id) => await run(`(()=>{ const inner = document.getElementById('${id}').shadowRoot.querySelector('button'); const cs = getComputedStyle(inner);
    const rgb = s => s.match(/\\d+/g).map(Number); const bg = rgb(cs.backgroundColor), fg = rgb(cs.color);
    return { bg, fg, dark: bg.every(v => v < 130), light: fg.reduce((a, v) => a + v, 0) / fg.length > 140 }; })()`);
  const closeStyle = await darkButton('familiesClose');
  need(closeStyle.dark && closeStyle.light, 'the close button is not dark with light text: bg ' + closeStyle.bg + ' fg ' + closeStyle.fg);
  if (+width >= 700) {
    // Faults 2 and 8: the header is not covered or dimmed by the panel.
    const hits = await run(`(()=>{ const out = {}; for (const id of ['pause', 'inspect', 'adminToggle', 'discoveriesBtn', 'familiesBtn']) {
      const e = document.getElementById(id); const r = e.getBoundingClientRect();
      const hit = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2);
      if (!hit || e.contains(hit) || hit === e) { out[id] = id; continue; }
      let h = hit; while (h && h.getRootNode && h.getRootNode() !== h && h.getRootNode().host) h = h.getRootNode().host;
      out[id] = h.id || h.tagName; } return out; })()`);
    for (const id of ['pause', 'inspect', 'adminToggle', 'discoveriesBtn', 'familiesBtn'])
      need(hits[id] === id, 'the header button ' + id + ' is covered by the panel: elementFromPoint hits ' + hits[id]);
    const before = await run(`document.getElementById('pause').textContent.trim()`);
    const pc = await run(`(()=>{ const r = document.getElementById('pause').getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2]; })()`);
    for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: pc[0], y: pc[1], button: 'left', clickCount: 1 });
    await sleep(400);
    const after = await run(`document.getElementById('pause').textContent.trim()`);
    need(after !== before, 'clicking Pause with Families open did not toggle it (still "' + after + '")');
    need(!await run(`document.getElementById('families').hidden`), 'clicking Pause closed the Families panel');
    await run(`fetch('/api/pause', { method: 'POST' })`);
  }
  // Open the biggest family's tree.
  const treeId = await run(`document.querySelector('#familiesList li.alive .family-row').id.replace('family-row-', '')`);
  await click(`document.querySelector('#familiesList li.alive .family-row')`, 'the biggest family');
  await until(`!document.getElementById('familyTree').hidden && document.querySelectorAll('#familyTreeInner .tree-node').length > 0`, 'the family tree');
  await sleep(350);
  const backStyle = await darkButton('familyTreeBack');
  need(backStyle.dark && backStyle.light, 'the "All families" button is not dark with light text: bg ' + backStyle.bg + ' fg ' + backStyle.fg);
  // Fault 5: the lines of a tree node's box sit on separate rows.
  const nodeLines = await run(`(()=>{ const bad = []; for (const nd of document.querySelectorAll('#familyTreeInner .tree-node')) {
    const parts = [...nd.querySelectorAll('.who, .when, .parents')].map(s => { const r = s.getBoundingClientRect(); return { cls: s.className, top: r.top, bottom: r.bottom }; });
    for (let i = 0; i + 1 < parts.length; i++) if (parts[i + 1].top < parts[i].bottom - 1) bad.push(nd.id + ': ' + parts[i].cls + ' and ' + parts[i + 1].cls + ' run together'); }
    return bad; })()`);
  need(nodeLines.length === 0, 'tree node text runs together: ' + nodeLines.slice(0, 3).join('; '));
  // Fault 7: every couple line sits below both of its boxes.
  const partner = await run(`(()=>{ const inner = document.getElementById('familyTreeInner'); const base = inner.getBoundingClientRect();
    const nodes = []; for (const nd of document.querySelectorAll('#familyTreeInner .tree-node')) { const r = nd.getBoundingClientRect(); nodes.push({ id: nd.id, cx: r.left - base.left + r.width / 2, bottom: r.bottom - base.top }); }
    const bad = []; const paths = [...document.querySelectorAll('#familyTreeInner svg.links path.partner')];
    for (const p of paths) { const nums = (p.getAttribute('d').match(/-?\\d+(?:\\.\\d+)?/g) || []).map(Number); if (nums.length < 4) continue;
      const [x1, y, x2] = [nums[0], nums[1], nums[2]];
      const a = nodes.find(nd => Math.abs(nd.cx - x1) <= 2), b = nodes.find(nd => Math.abs(nd.cx - x2) <= 2);
      if (!a || !b) { bad.push('couple line endpoints not found: ' + p.getAttribute('d')); continue; }
      if (!(y > Math.max(a.bottom, b.bottom) + 2)) bad.push('couple line ' + a.id + '-' + b.id + ' at y=' + y.toFixed(1) + ' is not below the boxes (bottoms ' + Math.round(a.bottom) + ', ' + Math.round(b.bottom) + ')'); }
    return { count: paths.length, bad }; })()`);
  need(partner.count > 0, 'the tree has no couple lines at all');
  need(partner.bad.length === 0, 'couple lines hidden behind the boxes: ' + partner.bad.slice(0, 3).join('; '));
  // Fault 1, first form: focus on the back button, press Escape.
  await run(`document.getElementById('familyTreeBack').focus()`);
  await key('Escape', 'Escape', 27);
  need(await run(`!document.getElementById('families').hidden && document.getElementById('familyTree').hidden && !document.getElementById('familiesList').hidden`),
    'Escape on the back button closed the panel instead of going back to the list');
  need(await run(`document.activeElement.id === 'family-row-${treeId}'`), 'Escape on the back button did not focus the family row: ' + await run(`document.activeElement.id`));
  // Fault 1, second form: reopen the tree, focus a person, Escape.
  await click(`document.getElementById('family-row-${treeId}')`, 'the family row again');
  await until(`!document.getElementById('familyTree').hidden && document.querySelectorAll('#familyTreeInner .tree-node').length > 0`, 'the family tree again');
  await sleep(250);
  await run(`document.querySelector('#familyTreeInner .tree-node').focus()`);
  await key('Escape', 'Escape', 27);
  need(await run(`!document.getElementById('families').hidden && document.getElementById('familyTree').hidden && !document.getElementById('familiesList').hidden`),
    'Escape on a person closed the panel instead of going back to the list');
  need(await run(`document.activeElement.id === 'family-row-${treeId}'`), 'Escape on a person did not focus the family row: ' + await run(`document.activeElement.id`));
  // The second Escape closes, and focus returns to the Families button.
  await key('Escape', 'Escape', 27);
  await until(`document.getElementById('families').hidden`, 'the second Escape closed the panel');
  need(await run(`document.activeElement.id === 'familiesBtn'`), 'the second Escape did not return focus to the Families button: ' + await run(`document.activeElement.id`));
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': heading, header, close/back colours, node lines, couple lines and Escape steps at ' + width + 'x' + height);
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9381}" "$S" "$TMP" 1280 800 desktop || die "the desktop leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9382}" "$S" "$TMP" 390 844 phone || die "the phone leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: families-wa-fixes (all eight faults)"

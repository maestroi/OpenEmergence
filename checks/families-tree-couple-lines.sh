#!/bin/sh
# checks/families-tree-couple-lines.sh — fault 16, the Keld tree on a
# seed-1 day-400 save at 1280x800 and 390x844: every child hangs from
# the line of its own couple. Paths for different parent sets must
# never run on one shared horizontal line — the lines down from
# Kiran, Juno and Ada joining above Generation 2 made Bluse look
# like Juno and Ada's child as much as Kiran's. Every expected
# parent-to-child path must still be there, so the check cannot
# pass on a tree with no lines at all.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8975}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
"$TMP/oe" run --seed 1 --ticks 57600 --llm stub --rules checks/before-land.json --save "$TMP/day400.json" >/dev/null 2>&1 || die "the day-400 village could not be played"
"$TMP/oe" serve --load "$TMP/day400.json" --port "$PORT" --llm stub >"$TMP/log" 2>&1 & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
curl -sf -X POST "$S/api/pause" >/dev/null || die "the server would not pause"
KELD=$(curl -sf "$S/api/families" | jq -r '.families[] | select(.name == "Keld") | .id') || die "no Keld family"
[ -n "$KELD" ] || die "no Keld family in /api/families"
cat > "$TMP/drive.js" <<'JS'
const { spawn } = require('child_process');
const [chrome, port, url, out, tmp, width, height, name, familyId] = process.argv.slice(2);
const ch = spawn(chrome, ['--no-sandbox', '--remote-debugging-port=' + port, '--user-data-dir=' + tmp + '/profile-' + name, 'about:blank'], { stdio: 'ignore' });
const sleep = ms => new Promise(r => setTimeout(r, ms));
const need = (ok, what) => { if (!ok) throw new Error(what); };
(async () => {
  let page;
  for (let t = 0; t < 50 && !page; t++) { await sleep(200); page = await fetch(`http://127.0.0.1:${port}/json`).then(r => r.json()).then(l => l.find(p => p.type === 'page')).catch(() => null); }
  need(page, 'no chrome page');
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise(r => { ws.onopen = r; });
  let n = 0; const wait = new Map(), errors = [];
  ws.onmessage = e => { const m = JSON.parse(e.data); if (wait.has(m.id)) { wait.get(m.id)(m.result); wait.delete(m.id); } if (m.method === 'Runtime.exceptionThrown') errors.push(m.params.exceptionDetails.exception?.description || m.params.exceptionDetails.text); if (m.method === 'Runtime.consoleAPICalled' && m.params.type === 'error') errors.push(m.params.args.map(a => a.value).join(' ')); };
  const send = (method, params = {}) => new Promise(r => { wait.set(++n, r); ws.send(JSON.stringify({ id: n, method, params })); });
  const run = async code => { const r = await send('Runtime.evaluate', { expression: code, returnByValue: true, awaitPromise: true }); need(!r.exceptionDetails, code + ': ' + r.exceptionDetails?.exception?.description); return r.result.value; };
  const until = async (code, what) => { for (let t = 0; t < 100; t++) { if (await run(code).catch(() => false)) return; await sleep(150); } throw new Error('never: ' + what); };
  const click = async (find, what) => {
    const at = await run(`(() => { const e = ${find}; if (!e) return null; e.scrollIntoView({block:'nearest'}); const r = e.getBoundingClientRect(), x = r.x+r.width/2, y = r.y+r.height/2; const hit = document.elementFromPoint(x, y); let root = hit; while (root && root.getRootNode && root.getRootNode() !== root && root.getRootNode().host) root = root.getRootNode().host;
      return (e.contains(hit) || e === hit || e === root || (e.shadowRoot && e.shadowRoot.contains(hit))) ? [x, y] : null })()`);
    need(at, what + ' cannot be clicked');
    for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: at[0], y: at[1], button: 'left', clickCount: 1 });
    await sleep(300);
  };
  await send('Runtime.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: +width, height: +height, deviceScaleFactor: 1, mobile: +width < 500 });
  await send('Page.navigate', { url });
  await until(`!!state && !!document.querySelector('canvas') && !!document.getElementById('familiesBtn')`, 'the page');
  await sleep(500);
  await click(`document.getElementById('familiesBtn')`, 'the Families button');
  await until(`!document.getElementById('families').hidden && document.querySelectorAll('#familiesList li.alive').length > 0`, 'the families list');
  await click(`document.getElementById('family-row-${familyId}')`, 'the Keld family');
  await until(`!document.getElementById('familyTree').hidden && document.querySelectorAll('#familyTreeInner .tree-node').length === 13`, 'the Keld tree');
  await until(`document.querySelectorAll('#familyTreeInner svg.links path').length > 0`, 'the tree links');
  await sleep(300);
  const report = await run(`(() => {
    const sc = document.getElementById('familyTreeScroll');
    sc.scrollTop = 0; sc.scrollLeft = 0;
    const inner = document.getElementById('familyTreeInner');
    const base = inner.getBoundingClientRect();
    const rel = el => { const r = el.getBoundingClientRect(); return { left: r.left - base.left, top: r.top - base.top, right: r.right - base.left, bottom: r.bottom - base.top }; };
    const nodes = {};
    document.querySelectorAll('#familyTreeInner .tree-node').forEach(nd => { nodes[nd.id.slice(5)] = { name: nd.querySelector('.who').textContent, ...rel(nd) }; });
    const paths = [...document.querySelectorAll('#familyTreeInner svg.links path')].filter(p => !p.getAttribute('class')).map(p => {
      const nums = (p.getAttribute('d').match(/-?\\d+(?:\\.\\d+)?/g) || []).map(Number);
      const pts = []; for (let i = 0; i + 1 < nums.length; i += 2) pts.push([nums[i], nums[i + 1]]);
      return pts;
    });
    return { nodes, paths };
  })()`);
  const data = await run(`fetch('/api/family-tree?family=${familyId}').then(r => r.json())`);
  const byId = new Map();
  data.generations.forEach(row => row.forEach(p => byId.set(p.id, p)));
  const near = (a, b) => Math.abs(a - b) <= 2;
  // Every parent-to-child path in the tree, keyed by the child's parent
  // set (the couple, or the single parent in the tree).
  const segs = []; // {y, lo, hi, key, label}
  let found = 0;
  const expected = [];
  data.generations.forEach(row => row.forEach(p => (p.parents || []).forEach(pid => { if (byId.has(pid)) expected.push([pid, p.id]); })));
  for (const [pid, cid] of expected) {
    const parent = report.nodes[pid], child = report.nodes[cid];
    need(parent && child, name + ': ' + byId.get(pid).name + ' or ' + byId.get(cid).name + ' is not in the tree');
    const want = report.paths.find(pts => pts.length >= 2 &&
      near(pts[0][0], (parent.left + parent.right) / 2) && near(pts[0][1], parent.bottom) &&
      near(pts[pts.length - 1][0], (child.left + child.right) / 2) && near(pts[pts.length - 1][1], child.top));
    if (!want) continue;
    found++;
    const key = [...(byId.get(cid).parents || [])].sort((a, b) => a - b).join('+');
    const label = byId.get(pid).name + ' -> ' + byId.get(cid).name + ' (parents ' + key + ')';
    for (let i = 0; i + 1 < want.length; i++) {
      const [x1, y1] = want[i], [x2, y2] = want[i + 1];
      if (Math.abs(y1 - y2) <= 0.01 && x1 !== x2) segs.push({ y: y1, lo: Math.min(x1, x2), hi: Math.max(x1, x2), key, label });
    }
  }
  need(found === expected.length, name + ': only ' + found + ' of ' + expected.length + ' parent-to-child lines are drawn');
  const shared = [];
  for (let i = 0; i < segs.length; i++) for (let j = i + 1; j < segs.length; j++) {
    const a = segs[i], b = segs[j];
    if (a.key === b.key || Math.abs(a.y - b.y) > 1.5) continue;
    if (Math.max(a.lo, b.lo) <= Math.min(a.hi, b.hi) + 2) shared.push(a.label + ' and ' + b.label + ' share one horizontal line at y=' + a.y.toFixed(1));
  }
  need(shared.length === 0, name + ': different couples hang from one shared line: ' + [...new Set(shared)].join('; '));
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': ' + found + ' parent-to-child lines, each couple on a line of its own, at ' + width + 'x' + height);
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9375}" "$S" "$OUT" "$TMP" 1280 800 desktop "$KELD" || die "the desktop leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9376}" "$S" "$OUT" "$TMP" 390 844 phone "$KELD" || die "the phone leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: families-tree-couple-lines (each couple's children hang from a line of their own)"

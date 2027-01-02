#!/bin/sh
# checks/families-tree-lines.sh — fault 16, the biggest tree on a
# seed-1 day-400 save at 1280x800 and 390x844: every parent has a
# line to every child in the tree, and no parent-to-child segment
# crosses a "GENERATION" heading or a person box other than its
# two ends — so a child is joined to its parents by an unbroken
# line that stays clear of the headings.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8974}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
"$TMP/oe" run --seed 1 --ticks 57600 --llm stub --rules checks/short-lives.json --save "$TMP/day400.json" >/dev/null 2>&1 || die "the day-400 village could not be played"
"$TMP/oe" serve --load "$TMP/day400.json" --port "$PORT" --llm stub >"$TMP/log" 2>&1 & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
curl -sf -X POST "$S/api/pause" >/dev/null || die "the server would not pause"
FACTS=$(node checks/tree-facts.mjs "$S") || die "no family to look at"; export FACTS
FAMILY=$(echo "$FACTS" | jq .big.id)
cat > "$TMP/drive.js" <<'JS'
const { spawn } = require('child_process');
const [chrome, port, url, tmp, width, height, name, familyId] = process.argv.slice(2);
const F = JSON.parse(process.env.FACTS);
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
  await send('Runtime.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: +width, height: +height, deviceScaleFactor: 1, mobile: +width < 500 });
  await send('Page.navigate', { url });
  await until(`!!state && !!document.querySelector('canvas') && !!document.getElementById('familiesBtn')`, 'the page');
  await sleep(500);
  await click(`document.getElementById('familiesBtn')`, 'the Families button');
  await until(`!document.getElementById('families').hidden && document.querySelectorAll('#familiesList li.alive').length > 0`, 'the families list');
  await click(`document.getElementById('family-row-${familyId}')`, 'the biggest family');
  await until(`!document.getElementById('familyTree').hidden && document.querySelectorAll('#familyTreeInner .tree-node').length === ${F.big.people}`, 'the biggest tree');
  await until(`document.querySelectorAll('#familyTreeInner svg.links path').length > 0`, 'the tree links');
  await sleep(300);
  const report = await run(`(() => {
    const sc = document.getElementById('familyTreeScroll');
    sc.scrollTop = 0; sc.scrollLeft = 0;
    const inner = document.getElementById('familyTreeInner');
    const base = inner.getBoundingClientRect();
    const rel = el => { const r = el.getBoundingClientRect(); return { left: r.left - base.left, top: r.top - base.top, right: r.right - base.left, bottom: r.bottom - base.top }; };
    const labels = [...document.querySelectorAll('#familyTreeInner .gen-label')].map(el => ({ text: el.textContent, ...rel(el) }));
    const nodes = {};
    document.querySelectorAll('#familyTreeInner .tree-node').forEach(nd => { nodes[nd.id.slice(5)] = { name: nd.querySelector('.who').textContent, ...rel(nd) }; });
    const paths = [...document.querySelectorAll('#familyTreeInner svg.links path')].filter(p => !p.getAttribute('class')).map(p => {
      const nums = (p.getAttribute('d').match(/-?\\d+(?:\\.\\d+)?/g) || []).map(Number);
      const pts = []; for (let i = 0; i + 1 < nums.length; i += 2) pts.push([nums[i], nums[i + 1]]);
      return pts;
    });
    return { labels, nodes, paths };
  })()`);
  const data = await run(`fetch('/api/family-tree?family=${familyId}').then(r => r.json())`);
  const byId = new Map();
  data.generations.forEach(row => row.forEach(p => byId.set(p.id, p)));
  const expected = [];
  data.generations.forEach(row => row.forEach(p => (p.parents || []).forEach(pid => { if (byId.has(pid)) expected.push([pid, p.id]); })));
  const near = (a, b) => Math.abs(a - b) <= 2;
  const hitsRect = (pt1, pt2, r, pad) => {
    const [x1, y1] = pt1, [x2, y2] = pt2;
    if (x1 === x2 && x1 > r.left - pad && x1 < r.right + pad && Math.max(y1, y2) > r.top - pad && Math.min(y1, y2) < r.bottom + pad) return true;
    if (y1 === y2 && y1 > r.top - pad && y1 < r.bottom + pad && Math.max(x1, x2) > r.left - pad && Math.min(x1, x2) < r.right + pad) return true;
    return false;
  };
  const missing = [], throughHeadings = [], throughBoxes = [];
  for (const [pid, cid] of expected) {
    const parent = report.nodes[pid], child = report.nodes[cid];
    need(parent && child, name + ': ' + byId.get(pid).name + ' or ' + byId.get(cid).name + ' is not in the tree');
    const want = report.paths.find(pts => pts.length >= 2 &&
      near(pts[0][0], (parent.left + parent.right) / 2) && near(pts[0][1], parent.bottom) &&
      near(pts[pts.length - 1][0], (child.left + child.right) / 2) && near(pts[pts.length - 1][1], child.top));
    if (!want) { missing.push(byId.get(pid).name + ' -> ' + byId.get(cid).name); continue; }
    for (let i = 0; i + 1 < want.length; i++) {
      for (const lab of report.labels)
        if (hitsRect(want[i], want[i + 1], lab, 2)) throughHeadings.push(byId.get(pid).name + ' -> ' + byId.get(cid).name + ' through ' + lab.text);
      for (const [id, nd] of Object.entries(report.nodes))
        if (+id !== pid && +id !== cid && hitsRect(want[i], want[i + 1], nd, 1)) throughBoxes.push(byId.get(pid).name + ' -> ' + byId.get(cid).name + ' through ' + nd.name);
    }
  }
  need(missing.length === 0, name + ': no line from parent to child: ' + missing.join(', '));
  need(throughHeadings.length === 0, name + ': a parent-to-child line crosses a generation heading: ' + [...new Set(throughHeadings)].join(', '));
  need(throughBoxes.length === 0, name + ': a parent-to-child line crosses a person box: ' + [...new Set(throughBoxes)].join(', '));
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': ' + expected.length + ' parent-to-child lines, none crossing a heading or a person box, at ' + width + 'x' + height);
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9373}" "$S" "$TMP" 1280 800 desktop "$FAMILY" || die "the desktop leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9374}" "$S" "$TMP" 390 844 phone "$FAMILY" || die "the phone leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: families-tree-lines (every child joined to its parents by a line clear of the headings)"

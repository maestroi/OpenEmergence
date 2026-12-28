#!/bin/sh
# checks/families-tree-look.sh — the family tree looks right as a
# person sees it (seed 1, day 400, the Neryn family, 43 people, 10
# generations), at 1280x800 and 390x844:
#   * every person is reachable inside the tree's own scrolling box,
#     and the box itself stays inside the window;
#   * every line of a person's box — name, alive/died, "child of …" —
#     stays inside the box;
#   * the dashed couple lines do not run through a name;
#   * the parent-to-child lines stay behind the generation headings
#     (the headings are painted over the links, on an opaque band).
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8962}; S="http://localhost:$PORT"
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
NERYN=$(curl -sf "$S/api/families" | jq -r '.families[] | select(.name == "Neryn") | .id') || die "no Neryn family"
[ -n "$NERYN" ] || die "no Neryn family in /api/families"
cat > "$TMP/drive.js" <<'JS'
const { spawn } = require('child_process');
const [chrome, port, url, tmp, width, height, name, familyId] = process.argv.slice(2);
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
  await click(`document.getElementById('family-row-${familyId}')`, 'the Neryn family');
  await until(`!document.getElementById('familyTree').hidden && document.querySelectorAll('#familyTreeInner .tree-node').length === 43`, 'the Neryn tree');
  await sleep(300);
  const look = await run(`(() => {
    const rect = el => { const b = el.getBoundingClientRect(); return { top: b.top, bottom: b.bottom, left: b.left, right: b.right }; };
    const sc = document.getElementById('familyTreeScroll'), inner = document.getElementById('familyTreeInner');
    const nodes = [...document.querySelectorAll('#familyTreeInner .tree-node')];
    // Every line of a person's box stays inside the box.
    const spilling = [];
    for (const nd of nodes) {
      const nb = rect(nd);
      for (const sel of ['.who', '.when', '.parents']) {
        const el = nd.querySelector(sel); if (!el) continue;
        const eb = rect(el);
        if (eb.top < nb.top - 0.5 || eb.bottom > nb.bottom + 0.5) spilling.push(nd.querySelector('.who').textContent + ' ' + sel);
      }
    }
    // The couple lines do not run through a name: a partner line's y
    // must not lie inside any .who rect whose x-range it crosses.
    const innerRect = rect(inner);
    const throughNames = [];
    for (const p of document.querySelectorAll('#familyTreeInner svg.links path.partner')) {
      const m = /M ([\\d.\\-]+) ([\\d.\\-]+) L ([\\d.\\-]+) ([\\d.\\-]+)/.exec(p.getAttribute('d'));
      if (!m) continue;
      const x1 = +m[1], x2 = +m[3], y = +m[2];
      for (const nd of nodes) {
        const who = nd.querySelector('.who'); if (!who) continue;
        const wb = rect(who);
        const yIn = y - innerRect.top + sc.scrollTop > wb.top - innerRect.top + sc.scrollTop && y - innerRect.top + sc.scrollTop < wb.bottom - innerRect.top + sc.scrollTop;
        const xIn = Math.max(x1, x2) > wb.left - innerRect.left + sc.scrollLeft && Math.min(x1, x2) < wb.right - innerRect.left + sc.scrollLeft;
        if (yIn && xIn) throughNames.push(who.textContent);
      }
    }
    // The headings are clear of the lines: the generations are painted
    // over the link layer, and each heading has an opaque band.
    const svg = document.querySelector('#familyTreeInner svg.links');
    const gen = document.querySelector('#familyTreeInner .gen');
    const label = document.querySelector('#familyTreeInner .gen-label');
    const cs = el => getComputedStyle(el);
    return { spilling, throughNames,
      box: rect(sc), fam: rect(document.getElementById('families')), winH: innerHeight, winW: innerWidth,
      svgZ: svg ? cs(svg).zIndex : null, genZ: gen ? cs(gen).zIndex : null,
      labelBg: label ? cs(label).backgroundColor : null, scrollBg: cs(sc).backgroundColor };
  })()`);
  need(look.spilling.length === 0, name + ': text sticks out of a person box: ' + look.spilling.join(', '));
  need(look.throughNames.length === 0, name + ': a couple line runs through: ' + look.throughNames.join(', '));
  need(look.box.top >= -1 && look.box.bottom <= look.winH + 1, name + ': the tree box runs from ' + look.box.top + ' to ' + look.box.bottom + ' in a ' + look.winH + 'px window');
  need(look.fam.bottom <= look.winH + 1, name + ': the families box runs to ' + look.fam.bottom + ' in a ' + look.winH + 'px window');
  need(look.svgZ !== null && look.genZ !== null && +look.svgZ < +look.genZ, name + ': generation headings are not painted over the links (svg z=' + look.svgZ + ', gen z=' + look.genZ + ')');
  need(look.labelBg && look.labelBg !== 'rgba(0, 0, 0, 0)' && look.labelBg === look.scrollBg, name + ': a generation heading has no opaque band (label ' + look.labelBg + ', scroll ' + look.scrollBg + ')');
  // Scroll the tree's own box to the very end: the last person must
  // land inside the box, inside the window.
  const end = await run(`(() => {
    const sc = document.getElementById('familyTreeScroll');
    sc.scrollTop = sc.scrollHeight; sc.scrollLeft = sc.scrollWidth;
    const nodes = [...document.querySelectorAll('#familyTreeInner .tree-node')];
    const last = nodes[nodes.length - 1].getBoundingClientRect();
    const scr = sc.getBoundingClientRect();
    return { lastTop: last.top, lastBottom: last.bottom, lastName: nodes[nodes.length - 1].querySelector('.who').textContent,
      scrTop: scr.top, scrBottom: scr.bottom, winH: innerHeight };
  })()`);
  need(end.lastBottom <= end.scrBottom + 1 && end.lastTop >= end.scrTop - 0.5, name + ': ' + end.lastName + ' is at ' + end.lastTop + '..' + end.lastBottom + ' after scrolling the tree box to the end (box ' + end.scrTop + '..' + end.scrBottom + ')');
  need(end.lastBottom <= end.winH + 1, name + ': ' + end.lastName + ' is at ' + end.lastBottom + ' in a ' + end.winH + 'px window after scrolling to the end');
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': tree text inside boxes, lines clear of names and headings, every person reachable in the box at ' + width + 'x' + height);
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9361}" "$S" "$TMP" 1280 800 desktop "$NERYN" || die "the desktop leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9362}" "$S" "$TMP" 390 844 phone "$NERYN" || die "the phone leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: families-tree-look (text inside boxes, lines clear, every person reachable at 1280x800 and 390x844)"

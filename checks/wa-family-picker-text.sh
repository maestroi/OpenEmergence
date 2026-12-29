#!/bin/sh
# checks/wa-family-picker-text.sh — fault 15, found after part 3:
# in "Choose my family" the text of the died-out families runs past
# the right edge of its button and is cut off at the edge of the
# box — "Fennel — 0 alive · 4 ever · died out, last was Otto",
# "Kellan … last was Isl", "Quade … last was E" — and on a wide
# window the box also has a sideways scrollbar. The whole text
# should fit inside its button, wrapped if needed, with no
# sideways scrolling. On a paused day-400 seed-1 village
# (--llm stub), in a real headless browser at 1280x800 and
# 390x844, opening ☆ My family must leave every pick's text
# inside its own button and the chooser without horizontal
# overflow, at every row, not only the first.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8991}; S="http://localhost:$PORT"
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
  const send = (method, params = {}) => new Promise(r => { wait.set(++n, r); ws.send(JSON.stringify({ id: n, method, params })) });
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
  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: +width, height: +height, deviceScaleFactor: 1, mobile: +width < 500 });
  await send('Page.navigate', { url });
  await until(`!!document.querySelector('canvas') && !!customElements.get('wa-button')`, 'the page with its parts');
  await click(`document.getElementById('listTab')`, 'the Villagers tab');
  await until(`document.querySelectorAll('#villager-list .villager-row').length > 0`, 'the villagers list');
  await click(`document.querySelector('#villager-list .villager-row')`, 'the first villager row');
  await until(`!!document.querySelector('#sel .family-name')`, 'the panel');
  await click(`document.getElementById('myFamily')`, 'the My family button');
  await until(`!document.getElementById('familyPicker').hidden && document.querySelectorAll('#familyPicker .family-pick wa-button').length > 0`, 'the family chooser');
  await sleep(400);
  const report = await run(`(() => {
    const picker = document.getElementById('familyPicker');
    const pickerBox = picker.getBoundingClientRect();
    const picks = [...picker.querySelectorAll('.family-pick wa-button')].map(el => {
      el.scrollIntoView({ block: 'nearest' });
      const btn = el.shadowRoot && el.shadowRoot.querySelector('.button');
      const host = el.getBoundingClientRect();
      const br = btn ? btn.getBoundingClientRect() : null;
      // A raw DOMRect does not survive returnByValue as fields, so
      // copy the numbers out like the host rect above.
      const inner = br ? { left: br.left, top: br.top, right: br.right, bottom: br.bottom, width: br.width, height: br.height } : null;
      // The pick's text is a slotted text node on the host; its
      // ranges are the ranges a person reads, wherever they wrap.
      const textNode = [...el.childNodes].find(n => n.nodeType === 3 && n.textContent.trim());
      const rects = [];
      if (textNode) {
        const range = document.createRange(); range.selectNodeContents(textNode);
        for (const r of range.getClientRects()) rects.push({ x: r.x, y: r.y, width: r.width, height: r.height, left: r.left, top: r.top, right: r.right, bottom: r.bottom });
      }
      return { id: el.id, text: el.textContent.trim(), host: { left: host.left, top: host.top, right: host.right, bottom: host.bottom, width: host.width, height: host.height },
        inner, rects, whiteSpace: btn ? getComputedStyle(btn).whiteSpace : null };
    });
    return { picker: { scrollWidth: picker.scrollWidth, clientWidth: picker.clientWidth, left: pickerBox.left, right: pickerBox.right, width: pickerBox.width }, picks };
  })()`);
  fs.writeFileSync(out + '/wa-family-picker-text.' + name + '.json', JSON.stringify(report, null, 2));
  need(report.picks.length > 1, 'the chooser has too few picks to measure: ' + report.picks.length);
  need(report.picker.scrollWidth <= report.picker.clientWidth + 1,
    'the chooser scrolls sideways: scrollWidth ' + report.picker.scrollWidth + ' > clientWidth ' + report.picker.clientWidth + ' (picker ' + report.picker.width + 'px)');
  const bad = [];
  for (const p of report.picks) {
    if (!p.inner) { bad.push(p.id + ' has no inner button'); continue; }
    if (p.host.left < report.picker.left - 1 || p.host.right > report.picker.right + 1)
      bad.push(p.id + ' host runs past the chooser box: host ' + p.host.left + '..' + p.host.right + ', box ' + report.picker.left + '..' + report.picker.right + ' ("' + p.text + '")');
    if (p.inner.left < p.host.left - 1 || p.inner.right > p.host.right + 1 || p.inner.left < report.picker.left - 1 || p.inner.right > report.picker.right + 1)
      bad.push(p.id + ' inner button runs past its host: inner ' + p.inner.left + '..' + p.inner.right + ', host ' + p.host.left + '..' + p.host.right + ' ("' + p.text + '")');
    for (const r of p.rects) {
      if (r.left < p.inner.left - 1 || r.right > p.inner.right + 1 || r.top < p.inner.top - 1 || r.bottom > p.inner.bottom + 1)
        bad.push(p.id + ' text runs past its button: text ' + r.left + '..' + r.right + ' x ' + r.top + '..' + r.bottom + ', button ' + p.inner.left + '..' + p.inner.right + ' x ' + p.inner.top + '..' + p.inner.bottom + ' ("' + p.text + '")');
    }
    if (!p.rects.length) bad.push(p.id + ' has no measurable text rects');
  }
  need(bad.length === 0, bad.join(' | '));
  need(!errors.length, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': all ' + report.picks.length + ' picks fit inside their buttons, no sideways scroll at ' + width + 'x' + height);
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9491}" "$S" "$OUT" "$TMP" 1280 800 desktop || die "the desktop leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9492}" "$S" "$OUT" "$TMP" 390 844 phone || die "the phone leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: wa-family-picker-text (fault 15 at 1280x800 and 390x844)"

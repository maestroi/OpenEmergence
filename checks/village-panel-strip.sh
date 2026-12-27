#!/bin/sh
# checks/village-panel-strip.sh — the status strip under the header
# (#village-panel: stage, stock, population, what is missing for the next
# stage) must not be cut off at the right window edge. The strip is one
# long row: at 1280x800 it used to end in "for a stone village: 5" and at
# 390x844 in "stored" with no number, because the strip scrolled sideways
# with its scrollbar hidden and nothing showed that it continued. This
# drives a real chrome-headless-shell over CDP at both sizes on a paused
# seed-1 world and requires every value in the strip to be inside the
# strip's own box, with no hidden horizontal overflow and no sideways
# scroll of the page. The text legs keep a fix that simply deletes the
# long rows from passing.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8943}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
"$TMP/oe" serve --seed 1 --port "$PORT" --llm stub >"$TMP/log" 2>&1 & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
curl -sf -X POST "$S/api/pause" >/dev/null
cat > "$TMP/drive.js" <<'JS'
const { spawn } = require('child_process'), fs = require('fs');
const [chrome, port, url, out, tmp] = process.argv.slice(2);
const ch = spawn(chrome, ['--no-sandbox', '--remote-debugging-port=' + port, '--user-data-dir=' + tmp + '/profile', 'about:blank'], { stdio: 'ignore' });
const sleep = ms => new Promise(r => setTimeout(r, ms));
const need = (ok, what) => { if (!ok) throw new Error(what); };
(async () => {
  let page;
  for (let t = 0; t < 50 && !page; t++) {
    await sleep(200);
    page = await fetch(`http://127.0.0.1:${port}/json`).then(r => r.json()).then(l => l.find(p => p.type === 'page')).catch(() => null);
  }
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
  const measure = `(() => {
    const el = document.getElementById('village-panel');
    const pr = el.getBoundingClientRect();
    const cut = [...el.querySelectorAll('*')].filter(c => {
      const r = c.getBoundingClientRect();
      if (r.width === 0 && r.height === 0) return false; // hidden separators (.dot)
      return r.right > pr.right + 1 || r.left < pr.left - 1 || r.bottom > pr.bottom + 1 || r.top < pr.top - 1;
    }).map(c => c.tagName + '.' + (c.className || '') + ' ' + JSON.stringify(c.textContent.slice(0, 50)) +
      ' right=' + Math.round(c.getBoundingClientRect().right) + ' bottom=' + Math.round(c.getBoundingClientRect().bottom));
    return {
      text: el.textContent, left: pr.left, right: pr.right, top: pr.top, bottom: pr.bottom,
      scrollWidth: el.scrollWidth, clientWidth: el.clientWidth, scrollLeft: el.scrollLeft,
      cut, innerWidth, docScrollWidth: document.documentElement.scrollWidth
    };
  })()`;
  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  for (const [size, width, height, mobile] of [['desktop', 1280, 800, false], ['phone', 390, 844, true]]) {
    await send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile });
    await send('Page.navigate', { url });
    await until(`document.getElementById('village-panel')?.textContent.includes('stored') && document.getElementById('village-panel')?.textContent.includes('for a stone village:')`, size + ': the status strip');
    await sleep(300);
    const m = await run(measure);
    console.log(size + ': ' + JSON.stringify(m));
    need(m.left >= -1 && m.right <= m.innerWidth + 1, size + ': the strip runs past the viewport (' + m.left + '..' + m.right + ' in ' + m.innerWidth + ')');
    need(m.scrollWidth <= m.clientWidth + 1, size + ': the strip hides ' + (m.scrollWidth - m.clientWidth) + 'px of itself behind a hidden scrollbar (scrollWidth ' + m.scrollWidth + ' > clientWidth ' + m.clientWidth + ')');
    need(m.cut.length === 0, size + ': ' + m.cut.length + ' value(s) in the strip are cut off: ' + m.cut.slice(0, 4).join(' | '));
    need(m.docScrollWidth <= m.innerWidth, size + ': the page scrolls sideways (' + m.docScrollWidth + ' > ' + m.innerWidth + ')');
    // The values themselves are still there — a fix may not delete the rows.
    for (const want of [/food \d+/, /wood \d+/, /stone \d+/, /fish \d+/, /stored \d+\/\d+/, /population \d+/, /births \d+/, /deaths \d+/, /food for .+ days/, /for a stone village:/, /people \(\d+ now\)/, /a home for everybody \(\d+ without\)/, /60 wood \(\d+ now\)/, /40 stone \(\d+ now\)/])
      need(want.test(m.text), size + ': the strip no longer shows ' + want + ': ' + m.text);
    fs.writeFileSync(`${out}/village-panel.${size}.png`, Buffer.from((await send('Page.captureScreenshot', { format: 'png' })).data, 'base64'));
  }
  need(!errors.length, 'page errors: ' + errors.join(' | '));
  console.log('PASS: village-panel-strip.sh');
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9343}" "$S" "$OUT" "$TMP" || die "the status-strip leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: village-panel-strip.sh"

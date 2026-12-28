#!/bin/sh
# checks/families-header.sh — the header at 1280x800 after the Families
# button joined the nav: the zoom cluster ("−", "Fit", "+") stays fully
# visible, the Inspector does not cover the "+" and leaves a gap after
# it, every point across the "+" hits the "+", and clicking the centre
# of the "+" zooms the map instead of toggling the Inspector.
# A real chrome-headless-shell over CDP; picture: families.header.desktop.png.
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
curl -sf -X POST "$S/api/pause" >/dev/null || die "the server would not pause"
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
  const until = async (code, what) => { for (let t = 0; t < 80; t++) { if (await run(code).catch(() => false)) return; await sleep(150); } throw new Error('never: ' + what); };
  await send('Runtime.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: 1280, height: 800, deviceScaleFactor: 1, mobile: false });
  await send('Page.navigate', { url });
  await until(`!!state && !!document.querySelector('canvas')`, 'the page');
  await sleep(500);
  const geom = await run(`(()=>{ const rect = id => { const r = document.getElementById(id).getBoundingClientRect(); return { left: r.left, right: r.right, top: r.top, bottom: r.bottom, width: r.width, height: r.height }; };
    const plus = rect('zoomIn'), insp = rect('inspect'), fit = rect('fit'), out = rect('zoomOut');
    const hits = [];
    for (const x of [plus.left + 4, plus.left + 13, plus.left + 19, plus.left + 25, plus.left + plus.width - 4]) hits.push(document.elementFromPoint(x, plus.top + plus.height / 2)?.id);
    return { plus, insp, fit, out, hits, scale: app.stage.scale.x, panelHidden: document.getElementById('panel').hidden }; })()`);
  need(geom.plus.left >= 0 && geom.plus.right <= 1280 && geom.plus.top >= 0 && geom.plus.bottom <= 800, 'the "+" is cut off: ' + JSON.stringify(geom.plus));
  need(geom.out.right <= geom.fit.left + 1 && geom.fit.right <= geom.plus.left + 1, 'the zoom cluster is not in order: ' + JSON.stringify(geom));
  need(geom.insp.left >= geom.plus.right + 6, 'the Inspector covers the "+" or leaves no gap: plus right ' + geom.plus.right + ', Inspector left ' + geom.insp.left);
  need(geom.hits.length === 5 && geom.hits.every(id => id === 'zoomIn'), 'points across the "+" hit ' + JSON.stringify(geom.hits) + ', not the "+"');
  fs.writeFileSync(`${out}/families.header.desktop.png`, Buffer.from((await send('Page.captureScreenshot', { format: 'png' })).data, 'base64'));
  const cx = geom.plus.left + geom.plus.width / 2, cy = geom.plus.top + geom.plus.height / 2;
  for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: cx, y: cy, button: 'left', clickCount: 1 });
  await sleep(400);
  const after = await run(`({ scale: app.stage.scale.x, panelHidden: document.getElementById('panel').hidden })`);
  need(after.panelHidden === geom.panelHidden, 'clicking the "+" toggled the Inspector panel');
  need(after.scale > geom.scale, 'clicking the "+" did not zoom: scale ' + geom.scale + ' -> ' + after.scale);
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS desktop: the zoom cluster is clear of the Inspector and "+" zooms');
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9343}" "$S" "$OUT" "$TMP" || die "the desktop header leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: header zoom cluster and Inspector at 1280x800"

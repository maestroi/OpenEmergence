#!/bin/sh
# checks/discoveries-phone-button.sh — at 390x844 the header button that
# opens the Discoveries list is recognisable as Discoveries: the word is
# rendered (not 0px) beside the count, the button is at least 44px high,
# and the header does not scroll sideways. Desktop keeps the same reading.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8942}; S="http://localhost:$PORT"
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
    const btn = document.getElementById('discoveriesBtn');
    const count = document.getElementById('discoveriesCount');
    const word = [...btn.childNodes].find(n => n.nodeType === 3 && n.textContent.trim());
    const r = btn.getBoundingClientRect(), cr = count.getBoundingClientRect();
    const centre = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2);
    return {
      text: btn.textContent.trim(), word: word ? word.textContent.trim() : '',
      fontSize: parseFloat(getComputedStyle(btn).fontSize),
      countFontSize: parseFloat(getComputedStyle(count).fontSize),
      width: r.width, height: r.height, countWidth: cr.width,
      centreInside: !!btn.contains(centre),
      scrollWidth: document.documentElement.scrollWidth, innerWidth,
      navRight: document.querySelector('nav').getBoundingClientRect().right
    };
  })()`;
  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  for (const [size, width, height, mobile, minHeight] of [['desktop', 1280, 800, false, 30], ['phone', 390, 844, true, 44]]) {
    await send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile });
    await send('Page.navigate', { url });
    await until(`!!state && !!document.getElementById('discoveriesBtn') && /of 10/.test(document.getElementById('discoveriesCount').textContent)`, size + ': the page with its count');
    await sleep(300);
    const m = await run(measure);
    console.log(size + ': ' + JSON.stringify(m));
    need(m.word === 'Discoveries', size + ': the button shows no "Discoveries" word (text: ' + JSON.stringify(m.text) + ', word: ' + JSON.stringify(m.word) + ')');
    need(m.fontSize > 0 && m.countFontSize > 0, size + ': the Discoveries word is not rendered (font-size ' + m.fontSize + 'px)');
    need(/of 10/.test(m.text), size + ': the button shows no count beside the word');
    need(m.width > m.countWidth + 30, size + ': the button is only as wide as the count (' + m.width + ' vs ' + m.countWidth + ')');
    need(m.height >= minHeight, size + ': the button is ' + m.height + 'px high, want at least ' + minHeight);
    need(m.centreInside, size + ': the button centre is not hit by the button');
    need(m.scrollWidth <= m.innerWidth, size + ': the page scrolls sideways (' + m.scrollWidth + ' > ' + m.innerWidth + ')');
    need(m.navRight <= m.innerWidth + 1, size + ': the nav runs past the viewport (' + m.navRight + ' > ' + m.innerWidth + ')');
    fs.writeFileSync(`${out}/discoveries.${size}.button.png`, Buffer.from((await send('Page.captureScreenshot', { format: 'png' })).data, 'base64'));
  }
  need(!errors.length, 'page errors: ' + errors.join(' | '));
  console.log('PASS: discoveries-phone-button.sh');
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9342}" "$S" "$OUT" "$TMP" || die "the phone-button leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: discoveries-phone-button.sh"

#!/bin/sh
# checks/my-family-away-died-out.sh — fault 25: on seed 1 day 400,
# with My person Agnes, My family the died-out Neryn family and the
# last visit set back to tick 23000, the "While you were away" card
# must show at most six text lines in total (the died-out heading
# counts) and must not repeat "have died out" in a list line.
# A real browser at 1280x800 on a saved day-400 village.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8965}; S="http://localhost:$PORT"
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
    if (m.method === 'Log.entryAdded' && m.params.entry.level === 'error') errors.push(m.params.entry.text);
  };
  const send = (method, params = {}) => new Promise(r => { wait.set(++n, r); ws.send(JSON.stringify({ id: n, method, params })); });
  const run = async code => { const r = await send('Runtime.evaluate', { expression: code, returnByValue: true, awaitPromise: true }); need(!r.exceptionDetails, code + ': ' + r.exceptionDetails?.exception?.description); return r.result.value; };
  const until = async (code, what) => { for (let t = 0; t < 80; t++) { if (await run(code).catch(() => false)) return; await sleep(150); } throw new Error('never: ' + what + ' | away: ' + await run(`document.getElementById('away')?.textContent || ''`).catch(() => '?')); };
  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: 1280, height: 800, deviceScaleFactor: 1, mobile: false });
  const open = async () => {
    await send('Page.navigate', { url });
    await until(`!!state && !!document.querySelector('canvas') && typeof lifePanel === 'function'`, 'the page');
    await sleep(700);
  };
  const blank = async () => { await send('Page.navigate', { url: url + '/healthz' }); await until(`location.pathname === '/healthz' && document.readyState === 'complete'`, 'the blank page'); };
  await blank();
  // Agnes and the Neryn family, from the real answers, seen at tick 23000.
  await run(`(async () => {
    let who = null;
    for (let id = 1; id <= 300 && !who; id++) {
      const s = await (await fetch('/api/life?person=' + id)).json();
      if (s.person && s.person.name === 'Agnes' && s.person.family_name === 'Neryn') who = s;
    }
    if (!who) throw new Error('Agnes not found');
    localStorage.setItem('oe-my-person', JSON.stringify({ village: who.village, id: who.person.id, name: who.person.name, since: who.person.since, seen: 23000 }));
    const f = await (await fetch('/api/families')).json();
    const fam = f.families.find(x => x.name === 'Neryn' && x.died_out);
    if (!fam) throw new Error('died-out Neryn family not found');
    localStorage.setItem('oe-my-family', JSON.stringify({ village: f.village, id: fam.id, name: fam.name, seen: 23000 }));
  })()`);
  await open();
  await until(`!document.getElementById('away').hidden && document.getElementById('away').textContent.includes('have died out')`, 'the died-out card');
  const card = await run(`(() => {
    const texts = [...document.querySelectorAll('#away p, #away li')].map(e => e.textContent);
    return { lines: texts.length, lis: document.querySelectorAll('#away li').length,
      diedOut: texts.filter(t => t.includes('have died out')).length, texts };
  })()`);
  fs.writeFileSync(out + '/my-family-away-died-out.card.json', JSON.stringify(card, null, 2));
  need(card.diedOut === 1, 'the died-out line appears ' + card.diedOut + ' times, want once (the heading): ' + JSON.stringify(card.texts));
  need(card.lines <= 6, card.lines + ' text lines on the card (heading + list), want at most six: ' + JSON.stringify(card.texts));
  need(card.lis >= 1, 'the card has no list lines: ' + JSON.stringify(card.texts));
  need(!errors.length, 'page errors: ' + errors.join(' | '));
  console.log('PASS: my-family-away-died-out.sh, ' + card.lines + ' lines in total, died out said once');
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9365}" "$S" "$OUT" "$TMP"

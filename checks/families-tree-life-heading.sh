#!/bin/sh
# checks/families-tree-life-heading.sh — a life story opened from a
# family tree is headed with the full name, the family name as a
# button: seed 1, day 400, the founder of the biggest family, at 1280x800 and
# 390x844. Runs TestLifeCarriesFamily, then drives a real browser.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8964}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
go test ./cmd/openemergence -run '^TestLifeCarriesFamily$' -count=1 -v || die "the life story does not carry the family name"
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
  await click(`[...document.querySelectorAll('#familyTreeInner .tree-node')].find(e => e.querySelector('.who').textContent === '${F.founder.name}')`, 'Hugo in the tree');
  await until(`!!document.getElementById('treeBack') && document.querySelector('#life h3')?.textContent.includes('${F.founder.name}')`, 'Hugo life story');
  const head = await run(`(() => {
    const h = document.querySelector('#life h3');
    const b = h.querySelector('wa-button');
    const cs = b ? getComputedStyle(b) : null;
    return { text: h.innerText, tag: b ? b.tagName : null, btnText: b ? b.textContent : null,
      underline: cs ? cs.textDecorationLine : null, color: cs ? cs.color : null, headingColor: getComputedStyle(h).color,
      height: b ? b.getBoundingClientRect().height : null };
  })()`);
  need(head.text.trim() === F.founder.name + ' ' + F.big.name, name + ': the story is headed ' + JSON.stringify(head.text) + ', want ' + F.founder.name + ' ' + F.big.name);
  need((head.tag === 'BUTTON' || head.tag === 'WA-BUTTON') && head.btnText === F.big.name, name + ': the family name is not a button: ' + JSON.stringify(head));
  need(head.underline && head.underline.includes('underline'), name + ': the family name reads as plain text (no underline): ' + JSON.stringify(head));
  need(head.color !== head.headingColor, name + ': the family name has the heading colour, not a button colour: ' + JSON.stringify(head));
  if (+width < 500) need(head.height >= 44, name + ': the family name button is ' + head.height + 'px high on a phone, want at least 44px');
  await click(`document.querySelector('#life h3 wa-button')`, 'the family name button');
  await until(`!document.getElementById('families').hidden && !document.getElementById('familiesList').hidden && !!document.querySelector('#family-${familyId} .here')`, 'the families list on the family');
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': ' + F.founder.name + ' ' + F.big.name + ' with the family name as a button at ' + width + 'x' + height);
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9364}" "$S" "$TMP" 1280 800 desktop "$FAMILY" || die "the desktop leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9365}" "$S" "$TMP" 390 844 phone "$FAMILY" || die "the phone leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: families-tree-life-heading (a founder, family name as a button, at 1280x800 and 390x844)"

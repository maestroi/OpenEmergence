#!/bin/sh
# checks/my-family.sh — GOAL.md outcome 5, in a real browser at
# 1280x800 and 390x844: choose a family next to "My person", the
# page remembers it after a reload and marks its people on the map;
# after a while away the card tells what happened to it, six lines
# at most together with "My person"; and when it dies out the page
# says so and shows its tree. The world is a saved village on day
# 125. Pictures: OUT (or the evidence directory).
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8951}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
# Noon: at midnight a whole family can be asleep indoors, with nobody on the map to mark.
"$TMP/oe" run --seed 1 --ticks 18072 --llm stub --save "$TMP/day125.json" >/dev/null 2>&1 || die "the village could not be played"
"$TMP/oe" serve --load "$TMP/day125.json" --port "$PORT" --autosave "$TMP/autosave" >"$TMP/log" 2>&1 & SERVE=$!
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
  const until = async (code, what) => { for (let t = 0; t < 80; t++) { if (await run(code).catch(() => false)) return; await sleep(150); } throw new Error('never: ' + what + ' | away: ' + await run(`document.getElementById('away')?.textContent || ''`).catch(() => '?') + ' | picker: ' + await run(`document.getElementById('familyPicker')?.textContent || ''`).catch(() => '?')); };
  const text = sel => run(`document.querySelector(${JSON.stringify(sel)})?.textContent || ''`);
  const click = async (find, what) => {
    const at = await run(`(() => { const e = ${find}; if (!e) return null; e.scrollIntoView({block:'nearest'}); const r = e.getBoundingClientRect(), x = r.x+r.width/2, y = r.y+r.height/2;
      const hit = document.elementFromPoint(x, y); let root = hit; while (root && root.getRootNode && root.getRootNode() !== root && root.getRootNode().host) root = root.getRootNode().host;
      return (e.contains(hit) || e === hit || e === root || (e.shadowRoot && e.shadowRoot.contains(hit))) ? [x, y, r.height] : null })()`);
    if (!at) throw new Error(what + ' cannot be clicked: ' + await run(`(() => { const e = ${find}; if (!e) return 'no element'; const r = e.getBoundingClientRect(); const h = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2); return JSON.stringify({ rect: [r.x, r.y, r.width, r.height], hit: h ? (h.id || h.tagName + '.' + h.className) : null, hidden: e.hidden, panelHidden: document.getElementById('panel')?.hidden }); })()`).catch(() => '?'));
    for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: at[0], y: at[1], button: 'left', clickCount: 1 });
    await sleep(300);
    return at[2];
  };
  const byText = (sel, t) => `[...document.querySelectorAll(${JSON.stringify(sel)})].find(e => e.textContent.includes(${JSON.stringify(t)}))`;
  const picture = async name => fs.writeFileSync(`${out}/my-family.${name}.png`, Buffer.from((await send('Page.captureScreenshot', { format: 'png' })).data, 'base64'));
  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  const open = async () => {
    await send('Page.navigate', { url });
    await until(`!!state && !!document.querySelector('canvas') && typeof lifePanel === 'function'`, 'the page');
    await sleep(700);
  };
  const blank = async () => { await send('Page.navigate', { url: url + '/healthz' }); await until(`location.pathname === '/healthz' && document.readyState === 'complete'`, 'the blank page'); };
  // Set a family as seen `days` ago, from the real news answer.
  const storeFamily = async (id, daysAgo) => {
    await blank();
    const f = await run(`fetch('/api/family-news?family=${id}').then(r => r.json())`);
    await run(`localStorage.setItem('oe-my-family', ${JSON.stringify(JSON.stringify({ village: f.village, id, name: f.family.name, seen: f.tick - daysAgo * 144 }))})`);
    return f;
  };
  // Set a person as seen `days` ago, from the real life answer.
  const storePerson = async (id, daysAgo) => {
    await blank();
    const s = await run(`fetch('/api/life?villager=${id}').then(r => r.json())`);
    await run(`localStorage.setItem('oe-my-person', ${JSON.stringify(JSON.stringify({ village: s.village, id: s.person.id, name: s.person.name, since: s.person.since, seen: s.tick - daysAgo * 144 }))})`);
    return s;
  };
  // Set a family as seen just before it died out.
  const storeDiedOut = async id => {
    await blank();
    const f = await run(`fetch('/api/family-news?family=${id}').then(r => r.json())`);
    need(f.died_out, 'family ' + id + ' is not died out');
    await run(`localStorage.setItem('oe-my-family', ${JSON.stringify(JSON.stringify({ village: f.village, id, name: f.family.name, seen: f.last_tick - 144 }))})`);
    return f;
  };

  for (const [size, width, height, mobile] of [['desktop', 1280, 800, false], ['phone', 390, 844, true]]) {
    await send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile });
    await blank(); await run('localStorage.clear()'); await open();
    need(await run(`document.getElementById('myFamilyChip').hidden && document.getElementById('myFamily').getAttribute('aria-pressed') === 'false'`), 'a family chip before choosing');

    // Choose the biggest family from the chooser next to "My person":
    // a villager row opens the Villager tab, where the row stands.
    if (mobile) await click(`document.getElementById('listTab')`, 'the Villagers tab');
    await until(`document.querySelectorAll('#villager-list .villager-row').length > 0`, 'the villager list');
    await click(`document.querySelector('#villager-list .villager-row')`, 'a villager');
    await until(`!document.getElementById('person').hidden && document.getElementById('myFamily').offsetHeight > 0`, 'the Villager tab');
    await click(`document.getElementById('myFamily')`, 'My family');
    await until(`!document.getElementById('familyPicker').hidden && document.querySelectorAll('#familyPicker .family-pick wa-button').length > 0`, 'the family chooser');
    await picture(size + '.chooser');
    need(await click(`document.querySelectorAll('#familyPicker .family-pick wa-button')[0]`, 'the first family') >= (mobile ? 44 : 36), 'a family choice is too small');
    await until(`!document.getElementById('myFamilyChip').hidden`, 'the family chip');
    const stored = await run(`JSON.parse(localStorage.getItem('oe-my-family') || 'null')`);
    need(stored && stored.id > 0 && stored.name, 'the choice is not remembered: ' + JSON.stringify(stored));
    need(await run(`document.getElementById('myFamily').getAttribute('aria-pressed') === 'true'`), 'My family is not pressed');
    // Its people stand out on the map.
    await until(`Array.isArray(window.__myFamilyMarked) && window.__myFamilyMarked.length > 0`, 'the family marked on the map');
    need(await run(`window.__myFamilyMarked.every(id => state.villagers.find(v => v.id === id)?.family_id === JSON.parse(localStorage.getItem('oe-my-family')).id)`), 'a marked person is not of my family');
    await picture(size + '.marked');

    // Remembered after a reload.
    await open();
    need(await run(`!document.getElementById('myFamilyChip').hidden && document.getElementById('myFamilyChip').textContent.includes(JSON.parse(localStorage.getItem('oe-my-family')).name)`), 'the family is forgotten after a reload');
    await until(`Array.isArray(window.__myFamilyMarked) && window.__myFamilyMarked.length > 0`, 'the family marked after a reload');

    // After a while away: news of the family, six lines at most.
    await storeFamily(stored.id, 25); await open();
    await until(`!document.getElementById('away').hidden`, 'the away card for my family');
    const lines = await run(`document.querySelectorAll('#away li').length`);
    need(lines >= 1 && lines <= 6, lines + ' lines on the away card');
    await picture(size + '.away');
    await click(`document.querySelector('#away .shut')`, 'the cross');
    await open(); need(await run(`document.getElementById('away').hidden`), 'the closed away card came back');

    // Together with "My person": still six lines at most.
    await storePerson(0, 25); await storeFamily(stored.id, 25); await open();
    await until(`!document.getElementById('away').hidden`, 'the combined away card');
    const both = await run(`document.querySelectorAll('#away li').length`);
    need(both >= 1 && both <= 6, both + ' lines on the combined away card');
    await click(`document.querySelector('#away .shut')`, 'the cross');

    // A family that died out: the page says so and shows its tree.
    await blank();
    const dead = await run(`fetch('/api/families').then(r => r.json()).then(d => d.families.find(f => f.died_out))`);
    need(dead, 'no family has died out');
    await storeDiedOut(dead.id); await open();
    await until(`!document.getElementById('away').hidden && document.getElementById('away').textContent.includes('have died out')`, 'the died-out card');
    need(await run(`document.getElementById('away').textContent.includes(${JSON.stringify(dead.last_name + ' was the last')})`), 'the card does not name the last one');
    await picture(size + '.died-out');
    await click(byText('#away wa-button', 'Show the ' + dead.name + ' family'), 'the family tree');
    await until(`!document.getElementById('familyTree').hidden`, 'the tree of the died-out family');
    need(await run(`document.getElementById('familyTreeName').textContent === ${JSON.stringify(dead.name)}`), 'the wrong family tree');
  }
  need(!errors.length, 'page errors: ' + errors.join(' | '));
  console.log('PASS: my-family.sh, pictures in ' + out);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9351}" "$S" "$OUT" "$TMP"

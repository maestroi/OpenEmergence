#!/bin/sh
# checks/wa-villager.sh — GOAL.md outcomes 3, 4 and 5 for the
# villager's panel. On a paused day-400 seed-1 village (--llm stub):
# outcome 3, focus on a relative in the life story, the panel
# scrolled halfway and marked text in a story line stay put through
# 30 state polls (counted through lifePanel, with the story line's
# node kept, not rebuilt) and a life-story refresh, while an
# admin-added villager changes the numbers halfway through; outcome
# 4, 60 Tabs reach every button of the panel and never fall to the
# page body, Escape goes back one step (picker, panel, tree story)
# and closing returns the focus to the opener; outcome 5, with the
# network watched the page asks only its own server, the vendored
# parts are at most 600 KB uncompressed, and the page is usable
# within one second of loading. The villager's panel has no text
# field, so outcome 3's text-field leg is the marked text in the
# life-story feed. At 1280x800 and 390x844.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8952}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
# Outcome 5, part one: what was added is at most 600 KB uncompressed,
# and the licence travels with it.
VENDOR_BYTES=$(du -sb web/vendor/webawesome | cut -f1)
[ "$VENDOR_BYTES" -le 614400 ] || die "web/vendor/webawesome is $VENDOR_BYTES bytes, over 600 KB uncompressed"
[ -f web/vendor/webawesome/LICENSE ] || die "web/vendor/webawesome has no LICENSE"
echo "vendor: $VENDOR_BYTES bytes (at most 600 KB), LICENSE present"
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
"$TMP/oe" run --seed 1 --ticks 57600 --llm stub --rules checks/before-land.json --save "$TMP/day400.json" >/dev/null 2>&1 || die "the day-400 village could not be played"
"$TMP/oe" serve --load "$TMP/day400.json" --port "$PORT" --llm stub >"$TMP/log" 2>&1 & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
curl -sf -X POST "$S/api/pause" >/dev/null || die "the server would not pause"
cat > "$TMP/drive.js" <<'JS'
const { spawn } = require('child_process');
const [chrome, port, url, tmp, width, height, name] = process.argv.slice(2);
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
  let n = 0; const wait = new Map(), errors = [], requests = [];
  ws.onmessage = e => {
    const m = JSON.parse(e.data);
    if (wait.has(m.id)) { wait.get(m.id)(m.result); wait.delete(m.id); }
    if (m.method === 'Runtime.exceptionThrown') errors.push(m.params.exceptionDetails.exception?.description || m.params.exceptionDetails.text);
    if (m.method === 'Log.entryAdded' && m.params.entry.level === 'error') errors.push(m.params.entry.text);
    if (m.method === 'Network.requestWillBeSent') requests.push(m.params.request.url);
  };
  const send = (method, params = {}) => new Promise(r => { wait.set(++n, r); ws.send(JSON.stringify({ id: n, method, params })) });
  const run = async code => { const r = await send('Runtime.evaluate', { expression: code, returnByValue: true, awaitPromise: true }); need(!r.exceptionDetails, code + ': ' + r.exceptionDetails?.exception?.description); return r.result.value; };
  const until = async (code, what) => { for (let t = 0; t < 80; t++) { if (await run(code).catch(() => false)) return; await sleep(150); } throw new Error('never: ' + what); };
  const click = async (find, what) => {
    const at = await run(`(() => { const e = ${find}; if (!e) return null; e.scrollIntoView({block:'nearest'}); const r = e.getBoundingClientRect(), x = r.x+r.width/2, y = r.y+r.height/2;
      const hit = document.elementFromPoint(x, y); let root = hit; while (root && root.getRootNode && root.getRootNode() !== root && root.getRootNode().host) root = root.getRootNode().host;
      return (e.contains(hit) || e === hit || e === root || (e.shadowRoot && e.shadowRoot.contains(hit))) ? [x, y, r.height] : null })()`);
    need(at, what + ' cannot be clicked');
    for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: at[0], y: at[1], button: 'left', clickCount: 1 });
    await sleep(250);
  };
  const key = async (name2, code2, vk) => { await send('Input.dispatchKeyEvent', { type: 'keyDown', key: name2, code: code2, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk }); await send('Input.dispatchKeyEvent', { type: 'keyUp', key: name2, code: code2, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk }); };
  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  await send('Network.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: +width, height: +height, deviceScaleFactor: 1, mobile: +width < 500 });
  // Outcome 5, part two: usable within one second of loading.
  const t0 = Date.now();
  await send('Page.navigate', { url });
  await until(`!!document.querySelector('canvas') && !!document.getElementById('familiesBtn') && !!customElements.get('wa-button')`, 'the page with its parts');
  const usableMs = Date.now() - t0;
  need(usableMs < 1000, 'the page is not usable within one second: ' + usableMs + 'ms');
  // Count real refreshes: every state poll reaches lifePanel, and
  // every life-story look is a fetch of /api/life.
  await run(`window.__lifePanels = 0; window.__lifeFetches = 0; const origLife = window.lifePanel; window.lifePanel = function(...a) { window.__lifePanels++; return origLife.apply(this, a); }; const origFetch = window.fetch; window.fetch = function(...a) { if (String(a[0]).includes('/api/life')) window.__lifeFetches++; return origFetch.apply(this, a); }`);
  await click(`document.getElementById('listTab')`, 'the Villagers tab');
  await until(`document.querySelectorAll('#villager-list .villager-row').length > 0`, 'the villagers list');
  await click(`document.querySelector('#villager-list .villager-row')`, 'the first villager row');
  await until(`document.querySelectorAll('#life ol li').length >= 3 && document.querySelectorAll('#life .kin wa-button').length > 0 && !!document.querySelector('#sel .family-name')`, 'the life story with relatives');
  const selId = await run(`selected ?? null`);
  // Outcome 3: focus on a relative, the panel scrolled halfway, and
  // marked text in a story line.
  const before = await run(`(async () => { const s = await (await fetch('/api/state')).json(); return s.villagers.length; })()`);
  const setup = await run(`(()=>{ const kin = document.querySelector('#life .kin wa-button'); kin.focus(); const p = document.getElementById('person'); p.scrollTop = Math.round((p.scrollHeight - p.clientHeight) / 2); const li = document.querySelector('#life ol li'); li.__marker = 42; const range = document.createRange(); range.selectNodeContents(li); const sel = getSelection(); sel.removeAllRanges(); sel.addRange(range); return { id: kin.id, scrollTop: p.scrollTop, text: sel.toString() }; })()`);
  need(await run(`document.activeElement.id === '${setup.id}'`), 'the relative did not take focus');
  need(await run(`getSelection().toString().length > 0`), 'the story line did not take marked text');
  const panelsStart = await run(`window.__lifePanels`), fetchesStart = await run(`window.__lifeFetches`);
  for (let i = 0; i < 30; i++) {
    await sleep(500);
    // Halfway through, add a villager: the state really changes
    // under the focus, scroll and marked text.
    if (i === 14) await run(`fetch('/api/admin/villager', { method: 'POST', body: JSON.stringify({ action: 'add' }) })`);
    const now = await run(`({ focus: document.activeElement.id, scrollTop: document.getElementById('person').scrollTop, text: getSelection().toString() })`);
    need(now.focus === setup.id, 'focus left the relative during refresh ' + (i + 1) + ': now ' + now.focus + ', want ' + setup.id);
    need(Math.abs(now.scrollTop - setup.scrollTop) <= 2, 'the panel moved during refresh ' + (i + 1) + ': scrollTop ' + now.scrollTop + ', want ' + setup.scrollTop);
    need(now.text === setup.text, 'the marked text changed during refresh ' + (i + 1));
  }
  // The page asks every half second too: on a busy machine the 30th answer comes a moment later.
  await until(`window.__lifePanels - ${panelsStart} >= 30`, '30 panel refreshes').catch(() => {});
  const panels = (await run(`window.__lifePanels`)) - panelsStart;
  const fetches = (await run(`window.__lifeFetches`)) - fetchesStart;
  need(panels >= 30, 'only ' + panels + ' panel refreshes in 30 polls, want at least 30');
  need(fetches >= 1, 'the life story was not refreshed once in 30 polls');
  need(await run(`document.querySelector('#life ol li').__marker === 42`), 'a story line was rebuilt during the refreshes instead of kept');
  const after = await run(`(async () => { const s = await (await fetch('/api/state')).json(); return s.villagers.length; })()`);
  need(after !== before, 'the village did not change during the 30 refreshes');
  console.log('  focus, scroll and marked text held through ' + panels + ' refreshes and ' + fetches + ' life-story looks');
  // Outcome 4: 60 Tabs reach every button of the panel, never the body.
  const want = await run(`[...document.querySelectorAll('#person wa-button, #person-row wa-button')].map(e => e.id).filter(Boolean)`);
  const first = await run(`[...document.querySelectorAll('#person wa-button')].find(e => e.id && e.getClientRects().length).id`);
  const seen = new Set([first]);
  await run(`document.getElementById(${JSON.stringify(first)}).focus()`);
  for (let i = 0; i < 60; i++) {
    await key('Tab', 'Tab', 9);
    await sleep(100);
    const now = await run(`document.activeElement.id || document.activeElement.tagName`);
    // No fall back to the body while Tab is walking the panel's own
    // buttons; once every one has been reached, Tab moves on to
    // the rest of the page (the chat feed, rebuilt by polls, can
    // drop focus there, outside this panel).
    if (!want.every(id => seen.has(id) || id === now))
      need(now !== 'BODY' && now !== 'HTML', 'Tab ' + (i + 1) + ' fell back to the page body before reaching every panel button');
    seen.add(now);
  }
  for (const id of want) need(seen.has(id), '60 Tabs never reached #' + id);
  // Escape from the panel goes back one step: the villager list,
  // with the focus on the villager's row. A second Escape closes
  // the panel and returns the focus to Inspector.
  await key('Escape', 'Escape', 27);
  await until(`!document.getElementById('villager-list').hidden && document.getElementById('person').hidden`, 'Escape went back to the villager list');
  need(await run(`document.activeElement.id === 'vrow-${selId}'`), 'Escape did not return focus to the villager row: ' + await run(`document.activeElement.id`));
  await key('Escape', 'Escape', 27);
  await until(`document.getElementById('panel').hidden`, 'the second Escape closed the panel');
  need(await run(`document.activeElement.id === 'inspect'`), 'the second Escape did not return focus to Inspector: ' + await run(`document.activeElement.id`));
  // The family chooser: Escape closes it and returns focus to its opener.
  await click(`document.getElementById('inspect')`, 'the Inspector button again');
  await until(`!document.getElementById('panel').hidden`, 'the panel again');
  await click(`document.getElementById('listTab')`, 'the Villagers tab again');
  await until(`document.querySelectorAll('#villager-list .villager-row').length > 0`, 'the villagers list again');
  await click(`document.querySelector('#villager-list .villager-row')`, 'the first villager row again');
  await until(`!!document.querySelector('#sel .family-name')`, 'the panel again');
  await click(`document.getElementById('myFamily')`, 'the My family button');
  await until(`!document.getElementById('familyPicker').hidden && document.querySelectorAll('#familyPicker .family-pick wa-button').length > 0`, 'the family chooser');
  await key('Escape', 'Escape', 27);
  await until(`document.getElementById('familyPicker').hidden`, 'Escape closed the chooser');
  need(await run(`document.activeElement.id === 'myFamily'`), 'Escape from the chooser did not return focus to My family: ' + await run(`document.activeElement.id`));
  // The close button returns the focus, too.
  await click(`document.getElementById('close')`, 'the close button');
  await until(`document.getElementById('panel').hidden`, 'the close button closed the panel');
  need(await run(`document.activeElement.id === 'inspect'`), 'the close button did not return focus to the Inspector button: ' + await run(`document.activeElement.id`));
  // Tree to story and back: Escape from a tree story goes to the
  // families list, and Escape again closes it.
  await click(`document.getElementById('familiesBtn')`, 'the Families button');
  await until(`!document.getElementById('families').hidden && document.querySelectorAll('#familiesList li.alive .family-row').length > 0`, 'the families list');
  await click(`document.querySelector('#familiesList li.alive .family-row')`, 'the biggest family');
  await until(`!document.getElementById('familyTree').hidden && document.querySelectorAll('#familyTreeInner .tree-node').length > 0`, 'the family tree');
  await click(`document.querySelector('#familyTreeInner .tree-node')`, 'a person in the tree');
  await until(`!!document.getElementById('treeBack') && !!document.querySelector('#life h3')`, 'the life story from the tree');
  await key('Escape', 'Escape', 27);
  await until(`!document.getElementById('families').hidden && document.getElementById('familyTree').hidden && !document.getElementById('familiesList').hidden`, 'Escape back to the families list');
  need(await run(`document.getElementById('familyTree').hidden && !document.getElementById('familiesList').hidden`), 'Escape from the story did not show the families list');
  await key('Escape', 'Escape', 27);
  await until(`document.getElementById('families').hidden`, 'Escape closed the list after the story step');
  // Outcome 5, part three: every request went to this server.
  const foreign = requests.filter(u => !u.startsWith(url) && !u.startsWith('data:') && !u.startsWith('blob:' + url));
  need(foreign.length === 0, 'the page asked another site: ' + JSON.stringify(foreign));
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': stay-put, 60 Tabs, Escape steps and focus return, ' + requests.length + ' requests all to this server, usable in ' + usableMs + 'ms at ' + width + 'x' + height);
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9352}" "$S" "$TMP" 1280 800 desktop || die "the desktop leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9353}" "$S" "$TMP" 390 844 phone || die "the phone leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: wa-villager (outcomes 3, 4 and 5 for the villager panel at 1280x800 and 390x844)"

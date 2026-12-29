#!/bin/sh
# checks/wa-family-picker-keyboard.sh — fault 14, found after part 3:
# opened a villager, pressed ☆ My family (chooser open), then Tabbed
# up to 60 times — focus went through the family name, the relatives
# and the page controls but never reached a family pick, because every
# pick button (and the chooser's ×) has tabIndex -1 on its host and
# the chooser never takes the focus. A keyboard-only visitor cannot
# choose a family. On a paused day-400 seed-1 village (--llm stub), in
# a real headless browser at 1280x800 and 390x844:
#   - every wa-button in the open chooser is tabbable on its host
#     (tabIndex >= 0, as the picks were before Web Awesome);
#   - opening the chooser moves the focus into it;
#   - Tab cycles through the ×, every pick and "Choose no family"
#     and wraps back to the first, never falling to the page body;
#   - Shift+Tab from the first pick wraps to the last;
#   - Enter on a pick chooses that family (chooser closes, "My
#     family" is pressed and the choice is remembered);
#   - Escape still closes the chooser with the focus back on
#     ☆ My family.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8981}; S="http://localhost:$PORT"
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
  let n = 0; const wait = new Map(), errors = [];
  ws.onmessage = e => {
    const m = JSON.parse(e.data);
    if (wait.has(m.id)) { wait.get(m.id)(m.result); wait.delete(m.id); }
    if (m.method === 'Runtime.exceptionThrown') errors.push(m.params.exceptionDetails.exception?.description || m.params.exceptionDetails.text);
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
  const key = async (name2, code2, vk, shift = false) => {
    // Enter activates a button on a raw keydown; a bare keyDown/keyUp
    // pair does not fire the click, so send the raw form for Enter.
    if (name2 === 'Enter') {
      await send('Input.dispatchKeyEvent', { type: 'rawKeyDown', key: name2, code: code2, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk, text: '\r' });
      await send('Input.dispatchKeyEvent', { type: 'char', key: name2, code: code2, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk, text: '\r' });
      await send('Input.dispatchKeyEvent', { type: 'keyUp', key: name2, code: code2, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk });
    } else {
      const params = { type: 'keyDown', key: name2, code: code2, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk };
      if (shift) params.modifiers = 8;
      await send('Input.dispatchKeyEvent', params);
      const up = { type: 'keyUp', key: name2, code: code2, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk };
      if (shift) up.modifiers = 8;
      await send('Input.dispatchKeyEvent', up);
    }
    await sleep(120);
  };
  const desc = () => run(`(()=>{ const e = document.activeElement; return { tag: e.tagName, id: e.id || '', text: (e.textContent || '').trim().slice(0, 40), inPicker: !!document.getElementById('familyPicker').contains(e) }; })()`);
  await send('Runtime.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: +width, height: +height, deviceScaleFactor: 1, mobile: +width < 500 });
  await send('Page.navigate', { url });
  await until(`!!document.querySelector('canvas') && !!customElements.get('wa-button')`, 'the page with its parts');
  await click(`document.getElementById('listTab')`, 'the Villagers tab');
  await until(`document.querySelectorAll('#villager-list .villager-row').length > 0`, 'the villagers list');
  await click(`document.querySelector('#villager-list .villager-row')`, 'the first villager row');
  await until(`!!document.querySelector('#sel .family-name')`, 'the panel');
  await click(`document.getElementById('myFamily')`, 'the My family button');
  await until(`!document.getElementById('familyPicker').hidden && document.querySelectorAll('#familyPicker .family-pick wa-button').length > 0`, 'the family chooser');
  // Every chooser button is tabbable on its host, as a plain button was.
  const untabbable = await run(`[...document.querySelectorAll('#familyPicker wa-button')].filter(e => e.tabIndex < 0).map(e => e.id || e.className || e.textContent.trim())`);
  need(untabbable.length === 0, 'chooser buttons with tabIndex -1: ' + untabbable.join(', '));
  // Opening moves the focus into the chooser.
  await until(`document.getElementById('familyPicker').contains(document.activeElement)`, 'focus inside the chooser after opening it');
  const first = await desc();
  need(first.id.startsWith('familyPick-'), 'opening the chooser did not focus a family pick: ' + JSON.stringify(first));
  const allPicks = await run(`[...document.querySelectorAll('#familyPicker .family-pick wa-button')].map(e => e.id)`);
  need(allPicks.length > 1, 'the chooser has too few picks to tab through: ' + allPicks.length);
  // Tab cycles through the whole chooser and wraps, never to the body.
  const visited = [first.id];
  for (let i = 0; i < 60; i++) {
    await key('Tab', 'Tab', 9);
    const now = await desc();
    need(now.tag !== 'BODY' && now.tag !== 'HTML', 'Tab ' + (i + 1) + ' fell back to the page body inside the chooser');
    need(now.inPicker, 'Tab ' + (i + 1) + ' left the chooser: ' + JSON.stringify(now));
    if (!visited.includes(now.id || now.text)) visited.push(now.id || now.text);
    if (now.id === first.id) break;
  }
  need(visited.includes(first.id) && visited.length > allPicks.length, 'Tab did not cycle through the whole chooser in 60 presses: ' + JSON.stringify(visited));
  for (const id of allPicks) need(visited.includes(id), '60 Tabs in the chooser never reached #' + id + ' (visited: ' + visited.join(', ') + ')');
  // Shift+Tab from the first pick goes back to the ×, and from
  // the × it wraps to the last control ("Choose no family").
  await run(`document.querySelector('#familyPicker .family-pick wa-button').focus()`);
  await key('Tab', 'Tab', 9, true);
  const back = await desc();
  need(back.inPicker && back.id === '' && back.text === '', 'Shift+Tab from the first pick did not go to the chooser cross: ' + JSON.stringify(back));
  await key('Tab', 'Tab', 9, true);
  const wrapped = await desc();
  need(wrapped.inPicker && !wrapped.id.startsWith('familyPick-') && wrapped.text === 'Choose no family', 'Shift+Tab from the cross did not wrap to the last chooser control: ' + JSON.stringify(wrapped));
  // Enter on a pick chooses that family, by keyboard alone. The
  // second pick (living families come first) rather than the last:
  // choosing a died-out family opens its tree over the panel.
  await run(`document.querySelector('#familyPicker .family-pick wa-button').focus()`);
  await key('Tab', 'Tab', 9);
  const chosen = await desc();
  need(chosen.id.startsWith('familyPick-'), 'Shift+Tab from the last control did not land on a pick: ' + JSON.stringify(chosen));
  await key('Enter', 'Enter', 13);
  await until(`document.getElementById('familyPicker').hidden`, 'Enter on a pick closed the chooser');
  need(await run(`document.getElementById('myFamily').getAttribute('aria-pressed') === 'true'`), 'Enter on a pick did not press My family');
  const remembered = await run(`JSON.parse(localStorage.getItem('oe-my-family') || 'null')`);
  need(remembered && String(remembered.id) === chosen.id.slice('familyPick-'.length), 'Enter on a pick remembered the wrong family: ' + JSON.stringify(remembered) + ' for ' + chosen.id);
  // Escape still closes a reopened chooser with the focus back on My family.
  await click(`document.getElementById('myFamily')`, 'the My family button again');
  await until(`!document.getElementById('familyPicker').hidden && document.querySelectorAll('#familyPicker .family-pick wa-button').length > 0`, 'the chooser again');
  await key('Escape', 'Escape', 27);
  await until(`document.getElementById('familyPicker').hidden`, 'Escape closed the chooser');
  need(await run(`document.activeElement.id === 'myFamily'`), 'Escape from the chooser did not return focus to My family: ' + await run(`document.activeElement.id`));
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': ' + allPicks.length + ' picks tabbable, focus enters the chooser, Tab cycles and wraps, Enter chooses #' + chosen.id + ', Escape returns focus');
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9481}" "$S" "$TMP" 1280 800 desktop || die "the desktop leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9482}" "$S" "$TMP" 390 844 phone || die "the phone leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: wa-family-picker-keyboard (fault 14 at 1280x800 and 390x844)"

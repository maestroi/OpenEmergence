#!/bin/sh
# checks/wa-person-fixes.sh — the four faults found after part 3 of the
# panels goal, each legged here so it fails until its fault is fixed.
# Seed 1, 57600 ticks (--llm stub), served RUNNING (not paused), in a
# real headless browser at 1280x800 and 390x844:
#   10. With focus on a relative and text marked in a life-story line,
#       the panel scrolled halfway stays at that scroll position
#       through 15 seconds of live refreshes.
#   11. Pressing the underlined family name opens Families, and
#       Escape closes it with the focus back on the family-name
#       button, not on the Families button in the header.
#   12. Pressing Escape with focus on a relative goes back one step
#       to the villager list and focuses the villager's row (the x
#       button, not Escape, returns the focus to Inspector).
#   13. The "Follow" button reads clearly: its text contrasts with
#       its own box, like "My person" and "My family" beside it.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8978}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
"$TMP/oe" run --seed 1 --ticks 57600 --llm stub --rules checks/before-land.json --save "$TMP/day400.json" >/dev/null 2>&1 || die "the day-400 village could not be played"
"$TMP/oe" serve --load "$TMP/day400.json" --port "$PORT" --llm stub >"$TMP/log" 2>&1 & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
# Deliberately not paused: fault 10 is the panel drifting while the
# village runs and the numbers change under it.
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
  const key = async (name2, code2, vk) => { await send('Input.dispatchKeyEvent', { type: 'keyDown', key: name2, code: code2, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk }); await send('Input.dispatchKeyEvent', { type: 'keyUp', key: name2, code: code2, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk }); await sleep(300); };
  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: +width, height: +height, deviceScaleFactor: 1, mobile: +width < 500 });
  await send('Page.navigate', { url });
  await until(`!!document.querySelector('canvas') && !!document.getElementById('familiesBtn') && !!customElements.get('wa-button')`, 'the page with its parts');
  await click(`document.getElementById('listTab')`, 'the Villagers tab');
  await until(`document.querySelectorAll('#villager-list .villager-row').length > 0`, 'the villagers list');
  await click(`document.querySelector('#villager-list .villager-row')`, 'the first villager row');
  await until(`document.querySelectorAll('#life ol li').length >= 3 && document.querySelectorAll('#life .kin wa-button').length > 0 && !!document.querySelector('#sel .family-name')`, 'the life story with relatives');
  const selId = await run(`selected ?? null`);
  need(selId !== null, 'no villager is selected');
  // Fault 13: the Follow button's text contrasts with its own box.
  const followStyle = await run(`(()=>{ const inner = document.getElementById('follow').shadowRoot.querySelector('button'); const cs = getComputedStyle(inner);
    const rgb = s => s.match(/\\d+/g).map(Number); const bg = rgb(cs.backgroundColor), fg = rgb(cs.color);
    const lum = c => { const f = v => { v /= 255; return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4); }; return 0.2126 * f(c[0]) + 0.7152 * f(c[1]) + 0.0722 * f(c[2]); };
    const ratio = (Math.max(lum(bg), lum(fg)) + 0.05) / (Math.min(lum(bg), lum(fg)) + 0.05);
    return { bg, fg, ratio }; })()`);
  need(followStyle.ratio >= 4.5, 'the Follow button is hard to read: text ' + followStyle.fg + ' on box ' + followStyle.bg + ' (contrast ' + followStyle.ratio.toFixed(2) + ':1, want at least 4.5:1)');
  // Fault 10: halfway scroll, focus on a relative, marked text in a
  // story line, while the village runs.
  const setup = await run(`(()=>{ const kin = document.querySelector('#life .kin wa-button'); kin.focus(); const p = document.getElementById('person'); p.scrollTop = Math.round((p.scrollHeight - p.clientHeight) / 2); const li = document.querySelector('#life ol li'); li.__marker = 42; const range = document.createRange(); range.selectNodeContents(li); const sel = getSelection(); sel.removeAllRanges(); sel.addRange(range); return { id: kin.id, scrollTop: p.scrollTop, text: sel.toString() }; })()`);
  need(await run(`document.activeElement.id === '${setup.id}'`), 'the relative did not take focus');
  need(await run(`getSelection().toString().length > 0`), 'the story line did not take marked text');
  for (let i = 0; i < 30; i++) {
    await sleep(500);
    const now = await run(`({ focus: document.activeElement.id, scrollTop: document.getElementById('person').scrollTop, text: getSelection().toString(), marker: document.querySelector('#life ol li')?.__marker ?? null })`);
    need(now.focus === setup.id, 'fault 10: focus left the relative during live refresh ' + (i + 1) + ': now ' + now.focus + ', want ' + setup.id);
    need(Math.abs(now.scrollTop - setup.scrollTop) <= 2, 'fault 10: the panel drifted during live refresh ' + (i + 1) + ': scrollTop ' + now.scrollTop + ', want ' + setup.scrollTop);
    need(now.text === setup.text, 'fault 10: the marked text changed during live refresh ' + (i + 1));
    need(now.marker === 42, 'fault 10: a story line was rebuilt during live refresh ' + (i + 1));
  }
  // Fault 11: the underlined family name opens Families; Escape
  // closes it with the focus back on that button.
  await click(`document.querySelector('#sel .family-name')`, 'the underlined family name');
  await until(`!document.getElementById('families').hidden && document.querySelectorAll('#familiesList .family-row').length > 0`, 'Families opened from the family name');
  await key('Escape', 'Escape', 27);
  await until(`document.getElementById('families').hidden`, 'Escape closed Families');
  need(await run(`document.activeElement.id === 'familyNameBtn'`), 'fault 11: Escape from Families did not return focus to the family-name button: ' + await run(`document.activeElement.id`));
  need(await run(`!document.getElementById('person').hidden`), 'fault 11: Escape from Families closed the villager panel');
  // Fault 12: Escape with focus on a relative goes back one step to
  // the villager list and focuses the villager's row.
  await run(`(()=>{ const kin = document.querySelector('#life .kin wa-button'); kin.focus(); return kin.id; })()`);
  await key('Escape', 'Escape', 27);
  await until(`!document.getElementById('villager-list').hidden && document.getElementById('person').hidden`, 'Escape went back to the villager list');
  need(await run(`document.activeElement.id === 'vrow-${selId}'`), 'fault 12: Escape did not return focus to the villager row: ' + await run(`document.activeElement.id`));
  // One more Escape closes the panel, and the focus goes to Inspector.
  await key('Escape', 'Escape', 27);
  await until(`document.getElementById('panel').hidden`, 'the second Escape closed the panel');
  need(await run(`document.activeElement.id === 'inspect'`), 'fault 12: closing the panel did not return focus to Inspector: ' + await run(`document.activeElement.id`));
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': scroll stayed put for 15s running, Follow contrast ' + followStyle.ratio.toFixed(2) + ':1, Families Escape back to the family name, panel Escape back to the villager row');
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9371}" "$S" "$TMP" 1280 800 desktop || die "the desktop leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9372}" "$S" "$TMP" 390 844 phone || die "the phone leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: wa-person-fixes (faults 10, 11, 12 and 13 at 1280x800 and 390x844)"

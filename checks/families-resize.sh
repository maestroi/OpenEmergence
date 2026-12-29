#!/bin/sh
# checks/families-resize.sh — fault 9: resizing the window while
# Families is open must move the open panel with it. Opened at
# 1280x800 and then made 390x844, the panel must become the phone
# sheet from below (inside the 844px window, last row reachable
# after scrolling to the bottom); widened back to 1280x800 it
# must become the side panel below the header again, with the
# header usable. Repeated, both ways. Seed 1, day 100, paused,
# in a real headless browser.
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
"$TMP/oe" run --seed 1 --ticks 14400 --llm stub --rules checks/before-land.json --save "$TMP/day100.json" >/dev/null 2>&1 || die "the day-100 village could not be played"
"$TMP/oe" serve --load "$TMP/day100.json" --port "$PORT" --llm stub >"$TMP/log" 2>&1 & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
curl -sf -X POST "$S/api/pause" >/dev/null || die "the server would not pause"
cat > "$TMP/drive.js" <<'JS'
const { spawn } = require('child_process');
const [chrome, port, url, tmp] = process.argv.slice(2);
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
  const click = async (find, what) => {
    const at = await run(`(() => { const e = ${find}; if (!e) return null; e.scrollIntoView({block:'nearest'}); const r = e.getBoundingClientRect(), x = r.x+r.width/2, y = r.y+r.height/2;
      const hit = document.elementFromPoint(x, y); let root = hit; while (root && root.getRootNode && root.getRootNode() !== root && root.getRootNode().host) root = root.getRootNode().host;
      return (e.contains(hit) || e === hit || e === root || (e.shadowRoot && e.shadowRoot.contains(hit))) ? [x, y] : null })()`);
    need(at, what + ' cannot be clicked');
    for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: at[0], y: at[1], button: 'left', clickCount: 1 });
    await sleep(300);
  };
  const key = async (name2, code2, vk) => { await send('Input.dispatchKeyEvent', { type: 'keyDown', key: name2, code: code2, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk }); await send('Input.dispatchKeyEvent', { type: 'keyUp', key: name2, code: code2, windowsVirtualKeyCode: vk, nativeVirtualKeyCode: vk }); await sleep(450); };
  const resize = async (width, height) => { await send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: width < 500 }); await sleep(250); };
  const state = () => run(`(()=>{ const f = document.getElementById('families'); const d = f.shadowRoot.querySelector('dialog'); const r = d.getBoundingClientRect();
    return { placement: f.placement, open: f.open, hidden: f.hidden, modal: d.open ? (d.matches(':modal') ? 'modal' : 'non-modal') : 'closed',
      left: r.left, top: r.top, right: r.right, bottom: r.bottom, width: r.width, height: r.height,
      innerWidth, innerHeight, headerH: parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--header-h')) || 0,
      focusId: document.activeElement ? (document.activeElement.id || document.activeElement.tagName) : '' }; })()`);
  const expectDesktop = async what => {
    let last;
    for (let t = 0; t < 40; t++) {
      last = await state();
      if (last.placement === 'end' && last.open && !last.hidden && last.modal === 'non-modal' &&
          last.right >= last.innerWidth - 1 && last.width >= 300 && last.width <= 500 &&
          last.top >= last.headerH - 2 && last.top <= last.headerH + 2 && last.bottom <= last.innerHeight + 1)
        return last;
      await sleep(150);
    }
    throw new Error('not the wide side panel after ' + what + ': ' + JSON.stringify(last));
  };
  const expectPhone = async what => {
    let last;
    for (let t = 0; t < 40; t++) {
      last = await state();
      if (last.placement === 'bottom' && last.open && !last.hidden && last.modal === 'modal' &&
          last.left >= 0 && last.left <= 16 && last.right >= last.innerWidth - 16 && last.right <= last.innerWidth &&
          last.bottom >= last.innerHeight - 1 && last.bottom <= last.innerHeight + 1 &&
          last.top >= last.headerH - 1 && last.top <= last.headerH + 16)
        return last;
      await sleep(150);
    }
    throw new Error('not the phone sheet after ' + what + ': ' + JSON.stringify(last));
  };
  const focusRow = async () => {
    const id = await run(`(()=>{ const rows = [...document.querySelectorAll('#familiesList .family-row')]; const row = rows[Math.min(2, rows.length - 1)]; row.scrollIntoView({block:'nearest'}); row.focus(); return row.id; })()`);
    await sleep(200);
    need(await run(`document.activeElement.id`) === id, 'focus did not land on ' + id);
    return id;
  };
  const lastRowOnScreen = async what => {
    await run(`document.getElementById('familiesPanel').scrollTop = document.getElementById('familiesPanel').scrollHeight`);
    await sleep(400); // let a poll pass: it must not snap the scroll back
    const got = await run(`(()=>{ const last = [...document.querySelectorAll('#familiesList li')].pop().getBoundingClientRect();
      const panel = document.getElementById('familiesPanel');
      return { top: last.top, bottom: last.bottom, innerHeight, scrollTop: panel.scrollTop, max: panel.scrollHeight - panel.clientHeight }; })()`);
    need(got.scrollTop >= got.max - 2, 'scrolling to the bottom snapped back after ' + what + ': ' + JSON.stringify(got));
    need(got.top >= 0 && got.bottom <= got.innerHeight + 1,
      'the last family row is at ' + got.top.toFixed(0) + '..' + got.bottom.toFixed(0) + ' in a ' + got.innerHeight + 'px window after ' + what);
  };
  const headerUsable = async what => {
    const hit = await run(`(()=>{ const e = document.getElementById('pause'); const r = e.getBoundingClientRect(); const h = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2); return h ? (h.id || h.tagName) : 'none'; })()`);
    need(hit === 'pause', 'the Pause button is covered after ' + what + ': elementFromPoint hits ' + hit);
  };
  await send('Runtime.enable'); await send('Page.enable');
  await resize(1280, 800);
  await send('Page.navigate', { url });
  await until(`!!state && !!document.getElementById('familiesBtn') && !!customElements.get('wa-drawer')`, 'the page');
  await sleep(400);
  await click(`document.getElementById('familiesBtn')`, 'the Families button');
  await until(`!document.getElementById('families').hidden && document.querySelectorAll('#familiesList .family-row').length > 0`, 'the families list at 1280x800');
  await expectDesktop('opening at 1280x800');
  // Desktop -> phone, twice, then phone -> desktop, twice.
  for (let cycle = 1; cycle <= 2; cycle++) {
    const focusId = await focusRow();
    await resize(390, 844);
    const phone = await expectPhone('resizing to 390x844 (cycle ' + cycle + ')');
    console.log('cycle ' + cycle + ' phone: ' + JSON.stringify(phone));
    need(await run(`document.activeElement.id`) === focusId,
      'focus left the row ' + focusId + ' when resizing to a phone: ' + await run(`document.activeElement.id`));
    await lastRowOnScreen('resizing to 390x844 (cycle ' + cycle + ')');
    const focusId2 = await focusRow();
    await resize(1280, 800);
    const desktop = await expectDesktop('resizing back to 1280x800 (cycle ' + cycle + ')');
    console.log('cycle ' + cycle + ' desktop: ' + JSON.stringify(desktop));
    need(await run(`document.activeElement.id`) === focusId2,
      'focus left the row ' + focusId2 + ' when resizing back to a wide window: ' + await run(`document.activeElement.id`));
    await headerUsable('resizing back to 1280x800 (cycle ' + cycle + ')');
  }
  // The drawer still closes with Escape after all the resizing.
  await key('Escape', 'Escape', 27);
  await until(`document.getElementById('families').hidden`, 'Escape closes the panel after the resizes');
  need(await run(`document.activeElement.id === 'familiesBtn'`), 'Escape after the resizes did not return focus to the Families button');
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS: the open Families panel becomes the phone sheet and the side panel as the window resizes, both ways, twice');
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9388}" "$S" "$TMP" || die "the resize leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: families-resize (open panel follows the window, both ways)"

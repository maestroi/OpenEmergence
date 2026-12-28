#!/bin/sh
# checks/family-rename.sh — GOAL.md outcome 6, in a real browser: in the
# admin panel a person gives a family a name of their own, and it is
# everywhere at once — the list, the state, the tree and a new feed
# line; a duplicate or a name with HTML is refused with a reason the
# page shows; and with an admin password the rename needs the login
# like the other admin buttons. The world is a saved village on day 10.
# Pictures: OUT (or the evidence directory).
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8952}; PORT2=${PORT2:-8953}; S="http://localhost:$PORT"; S2="http://localhost:$PORT2"
SERVE=; SERVE2=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; [ -n "$SERVE2" ] && kill "$SERVE2" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
"$TMP/oe" run --seed 1 --ticks 1440 --llm stub --save "$TMP/day10.json" >/dev/null 2>&1 || die "the village could not be played"
cd "$TMP" || die "cannot enter the temp dir"
"$TMP/oe" serve --load "$TMP/day10.json" --port "$PORT" >"$TMP/log" 2>&1 & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
curl -sf -X POST "$S/api/pause" >/dev/null
cat > "$TMP/drive.js" <<'JS'
const { spawn } = require('child_process'), fs = require('fs');
const [chrome, port, url, out, tmp, mode] = process.argv.slice(2);
const ch = spawn(chrome, ['--no-sandbox', '--remote-debugging-port=' + port, '--user-data-dir=' + tmp + '/profile-' + mode, 'about:blank'], { stdio: 'ignore' });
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
    // The refused renames answer 400 and the logged-out ones 401 on
    // purpose: those log entries are what this check is testing.
    if (m.method === 'Log.entryAdded' && m.params.entry.level === 'error' && !/status of (400|401)/.test(m.params.entry.text)) errors.push(m.params.entry.text);
  };
  const send = (method, params = {}) => new Promise(r => { wait.set(++n, r); ws.send(JSON.stringify({ id: n, method, params })); });
  const run = async code => { const r = await send('Runtime.evaluate', { expression: code, returnByValue: true, awaitPromise: true }); need(!r.exceptionDetails, code + ': ' + r.exceptionDetails?.exception?.description); return r.result.value; };
  const until = async (code, what) => { for (let t = 0; t < 80; t++) { if (await run(code).catch(() => false)) return; await sleep(150); } throw new Error('never: ' + what); };
  const click = async (find, what) => {
    const at = await run(`(() => { const e = ${find}; if (!e) return null; e.scrollIntoView({block:'nearest'}); const r = e.getBoundingClientRect(), x = r.x+r.width/2, y = r.y+r.height/2;
      return e.contains(document.elementFromPoint(x, y)) ? [x, y, r.height] : null })()`);
    need(at, what + ' cannot be clicked');
    for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: at[0], y: at[1], button: 'left', clickCount: 1 });
    await sleep(300);
    return at[2];
  };
  const picture = async name => fs.writeFileSync(`${out}/family-rename.${mode}.${name}.png`, Buffer.from((await send('Page.captureScreenshot', { format: 'png' })).data, 'base64'));
  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: 1280, height: 800, deviceScaleFactor: 1, mobile: false });
  await send('Page.navigate', { url });
  await until(`!!state && !!document.querySelector('canvas')`, 'the page');
  await click(`document.getElementById('adminToggle')`, 'the Admin button');
  await until(`document.body.classList.contains('admin-open') && document.querySelectorAll('#admin-family-rename-family option').length > 0`, 'the rename form');
  const families = await run(`fetch('/api/families').then(r => r.json())`);
  const target = families.families[0];
  need(target, 'no families to rename');
  const rename = async (id, name) => {
    await run(`document.getElementById('admin-family-rename-family').value = ${JSON.stringify(String(id))}`);
    await run(`document.getElementById('admin-family-rename-name').value = ${JSON.stringify(name)}`);
    await click(`document.getElementById('admin-family-rename-do')`, 'Rename family');
    await sleep(300);
    return run(`document.getElementById('admin-family-rename-note').textContent`);
  };
  if (mode === 'login') {
    let note = await rename(target.id, 'Thistledown');
    need(note.includes('needs login'), 'a rename without login did not say so: ' + note);
    need((await run(`fetch('/api/families').then(r => r.json())`)).families.find(f => f.id === target.id).name === target.name, 'the rename went through without a login');
    await run(`document.getElementById('admin-login-password').value = 'hunter2'`);
    await click(`document.getElementById('admin-login-do')`, 'Login');
    await until(`document.getElementById('admin-login-note').textContent.includes('logged in')`, 'the login');
    note = await rename(target.id, 'Thistledown');
    need(note.includes('renamed'), 'the rename after login did not work: ' + note);
    await picture('logged-in');
  } else {
    const old = target.name;
    let note = await rename(target.id, 'Willowmere');
    need(note.includes('renamed'), 'the rename did not work: ' + note);
    await picture('renamed');
    // Everywhere at once: list, state, tree and a new feed line.
    need((await run(`fetch('/api/families').then(r => r.json())`)).families.find(f => f.id === target.id).name === 'Willowmere', 'the list does not carry the new name');
    need(await run(`fetch('/api/state').then(r => r.json()).then(s => s.villagers.some(v => v.family_id === ${target.id} && v.family_name === 'Willowmere'))`), 'the state does not carry the new name');
    need((await run(`fetch('/api/family-tree?family=${target.id}').then(r => r.json())`)).family.name === 'Willowmere', 'the tree does not carry the new name');
    need(await run(`fetch('/api/state').then(r => r.json()).then(s => (s.feed || []).some(l => l.includes('renamed the ' + ${JSON.stringify(old)} + ' family to Willowmere')))`), 'the feed does not say the family was renamed');
    // A name another family has is refused, with its reason on the page.
    note = await rename(families.families[1].id, 'Willowmere');
    need(note.includes('already used by another family'), 'a duplicate name was not refused with its reason: ' + note);
    // HTML is refused, and typed text never becomes HTML.
    note = await rename(target.id, '<b>Bo</b>');
    need(note.includes('may only use letters'), 'an HTML name was not refused: ' + note);
    need(!await run(`!!document.querySelector('#admin-family-rename-note b')`), 'a typed name became HTML in the note');
    // A short name is refused too.
    note = await rename(target.id, 'X');
    need(note.includes('2 to 20 letters'), 'a one-letter name was not refused: ' + note);
    need((await run(`fetch('/api/families').then(r => r.json())`)).families.find(f => f.id === target.id).name === 'Willowmere', 'a refused rename changed the name');
  }
  need(!errors.length, 'page errors: ' + errors.join(' | '));
  console.log('PASS family-rename (' + mode + ')');
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9352}" "$S" "$OUT" "$TMP" open || die "the open rename leg failed"
# Survives a save, a load and a restart. With --load, /api/save writes
# back to the file it was loaded from, so the restart loads that file.
curl -sf -X POST "$S/api/save" >/dev/null || die "the save failed"
kill "$SERVE" 2>/dev/null; SERVE=
"$TMP/oe" serve --load "$TMP/day10.json" --port "$PORT" >"$TMP/log2" 2>&1 & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no restarted server: $(tail -3 "$TMP/log2")"; sleep 0.2; done
curl -sf "$S/api/families" | grep -q '"name":"Willowmere"' || die "the rename did not survive a save, a load and a restart"
kill "$SERVE" 2>/dev/null; SERVE=
# With a password, the rename needs the login.
OPENEMERGENCE_ADMIN_PASSWORD=hunter2 "$TMP/oe" serve --load "$TMP/day10.json" --port "$PORT2" >"$TMP/log3" 2>&1 & SERVE2=$!
i=0; until curl -sf "$S2/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no password server: $(tail -3 "$TMP/log3")"; sleep 0.2; done
node "$TMP/drive.js" "$CHROME" "${CDP2:-9353}" "$S2" "$OUT" "$TMP" login || die "the login rename leg failed"
kill "$SERVE2" 2>/dev/null; SERVE2=
echo "PASS: family rename in the admin panel, everywhere at once, with login, surviving save, load and restart"

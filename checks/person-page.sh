#!/bin/sh
# checks/person-page.sh — "My person" in a real browser, at 1280x800 and 390x844:
# pick somebody, come back to the card, close it for good, read the story of
# somebody dead, follow a relative, and be told that the village was started
# again. Names go on the page as text. The world is a saved village on day 125, when
# the first people have died. Pictures: OUT (or the evidence directory).
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8937}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
"$TMP/oe" run --seed 1 --ticks 18000 --llm stub --rules checks/short-lives.json --save "$TMP/plain.json" >/dev/null 2>&1 || die "the village could not be played"
# One living child of a dead parent gets a name that is HTML.
python3 - "$TMP" <<'PY' || die "the save has nobody to test with"
import json, sys
d = json.load(open(sys.argv[1] + "/plain.json"))
people = {p["id"]: p for p in d["lives"]["people"]}
dead = {i for i, p in people.items() if any(" died " in e for e in p.get("events", []))}
end = lambda i: int(people[i]["events"][-1].split()[0])
late = [i for i in sorted(dead, key=end) if any(i in p.get("parents", []) and j not in dead for j, p in people.items())]
gone = [i for i in late if d["tick"] - end(i) > 11 * 144]
fresh = [i for i in late if i not in d["lives"]["places"] or d["tick"] - end(i) < 9 * 144][-1]
kid = next(j for j, p in people.items() if fresh in p.get("parents", []) and j not in dead)
old, new = people[kid]["name"], "<b class=xss>Bo</b>"
text = json.dumps(d).replace(json.dumps(old), json.dumps(new))
open(sys.argv[1] + "/save.json", "w").write(text)
json.dump({"fresh": fresh, "gone": gone[-1] if gone else fresh, "kid": kid, "name": new}, open(sys.argv[1] + "/who.json", "w"))
PY
"$TMP/oe" serve --load "$TMP/save.json" --port "$PORT" --autosave "$TMP/autosave" >"$TMP/log" 2>&1 & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
curl -sf -X POST "$S/api/pause" >/dev/null
cat > "$TMP/drive.js" <<'JS'
const { spawn } = require('child_process'), fs = require('fs');
const [chrome, port, url, out, tmp] = process.argv.slice(2);
const who = JSON.parse(fs.readFileSync(tmp + '/who.json'));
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
  const until = async (code, what) => { for (let t = 0; t < 60; t++) { if (await run(code).catch(() => false)) return; await sleep(150); } throw new Error('never: ' + what + ' | card: ' + await text('#away') + ' | life: ' + await text('#life')); };
  const text = sel => run(`document.querySelector(${JSON.stringify(sel)})?.textContent || ''`);
  const click = async (find, what) => { // a real click, on what is really on top there
    const at = await run(`(() => { const e = ${find}; if (!e) return null; e.scrollIntoView({block:'nearest'}); const r = e.getBoundingClientRect(), x = r.x+r.width/2, y = r.y+r.height/2;
      const hit = document.elementFromPoint(x, y); let root = hit; while (root && root.getRootNode && root.getRootNode() !== root && root.getRootNode().host) root = root.getRootNode().host;
      return (e.contains(hit) || e === hit || e === root || (e.shadowRoot && e.shadowRoot.contains(hit))) ? [x, y, r.height] : null })()`);
    need(at, what + ' cannot be clicked');
    for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: at[0], y: at[1], button: 'left', clickCount: 1 });
    await sleep(250);
    return at[2];
  };
  const byText = (sel, t) => `[...document.querySelectorAll(${JSON.stringify(sel)})].find(e => e.textContent.includes(${JSON.stringify(t)}))`;
  const picture = async name => fs.writeFileSync(`${out}/person.${name}.png`, Buffer.from((await send('Page.captureScreenshot', { format: 'png' })).data, 'base64'));
  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  const open = async () => {
    await send('Page.navigate', { url });
    await until(`!!state && !!document.querySelector('canvas') && typeof lifePanel === 'function'`, 'the page');
    await sleep(700);
  };
  // Set from a page without scripts: the real one writes its own visit down when it goes.
  const blank = async () => { await send('Page.navigate', { url: url + '/healthz' }); await until(`location.pathname === '/healthz' && document.readyState === 'complete'`, 'the blank page'); };
  const store = async (id, days) => { await blank(); const s = await run(`fetch('/api/life?person=${id}').then(r => r.json())`);
    await run(`localStorage.setItem('oe-my-person', ${JSON.stringify(JSON.stringify({ village: s.village, id, name: s.person.name, since: s.person.since, seen: s.tick - days * 144 }))})`); return s; };

  for (const [size, width, height, mobile] of [['desktop', 1280, 800, false], ['phone', 390, 844, true]]) {
    await send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile });
    await blank(); await run('localStorage.clear()'); await open();
    need(await run(`document.getElementById('away').hidden && document.getElementById('myChip').hidden`), 'a card for somebody who follows nobody');

    // Pick somebody who lives.
    const alive = await run(`(async () => { let best = [0]; for (const v of state.villagers.filter(v => v.action !== 'grave' && !v.name.includes('<'))) { const s = await (await fetch('/api/life?villager=' + v.id)).json(); if (s.story.length > best[0]) best = [s.story.length, v.id, v.name, s.person.id]; } return best; })()`);
    if (mobile) await click(`document.getElementById('listTab')`, 'the Villagers tab');
    await click(`document.getElementById('vrow-${alive[1]}')`, 'the row of ' + alive[2]);
    await until(`document.querySelectorAll('#life li').length === ${alive[0]}`, 'the story of ' + alive[2]);
    need(await click(`document.getElementById('mine')`, 'My person') >= (mobile ? 44 : 30), 'the button is too small');
    need(await run(`document.getElementById('mine').getAttribute('aria-pressed') === 'true'`), 'not picked');
    await picture(size + '.panel');
    await run(`document.querySelector('#life h3').scrollIntoView()`); await picture(size + '.story');
    await open();
    need(await run(`document.getElementById('away').hidden`), 'a card without anything new: ' + await text('#away'));
    await until(`!document.getElementById('myChip').hidden`, 'the name on the map');

    // Come back after 25 days.
    await store(alive[3], 25); await open();
    await until(`!document.getElementById('away').hidden`, 'the card');
    const lines = await run(`document.querySelectorAll('#away li').length`);
    need(lines >= 3 && lines <= 6, lines + ' lines on the card');
    await picture(size + '.card');
    await open(); await until(`!document.getElementById('away').hidden`, 'the card that nobody closed');
    await click(`document.querySelector('#away .shut')`, 'the cross');
    await open(); need(await run(`document.getElementById('away').hidden`), 'the closed card came back');
    await click(`document.getElementById('myChip')`, 'the name on the map');
    await until(`document.querySelectorAll('#life li').length === ${alive[0]}`, 'the story by the name on the map');

    // Somebody who died, with a living child whose name is HTML.
    await store(who.fresh, 12); await open();
    await until(`document.getElementById('away').textContent.includes('no longer alive')`, 'the news of the death');
    await picture(size + '.died');
    await click(byText('#away wa-button', 'Read the life story'), 'the story');
    await until(`/died of|no longer|exhaustion/.test(document.getElementById('life').textContent)`, 'how they died');
    await run(`document.querySelector('#life h3').scrollIntoView()`); await picture(size + '.dead');
    need((await text('#life')).includes(who.name), 'the name is not there as text');
    need(await run(`!document.querySelector('#life .xss, #away .xss, #myChip .xss')`), 'a name is HTML');
    await click(byText('#life .kin wa-button', who.name), 'the child');
    await until(`document.querySelector('#sel .title')?.textContent.includes(${JSON.stringify(who.name)})`, 'the child in the panel');

    // The card also makes that child my person.
    await store(who.fresh, 12); await open();
    await until(`!document.getElementById('away').hidden`, 'the card about the death');
    await click(byText('#away wa-button', 'Follow ' + who.name), 'Follow the child');
    await until(`JSON.parse(localStorage.getItem('oe-my-person')).id === ${who.kid}`, 'the child as my person');

    // Somebody whose grave is gone.
    await store(who.gone, 0); await open();
    await click(`document.getElementById('myChip')`, 'the name on the map');
    await until(`document.getElementById('person').classList.contains('past') && document.querySelectorAll('#life li').length > 2`, 'the story of somebody whose grave is gone');
    await picture(size + '.past');
    need(await run(`document.documentElement.scrollWidth <= innerWidth`), 'the page scrolls sideways');
  }
  // Started again, in front of a page that is open.
  await run(`fetch('/api/admin/world', { method: 'POST', body: JSON.stringify({ seed: 1, villagers: 20 }) })`);
  await until(`document.getElementById('away').textContent.includes('started again')`, 'that the village was started again');
  await until(`document.getElementById('life').textContent === ''`, 'an end to the story from the old village');
  await sleep(300); await picture('phone.again');
  await click(byText('#away wa-button', 'Pick somebody new'), 'Pick somebody new');
  need(await run(`!document.getElementById('villager-list').hidden && !localStorage.getItem('oe-my-person')`), 'no list to pick from');
  need(!errors.length, 'page errors: ' + errors.join(' | '));
  console.log('PASS: person-page.sh, pictures in ' + out);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9337}" "$S" "$OUT" "$TMP"

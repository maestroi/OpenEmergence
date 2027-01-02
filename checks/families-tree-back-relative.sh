#!/bin/sh
# checks/families-tree-back-relative.sh — fault 24, the way back
# after following a relative: opening Ives from Families, pressing
# Remy in the tree, then following her partner Hugo in the Family
# list must keep the "← Back to the family tree" button (on a phone
# the Families box also stays reachable from it), and pressing it
# must return to the tree; the same from a living person followed
# to a living relative. Seen to fail before the fix: the Back
# button was there for Remy herself and disappeared for Hugo.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8979}; S="http://localhost:$PORT"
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
FACTS=$(node checks/tree-facts.mjs "$S") || die "no family to look at"; export FACTS
cat > "$TMP/drive.js" <<'JS'
const { spawn } = require('child_process');
const [chrome, port, url, out, tmp, width, height, name] = process.argv.slice(2);
const F = JSON.parse(process.env.FACTS);
const ch = spawn(chrome, ['--no-sandbox', '--remote-debugging-port=' + port, '--user-data-dir=' + tmp + '/profile-' + name, 'about:blank'], { stdio: 'ignore' });
const sleep = ms => new Promise(r => setTimeout(r, ms));
const need = (ok, what) => { if (!ok) throw new Error(what); };
(async () => {
  let page;
  for (let t = 0; t < 50 && !page; t++) { await sleep(200); page = await fetch(`http://127.0.0.1:${port}/json`).then(r => r.json()).then(l => l.find(p => p.type === 'page')).catch(() => null); }
  need(page, 'no chrome page');
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise(r => { ws.onopen = r; });
  let n = 0; const wait = new Map(), errors = [];
  ws.onmessage = e => { const m = JSON.parse(e.data); if (wait.has(m.id)) { wait.get(m.id)(m.result); wait.delete(m.id); } if (m.method === 'Runtime.exceptionThrown') errors.push(m.params.exceptionDetails.exception?.description || m.params.exceptionDetails.text); if (m.method === 'Runtime.consoleAPICalled' && m.params.type === 'error') errors.push(m.params.args.map(a => a.value).join(' ')); };
  const send = (method, params = {}) => new Promise(r => { wait.set(++n, r); ws.send(JSON.stringify({ id: n, method, params })); });
  const run = async code => { const r = await send('Runtime.evaluate', { expression: code, returnByValue: true, awaitPromise: true }); need(!r.exceptionDetails, code + ': ' + r.exceptionDetails?.exception?.description); return r.result.value; };
  const until = async (code, what) => { for (let t = 0; t < 100; t++) { if (await run(code).catch(() => false)) return; await sleep(150); } throw new Error('never: ' + what); };
  const click = async (find, what) => {
    const at = await run(`(() => { const e = ${find}; if (!e) return null; e.scrollIntoView({block:'nearest'}); const r = e.getBoundingClientRect(), x = r.x+r.width/2, y = r.y+r.height/2; const hit = document.elementFromPoint(x, y); let root = hit; while (root && root.getRootNode && root.getRootNode() !== root && root.getRootNode().host) root = root.getRootNode().host;
      return (e.contains(hit) || e === hit || e === root || (e.shadowRoot && e.shadowRoot.contains(hit))) ? [x, y] : null })()`);
    need(at, what + ' cannot be clicked');
    for (const type of ['mousePressed', 'mouseReleased']) await send('Input.dispatchMouseEvent', { type, x: at[0], y: at[1], button: 'left', clickCount: 1 });
    await sleep(300);
  };
  await send('Runtime.enable'); await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: +width, height: +height, deviceScaleFactor: 1, mobile: +width < 500 });
  await send('Page.navigate', { url });
  await until(`!!state && !!document.querySelector('canvas') && !!document.getElementById('familiesBtn')`, 'the page');
  await sleep(500);
  await click(`document.getElementById('familiesBtn')`, 'the Families button');
  await until(`!document.getElementById('families').hidden && document.querySelectorAll('#familiesList li.alive').length > 0`, 'the families list');
  await click(`document.getElementById('family-row-${F.big.id}')`, 'the biggest family');
  await until(`!document.getElementById('familyTree').hidden && document.querySelectorAll('#familyTreeInner .tree-node').length === ${F.big.people}`, 'the biggest tree');
  need(await run(`document.getElementById('tree-${F.founder.id}')?.querySelector('.who').textContent === '${F.founder.name}'`), 'the founder in the tree is not ' + F.founder.name);
  await click(`document.getElementById('tree-${F.founder.id}')`, 'the founder in the tree');
  await until(`!!document.getElementById('treeBack') && document.querySelector('#life h3')?.textContent.includes('${F.founder.name}')`, "Remy's life story");
  // Follow Hugo, Remy's partner, from the Family list: the way back
  // to the tree must stay with her story too.
  await until(`[...document.querySelectorAll('#life .kin wa-button')].some(e => e.textContent.trim().startsWith('${F.founder.partner} ') && e.textContent.includes('partner'))`, "Hugo, Remy's partner, in the Family list");
  await click(`[...document.querySelectorAll('#life .kin wa-button')].find(e => e.textContent.trim().startsWith('${F.founder.partner} ') && e.textContent.includes('partner'))`, 'Hugo in the Family list');
  await until(`!!document.getElementById('treeBack') && document.querySelector('#life h3')?.textContent.includes('${F.founder.partner}')`, "Hugo's life story keeps the way back to the tree");
  await click(`document.getElementById('treeBack')`, 'back to the family tree from Hugo');
  // The story must leave, not just the Families box reappear: wait
  // past a state poll, then demand the panel closed, no story and
  // no stale Back button, the tree shown, and focus in the tree.
  await until(`!document.getElementById('familyTree').hidden && document.querySelectorAll('#familyTreeInner .tree-node').length === ${F.big.people}`, 'the tree after going back from Hugo');
  await sleep(1200);
  need(await run(`document.getElementById('panel').hidden`), 'going back from Hugo left the life-story panel open');
  need(await run(`!document.querySelector('#life h3') && !document.getElementById('treeBack')`), 'going back from Hugo left the life story on screen');
  need(await run(`document.activeElement.id === 'familyTreeBack'`), 'focus did not move into the tree: ' + await run(`document.activeElement.id || document.activeElement.className`));
  // Same way back from a living person followed to a living
  // relative: Kjell from the tree, then their first living relative
  // in the Family list, whose story opens through the villager
  // panel instead of the dead-person story.
  await click(`document.getElementById('tree-${F.living.id}')`, 'a living person in the tree');
  await until(`!!document.getElementById('treeBack')`, "a living person's life story");
  await until(`[...document.querySelectorAll('#life .kin wa-button')].some(e => !e.textContent.includes(', died'))`, 'a living relative in the Family list');
  const relative = await run(`[...document.querySelectorAll('#life .kin wa-button')].find(e => !e.textContent.includes(', died')).textContent.trim().split(' ')[0]`);
  await click(`[...document.querySelectorAll('#life .kin wa-button')].find(e => !e.textContent.includes(', died'))`, 'a living relative in the Family list');
  await until(`!!document.getElementById('treeBack')`, relative + "'s life story keeps the way back to the tree");
  await click(`document.getElementById('treeBack')`, 'back to the family tree from ' + relative);
  await sleep(1200);
  need(await run(`!document.querySelector('#life h3') && !document.getElementById('treeBack')`), 'going back from ' + relative + ' left the life story on screen');
  need(await run(`document.activeElement.id === 'familyTreeBack'`), 'focus did not move into the tree again: ' + await run(`document.activeElement.id || document.activeElement.className`));
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': Back stays after following Remy to Hugo, at ' + width + 'x' + height);
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9379}" "$S" "$OUT" "$TMP" 1280 800 desktop || die "the desktop leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9380}" "$S" "$OUT" "$TMP" 390 844 phone || die "the phone leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: families-tree-back-relative (Back to the tree stays after following a relative)"

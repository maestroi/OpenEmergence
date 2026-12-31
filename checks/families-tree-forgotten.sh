#!/bin/sh
# checks/families-tree-forgotten.sh — fault 19: a tree entry for a
# person the book has forgotten ("somebody / forgotten") must answer
# when pressed — a message that the book has forgotten them, with the
# way back to the tree — not stay silent and leave the panel as it
# was. The village is played for 100 days, then its save is pruned
# exactly as forgetOld prunes it (every dead life dropped, the living
# kept), so the family records still hold the forgotten people.
set -u
cd "$(dirname "$0")/.." || exit 1
OUT=${OUT:-$(git rev-parse --absolute-git-dir)/openloop-evidence}; mkdir -p "$OUT"
TMP=$(mktemp -d); PORT=${PORT:-8993}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
CHROME="$HOME/.local/bin/chrome-headless-shell"
[ -x "$CHROME" ] || die "chrome-headless-shell missing at $CHROME"
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
"$TMP/oe" run --seed 1 --ticks 14400 --llm stub --rules checks/short-lives.json --save "$TMP/day100.json" >/dev/null 2>&1 || die "the day-100 village could not be played"
python3 - "$TMP/day100.json" "$TMP/forgotten.json" <<'PY' || die "could not prune the save to a forgotten book"
import json, sys
d = json.load(open(sys.argv[1]))
people = d["lives"]["people"]
def dead(p):
    return p.get("events") and p["events"][-1].split(" ")[1:2] == ["died"]
kept = [p for p in people if not dead(p)]
if len(kept) == len(people) or len(kept) == 0:
    raise SystemExit("pruning kept %d of %d lives" % (len(kept), len(people)))
d["lives"]["people"] = kept
json.dump(d, open(sys.argv[2], "w"))
PY
"$TMP/oe" serve --load "$TMP/forgotten.json" --port "$PORT" --llm stub >"$TMP/log" 2>&1 & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
curl -sf -X POST "$S/api/pause" >/dev/null || die "the server would not pause"
# Find a family whose tree still holds a forgotten person.
read FAM NODE <<EOF
$(python3 - "$S" <<'PY'
import json, sys, urllib.request
base = sys.argv[1]
fams = json.load(urllib.request.urlopen(base + "/api/families"))["families"]
for f in fams:
    tree = json.load(urllib.request.urlopen(base + "/api/family-tree?family=%d" % f["id"]))
    for row in tree["generations"]:
        for p in row:
            if p.get("forgotten"):
                print(f["id"], p["id"]); sys.exit(0)
sys.exit(1)
PY
)
EOF
[ -n "${FAM:-}" ] && [ -n "${NODE:-}" ] || die "no forgotten person in any tree of the pruned village"
echo "forgotten person $NODE in family $FAM"
cat > "$TMP/drive.js" <<'JS'
const { spawn } = require('child_process');
const [chrome, port, url, out, tmp, width, height, name, fam, node] = process.argv.slice(2);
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
  await until(`!document.getElementById('families').hidden && document.querySelectorAll('#familiesList li').length > 0`, 'the families list');
  await click(`document.getElementById('family-row-${fam}')`, 'the family with a forgotten person');
  await until(`!document.getElementById('familyTree').hidden && !!document.getElementById('tree-${node}')`, 'the tree with the forgotten person');
  need(await run(`document.getElementById('tree-${node}').classList.contains('forgotten') && document.getElementById('tree-${node}').querySelector('.who').textContent === 'somebody'`), 'tree-' + node + ' is not the forgotten somebody');
  await click(`document.getElementById('tree-${node}')`, 'the forgotten somebody in the tree');
  // The press must answer: a panel saying the book has forgotten
  // them, with the way back to the tree — not silence.
  await until(`!document.getElementById('panel').hidden && !!document.querySelector('#life h3')`, 'an answer for the forgotten person');
  need(await run(`document.querySelector('#life h3').textContent.includes('somebody')`), 'the answer is not headed somebody: ' + await run(`document.querySelector('#life h3').textContent`));
  need(await run(`/forgotten/i.test(document.getElementById('life').textContent)`), 'the answer does not say the book has forgotten them: ' + await run(`document.getElementById('life').textContent`));
  need(await run(`!!document.getElementById('treeBack')`), 'the answer has no way back to the family tree');
  await click(`document.getElementById('treeBack')`, 'back to the family tree');
  await until(`!document.getElementById('familyTree').hidden && !!document.getElementById('tree-${node}')`, 'the tree after going back');
  await sleep(600);
  need(await run(`document.getElementById('panel').hidden`), 'going back from the forgotten answer left the panel open');
  need(errors.length === 0, 'page errors: ' + errors.join(' | '));
  console.log('PASS ' + name + ': pressing a forgotten somebody answers, at ' + width + 'x' + height);
  ch.kill();
  process.exit(0);
})().catch(e => { console.log('FAIL: ' + e.message); process.exitCode = 1; }).finally(() => ch.kill());
JS
node "$TMP/drive.js" "$CHROME" "${CDP:-9395}" "$S" "$OUT" "$TMP" 1280 800 desktop "$FAM" "$NODE" || die "the desktop leg failed"
node "$TMP/drive.js" "$CHROME" "${CDP2:-9396}" "$S" "$OUT" "$TMP" 390 844 phone "$FAM" "$NODE" || die "the phone leg failed"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: families-tree-forgotten (a forgotten somebody answers when pressed)"

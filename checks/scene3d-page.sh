#!/bin/sh
# checks/scene3d-page.sh — the 3D view draws the test village, whole and always the same.
# Opens /3d/scene.html (web/3d/scenario.js, no simulation behind it) in a real
# browser: by day, at night with a fire, and 400 villagers on a 128 map. Each
# must come up without a page error, with every villager and building, in few
# draw calls, and not blank; the same address must give the same picture twice;
# a villager that walks must neither jump nor freeze. Needs the asset pack in
# ./3dassets (OE_3DASSETS), which is not in the repository: not in ci-list.json.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
TMP=$(mktemp -d) || exit 1
die() { printf 'FAIL: %s\n' "$1"; exit 1; }
trap '[ -f "$TMP/pid" ] && kill "$(cat "$TMP/pid")" 2>/dev/null; rm -rf "$TMP"' EXIT
OE_3DASSETS=${OE_3DASSETS:-$PWD/3dassets}; export OE_3DASSETS
[ -d "$OE_3DASSETS" ] || die "no asset pack at $OE_3DASSETS"
NODE=$(command -v node) || die "node not available"
CHROME=${CHROME:-$HOME/.local/bin/chrome-headless-shell}
[ -x "$CHROME" ] || CHROME=$(command -v google-chrome chromium | head -1)
[ -x "$CHROME" ] || die "no browser at $CHROME (set CHROME)"
PORT=8971
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
"$TMP/oe" run --seed 1 --ticks 1 --llm stub --save "$TMP/w.json" >/dev/null 2>&1 || die "no world to serve"
(cd "$TMP" && exec ./oe serve --load w.json --port $PORT --llm stub >log 2>&1) &
echo $! > "$TMP/pid"
for _ in 1 2 3 4 5 6 7 8 9 10; do curl -s -o /dev/null "http://localhost:$PORT/api/state" && break; sleep .5; done

cat > "$TMP/driver.mjs" <<'JS'
import { spawn } from 'node:child_process';
import { writeFileSync } from 'node:fs';
const [chrome, port, dir, ev] = process.argv.slice(2), base = `http://localhost:${port}/3d/scene.html?t=2`;
const p = spawn(chrome, ['--headless', '--no-sandbox', '--remote-debugging-port=0', `--user-data-dir=${dir}/profile`, '--window-size=960,540', '--hide-scrollbars', '--ignore-gpu-blocklist', '--enable-unsafe-swiftshader', ...(process.env.CHROME_ARGS || '').split(' ').filter(Boolean), 'about:blank'], { stdio: ['ignore', 'ignore', 'pipe'] });
const quit = (code, text) => { console.log(text); p.on('exit', () => process.exit(code)); p.kill(); };
setTimeout(() => quit(1, 'FAIL: not done in 150 s'), 150000);
const at = await new Promise(f => { let s = ''; p.stderr.on('data', d => { s += d; const m = s.match(/ws:\/\/[^/]+/); if (m) f(m[0].replace('ws', 'http')); }); });
const page = (await (await fetch(at + '/json')).json()).find(t => t.type === 'page'), ws = new WebSocket(page.webSocketDebuggerUrl), wait = new Map(), errors = []; let id = 0;
await new Promise(f => { ws.onopen = f; });
ws.onmessage = e => { const m = JSON.parse(e.data); if (m.id) wait.get(m.id)(m); else if (m.method === 'Runtime.exceptionThrown') errors.push(m.params.exceptionDetails.exception?.description); else if (m.method === 'Runtime.consoleAPICalled' && /error|warning/.test(m.params.type)) errors.push(m.params.args.map(a => a.value).join(' ')); };
const send = (method, params = {}) => new Promise(f => { wait.set(++id, f); ws.send(JSON.stringify({ id, method, params })); });
const run = async expression => { const r = await send('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true }); if (r.result.exceptionDetails) throw new Error(r.result.exceptionDetails.exception?.description); return r.result.result.value; };
await send('Runtime.enable'); await send('Page.enable');
// The picture as a hash, and how many different colours it holds.
const LOOK = `(()=>{const r=view3d;r.step(r.time,0);const g=r.renderer.getContext(),w=g.drawingBufferWidth,h=g.drawingBufferHeight,p=new Uint8Array(w*h*4);g.readPixels(0,0,w,h,g.RGBA,g.UNSIGNED_BYTE,p);let k=7;const c=new Set();for(let i=0;i<p.length;i+=4){k=Math.imul(k^(p[i]<<16|p[i+1]<<8|p[i+2]),16777619);c.add(p[i]>>3<<10|p[i+1]>>3<<5|p[i+2]>>3)}return {hash:k,colours:c.size,...stats}})()`;
const open = async (name, query) => {
  await send('Page.navigate', { url: 'about:blank' }); await send('Page.navigate', { url: base + query });
  for (let t = 0; !await run('window.ready===true').catch(() => false); t++) { if (t > 400) await must(false, `${name} never came up: ${errors[0] || 'no error'}`); await new Promise(f => setTimeout(f, 100)); }
  const s = await run(LOOK); writeFileSync(`${ev}/scene3d.${name}.png`, Buffer.from((await send('Page.captureScreenshot')).result.data, 'base64'));
  console.log(name, JSON.stringify(s)); return s;
};
const must = (ok, text) => { if (ok) return console.log('PASS: ' + text); quit(1, 'FAIL: ' + text); return new Promise(() => {}); };
const day = await open('day', ''), again = await open('day', ''), night = await open('night', '&hour=23&fire=1'), many = await open('many', '&villagers=400&blocks=2');
await must(!errors.length, 'no page errors ' + (errors[0] || ''));
await must(day.people === 60 && many.people === 400 && day.buildings === 37 && many.buildings === 148, 'every villager and building is there');
await must([day, night, many].every(s => s.colours > 400), 'the pictures are not blank');
await must(day.hash === again.hash, 'the same address gives the same picture');
await must(day.hash !== night.hash, 'night does not look like day');
await must(day.calls < 160 && many.calls < 220, 'few draw calls');
// One villager walks a square a second. A state arrives between two frames, on
// the clock of the last; then every frame must move the villager, none by a jump.
const walk = JSON.parse(await run(`(()=>{const P=view3d.people,t=view3d.time,s={size:128,tiles:[],pace:{day_seconds:144},villagers:[{id:1,name:'A',x:60,y:60,action:'move_to'}]},out=[];P.set(s,t,new Set());for(let i=1;i<=300;i++){if(i%60===0){s.villagers[0].x++;P.set(s,t+(i-1)/60,new Set())}P.update(t+i/60,1/60,view3d.frustum,view3d.camera.position,24);if(i>150)out.push(P.all.get(1).x)}const d=out.slice(1).map((x,i)=>x-out[i]);return JSON.stringify([Math.min(...d),Math.max(...d)])})()`));
await must(walk[0] > .005 && walk[1] < .035, `a walk is even: ${walk.map(v => v.toFixed(3))} squares a frame`);
quit(0, 'scene3d-page: OK');
JS
"$NODE" "$TMP/driver.mjs" "$CHROME" $PORT "$TMP" "$EV"

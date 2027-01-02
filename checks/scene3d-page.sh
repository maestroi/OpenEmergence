#!/bin/sh
# checks/scene3d-page.sh — the 3D view draws the test village, whole and always the same.
# Opens /3d/scene.html (web/3d/scenario.js, no simulation behind it) in a real
# browser: by day, at night with a fire, and 400 villagers on a 128 map. Each
# must come up without a page error, with every villager and building, in few
# draw calls, and not blank; the same address must give the same picture twice;
# a villager that walks must neither jump nor freeze. And the island around the
# map: on real worlds of 64, 96 and 128 no square of the map is touched, the river
# reaches the sea at both ends and no lake does; the coast follows from the seed
# alone; the whole of it fits the picture, also on a phone; the camera stays on
# land; pictures by day, in the evening, in winter and in the rain. Needs the asset pack in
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
for w in 64:4 96:12 128:5; do # size:seed, each with a lake at the edge of the map
	"$TMP/oe" run --seed ${w#*:} --map-size ${w%:*} --ticks 1 --llm stub --save "$TMP/isle${w%:*}.json" >/dev/null 2>&1 &
done
wait
(cd "$TMP" && exec ./oe serve --load w.json --port $PORT --llm stub >log 2>&1) &
echo $! > "$TMP/pid"
for _ in 1 2 3 4 5 6 7 8 9 10; do curl -s -o /dev/null "http://localhost:$PORT/api/state" && break; sleep .5; done

cat > "$TMP/driver.mjs" <<'JS'
import { spawn } from 'node:child_process';
import { readFileSync, writeFileSync } from 'node:fs';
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
const LOOK = `(()=>{const r=view3d;r.step(r.time,0);const g=r.renderer.getContext(),w=g.drawingBufferWidth,h=g.drawingBufferHeight,p=new Uint8Array(w*h*4);g.readPixels(0,0,w,h,g.RGBA,g.UNSIGNED_BYTE,p);let k=7;const c=new Set(),sea=[0,0,0];for(let y=h-40;y<h;y++)for(let x=0;x<80;x++)for(const k of [0,1,2])sea[k]+=p[(y*w+x)*4+k]/3200;for(let i=0;i<p.length;i+=4){k=Math.imul(k^(p[i]<<16|p[i+1]<<8|p[i+2]),16777619);c.add(p[i]>>3<<10|p[i+1]>>3<<5|p[i+2]>>3)}return {hash:k,colours:c.size,sea:sea.map(Math.round),...stats}})()`;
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

// The island. What the terrain makes of a real world: how near the sea comes to the
// map, where one gets onto the map over water from the open sea, and the coastline.
const isle = async s => { const { Terrain, LEVEL } = await import('/3d/terrain.js'), t = new Terrain(), n = s.size, P = 40, S = 2, F = (n + 2 * P) * S, wet = new Uint8Array(F * F), seen = new Uint8Array(F * F), at = i => [(i % F + .5) / S - P, (Math.floor(i / F) + .5) / S - P];
  t.build(s, []); const coast = JSON.stringify(t.outline.points); for (let i = 0; i < F * F; i++) wet[i] = t.heightAt(...at(i)) < LEVEL - .02;
  const ways = new Set(), todo = [0]; while (todo.length) { const i = todo.pop(); for (const j of [i - 1, i + 1, i - F, i + F]) if (wet[j] && !seen[j] && Math.abs(j % F - i % F) < 2) { seen[j] = 1; const [x, z] = at(j); if (x < 0 || z < 0 || x > n || z > n) todo.push(j); else ways.add([x < 1 ? 'west' : x > n - 1 ? 'east' : Math.floor(x), z < 1 ? 'north' : z > n - 1 ? 'south' : Math.floor(z)].join()); } }
  let near = -99; for (let a = 0; a <= n; a += .5) for (const [x, z] of [[a, -.01], [a, n + .01], [-.01, a], [n + .01, a]]) near = Math.max(near, t.coast(x, z));
  const out = t.outline.points.map(([x, z]) => Math.hypot(Math.max(0, -x, x - n), Math.max(0, -z, z - n)));
  t.build({ ...s, bridges: [[5 * n + 5]] }, [{ x: 9, y: 9, w: 2, h: 2 }]); const later = JSON.stringify(t.outline.points); t.build({ ...s, seed: s.seed + 1 }, []);
  return { near, ways: [...ways], least: Math.min(...out), most: Math.max(...out), same: later === coast, other: JSON.stringify(t.outline.points) !== coast }; };
for (const size of [64, 96, 128]) {
  const { seed, tiles } = JSON.parse(readFileSync(`${dir}/isle${size}.json`)), q = await run(`(${isle})(${JSON.stringify({ size, seed, tiles })})`), ends = ['west', 'east', 'north', 'south'].filter(e => q.ways.some(w => w.includes(e)));
  await must(q.near < -7.5, `map of ${size}: the coast leaves every square as it is, the nearest is ${(-q.near).toFixed(1)} from the sea`);
  await must(['west,east', 'north,south'].includes(ends.join()) && ends.every(e => { const at = q.ways.filter(w => w.includes(e)).map(w => +w.replace(/\D/g, '')); return Math.max(...at) - Math.min(...at) < 3; }), `map of ${size}: the river reaches the sea at both ends, ${ends.join(' and ')}, and nothing else does`);
  await must(q.most - q.least > 6 && q.most < 35, `map of ${size}: the coast is irregular, ${q.least.toFixed(0)} to ${q.most.toFixed(0)} squares out`);
  await must(q.same && q.other, `map of ${size}: it stays when the village builds, and another seed has another`);
}
const COAST = 'JSON.stringify(view3d.terrain.outline.points)', FITS = `(()=>{const r=view3d;r.worldFit();Object.assign(r.view,r.goal);r.step(r.time,0);const q=r.terrain.outline.points.map(([x,z])=>r.camera.position.clone().set(x,-.2,z).project(r.camera));return Math.max(...q.map(v=>Math.max(Math.abs(v.x),Math.abs(v.y))))})()`;
const isles = {}, coasts = new Set(); for (const [name, query] of [['day', ''], ['evening', '&hour=18.6'], ['winter', '&season=winter'], ['rain', '&rain=1']]) { isles[name] = await open('island-' + name, '&view=world' + query); coasts.add(await run(COAST)); }
await must(coasts.size === 1, 'the coast is the same after every reload, at any hour and in any season');
const names = Object.keys(isles), apart = Math.min(...names.flatMap((a, i) => names.slice(i + 1).map(b => Math.hypot(...isles[a].sea.map((v, k) => v - isles[b].sea[k]))))); await must(apart > 12, `the sea follows the hour, the season and the rain: ${names.map(k => k + ' ' + isles[k].sea).join(', ')}`);
await must(names.every(k => isles[k].calls < 160), 'few draw calls for the whole island');
const wide = await run(FITS); await send('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 1, mobile: true }); await new Promise(f => setTimeout(f, 300)); const tall = await run(FITS); await send('Emulation.clearDeviceMetricsOverride'); await new Promise(f => setTimeout(f, 300));
await must(wide < .95 && tall < .95 && wide > .7 && tall > .7, `the whole island fills the picture with sea around it: ${wide.toFixed(2)} of it, on a phone ${tall.toFixed(2)}`);
await run('Object.assign(view3d.goal,{x:60,z:40,zoom:30});Object.assign(view3d.view,view3d.goal);view3d.step(view3d.time,0)');
const mouse = (type, x, y, buttons) => send('Input.dispatchMouseEvent', { type, x, y, button: 'left', buttons, clickCount: 1 });
for (let i = 0; i < 6; i++) { await mouse('mousePressed', 700, 400, 1); for (const k of [1, 2, 3]) await mouse('mouseMoved', 700 - k * 130, 400 - k * 80, 1); await mouse('mouseReleased', 310, 160, 0); }
const gone = await run('view3d.terrain.coast(view3d.goal.x,view3d.goal.z)'); await must(gone > -4 && gone < 2, `dragged out to sea six times, the camera stays at the beach (${gone.toFixed(1)} squares past the water's edge)`);
await must(!errors.length, 'and no page errors ' + (errors[0] || ''));
quit(0, 'scene3d-page: OK');
JS
"$NODE" "$TMP/driver.mjs" "$CHROME" $PORT "$TMP" "$EV"

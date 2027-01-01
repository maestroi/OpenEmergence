#!/bin/sh
# checks/game-page.sh — the game page (/) in a real browser, with a real mouse.
# A tap on a villager, a house and the open ground each opens its card; the
# camera follows a villager until somebody drags it away; every page of the book
# opens, by button and by key; a claimed person and family are still there after
# a reload; the clock can be stopped; who is not logged in can look at all of it
# and change nothing; and no model is asked by looking. No page may log an error.
# Needs the 3D models in ./3dassets (OE_3DASSETS), which are not in the
# repository: not in ci-list.json, as scene3d-page.sh. It runs on what
# tools/pack-3d-models.py makes of them.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
TMP=$(mktemp -d) || exit 1
die() { printf 'FAIL: %s\n' "$1"; exit 1; }
trap 'for f in "$TMP"/pid*; do [ -f "$f" ] && kill "$(cat "$f")" 2>/dev/null; done; rm -rf "$TMP"' EXIT
OE_3DASSETS=${OE_3DASSETS:-$PWD/3dassets}; export OE_3DASSETS
[ -d "$OE_3DASSETS" ] || die "no asset pack at $OE_3DASSETS"
NODE=$(command -v node) || die "node not available"
CHROME=${CHROME:-$HOME/.local/bin/chrome-headless-shell}
[ -x "$CHROME" ] || CHROME=$(command -v google-chrome chromium | head -1)
[ -x "$CHROME" ] || die "no browser at $CHROME (set CHROME)"
"$NODE" web/game/words.test.mjs || die "web/game/words.test.mjs"
PORT=8973; LOCKED=8974
unset OPENEMERGENCE_PAGE OPENEMERGENCE_ADMIN_PASSWORD
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
python3 tools/pack-3d-models.py "$OE_3DASSETS" "$TMP/models" || die "tools/pack-3d-models.py"
OE_3DASSETS="$TMP/models"
"$TMP/oe" run --seed 42 --ticks 2940 --llm stub --save "$TMP/w.json" >/dev/null 2>&1 || die "no world to serve"
echo open-sesame > "$TMP/pw"
(cd "$TMP" && exec ./oe serve --load w.json --port $PORT --llm stub --autosave a1 --saves s1 >log1 2>&1) & echo $! > "$TMP/pid1"
(cd "$TMP" && exec ./oe serve --load w.json --port $LOCKED --llm stub --autosave a2 --saves s2 --admin-password-file pw >log2 2>&1) & echo $! > "$TMP/pid2"
for p in $PORT $LOCKED; do for _ in 1 2 3 4 5 6 7 8 9 10; do curl -s -o /dev/null "http://localhost:$p/api/state" && break; sleep .5; done; done

cat > "$TMP/driver.mjs" <<'JS'
import { spawn } from 'node:child_process';
import { writeFileSync } from 'node:fs';
const [chrome, port, locked, dir, ev] = process.argv.slice(2);
const p = spawn(chrome, ['--headless', '--no-sandbox', '--remote-debugging-port=0', `--user-data-dir=${dir}/profile`, '--window-size=1280,800', '--hide-scrollbars', '--ignore-gpu-blocklist', '--enable-unsafe-swiftshader', '--use-angle=gl-egl', 'about:blank'], { stdio: ['ignore', 'ignore', 'pipe'] });
const quit = (code, text) => { console.log(text); p.on('exit', () => process.exit(code)); p.kill(); };
setTimeout(() => quit(1, 'FAIL: not done in 120 s'), 120000);
const at = await new Promise(f => { let s = ''; p.stderr.on('data', d => { s += d; const m = s.match(/ws:\/\/[^/]+/); if (m) f(m[0].replace('ws', 'http')); }); });
const page = (await (await fetch(at + '/json')).json()).find(t => t.type === 'page'), ws = new WebSocket(page.webSocketDebuggerUrl), wait = new Map(), errors = [], asked = []; let id = 0;
await new Promise(f => { ws.onopen = f; });
ws.onmessage = e => { const m = JSON.parse(e.data); if (m.id) return wait.get(m.id)(m); if (m.method === 'Runtime.exceptionThrown') errors.push(m.params.exceptionDetails.exception?.description); else if (m.method === 'Runtime.consoleAPICalled' && m.params.type === 'error') errors.push(m.params.args.map(a => a.value ?? a.description).join(' ')); else if (m.method === 'Network.requestWillBeSent') asked.push(m.params.request.method + ' ' + new URL(m.params.request.url).pathname); };
const send = (method, params = {}) => new Promise(f => { wait.set(++id, f); ws.send(JSON.stringify({ id, method, params })); });
const run = async expression => { const r = await send('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true }); if (r.result.exceptionDetails) throw new Error(r.result.exceptionDetails.exception?.description); return r.result.result.value; };
const sleep = ms => new Promise(f => setTimeout(f, ms));
const must = (ok, text) => { if (ok) return console.log('PASS: ' + text); return send('Page.captureScreenshot').then(r => { writeFileSync(`${ev}/game.fail.png`, Buffer.from(r.result.data, 'base64')); quit(1, 'FAIL: ' + text); return new Promise(() => {}); }); };
const until = async (expression, text, ms = 15000) => { for (const end = Date.now() + ms; Date.now() < end; await sleep(100)) if (await run(`!!(${expression})`).catch(() => false)) return must(true, text); return must(false, text); };
const mouse = (type, x, y, buttons = 0) => send('Input.dispatchMouseEvent', { type, x, y, button: type === 'mouseMoved' && !buttons ? 'none' : 'left', buttons, clickCount: 1 });
const tap = async ({ x, y }) => { await mouse('mouseMoved', x, y); await mouse('mousePressed', x, y, 1); await mouse('mouseReleased', x, y); await sleep(250); };
const key = async (k, code = k) => { for (const type of ['keyDown', 'keyUp']) await send('Input.dispatchKeyEvent', { type, key: k, code, text: type === 'keyDown' && k.length === 1 ? k : undefined }); await sleep(250); };
const shot = async name => writeFileSync(`${ev}/game.${name}.png`, Buffer.from((await send('Page.captureScreenshot')).result.data, 'base64'));
const open = async p => { await send('Page.navigate', { url: `http://localhost:${p}/` }); await until('window.game?.ready && game.state', 'the world is there on port ' + p, 60000); await sleep(800); };
const click = (sel, text) => run(`(()=>{const b=[...document.querySelectorAll(${JSON.stringify(sel)})].find(b=>!${JSON.stringify(text || '')}||b.textContent.includes(${JSON.stringify(text || '')})||b.getAttribute('aria-label')===${JSON.stringify(text || '')});b.click()})()`).then(() => sleep(250));
await send('Runtime.enable'); await send('Page.enable'); await send('Network.enable');

await open(port);
await run(`fetch('/api/pause',{method:'POST'})`); await until('game.state.paused', 'the village stands still'); await sleep(1500);
// a spot of the world where nothing of the interface lies, and what is there
const SPOT = `(f=>{const r=__oe3d;for(const p of f(r)){const e=document.elementFromPoint(p.x,p.y);if(e?.tagName==='CANVAS'&&p.ok(p))return{x:p.x,y:p.y,what:p.what}}})`;
const PROJECT = `(x,y,z)=>{const v=__oe3d.camera.position.clone().set(x,y,z).project(__oe3d.camera);return{x:(v.x+1)/2*innerWidth,y:(1-v.y)/2*innerHeight}}`;
const who = await run(`${SPOT}(r=>game.state.villagers.filter(v=>v.action!=='grave'&&r.headOf(v.id)).map(v=>{const q=r.people.all.get(v.id);return{...(${PROJECT})(q.x,q.y+.35,q.z),what:v.id,ok:p=>{const {ray}=r.onGround({clientX:p.x,clientY:p.y});return p.x>340&&p.x<850&&p.y>160&&p.y<580&&r.people.hit(ray)?.id===v.id&&!r.buildings.hit(ray)}}}))`);
await must(who, 'somebody is in sight'); await tap(who);
await until(`game.selected?.type==='person' && document.querySelector('.card .who-head h2')?.textContent===game.selected.name`, 'a tap on a villager opens the card');
await until(`document.querySelector('.card .face img')?.naturalWidth===224`, 'with a portrait');
for (const t of ['Family', 'Character', 'Story', 'Today']) { await click('.card [role=tab]', t); await must(await run(`document.querySelector('.card [aria-selected=true]').textContent===${JSON.stringify(t)} && document.querySelector('.card .body').textContent.length>10`), 'the card shows ' + t); }
await click('.card .btn', 'Follow'); await must(await run('game.follow && __oe3d.followId===game.selected.id'), 'the camera follows'); await shot('person');
await mouse('mouseMoved', 660, 480); await mouse('mousePressed', 660, 480, 1); for (let i = 1; i < 9; i++) await mouse('mouseMoved', 660 - i * 12, 480 - i * 8, 1); await mouse('mouseReleased', 564, 416); await sleep(400);
await must(await run('!game.follow && __oe3d.followId==null && game.selected?.type==="person"'), 'until somebody drags the map, and the card stays');
const name = await run(`(()=>{for(const l of document.querySelectorAll('.label:not(.chosen):not(.bare)')){const r=l.getBoundingClientRect(),p={x:r.x+r.width/2,y:r.y+r.height/2};if(document.elementFromPoint(p.x,p.y)?.tagName==='CANVAS')return{...p,is:l.textContent}}})()`);
if (name) { await tap(name); await must(await run(`game.selected?.name===${JSON.stringify(name.is)}`), 'a tap on a name is a tap on its villager'); }
await until(`[...document.querySelectorAll('.card .btn')].some(b=>b.textContent==='Make my person')`, 'whom one can claim'); await click('.card .btn', 'Make my person'); await must(await run(`JSON.parse(localStorage['oe-my-person']).id===game.mine.person.id`), 'the person is mine');
await key('Escape'); await must(await run('!game.selected'), 'Escape closes the card');
await key('Home'); await sleep(1200);
const house = await run(`${SPOT}(r=>game.state.buildings.filter(b=>b.done).map(b=>({...(${PROJECT})(b.x+(b.w||2)/2,r.terrain.floorAt(b.x+(b.w||2)/2,b.y+(b.h||2)/2)+.5,b.y+(b.h||2)/2),what:b.x+','+b.y,ok:p=>p.x>340&&p.x<1200&&p.y>160&&p.y<580})))`);
await must(house, 'a building is in sight'); await tap(house); await until(`game.selected?.type==='building' && document.querySelector('.card .thing-head h2')`, 'a tap on a building opens its card');
const land = await run(`${SPOT}(r=>game.state.field.concat((game.state.bushes||[])).map(f=>({...(${PROJECT})(f.x+.5,r.terrain.floorAt(f.x+.5,f.y+.5),f.y+.5),what:f.x+','+f.y,ok:p=>{const {ray}=r.onGround({clientX:p.x,clientY:p.y}),on=e=>{const q=e.getBoundingClientRect();return p.x>q.left-3&&p.x<q.right+3&&p.y>q.top-3&&p.y<q.bottom+3};return p.x>340&&p.x<850&&p.y>160&&p.y<580&&!r.people.hit(ray)&&!r.buildings.hit(ray)&&![...document.querySelectorAll('.label')].some(on)}})))`);
if (land) { await tap(land); await must(await run(`game.selected?.type==='ground' && !!document.querySelector('.card h2')`), 'a tap on a field or a bush says what it is'); }
await key('Escape');

{ // nothing of the interface lies on anything else of it
  const over = await run(`(()=>{const q=['.almanac','.stores','.dock','.view'].map(s=>[s,document.querySelector(s).getBoundingClientRect()]);for(const [a,p] of q)for(const [b,r] of q)if(a<b&&p.left<r.right&&r.left<p.right&&p.top<r.bottom&&r.top<p.bottom)return a+' and '+b})()`); await must(!over, 'the parts of the interface keep clear of each other ' + (over || ''));
}
for (const [k, title] of [['c', 'Chronicle'], ['p', 'People'], ['f', 'Families'], ['v', 'Settlement'], ['d', 'Discoveries'], ['t', 'World tools']]) { await key(k); await until(`document.querySelector('.book h2')?.textContent===${JSON.stringify(title)} && document.querySelector('.book .page').textContent.length>40`, title + ' opens with a key'); await shot(title.toLowerCase().replace(' ', '-')); }
for (const t of ['Rules', 'Saves', 'AI', 'Activity log']) { await click('.book [role=tab]', t); await until(`document.querySelector('.book [role=tabpanel]').textContent.length>60`, 'the tools show ' + t); }
await click('.dock button', 'Families'); await until(`document.querySelectorAll('.tree .kin').length>1`, 'a family tree'); await click('.family-head .btn', 'Make my family'); await click('.tree .kin'); await must(await run(`!!game.selected && !!document.querySelector('.card h2')`), 'somebody in the tree opens beside it');
await key('Escape'); await key('Escape'); await must(await run('!game.book && !game.selected'), 'Escape closes one after the other');
await key('h'); await must(await run(`!document.querySelector('.hud') && !!document.querySelector('.back-ui')`), 'H leaves only the world'); await key('h'); await must(await run(`!!document.querySelector('.hud')`), 'and brings the rest back');
await key(' ', 'Space'); await until('!game.state.paused', 'the space bar lets time pass');
await open(port); await must(await run(`document.querySelectorAll('.mine .own').length===2`), 'my person and my family are there after a reload');
await must(!asked.some(a => a.includes('/api/talk')), 'nobody was made to talk for the page');

// a phone: nothing to press is smaller than a finger, and all the stores are there
await send('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 1, mobile: true }); await send('Emulation.setTouchEmulationEnabled', { enabled: true }); await open(port);
const small = `[...document.querySelectorAll('button,a,select,input:not([type=range]),summary')].filter(e=>{const r=e.getBoundingClientRect();return r.width&&r.top<innerHeight&&r.bottom>0&&(r.height<43.5||r.width<43.5&&!e.matches('.link'))}).map(e=>(e.getAttribute('aria-label')||e.textContent).trim().slice(0,30)+' '+Math.round(e.getBoundingClientRect().width)+'x'+Math.round(e.getBoundingClientRect().height))`;
await must(await run('game.models') && !(await run(`document.querySelector('.hud').textContent.includes('models are missing')`)), 'the page knows that the models are there');
await must(await run(`[...document.querySelectorAll('.stores .good')].every(e=>{const r=e.getBoundingClientRect();return r.left>=0&&r.right<=innerWidth}) && document.documentElement.scrollWidth<=innerWidth`), 'all stores are in sight on a phone'); await shot('phone');
for (const at of ['', ...['chronicle', 'people', 'families', 'settlement', 'discoveries', 'tools'].map(p => `m.openBook('${p}')`), ...['rules', 'saves', 'brain', 'log'].map(t => `m.openBook('tools',{tab:'${t}'})`), `m.openBook(null);m.selectPerson(game.state.villagers.find(v=>v.action!=='grave').id)`]) { if (at) await run(`import('/game/store.js').then(m=>{${at}})`); await sleep(500); const few = await run(small); await must(!few.length, 'a finger finds everything: ' + (at.match(/'(\w+)'\}?\)$/)?.[1] || (at ? 'a villager' : 'the village')) + ' ' + few.slice(0, 5).join(', ')); }
await send('Emulation.clearDeviceMetricsOverride'); await send('Emulation.setTouchEmulationEnabled', { enabled: false });

asked.length = 0; await open(locked);
await must(await run(`[...document.querySelectorAll('.pace button')].every(b=>b.disabled)`), 'not logged in, the clock is not mine'); await key(' ', 'Space'); await key('t');
await must(await run(`!!document.querySelector('.login') && [...document.querySelectorAll('.tool.world .cols button, .tool.world .cols input')].every(b=>b.disabled)`), 'and the tools are only to look at');
await must(!asked.some(a => a.startsWith('POST')), 'nothing was sent'); await shot('locked');
await run(`document.querySelector('.login input').focus()`); await send('Input.insertText', { text: 'wrong' }); await click('.login .btn'); await until(`document.querySelector('.login [role=alert]')`, 'a wrong password says so');
await sleep(1200); await run(`document.querySelector('.login input').focus()`); await send('Input.insertText', { text: 'open-sesame' }); await click('.login .btn'); await until(`!document.querySelector('.login') && [...document.querySelectorAll('.pace button')].every(b=>!b.disabled)`, 'the right one opens the tools and the clock');
await open(locked); await must(await run('!game.locked'), 'also after a reload');
const real = errors.filter(e => !/status of 401/.test(e)); await must(!real.length, 'no page errors ' + (real[0] || ''));
quit(0, 'game page: ok');
JS
"$NODE" "$TMP/driver.mjs" "$CHROME" $PORT $LOCKED "$TMP" "$EV"

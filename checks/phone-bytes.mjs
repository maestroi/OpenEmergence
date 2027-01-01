// What a phone downloads: node checks/phone-bytes.mjs CHROME SERVER_PORT [SECONDS] [PATH]
// checks/phone-bytes.sh runs it on a village of its own. Opens the page with an empty cache at phone size, through a little proxy that
// counts the bytes that really go over the line, for the first 20 seconds and
// then per minute. The browser's own list says what they were. It also counts the
// `data:` addresses inside the models as downloads, though they come from memory:
// they are told apart here.
import { spawn } from 'node:child_process';
import { createServer, connect } from 'node:net';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
const [chrome, back, after = 60, path = '/'] = process.argv.slice(2);
let down = 0;
const proxy = createServer(c => { const s = connect(+back, '127.0.0.1'); s.on('data', d => { down += d.length; c.write(d); }); c.on('data', d => s.write(d)); for (const [a, b] of [[c, s], [s, c]]) { a.on('end', () => b.end()); a.on('error', () => b.destroy()); } });
await new Promise(f => proxy.listen(0, '127.0.0.1', f));
const dir = mkdtempSync(tmpdir() + '/phone-'), p = spawn(chrome, ['--headless', '--no-sandbox', '--remote-debugging-port=0', `--user-data-dir=${dir}`, '--hide-scrollbars', '--ignore-gpu-blocklist', '--enable-unsafe-swiftshader', '--use-angle=gl-egl', 'about:blank'], { stdio: ['ignore', 'ignore', 'pipe'] });
const at = await new Promise(f => { let s = ''; p.stderr.on('data', d => { s += d; const m = s.match(/ws:\/\/[^/]+/); if (m) f(m[0].replace('ws', 'http')); }); });
const page = (await (await fetch(at + '/json')).json()).find(t => t.type === 'page'), ws = new WebSocket(page.webSocketDebuggerUrl); await new Promise(f => { ws.onopen = f; });
let id = 0; const wait = new Map(), url = new Map(), kinds = {}; let phase = 'first 20 s';
const kind = u => /^(data|blob):/.test(u) ? 'from memory (data:, blob:)' : ((u = new URL(u).pathname), u.startsWith('/3dassets/') ? 'models' : u.startsWith('/api/') ? u : /\.woff2$/.test(u) ? 'fonts' : 'page, scripts, styles');
ws.onmessage = e => { const m = JSON.parse(e.data), q = m.params; if (m.id) return wait.get(m.id)?.(m.result); if (m.method === 'Network.requestWillBeSent') url.set(q.requestId, q.request.url); if (m.method === 'Network.loadingFinished') { const k = kind(url.get(q.requestId) || 'about:x'), r = (kinds[phase] ||= {})[k] ||= [0, 0]; r[0] += q.encodedDataLength; r[1]++; } };
const send = (method, params = {}) => new Promise(f => { wait.set(++id, f); ws.send(JSON.stringify({ id, method, params })); }), sleep = s => new Promise(f => setTimeout(f, s * 1000));
await send('Network.enable'); await send('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 2, mobile: true });
await send('Page.navigate', { url: `http://127.0.0.1:${proxy.address().port}${path}` });
const mb = n => (n / 1e6).toFixed(2) + ' MB', say = (k, n) => { console.log(`${k}: ${mb(n)} over the line`); for (const [w, [b, c]] of Object.entries(kinds[k] || {}).sort((a, b) => b[1][0] - a[1][0])) console.log(`   ${mb(b).padStart(9)} in ${String(c).padStart(3)}  ${w}`); };
await sleep(20); const first = down; phase = `the next ${after} s`; say('first 20 s', first);
await sleep(+after); const minute = (down - first) * 60 / after; say(phase, down - first);
const ok = first <= 7e6 && minute <= 1e6;
console.log(`${ok ? 'PASS' : 'FAIL'}: ${path} ${mb(first)} in the first 20 s (at most 7), then ${mb(minute)} a minute (at most 1)`);
p.on('exit', () => { rmSync(dir, { recursive: true, force: true, maxRetries: 5 }); process.exit(ok ? 0 : 1); }); p.kill();

// node checks/same-state.mjs SERVER_PORT: web/state.js puts the village together
// from patches; it must be the one the server has. The village is stopped for
// each look and goes on between two of them.
import { isDeepStrictEqual } from 'node:util';
import { readFileSync } from 'node:fs';
const at = `http://127.0.0.1:${process.argv[2]}`, net = fetch; globalThis.fetch = (u, o) => net(at + u, o);
await import('data:text/javascript,' + encodeURIComponent(readFileSync(new URL('../web/state.js', import.meta.url), 'utf8')));
const post = (u, body) => fetch(u, { method: 'POST', body }), ticks = new Set();
await post('/api/speed', '{"speed":16}');
for (let i = 0; i < 40; i++) {
  await post('/api/play'); await new Promise(f => setTimeout(f, 20 + 40 * (i % 6))); await post('/api/pause');
  const who = [undefined, 'none', '1', '2'][(i >> 1) % 4], [a, a2] = await Promise.all([askState(who), askState(who)]), all = await (await fetch('/api/state' + (who ? '?detail=' + who : ''))).json(); // two at once, as when somebody is tapped
  const got = a2 || a; ticks.add(got.tick); all.seed = String(all.seed); for (const k of ['soil', 'stony']) all[k] ??= [];
  for (const k of new Set([...Object.keys(all), ...Object.keys(got)])) if (!isDeepStrictEqual(got[k], all[k])) { console.log(`FAIL: look ${i}, tick ${all.tick}: "${k}" is not the server's`, JSON.stringify(got[k])?.slice(0, 200), JSON.stringify(all[k])?.slice(0, 200)); process.exit(1); }
}
await post('/api/play'); if (ticks.size < 20) { console.log(`FAIL: the village hardly moved (${ticks.size} ticks seen)`); process.exit(1); }
console.log(`PASS: put together from patches, the village is the server's, ${ticks.size} times`);

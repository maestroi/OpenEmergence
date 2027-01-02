// A made-up village in the shape of /api/state, for looking at the renderer:
// the same arguments always give the same picture, and no simulation runs.
// It has one of everything the renderer can draw. See scene.html.
const WATER = 2, TREE = 1, JOBS = ['farmer', 'farmer', 'fisher', 'woodcutter', 'hauler', 'forager', 'quarrier', 'builder'];
const NAMES = 'Mira Tomas Ana Kiran Bea Oskar Nila Remy Juno Pia Luna Isla Dina Felix Hugo Iris Jonas Kaya Leo Maja Noor Otto Petra Quinn Rosa Sami Tilda Umar Vera Wim Yara Zeno'.split(' ');
const rnd = (a, b) => { let h = Math.imul(a + 11, 374761393) ^ Math.imul(b + 7, 668265263); h = Math.imul(h ^ h >>> 13, 1274126177); return ((h ^ h >>> 16) >>> 0) / 4294967296; };

// villagers: how many; blocks: 1 for one village on a 64 map, 2 for four on 128;
// size: a bigger map than they fill, with empty land around them; seed: of the coast
export function scenario({ villagers = 60, hour = 10, season = 'summer', rain = false, tick = 0, blocks = 1, fire = false, size = 0, seed = 42 } = {}) {
  const B = 64, n = Math.max(size, B * blocks), M = (n - B * blocks) / 2, tiles = new Array(n * n).fill(0), id = (x, y) => y * n + x;
  const soil = [], stony = [], paths = new Set(), stone = new Set(), field = [], bushes = [], saplings = [], bridges = [], buildings = [], sites = [], people = [], beds = [], spots = [];
  for (let oy = M; oy < n - M; oy += B) for (let ox = M; ox < n - M; ox += B) {
    const at = (x, y) => id(ox + x, oy + y), put = (x, y, t) => { if (x >= 0 && y >= 0 && x < B && y < B) tiles[at(x, y)] = t; };
    const river = y => Math.round(43 + 3.4 * Math.sin(y / 64 * 6.283 + .6) + 1.6 * Math.sin(y / 32 * 6.283));
    for (let y = 0; y < B; y++) for (let x = 0; x < B; x++) {
      for (const [cx, cy, r] of [[7, 9, 7], [26, 5, 5], [8, 54, 8], [57, 50, 7], [56, 12, 6], [30, 58, 5], [4, 32, 4]]) if (Math.hypot(x - cx, (y - cy) * 1.15) < r * (.72 + .5 * rnd(x + cx, y)) ) put(x, y, TREE);
      if (Math.hypot(x - 13, (y - 21) * 1.2) < 4.6 + rnd(x, y)) stony.push(at(x, y));
      if (x > 9 && x < 25 && y > 37 && y < 50) soil.push(at(x, y));
    }
    for (let y = 0; y < B; y++) for (let k = 0; k < 2; k++) put(river(y) + k, y, WATER);
    for (let y = 0; y < M; y++) for (let k = 0; k < 2; k++) tiles[id(ox + river(0) + k, y)] = tiles[id(ox + river(B - 1) + k, n - 1 - y)] = WATER;
    for (let y = 12; y < 24; y++) for (let x = 38; x < 54; x++) if (Math.hypot((x - 46) / 6, (y - 18) / 4.4) < 1) put(x, y, WATER);
    const road = (x0, y0, x1, y1, paved) => { for (let x = x0; x <= x1; x++) for (let y = y0; y <= y1; y++) { if (tiles[at(x, y)] === WATER) continue; tiles[at(x, y)] = 0; (paved ? stone : paths).add(at(x, y)); } };
    road(14, 30, 41, 30); road(46, 30, 52, 30); road(27, 15, 27, 45); road(21, 30, 33, 30, true); road(27, 25, 27, 35, true); road(18, 38, 27, 38); road(27, 21, 37, 21); road(37, 18, 38, 21); road(15, 24, 15, 30); road(33, 30, 33, 41); road(52, 25, 52, 30);
    bridges.push([0, 1].map(k => at(river(30) + k, 30)));
    for (let k = 0; k < 2; k++) put(river(51) + k, 51, 0); // a ford
    const build = (kind, x, y, w, h, door, o = {}) => { for (let j = 0; j < h; j++) for (let i = 0; i < w; i++) tiles[at(x + i, y + j)] = 0; const b = { kind, x: ox + x, y: oy + y, w, h, done: true, doors: [at(...door)], name: kind.replace('_', ' '), why: '', gives: '', ...o }; buildings.push(b); paths.add(at(...door)); return b; };
    for (const [x, y, dx, dy, name] of [[23, 27, 0, 2], [20, 27, 0, 2, 'stone house'], [17, 27, 0, 2], [30, 27, 0, 2, 'stone house'], [34, 27, 0, 2], [37, 27, 0, 2], [20, 31, 0, -1, 'stone house'], [17, 31, 1, -1], [36, 31, 0, -1], [24, 23, 2, 1], [24, 19, 2, 1], [28, 17, -1, 1], [29, 22, 0, -1], [32, 22, 0, -1], [30, 18, 1, 2], [34, 35, -1, 0], [34, 38, -1, 0], [30, 36, 2, 1], [50, 27, 1, 2], [49, 31, 1, -1]]) { beds.push(buildings.length); build('house', x, y, 2, 2, [x + dx, y + dy], name && { name }); }
    build('storehouse', 23, 31, 3, 3, [24, 30], { name: 'big storehouse' }); build('storehouse', 28, 31, 3, 3, [29, 30]); build('well', 28, 28, 1, 1, [28, 29]);
    build('workshop', 31, 32, 2, 2, [32, 31], { w: 2 }); build('school', 28, 12, 4, 3, [28, 15]); build('archive', 23, 15, 3, 2, [26, 16]); build('henhouse', 16, 34, 2, 2, [18, 35], { hens: 5 });
    build('fishing_hut', 39, 17, 2, 2, [38, 18]); build('quarry_pit', 13, 22, 2, 2, [15, 24]);
    for (const [x, y, state] of [[10, 39, 'ripe'], [15, 39, 'growing'], [20, 40, 'ripe'], [10, 44, 'planted'], [15, 44, 'roots'], [20, 45, 'bare']]) {
      build('farm_plot', x, y, 2, 2, [x + 1, y - 1]);
      for (let j = 0; j < 4; j++) for (let i = 0; i < 4; i++) if (i > 1 || j > 1) { tiles[at(x + i, y + j)] = 0; field.push({ x: ox + x + i, y: oy + y + j, planted: state !== 'bare', growing: state === 'growing' || state === 'roots', ripe: state === 'ripe' && rnd(x + i, y + j) < .85, roots: state === 'roots' }); spots.push(['field', x + i, y + j, state]); }
    }
    for (const [x, y, progress, kind] of [[33, 13, 55, 'house'], [30, 40, 20, 'storehouse']]) { const w = kind === 'house' ? 2 : 3; for (let j = 0; j < w; j++) for (let i = 0; i < w; i++) tiles[at(x + i, y + j)] = 0; buildings.push({ kind, x: ox + x, y: oy + y, w, h: w, done: false, doors: [], name: kind }); sites.push({ kind, x: ox + x, y: oy + y, w, h: w, progress, need: '', name: kind }); spots.push(['site', x - 1, y + 1], ['site', x + w, y]); }
    if (fire) buildings[buildings.length - 24].burning = 'flames';
    for (const [x, y] of [[14, 12], [16, 11], [15, 14], [33, 8], [34, 10], [17, 52], [19, 53], [52, 44], [50, 46], [5, 38]]) { tiles[at(x, y)] = 0; bushes.push({ x: ox + x, y: oy + y, berries: Math.floor(rnd(x, y) * 5) }); spots.push(['bush', x + 1, y]); }
    for (const [x, y] of [[20, 9], [21, 11], [17, 57], [48, 55], [50, 57]]) { tiles[at(x, y)] = TREE; saplings.push(at(x, y)); }
    for (const list of [paths, stone]) for (const i of [...list]) if (tiles[i] === WATER) list.delete(i);
    for (let y = 2; y < B - 2; y++) for (let x = 2; x < B - 2; x++) if (tiles[at(x, y)] === 0) { if (tiles[at(x + 1, y)] === WATER && rnd(x, y) < .3) spots.push(['bank', x, y]); if (tiles[at(x - 1, y)] === TREE && rnd(x, y + 9) < .3) spots.push(['wood', x, y]); }
    for (const [x, y] of [[16, 24], [12, 24], [16, 22], [11, 21]]) spots.push(['stone', x, y]);
  }
  const night = hour >= 22 || hour < 6, [streets, per] = [[...paths, ...stone], Math.ceil(villagers / (blocks * blocks))];
  const where = { farmer: 'field', fisher: 'bank', woodcutter: 'wood', forager: 'bush', quarrier: 'stone', builder: 'site' }, groups = Object.groupBy(spots.map((p, i) => [...p, i]), p => p[0]), per1 = spots.length / (blocks * blocks);
  const walk = k => { // up and down the main roads, one square a tick
    const q = k % (blocks * blocks), ox = M + q % blocks * B, oy = M + Math.floor(q / blocks) * B, r = rnd(k, 3), len = r < .5 ? 26 : 29, u = (tick + Math.floor(r * 977)) % (len * 2), d = u < len ? u : len * 2 - u; return r < .5 ? [ox + 14 + d, oy + 30] : [ox + 27, oy + 15 + d]; };
  for (let i = 0; i < villagers; i++) {
    const q = i % (blocks * blocks), j = Math.floor(i / (blocks * blocks)), ox = M + q % blocks * B, oy = M + Math.floor(q / blocks) * B, child = j % 6 === 5, job = child ? 'none' : JOBS[j % JOBS.length], r = rnd(i, 1), home = beds[i % beds.length], b = buildings[home];
    const v = { id: i, name: NAMES[i % NAMES.length] + (i >= NAMES.length ? ' ' + Math.floor(i / NAMES.length) : ''), job, is_child: child, old: !child && r > .88, carry: 0, action: 'idle', home, x: 0, y: 0 };
    if (night && r < .9) { const d = b.doors[0]; Object.assign(v, { action: 'sleep', x: d % n, y: Math.floor(d / n) }); if (j > 52) Object.assign(v, { x: ox + 22 + j % 9, y: oy + 35 + j % 2, home: null }); }
    else if (child) Object.assign(v, { x: ox + 26 + Math.floor(rnd(i, tick >> 3) * 7), y: oy + 33 + Math.floor(rnd(tick >> 3, i) * 4), focus: { short: 'playing' } });
    else if (j % 9 === 4) Object.assign(v, { action: 'talk', x: ox + 24 + j % 5, y: oy + 29 });
    else if (where[job] && r < .78) { const own = groups[where[job]].filter(p => Math.floor(p[p.length - 1] / per1) === q), p = own[Math.floor(rnd(i, 5) * own.length)], f = p[3]; Object.assign(v, { x: ox + p[1], y: oy + p[2], action: { field: f === 'ripe' ? 'harvest' : f === 'bare' ? 'plant' : 'gather', bank: 'fish', wood: 'chop', bush: 'gather', stone: 'quarry', site: 'build' }[p[0]] }); }
    else { const [x, y] = walk(i); Object.assign(v, { action: 'move_to', x, y, carry: r < .9 ? 2 : 0 }); }
    people.push(v);
  }
  const dead = [0, 1, 2, 3].map(k => ({ id: 9000 + k, name: 'grave' + k, action: 'grave', x: M + 34 + k % 3, y: M + 44 + (k > 2 ? 2 : 0) }));
  const minutes = Math.round(hour * 60), time = String(Math.floor(minutes / 60) % 24).padStart(2, '0') + ':' + String(minutes % 60).padStart(2, '0');
  return { seed, tick, day: 60, time, rain, paused: false, size: n, map: 'scenario' + blocks + n, tiles, soil, stony, bushes, field, saplings, buildings, bridges, paths: [...paths], stone_paths: [...stone], graveyard: { x: M + 33, y: M + 43, w: 5, h: 4 }, season: { name: season, text: season }, villagers: [...people, ...dead], talks: [], village: { sites } };
}

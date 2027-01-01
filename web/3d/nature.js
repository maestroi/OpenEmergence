// Everything that grows or lies about. Each placement depends only on its own
// square and the seed, so felling one tree never moves another.
import * as THREE from 'three';
import { model, pieces, paint, merge, thin, scatter, spread, empty, hash2, noise } from './assets.js';
import { worldMaterial, LEAF } from './light.js';
import { TREES, ROCKS, PEBBLE, WHEAT, MOUNTAINS, STUMPS, FENCE } from './registry.js';
import { LEVEL } from './terrain.js';

const still = worldMaterial(), swaying = worldMaterial({ sway: .012 }), grassy = worldMaterial({ sway: .35 }), corn = worldMaterial({ sway: .16 });
const two = m => { m.side = THREE.DoubleSide; return m; }; two(grassy); two(corn);
const C = (h, s, l) => new THREE.Color().setHSL(h, s, l);

// Turn a model's greens into leaves that take the instance's colour, darker
// below and brighter on top: that is what gives the crowns their volume.
function leafy(geo, lo = .62, hi = 1.16) {
  geo = geo.clone(); const c = geo.attributes.color = geo.attributes.color.clone(), p = geo.attributes.position, nm = geo.attributes.normal;
  let y0 = 1e9, y1 = -1e9; const green = [];
  for (let i = 0; i < p.count; i++) if (c.getY(i) > c.getX(i)) { green.push(i); y0 = Math.min(y0, p.getY(i)); y1 = Math.max(y1, p.getY(i)); }
  for (const i of green) c.setXYZ(i, ...LEAF(lo + (hi - lo) * ((p.getY(i) - y0) / (y1 - y0) * .65 + (nm.getY(i) * .5 + .5) * .35)));
  return geo;
}
// Set a geometry down with its middle at the origin and its foot on the ground.
function grounded(geo, scale = 1, sink = 0) {
  geo = geo.clone(); geo.computeBoundingBox(); const b = geo.boundingBox;
  return geo.translate(-(b.min.x + b.max.x) / 2, -b.min.y - sink, -(b.min.z + b.max.z) / 2).scale(scale, scale, scale);
}
function blades(n, h, w, spread, lean) { // a tuft: n bent triangles
  const pos = [], col = [], nor = [];
  for (let i = 0; i < n; i++) {
    const a = i / n * 6.283 + hash2(i, n) * 1.2, r = spread * (.3 + .7 * hash2(i, 3)), x = Math.cos(a) * r, z = Math.sin(a) * r, H = h * (.65 + .5 * hash2(i, 9));
    const dx = -Math.sin(a) * w, dz = Math.cos(a) * w, tx = x + Math.cos(a) * lean, tz = z + Math.sin(a) * lean;
    pos.push(x - dx, 0, z - dz, x + dx, 0, z + dz, tx, H, tz); col.push(...LEAF(.78), ...LEAF(.78), ...LEAF(1.22)); for (let k = 0; k < 3; k++) nor.push(0, 1, 0);
  }
  const g = new THREE.BufferGeometry();
  for (const [k, v] of [['position', pos], ['normal', nor], ['color', col]]) g.setAttribute(k, new THREE.Float32BufferAttribute(v, 3));
  return g;
}
const tagged = (geo, v) => { const n = geo.attributes.position.count; return geo.setAttribute('color', new THREE.Float32BufferAttribute(Array.from({ length: n }, () => v).flat(), 3)); };

const TUFT = blades(7, .15, .02, .09, .06), REED = blades(7, .62, .02, .1, .09);
const SPROUTS = merge(Array.from({ length: 15 }, (_, i) => blades(4, .1, .014, .03, .04).translate(((i % 5) + .5) / 5 - .5, .02, (Math.floor(i / 5) + .5) / 3 - .5)));
const FLOWER = merge([paint(new THREE.ConeGeometry(.008, .15, 3).translate(0, .075, 0), 0x5f8f3a), tagged(new THREE.IcosahedronGeometry(.036, 0).scale(1, .7, 1).translate(0, .16, 0), LEAF(1))]);
const BERRY = paint(new THREE.IcosahedronGeometry(.045, 0), 0xd1364a);
const GRAVE = merge([paint(new THREE.BoxGeometry(.24, .3, .07).translate(0, .15, 0), 0xb9b6ad), paint(new THREE.CylinderGeometry(.12, .12, .07, 8).rotateX(Math.PI / 2).translate(0, .3, 0), 0xb9b6ad), paint(new THREE.BoxGeometry(.3, .05, .5).translate(0, .01, .24), 0x86684a)]);

let kit; // the pack's pieces, cut and coloured once
const loadKit = () => kit ||= (async () => {
  const [trees, rocks, pebble, wheat, mountains, stumps, fence] = await Promise.all([
    Promise.all(TREES.map(u => model(u))), Promise.all(ROCKS.map(u => model(u))), model(PEBBLE), model(WHEAT),
    Promise.all(MOUNTAINS.map(u => model(u, { tint: { Dirt: 0x7f8f55, Stone: 0xa8a79f } }))), model(STUMPS), model(FENCE)]);
  const stalks = pieces(wheat), crowns = pieces(await model(TREES[1], { only: ['Green'] }));
  // One square of corn: three rows of the pack's own stalks, and for the ripe
  // field an ear on each, which the pack's stalks lack.
  const rows = merge(Array.from({ length: 42 }, (_, i) => grounded(stalks[i * 7 % stalks.length], 2.3).scale(1.15, 1, 1.15).rotateY(hash2(i, 1) * 6).translate(((i % 14) + .5) / 14 - .5 + (hash2(i, 2) - .5) * .05, 0, (Math.floor(i / 14) + .5) / 3 - .5 + (hash2(i, 4) - .5) * .15)));
  const p = rows.attributes.position; rows.setAttribute('color', new THREE.Float32BufferAttribute(Array.from({ length: p.count }, (_, i) => LEAF(.6 + 1.1 * p.getY(i))).flat(), 3));
  const tops = pieces(rows).map(g => { const q = g.attributes.position; let i = 0; for (let j = 1; j < q.count; j++) if (q.getY(j) > q.getY(i)) i = j; return [q.getX(i), q.getY(i), q.getZ(i)]; });
  const ears = merge([rows, ...tops.map(([x, y, z], i) => tagged(new THREE.ConeGeometry(.026, .13, 4).rotateZ((hash2(i, 6) - .5) * .7).translate(x, y + .02, z), LEAF(1.3)))]);
  const ball = grounded(crowns[0]), head = ball.scale(...[1, .8, 1].map(v => v * .24 / (ball.computeBoundingBox(), ball.boundingBox.max.x * 2))), heads = merge(Array.from({ length: 9 }, (_, i) => head.clone().rotateY(i * 2.1).translate(((i % 3) + .5) / 3 - .5, 0, (Math.floor(i / 3) + .5) / 3 - .5)));
  const q = heads.attributes.position; heads.setAttribute('color', new THREE.Float32BufferAttribute(Array.from({ length: q.count }, (_, i) => LEAF(.55 + 4 * q.getY(i))).flat(), 3));
  const rail = pieces(fence).filter(g => g.boundingBox.min.z > .5 && g.boundingBox.max.x < 0); // one corner's side of the fence
  const full = trees.map(g => leafy(grounded(g)));
  return { trees: full, distant: full.map(g => thin(g, .09)), rocks: rocks.map(g => grounded(g, 1, .03)), pebble: grounded(pebble, 1, .03), rows, ears, heads,
    bush: leafy(grounded(merge([crowns[0].clone(), crowns[1].clone().translate(.24, -.06, .08)]), 1.35, .05), .66, 1.15), mountains: mountains.map(g => grounded(g, 1, .06)),
    stump: grounded(pieces(stumps).find(g => g.attributes.position.count === 108), 1.6), fence: rail.length ? grounded(merge(rail)) : null };
})();

// Leaves through the year. Autumn lights up the broadleaved trees only.
function foliage(season, pine, r, drift) {
  if (pine) return C(.325 - .045 * r + .02 * drift, .34, .25 + .07 * r);
  if (season === 'autumn') return C(.05 + .085 * ((r * 3.7 + drift) % 1), .66, .38 + .08 * r);
  if (season === 'winter') return C(.14, .16, .42 + .06 * r);
  if (season === 'spring' && r > .93) return C(.95, .55, .76);
  return C(.235 + .05 * drift + .035 * (r - .5), .50, (season === 'summer' ? .35 : .39) + .08 * r);
}

export class Nature {
  constructor(terrain) { this.t = terrain; this.group = new THREE.Group(); this.keys = {}; for (const k of ['far', 'woods', 'meadow', 'crops', 'berries', 'graves']) this.group.add(this[k] = new THREE.Group()); }
  // Rebuild only the layers whose input changed.
  async build(s, blocked, moved) {
    const k = await loadKit().catch(e => { if (!this.bare) console.warn('3D: no plants or rocks,', e.message); this.bare = true; }); if (!k) return;
    const season = s.season?.name || '', n = s.size, t = this.t, seed = t.seed;
    const again = (name, ...v) => { const key = JSON.stringify(v); if (!moved && this.keys[name] === key) return false; this.keys[name] = key; empty(this[name]); return true; };
    const on = (x, z, extra) => ({ x, y: t.heightAt(x, z), z, ...extra }), xy = i => [i % n, Math.floor(i / n)];
    const tree = (x, z, s0, r, out) => {
      const drift = noise(x / 7, z / 7, seed + 5), pine = noise(x / 9, z / 9, seed + 8) + (r - .5) * .25 > .56;
      const size = pine ? 2.5 + 2.2 * r : 1.6 + 1.5 * r;
      out[pine ? 2 : r * 7.3 % 1 > .5 ? 1 : 0].push(on(x, z, { ry: r * 40, s: [size * s0, size * s0 * (.92 + .2 * (r * 5.7 % 1)), size * s0], color: foliage(season, pine, r, drift) }));
    };
    const stand = (group, lists, shapes = k.trees) => lists.forEach((l, i) => l.length && group.add(spread(shapes[i], swaying, l)));

    if (again('far', season, n)) { // the land around the map: groves, and mountains in the haze
      const out = [[], [], []], R = 44;
      for (let z = -R; z < n + R; z += 2.4) for (let x = -R; x < n + R; x += 2.4) {
        if (x > -1 && z > -1 && x < n + 1 && z < n + 1) continue;
        const r = hash2(Math.round(x * 10), Math.round(z * 10), seed + 31);
        if (noise(x / 10, z / 10, seed + 33) + r * .22 < .66) continue;
        const px = x + r * 1.6, pz = z + (r * 9.1 % 1) * 1.6; if (t.wet(px, pz) < .02) tree(px, pz, 1.1, r, out);
      }
      stand(this.far, out, k.distant);
      const peaks = [[], [], []];
      for (let i = 0; i < 15; i++) {
        const a = i / 15 * 6.283 + hash2(i, 1, seed) * .2, r = n * .5 + 33 + 9 * hash2(i, 2, seed), x = n / 2 + Math.cos(a) * r * 1.1, z = n / 2 + Math.sin(a) * r * 1.1;
        if (t.wet(x, z) < .01) peaks[i % 3].push(on(x, z, { ry: hash2(i, 3, seed) * 6, s: (i % 3 === 2 ? 7.5 : 5.5) * (.8 + .5 * hash2(i, 4, seed)) }));
      }
      peaks.forEach((l, i) => l.length && this.far.add(scatter(k.mountains[i], still, l)));
    }
    const young = new Set(s.saplings || []), wood = i => s.tiles[i] === 1 && !young.has(i);
    if (again('woods', season, s.map)) {
      const out = [[], [], []], low = [], stumps = [];
      s.tiles.forEach((tile, i) => {
        if (tile !== 1) return; const [x, y] = xy(i), r = hash2(x, y, seed + 1), q = hash2(x, y, seed + 2), px = x + .5 + (r - .5) * .6, pz = y + .5 + (q - .5) * .6;
        if (young.has(i)) return tree(px, pz, .34, r, out);
        const near = [i - 1, i + 1, i - n, i + n].filter(wood).length;
        tree(px, pz, near < 3 ? .82 : 1, r, out);
        if (q < .34) low.push(on(x + .5 + (q * 9 % 1 - .5) * .9, y + .5 + (r * 9 % 1 - .5) * .9, { ry: q * 50, s: .55 + .5 * r, color: foliage(season, false, r, .2).multiplyScalar(.86) }));
        if (near < 3 && r * 31 % 1 < .25) stumps.push(on(x + .5 - (r - .5) * .9, y + .5 - (q - .5) * .9, { ry: r * 9, s: .8 + .5 * q }));
      });
      stand(this.woods, out);
      if (low.length) this.woods.add(spread(k.bush, swaying, low)); if (stumps.length) this.woods.add(scatter(k.stump, still, stumps));
    }
    if (again('meadow', season, s.map, s.paths, s.stone_paths, s.field?.map(f => [f.x, f.y]), s.bushes?.map(b => [b.x, b.y]), s.graveyard)) {
      const tufts = [], flowers = [], reeds = [], stones = [], boulders = [[], [], []], stony = new Set(s.stony || []), soil = new Set(s.soil || []);
      const tone = season === 'autumn' ? [.15, .46, .46] : season === 'winter' ? [.17, .2, .48] : [.25, .42, season === 'summer' ? .37 : .41];
      const petals = [0xfff4e0, 0xf6cf4f, 0xe9788c, 0xa98bdc, 0xffffff].map(h => new THREE.Color(h));
      for (let i = 0; i < n * n; i++) {
        if (s.tiles[i] !== 0 || blocked.has(i)) continue;
        const [x, y] = xy(i), r = hash2(x, y, seed + 41), q = hash2(x, y, seed + 43), lush = noise(x / 5, y / 5, seed + 44);
        const wet = t.wet(x + .5, y + .5), rock = stony.has(i), spot = k2 => [x + .08 + .84 * hash2(x * 7 + k2, y, seed + 45), y + .08 + .84 * hash2(x, y * 7 + k2, seed + 46)];
        if (rock) {
          if (r < .085) { const [a, b] = spot(0); boulders[Math.floor(q * 3)].push(on(a, b, { ry: q * 30, s: 1.0 + .8 * (r * 90 % 1) })); }
          else if (r < .42) for (let j = 0; j < 1 + q * 2.4; j++) { const [a, b] = spot(j); stones.push(on(a, b, { ry: a * 9, s: .5 + 1.1 * hash2(j, i, seed) })); }
        } else if (r > .995) { const [a, b] = spot(0); boulders[2].push(on(a, b, { ry: q * 30, s: .9 + q * .5 })); }
        if (wet > .17 && wet < .5) {
          for (let j = 0; j < 2; j++) if (hash2(i, j, seed + 47) < .5) { const [a, b] = spot(j), h = t.heightAt(a, b); if (h > LEVEL - .1 && h < LEVEL + .13) reeds.push({ x: a, y: Math.max(h, LEVEL - .06), z: b, ry: a * 20, s: .7 + .5 * q, color: C(.2 + .03 * q, .36, .42) }); }
          if (q < .3) { const [a, b] = spot(5); stones.push(on(a, b, { ry: a * 9, s: .6 + r })); }
        }
        const many = Math.round((rock ? .4 : 1) * (lush * 4.4 - .7 + r));
        for (let j = 0; j < many; j++) { const [a, b] = spot(j + 10); if (t.heightAt(a, b) > LEVEL + .1) tufts.push(on(a, b, { ry: a * 30, s: [.8 + .5 * q, .7 + .9 * hash2(i, j, seed + 48), .8 + .5 * q], color: C(tone[0] + .03 * (lush - .5), tone[1], tone[2] + .07 * (hash2(j, i, seed) - .5)) })); }
        if (season !== 'winter' && !soil.has(i) && noise(x / 4, y / 4, seed + 49) > (season === 'autumn' ? .76 : .62)) for (let j = 0; j < 1 + r * 4; j++) { const [a, b] = spot(j + 20); if (t.heightAt(a, b) > LEVEL + .1) flowers.push(on(a, b, { ry: a * 9, s: .8 + .6 * q, color: petals[Math.floor(noise(x / 6, y / 6, seed + 50) * 7 + j * .4) % 5] })); }
      }
      const quiet = { shadow: false };
      for (const [g, m, l, o] of [[TUFT, grassy, tufts, quiet], [FLOWER, grassy, flowers, quiet], [REED, grassy, reeds, quiet], [k.pebble, still, stones], ...k.rocks.map((g, i) => [g, still, boulders[i]])]) if (l.length) this.meadow.add(spread(g, m, l, o));
    }
    if (again('crops', s.field)) {
      const sprouts = [], rows = [], ears = [], heads = [];
      for (const f of s.field || []) {
        if (!f.planted && !f.ripe) continue;
        const r = hash2(f.x, f.y, seed + 61), o = on(f.x + .5, f.y + .5, { ry: r > .5 ? Math.PI : 0 });
        if (f.roots) { o.s = f.ripe ? 1 : f.growing ? .8 : .5; o.s = [1, o.s, 1]; o.color = C(.27, .42, .40 + .05 * r); (f.ripe || f.growing ? heads : sprouts).push(o); }
        else if (f.ripe) { o.s = [1, 1 + .12 * r, 1]; o.color = C(.115 + .012 * r, .72, .5); ears.push(o); }
        else if (f.growing) { o.s = [1, .68 + .1 * r, 1]; o.color = C(.225 + .02 * r, .46, .42); rows.push(o); }
        else { o.color = C(.27, .5, .46); sprouts.push(o); }
      }
      if (sprouts.length) this.crops.add(scatter(SPROUTS, grassy, sprouts, { shadow: false }));
      if (rows.length) this.crops.add(scatter(k.rows, corn, rows)); if (ears.length) this.crops.add(scatter(k.ears, corn, ears)); if (heads.length) this.crops.add(scatter(k.heads, still, heads));
    }
    if (again('berries', season, s.bushes)) {
      const bushes = [], berries = [];
      for (const b of s.bushes || []) {
        const r = hash2(b.x, b.y, seed + 71), c = on(b.x + .5, b.y + .5, { ry: r * 6, s: 1.05 + .2 * r, color: C(.28, .44, .36) }); bushes.push(c);
        for (let j = 0; j < Math.min(9, b.berries * 2); j++) { const a = j * 2.4 + r * 6, e = .25 + .6 * hash2(j, b.x, seed); berries.push({ x: c.x + Math.cos(a) * .30 * Math.cos(e), y: c.y + .16 + .26 * Math.sin(e), z: c.z + Math.sin(a) * .28 * Math.cos(e) }); }
      }
      if (bushes.length) this.berries.add(scatter(k.bush, swaying, bushes)); if (berries.length) this.berries.add(scatter(BERRY, still, berries));
    }
    const dead = (s.villagers || []).filter(v => v.action === 'grave').map(v => [v.x, v.y]);
    if (again('graves', dead, s.graveyard)) {
      if (dead.length) this.graves.add(scatter(GRAVE, still, dead.map(([x, y]) => on(x + .5, y + .35, { ry: (hash2(x, y, seed) - .5) * .3, s: 1.15 }))));
      const g = s.graveyard; if (g && k.fence) {
        const rails = [], w = k.fence.boundingBox ?? (k.fence.computeBoundingBox(), k.fence.boundingBox), long = w.max.x - w.min.x, f = 1 / long;
        for (let i = 0; i < g.w; i++) for (const z of [g.y, g.y + g.h]) if (z === g.y || i !== Math.floor(g.w / 2)) rails.push(on(g.x + i + .5, z, { s: [f, 1.7, 1.7] }));
        for (let i = 0; i < g.h; i++) for (const x of [g.x, g.x + g.w]) rails.push(on(x, g.y + i + .5, { ry: Math.PI / 2, s: [f, 1.7, 1.7] }));
        this.graves.add(scatter(k.fence, still, rails));
      }
    }
  }
}

// Buildings, sites, bridges, wells, hens, smoke. One InstancedMesh per look, so a
// town of two hundred houses is a dozen draw calls.
import * as THREE from 'three';
import { model, pieces, paint, merge, scatter, empty, hash2, PALETTE } from './assets.js';
import { worldMaterial, U, PANE } from './light.js';
import { lookOf, rts, DOCK, CRATES, BARREL, LOGS } from './registry.js';
import { LEVEL } from './terrain.js';

const solid = worldMaterial(), walls = worldMaterial({ clip: true }); walls.side = THREE.DoubleSide;
const puffy = new THREE.MeshLambertMaterial({ transparent: true, opacity: .55, depthWrite: false });
puffy.onBeforeCompile = sh => { sh.fragmentShader = sh.fragmentShader.replace('#include <opaque_fragment>', '#include <opaque_fragment>\ngl_FragColor.a *= pow(abs(normalize(vNormal).z), 2.5);'); }; // thin at the rim
const flame = new THREE.MeshBasicMaterial({ toneMapped: false }), FIRE = [0xff7a22, 0xffa62e, 0xffd95a].map(h => new THREE.Color(h)), SOOT = new THREE.Color(0x2f2a2c), STEAM = new THREE.Color(0xf4f1ec);
const wood = PALETTE.Wood, box = (w, h, d, x, y, z, c) => paint(new THREE.BoxGeometry(w, h, d).translate(x, y, z), c);

// Roof boards of the all-wood models get their own colour: what faces up, high enough.
function reroof(geo, from, hex) {
  const c = new THREE.Color(hex), p = geo.attributes.position, n = geo.attributes.normal, k = geo.attributes.color;
  for (let i = 0; i < p.count; i++) if (n.getY(i) > .35 && p.getY(i) > from) { const v = .9 + .18 * hash2(Math.round(p.getZ(i) * 9), Math.round(n.getX(i) * 3)); k.setXYZ(i, c.r * v, c.g * v, c.b * v); }
}
const shapes = new Map();
function shape(look) { // -> {geo, sails?, w, d, h}: middle of the body at the origin
  const key = JSON.stringify(look);
  if (!shapes.has(key)) shapes.set(key, (async () => {
    const url = rts(look.file); let geo = (await model(url, { only: look.only, tint: look.tint })).clone();
    let body = (await (look.body ? model(url, { only: [look.body] }) : geo)).clone();
    if (look.roof || look.thatch) { geo.attributes.color = geo.attributes.color.clone(); reroof(geo, look.thatch ?? .45, look.roof ?? 0xd8b160); }
    let sails = null, hub = null;
    if (look.mill) {
      const all = pieces(geo), turning = g => g.boundingBox.min.z > .29 && g.boundingBox.max.y > .32;
      sails = merge(all.filter(turning)); geo = merge(all.filter(g => !turning(g))); sails.computeBoundingBox(); hub = sails.boundingBox.getCenter(new THREE.Vector3()); sails.translate(-hub.x, -hub.y, -hub.z);
    }
    if (look.turn) { geo.rotateY(look.turn); body.rotateY(look.turn); }
    if (look.panes) geo = merge([geo, ...look.panes.flatMap(([x, y, z, w, h]) => {
      const glass = new THREE.BoxGeometry(w, h, .02).translate(x, y, z + .012); glass.setAttribute('color', new THREE.Float32BufferAttribute(Array.from({ length: glass.attributes.position.count }, () => PANE).flat(), 3));
      return [box(w + .035, h + .035, .02, x, y, z, 0x7a4f30), glass, box(.012, h, .026, x, y, z + .012, 0x7a4f30)];
    })]);
    body.computeBoundingBox(); const b = body.boundingBox, cx = (b.min.x + b.max.x) / 2, cz = (b.min.z + b.max.z) / 2;
    geo.translate(-cx, 0, -cz); geo.computeBoundingBox();
    return { geo, sails, hub: hub && hub.sub(new THREE.Vector3(cx, 0, cz)), w: b.max.x - b.min.x, d: b.max.z - b.min.z, h: geo.boundingBox.max.y };
  })());
  return shapes.get(key);
}
const roofTiles = new THREE.ConeGeometry(.78, .42, 4).rotateY(Math.PI / 4).translate(0, 1.23, 0);
const WELL = (() => { const geo = merge([paint(new THREE.CylinderGeometry(.44, .48, .42, 10).translate(0, .21, 0), PALETTE.Stone), paint(new THREE.CylinderGeometry(.34, .34, .02, 10).translate(0, .425, 0), 0x2f6f80), box(.08, 1.1, .08, -.42, .55, 0, wood), box(.08, 1.1, .08, .42, .55, 0, wood), box(.9, .06, .06, 0, .92, 0, wood), paint(roofTiles, PALETTE.Main), paint(new THREE.CylinderGeometry(.09, .07, .13, 8).translate(.05, .66, 0), PALETTE.Wood_Light)]); return { geo, w: 1, d: 1, h: 1.45 }; })();
const SCAFFOLD = (() => { // one unit wide, deep and high; stretched over the site
  const g = []; for (const x of [0, .5, 1]) for (const z of [0, 1]) g.push(box(.035, 1, .035, x, .5, z, 0xb98a55));
  for (const y of [.38, .76]) { for (const z of [0, 1]) g.push(box(1.08, .03, .03, .5, y, z, 0xb98a55)); for (const x of [0, 1]) g.push(box(.03, .03, 1.08, x, y, .5, 0xb98a55)); g.push(box(1, .02, .12, .5, y + .02, 1.02, PALETTE.Wood_Light)); }
  return merge(g);
})();
const HEN = merge([paint(new THREE.IcosahedronGeometry(.1, 1).scale(.85, .85, 1.2).translate(0, .12, 0), 0xfbf3e2), paint(new THREE.IcosahedronGeometry(.055, 1).translate(0, .23, .1), 0xfbf3e2), paint(new THREE.ConeGeometry(.022, .06, 4).rotateX(Math.PI / 2).translate(0, .225, .17), 0xe59a35), box(.02, .04, .06, 0, .29, .1, 0xd2493a), paint(new THREE.ConeGeometry(.06, .13, 5).rotateX(-1).translate(0, .18, -.13), 0xe7d6b8)]);
const PUFF = new THREE.IcosahedronGeometry(1, 1), FLAME = new THREE.ConeGeometry(.5, 1.2, 5).translate(0, .6, 0);
const M = new THREE.Matrix4(), Q = new THREE.Quaternion(), E = new THREE.Euler(), P = new THREE.Vector3(), S = new THREE.Vector3();

export const spanOf = b => [b.w || 2, b.h || 2];
export class Buildings {
  constructor(terrain) {
    this.t = terrain; this.group = new THREE.Group(); this.key = ''; this.list = []; this.hens = []; this.fires = []; this.mills = [];
    this.smoke = new THREE.InstancedMesh(PUFF, puffy, 420); this.flames = new THREE.InstancedMesh(FLAME, flame, 120);
    this.smoke.frustumCulled = this.flames.frustumCulled = false; this.smoke.count = this.flames.count = 0;
    this.stand = new THREE.Group(); this.group.add(this.stand, this.smoke, this.flames);
  }
  static plan(s) { // what stands or is going up: [{b, built 0..1, ruin, site}]
    const sites = new Map((s.village?.sites || []).map(x => [x.x + ',' + x.y, x]));
    const all = (s.buildings || []).map(b => { const site = sites.get(b.x + ',' + b.y); sites.delete(b.x + ',' + b.y); return { b, site, ruin: !!b.ruin, built: b.ruin ? .42 : b.done ? 1 : (site?.progress || 0) / 100 }; });
    for (const x of sites.values()) all.push({ b: x, site: x, ruin: false, built: (x.progress || 0) / 100 });
    return all;
  }
  facing(b, s) { // towards the door; a pier towards the water
    const [w, h] = spanOf(b), n = s.size;
    if (b.kind === 'fishing_hut') { let best = [0, -1]; for (const [a, x, z] of [[0, b.x + w / 2, b.y + h + 1], [Math.PI / 2, b.x + w + 1, b.y + h / 2], [Math.PI, b.x + w / 2, b.y - 1], [-Math.PI / 2, b.x - 1, b.y + h / 2]]) { const m = this.t.wet(x, z); if (m > best[1]) best = [a, m]; } return best[0]; }
    if (!b.doors?.length) return 0; if (b.kind === 'storehouse') return b.x % 2 ? 0 : Math.PI / 2; // its open front to the default view
    const i = b.doors[0], x = i % n, y = Math.floor(i / n);
    return y >= b.y + h ? 0 : x >= b.x + w ? Math.PI / 2 : y < b.y ? Math.PI : x < b.x ? -Math.PI / 2 : 0;
  }
  async build(s, blocked, moved) {
    const plan = Buildings.plan(s), key = JSON.stringify([plan.map(({ b, built, ruin, site }) => [b.kind, b.x, b.y, b.w, b.h, b.name, b.hens, b.burning, b.doors, built, ruin, !!site]), s.bridges]);
    if (key === this.key && !moved) { plan.forEach((p, i) => { this.list[i].b = p.b; }); return false; } // the same town, told anew
    this.key = key;
    const looks = new Map(), seed = this.t.seed, list = [], props = { [CRATES]: [], [BARREL]: [], [LOGS]: [] }, frames = [], hens = [], mills = [];
    for (const { b, built, ruin, site } of plan) {
      const r = hash2(b.x, b.y, seed + 81), [w, h] = spanOf(b), x = b.x + w / 2, z = b.y + h / 2, a = this.facing(b, s), y = this.t.heightAt(x, z);
      const look = b.kind === 'well' ? null : lookOf(b, r), sh = b.kind === 'well' ? WELL : await shape(look || lookOf({ kind: 'storehouse' }, r)).catch(() => null);
      const side = Math.abs(Math.sin(a)) > .5, W = side ? h : w, D = side ? w : h;
      const g = sh || { geo: box(1, .8, 1, 0, .4, 0, 0xc08a54), w: 1, d: 1, h: .8 }, scale = Math.min(W / g.w, D / g.d) * (b.kind === 'well' ? .98 : look?.over ?? 1.02);
      const e = { b, x, y: y - (look?.pier ? -.02 : .015), z, a, scale, h: g.h * scale, built, ruin, lit: 0, shape: g, home: b.kind === 'house' };
      e.front = [x + Math.sin(a) * (D / 2 + .35), z + Math.cos(a) * (D / 2 + .35)];
      e.box = new THREE.Box3(new THREE.Vector3(b.x, y - .1, b.y), new THREE.Vector3(b.x + w, y + Math.max(.6, e.h * Math.max(.25, built)), b.y + h));
      list.push(e); if (!looks.has(g)) looks.set(g, []); looks.get(g).push(e);
      if (g.sails && built >= 1) mills.push(e);
      if (site && !ruin) frames.push({ x: b.x - .08, y: y - .05, z: b.y - .08, s: [w + .16, Math.max(1, e.h * .82), h + .16] });
      // Goods lie at the free squares beside stores, workshops and sites.
      if (/store|workshop/.test(b.kind) || site) for (const [px, pz, k] of [[b.x - .45, b.y + h - .5, 0], [b.x + w + .45, b.y + .6, 1], [b.x + w + .45, b.y + h - .4, 2]]) {
        if (blocked.has(Math.floor(pz) * s.size + Math.floor(px)) || hash2(b.x + k, b.y, seed + 83) < .3) continue;
        const kind = [LOGS, CRATES, BARREL][(k + Math.floor(r * 3)) % 3]; props[kind].push({ x: px, y: this.t.heightAt(px, pz) + (kind === LOGS ? .08 : 0), z: pz, ry: kind === LOGS ? Math.PI / 2 + (r - .5) * .4 : r * 6, s: kind === LOGS ? .62 : kind === BARREL ? 2.6 : 1.5 });
        if (kind === BARREL) props[kind].push({ x: px + .22, y: this.t.heightAt(px, pz), z: pz + .2, ry: r * 9, s: 2.4 });
      }
      for (let k = 0; k < Math.min(6, b.hens || 0); k++) hens.push({ x: e.front[0], z: e.front[1], k, a });
    }
    const meshes = []; // everything is loaded before the old town goes
    for (const [g, es] of looks) {
      const geo = g.geo.clone(), state = new THREE.InstancedBufferAttribute(new Float32Array(es.length * 2), 2); geo.setAttribute('iState', state);
      const m = scatter(geo, walls, es.map(e => ({ x: e.x, y: e.y, z: e.z, ry: e.a, s: e.scale, color: new THREE.Color().setScalar(e.ruin ? .3 : .94 + .12 * hash2(e.b.x, e.b.y, 5)) })));
      es.forEach((e, i) => { e.slot = [state, i]; state.setXY(i, 0, e.built >= 1 ? 99 : g.h * Math.max(.06, e.built)); }); m.userData.own = true; meshes.push(m);
    }
    for (const [url, items] of Object.entries(props)) if (items.length) { const g = await model(url).catch(() => null); if (g) meshes.push(scatter(g, solid, items)); }
    if (frames.length) meshes.push(scatter(SCAFFOLD, solid, frames));
    const dock = this.t.crossings.length && await model(DOCK).catch(() => null);
    if (dock) meshes.push(scatter(dock, solid, this.t.crossings.map(c => { const len = c.w + 1.5; return { x: c.across ? c.x + c.w / 2 : c.x + .5, y: LEVEL + .17, z: c.across ? c.y + .5 : c.y + c.w / 2, ry: c.across ? Math.PI / 2 : 0, s: [1.75, 1.25, len / 1.22] }; })));
    this.sails = mills.length ? scatter(mills[0].shape.sails, solid, mills.map(() => ({ x: 0, y: 0, z: 0 }))) : null;
    if (this.sails) { this.sails.frustumCulled = false; meshes.push(this.sails); }
    this.flock = hens.length ? scatter(HEN, solid, hens.map(() => ({ x: 0, y: 0, z: 0 }))) : null;
    if (this.flock) { this.flock.frustumCulled = false; meshes.push(this.flock); }
    empty(this.stand); this.stand.add(...meshes); this.list = list; this.hens = hens; this.mills = mills; this.lit = '';
    return true;
  }
  // Who is at home decides which windows are lit.
  lights(s, home) {
    const key = this.list.map((e, i) => home.get(e.b) || (/archive|school|workshop|big/.test(e.b.kind + e.b.name) ? 1 : 0)).join();
    if (key === this.lit) return false; this.lit = key;
    key.split(',').forEach((v, i) => { const e = this.list[i]; if (!e) return; e.lit = e.built >= 1 && !e.ruin && +v ? 1 : 0; const [a, k] = e.slot; a.setX(k, e.lit); a.needsUpdate = true; });
    return true;
  }
  // The detail map: contact shade, lamplight and trodden ground, 4 x 4 per square.
  detail(s) {
    const F = 4, n = s.size * F, d = new Uint8Array(n * n * 4);
    const dab = (c, x, z, r, v, pow = 1) => { for (let j = Math.max(0, Math.floor((z - r) * F)); j < Math.min(n, (z + r) * F); j++) for (let i = Math.max(0, Math.floor((x - r) * F)); i < Math.min(n, (x + r) * F); i++) { const q = 1 - Math.hypot((i + .5) / F - x, (j + .5) / F - z) / r; if (q > 0) { const k = (j * n + i) * 4 + c; d[k] = Math.max(d[k], 255 * v * q ** pow); } } };
    const slab = (c, b, r, v) => { const [w, h] = spanOf(b); for (let j = Math.max(0, Math.floor((b.y - r) * F)); j < Math.min(n, (b.y + h + r) * F); j++) for (let i = Math.max(0, Math.floor((b.x - r) * F)); i < Math.min(n, (b.x + w + r) * F); i++) { const x = (i + .5) / F, z = (j + .5) / F, o = Math.hypot(Math.max(0, b.x - x, x - b.x - w), Math.max(0, b.y - z, z - b.y - h)), q = 1 - o / r; if (q > 0) { const k = (j * n + i) * 4 + c; d[k] = Math.max(d[k], 255 * v * Math.min(1, q)); } } };
    s.tiles.forEach((t, i) => { if (t === 1) dab(0, i % s.size + .5, Math.floor(i / s.size) + .5, 1.1, .55); });
    for (const e of this.list) {
      if (!this.t.decks.size || e.b.kind !== 'fishing_hut') { slab(0, e.b, .7, .8); slab(2, e.b, 1.05, .8); dab(2, ...e.front, 1.3, 1); }
      if (e.lit) { dab(1, ...e.front, 2.9, .95, 1.5); dab(1, e.x, e.z, 2.2, .42); }
      if (e.b.burning === 'flames') dab(1, e.x, e.z, 6, 1, 1.2);
    }
    U.uDetail.value.dispose(); const t = U.uDetail.value = new THREE.DataTexture(d, n, n); t.minFilter = t.magFilter = THREE.LinearFilter; t.needsUpdate = true; U.uSize.value = s.size;
  }
  hit(ray) { let best = null, at = Infinity; for (const e of this.list) { const p = ray.ray.intersectBox(e.box, P); if (p) { const d = p.distanceTo(ray.ray.origin); if (d < at) { at = d; best = e.b; } } } return best && { b: best, at }; }
  update(time, hearths) {
    if (this.sails) { this.mills.forEach((e, i) => { const h = e.shape.hub; P.set(h.x, h.y, h.z).multiplyScalar(e.scale).applyAxisAngle(S.set(0, 1, 0), e.a).add(S.set(e.x, e.y, e.z)); Q.setFromEuler(E.set(0, e.a, time * .5 + i, 'YXZ')); this.sails.setMatrixAt(i, M.compose(P, Q, S.setScalar(e.scale))); }); this.sails.instanceMatrix.needsUpdate = true; }
    if (this.flock) { this.hens.forEach((h, i) => { // a few steps, a look around, a peck
      const c = Math.floor(time / 2.2 + h.k * .37), u = Math.min(1, (time / 2.2 + h.k * .37 - c) * 2.5), at = k => [h.x + (hash2(h.k, k, 91) - .5) * 2.2 + Math.sin(h.a) * .5, h.z + (hash2(k, h.k, 92) - .5) * 2.2 + Math.cos(h.a) * .5], [ax, az] = at(c), [bx, bz] = at(c + 1);
      P.set(ax + (bx - ax) * u, 0, az + (bz - az) * u); P.y = this.t.heightAt(P.x, P.z) + (u < 1 ? Math.abs(Math.sin(u * 25)) * .025 : 0); Q.setFromEuler(E.set(u === 1 && (c + h.k) % 3 ? .5 + .3 * Math.sin(time * 7 + h.k) : 0, Math.atan2(bx - ax, bz - az), 0, 'YXZ')); this.flock.setMatrixAt(i, M.compose(P, Q, S.setScalar(1)));
    }); this.flock.instanceMatrix.needsUpdate = true; }
    let n = 0, f = 0; Q.identity();
    const puff = (x, y, z, age, size, rise, tint = STEAM) => { if (n >= 420) return; P.set(x + age * age * .9 + .12 * Math.sin(time + y + age * 5), y + age * rise, z + age * .3); this.smoke.setColorAt(n, tint); this.smoke.setMatrixAt(n++, M.compose(P, Q, S.setScalar(size * (.35 + age) * Math.min(1, (1 - age) * 2.2)))); };
    for (const e of this.list) {
      if (e.b.burning) { for (let k = 0; k < 16; k++) puff(e.x + (hash2(k, 1) - .5), e.y + e.h * .8, e.z + (hash2(k, 2) - .5), (time * .22 + k / 16) % 1, 1, 5, SOOT); if (e.b.burning === 'flames') for (let k = 0; k < 24 && f < 120; k++) { // tongues all over the roof, the bright ones within
          const u = (time * (1.1 + .5 * hash2(k, 6)) + hash2(k, 7)) % 1, r = .95 - .25 * (k % 3), h = Math.sin(u * Math.PI); P.set(e.x + (hash2(k, 3) - .5) * 1.9 * r, e.y + e.h * (.42 + .4 * (1 - Math.abs(hash2(k, 3) - .5) * 2)) + u * .35, e.z + (hash2(k, 4) - .5) * 1.9 * r);
          this.flames.setColorAt(f, FIRE[k % 3]); this.flames.setMatrixAt(f++, M.compose(P, Q, S.set(.5 * h, .95 * h * (1 - .18 * (k % 3)), .5 * h)));
        } }
      else if (hearths && e.home && e.lit && e.built >= 1 && hash2(e.b.x, e.b.y, 7) < .6) for (let k = 0; k < 5; k++) puff(e.x, e.y + e.h * .9, e.z, (time * .16 + k / 5 + hash2(e.b.x, e.b.y)) % 1, .3, 2.1);
    }
    this.smoke.count = n; this.flames.count = f; for (const m of [this.smoke, this.flames]) { m.instanceMatrix.needsUpdate = true; if (m.instanceColor) m.instanceColor.needsUpdate = true; }
  }
}

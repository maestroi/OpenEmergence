// Asset layer: glTF file -> one merged, palette-coloured geometry per model, so
// that every model in the world is a single draw call with the same material.
// The Quaternius packs use flat named materials (Wood, Stone, Main …); the
// colours here replace the pack's, which is what makes the packs match.
import * as THREE from 'three';
import { GLTFLoader } from 'three/addons/loaders/GLTFLoader.js';
import { mergeGeometries } from 'three/addons/utils/BufferGeometryUtils.js';

export const PALETTE = {
  Wood: 0x8f5f3a, Wood_Light: 0xc08a54, Stone: 0xb3ad9d, Walls: 0xf3e6c9, Main: 0xc4614a,
  Green: 0x6f9f3c, Dirt: 0x7d5a3a, Wheat: 0xe9c04f, Fabric: 0xf0d9a0, Snow: 0xf4f6f2,
  Metal: 0x6b6762, Metal_Light: 0xa7a9a8, Yellow: 0xedc34e, Red: 0xd2493a, Gold: 0xe8b64c,
  Water: 0x58b7c4, Orange: 0xe58a3c, Glass: 0x9fc4cf,
};
const loader = new GLTFLoader();
const files = new Map();
export const loadFile = url => files.get(url) || files.set(url, loader.loadAsync(url)).get(url);

// Give a geometry one flat colour (linear, as three expects vertex colours).
export function paint(geo, hex) {
  const c = new THREE.Color(hex), n = geo.attributes.position.count, a = new Float32Array(n * 3);
  for (let i = 0; i < n; i++) a.set([c.r, c.g, c.b], i * 3);
  return geo.setAttribute('color', new THREE.BufferAttribute(a, 3));
}
// Merge painted parts into one indexed-free geometry of position/normal/color.
export function merge(parts) {
  return mergeGeometries(parts.map(g => {
    const o = g.index ? g.toNonIndexed() : g;
    for (const k of Object.keys(o.attributes)) if (!['position', 'normal', 'color'].includes(k)) o.deleteAttribute(k);
    return o;
  }));
}

// A model of the pack. `only` keeps some materials, `tint` overrides colours.
const models = new Map();
export function model(url, { only, tint = {} } = {}) {
  const key = url + JSON.stringify([only, tint]);
  if (!models.has(key)) models.set(key, loadFile(url).then(({ scene }) => {
    scene.updateMatrixWorld(true);
    const parts = [];
    scene.traverse(o => {
      if (!o.isMesh || only && !only.includes(o.material.name)) return;
      const name = o.material.name, hex = tint[name] ?? PALETTE[name];
      parts.push(paint(o.geometry.clone().applyMatrix4(o.matrixWorld), hex ?? o.material.color));
    });
    const geo = merge(parts); geo.computeBoundingBox();
    return geo;
  }));
  return models.get(key);
}

// Split a geometry into its separate pieces (one stalk of a wheat field, one
// crown of a tree), largest first. Vertices at the same spot belong together.
export function pieces(geo) {
  const p = geo.attributes.position, n = p.count, parent = Int32Array.from({ length: n }, (_, i) => i);
  const find = i => { while (parent[i] !== i) i = parent[i] = parent[parent[i]]; return i; };
  const at = new Map();
  for (let i = 0; i < n; i++) {
    const k = [p.getX(i), p.getY(i), p.getZ(i)].map(v => Math.round(v * 1e4)).join();
    if (at.has(k)) parent[find(i)] = find(at.get(k)); else at.set(k, i);
    if (i % 3) parent[find(i)] = find(i - 1);
  }
  const groups = new Map();
  for (let i = 0; i < n; i += 3) { const r = find(i); groups.get(r)?.push(i) ?? groups.set(r, [i]); }
  return [...groups.values()].sort((a, b) => b.length - a.length).map(tris => {
    const out = new THREE.BufferGeometry();
    for (const [name, attr] of Object.entries(geo.attributes)) {
      const s = attr.itemSize * 3, a = new Float32Array(tris.length * s);
      tris.forEach((t, k) => a.set(attr.array.subarray(t * attr.itemSize, t * attr.itemSize + s), k * s));
      out.setAttribute(name, new THREE.BufferAttribute(a, attr.itemSize));
    }
    out.computeBoundingBox();
    return out;
  });
}

// Deterministic noise shared by everything that is placed or coloured.
export const hash2 = (x, y, seed = 0) => { let h = Math.imul(x + 1, 374761393) ^ Math.imul(y + 1, 668265263) ^ seed; h = Math.imul(h ^ h >>> 13, 1274126177); h = Math.imul(h ^ h >>> 16, 0x5bd1e995); return ((h ^ h >>> 15) >>> 0) / 4294967296; };
export const hashStr = s => { let h = 2166136261; for (const c of String(s)) h = Math.imul(h ^ c.charCodeAt(0), 16777619); return h >>> 0; };
export function noise(x, y, seed = 0) { // smooth value noise, 0..1
  const x0 = Math.floor(x), y0 = Math.floor(y); let u = x - x0, v = y - y0;
  u = u * u * (3 - 2 * u); v = v * v * (3 - 2 * v);
  return (hash2(x0, y0, seed) * (1 - u) + hash2(x0 + 1, y0, seed) * u) * (1 - v) + (hash2(x0, y0 + 1, seed) * (1 - u) + hash2(x0 + 1, y0 + 1, seed) * u) * v;
}

// Many copies of one geometry. items: {x, y, z, ry?, rx?, s | [sx, sy, sz], color?}
const O = new THREE.Object3D();
export function scatter(geo, mat, items, { shadow = true, receive = true } = {}) {
  const m = new THREE.InstancedMesh(geo, mat, Math.max(1, items.length)); m.count = items.length;
  items.forEach((p, i) => {
    O.position.set(p.x, p.y, p.z); O.rotation.set(p.rx || 0, p.ry || 0, 0);
    Array.isArray(p.s) ? O.scale.set(...p.s) : O.scale.setScalar(p.s ?? 1);
    O.updateMatrix(); m.setMatrixAt(i, O.matrix); if (p.color) m.setColorAt(i, p.color);
  });
  m.castShadow = shadow; m.receiveShadow = receive;
  return m;
}
// The same in patches of 32 x 32 squares, so that the camera and the sun skip
// what they do not see: for what covers the whole map.
export function spread(geo, mat, items, o) {
  const patches = new Map(), g = new THREE.Group();
  for (const i of items) { const k = Math.floor(i.x / 32) + ',' + Math.floor(i.z / 32); patches.get(k)?.push(i) ?? patches.set(k, [i]); }
  for (const list of patches.values()) g.add(scatter(geo, mat, list, o));
  return g;
}
// Clear a layer and free its instances; shapes are shared and stay, except those
// made for one mesh alone (userData.own).
export function empty(group) { for (const o of [...group.children]) { group.remove(o); o.traverse(m => { m.dispose?.(); if (m.userData.own) m.geometry.dispose(); }); } }

// Coarser copy: corners within one cell meet in their middle, and triangles
// that lose a corner go. Colour stays with the triangle, so edges stay crisp.
export function coarse({ p, n, c, s = [] }, cell) {
  const spots = new Map(), n0 = p.length / 3, of = new Int32Array(n0), sums = [];
  for (let i = 0; i < n0; i++) {
    const key = [0, 1, 2].map(k => Math.round(p[i * 3 + k] / cell)).join(); let j = spots.get(key);
    if (j === undefined) { spots.set(key, j = sums.length); sums.push([0, 0, 0, 0, 0, 0, 0, s.slice(i * 4, i * 4 + 3)]); }
    of[i] = j; const t = sums[j]; for (let k = 0; k < 3; k++) { t[k] += p[i * 3 + k]; t[3 + k] += n[i * 3 + k]; } t[6]++;
  }
  const out = { p: [], n: [], c: [], s: [] }, seen = new Set();
  for (let i = 0; i < n0; i += 3) {
    const t = [of[i], of[i + 1], of[i + 2]]; if (t[0] === t[1] || t[1] === t[2] || t[0] === t[2]) continue;
    const key = [...t].sort((a, b) => a - b).join(); if (seen.has(key)) continue; seen.add(key);
    t.forEach((j, k) => { const q = sums[j], L = Math.hypot(q[3], q[4], q[5]) || 1; out.p.push(q[0] / q[6], q[1] / q[6], q[2] / q[6]); out.n.push(q[3] / L, q[4] / L, q[5] / L); out.c.push(...c.slice((i + k) * 3, (i + k) * 3 + 3)); if (s.length) out.s.push(...q[7], s[(i + k) * 4 + 3]); });
  }
  return out;
}
export function thin(geo, cell) { // the same for the leaves of a tree; a trunk is too slender for it and stays
  const [p, n, c] = ['position', 'normal', 'color'].map(k => geo.attributes[k].array), crown = { p: [], n: [], c: [] }, trunk = { p: [], n: [], c: [] }, g = new THREE.BufferGeometry();
  for (let i = 0; i < p.length; i += 9) { const to = c[i] < 0 ? crown : trunk; to.p.push(...p.slice(i, i + 9)); to.n.push(...n.slice(i, i + 9)); to.c.push(...c.slice(i, i + 9)); }
  const out = coarse(crown, cell); for (const k in trunk) out[k] = out[k].concat(trunk[k]);
  for (const [k, v] of [['position', out.p], ['normal', out.n], ['color', out.c]]) g.setAttribute(k, new THREE.Float32BufferAttribute(v, 3));
  return g;
}

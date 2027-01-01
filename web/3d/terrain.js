// The ground and the water. The simulation's squares stay as they are; here
// they become smooth fields: water squares are blurred into a river bed that one
// continuous sheet of water fills, and paths, fields and soil are masks that the
// ground's shader turns into soft, slightly ragged edges.
import * as THREE from 'three';
import { noise, hashStr } from './assets.js';
import { patch } from './light.js';

const WATER = 2, FINE = 3; // vertices per square on the map
const APRON = [...Array.from({ length: 23 }, (_, i) => 2 + 2 * i), 54, 66, 84, 110, 150]; // grid lines on the land around it
export const LEVEL = -0.2;             // the water's surface
const smooth = (a, b, v) => { v = Math.min(1, Math.max(0, (v - a) / (b - a))); return v * v * (3 - 2 * v); };
const spline = t => { const u = 1 - t, t2 = t * t, t3 = t2 * t; return [u * u * u / 6, (4 - 6 * t2 + 3 * t3) / 6, (1 + 3 * t + 3 * t2 - 3 * t3) / 6, t3 / 6]; };

// Where the river is broken by a strip of grass one square long the sim has a
// ford. Returned as crossings [{x, y, w, across}]: the water runs on, a bridge spans it.
export function fords(tiles, n) {
  const out = [];
  for (const vertical of [true, false]) {
    const at = (x, y) => x < 0 || y < 0 || x >= n || y >= n ? -1 : tiles[vertical ? y * n + x : x * n + y];
    const water = (x, y) => at(x, y) === WATER;
    const band = (x, y) => !water(x, y) || water(x - 1, y) ? 0 : !water(x + 1, y) ? 1 : water(x + 2, y) ? 0 : 2;
    const runs = (x, y, d, w) => { for (let k = 1; k <= 3; k++) { const s = [0, -1, 1].find(dx => Math.abs(dx) < w && band(x + dx, y + k * d) === w); if (s === undefined) return false; x += s; } return true; };
    for (let y = 4; y < n - 4; y++) for (let x = 0; x < n; x++) {
      const w = band(x, y - 1);
      if (!w || water(x, y) || w === 2 && water(x + 1, y) || !runs(x, y - 1, -1, w)) continue;
      const s = [0, -1, 1, -2, 2].find(dx => Math.abs(dx) <= 2 * (w - 1) && band(x + dx, y + 1) === w && runs(x + dx, y + 1, 1, w));
      if (s === undefined) continue;
      const a = x + Math.trunc(s / 2);
      out.push(vertical ? { x: a, y, w, across: true } : { x: y, y: a, w, across: false });
    }
  }
  return out;
}

const GROUND = /* glsl */`
uniform sampler2D uMaskA, uMaskB; uniform vec3 uGrass[3];
vec4 blurred(sampler2D t, vec2 p) { // cubic filter: round corners out of square squares
  p -= .5; vec2 f = fract(p); p -= f; vec2 a = f * f, b = a * f, i = 1. - f;
  vec2 w0 = i * i * i / 6., w1 = (4. - 6. * a + 3. * b) / 6., w3 = b / 6., w2 = 1. - w0 - w1 - w3;
  vec2 g0 = w0 + w1, g1 = w2 + w3, c0 = (p - .5 + w1 / g0) / uSize, c1 = (p + 1.5 + w3 / g1) / uSize;
  return g0.y * (g0.x * texture2D(t, c0) + g1.x * texture2D(t, vec2(c1.x, c0.y))) + g1.y * (g0.x * texture2D(t, vec2(c0.x, c1.y)) + g1.x * texture2D(t, c1));
}
vec3 cobbles(vec2 p) { p *= 3.2; vec2 i = floor(p), f = fract(p); float a = 9., b = 9.; vec2 id = i;
  for (int y = -1; y <= 1; y++) for (int x = -1; x <= 1; x++) { vec2 g = vec2(x, y), o = vec2(h21(i + g), h21(i + g + 7.3)) * .7 + .15; float d = length(g + o - f); if (d < a) { b = a; a = d; id = i + g; } else b = min(b, d); }
  return mix(vec3(.36, .33, .28), mix(vec3(.55, .52, .46), vec3(.72, .68, .6), h21(id + 3.)), smoothstep(.03, .16, b - a)); }`;
const GROUND_COLOUR = /* glsl */`
vec2 p = vW.xz; float n1 = vnoise(p * .085), n2 = vnoise(p * .55 + 9.), n3 = vnoise(p * 4.3), n4 = vnoise(p * 13.);
vec2 ragged = p + (vec2(vnoise(p * 1.9), vnoise(p * 1.9 + 31.)) - .5) * .62 + (vec2(n4, vnoise(p * 11. + 5.)) - .5) * .1;
float inside = step(0., p.x) * step(0., p.y) * step(p.x, uSize) * step(p.y, uSize);
vec4 A = blurred(uMaskA, ragged) * inside, B = blurred(uMaskB, ragged) * inside; // A: path, stone, field, - ; B: good soil, stony, forest, -
float field = blurred(uMaskA, p + (ragged - p) * .25).b * inside;
vec3 g = mix(uGrass[0], uGrass[1], smoothstep(.22, .78, n1 * .65 + n2 * .35)); // meadow: broad drifts …
g = mix(g, uGrass[2], .55 * smoothstep(.58, .8, vnoise(p * .21 + 40.)));       // … dry patches
g *= .93 + .1 * n3 + .05 * n4;                                                // … and brush strokes
g = mix(g, g * vec3(.72, .76, .7), smoothstep(.1, .8, B.b));
g = mix(g, vec3(.36, .33, .14) * (.8 + .4 * n3), .34 * smoothstep(.3, .8, B.r));
g = mix(g, mix(vec3(.45, .44, .36), vec3(.58, .56, .48), n3), .62 * smoothstep(.35, .7, B.g * .75 + n2 * .35) * smoothstep(.1, .5, B.g));
vec3 earth = mix(vec3(.60, .42, .24), vec3(.72, .54, .33), n3 * .6 + n2 * .4) * (.94 + .1 * n4);
g = mix(g, earth, .72 * smoothstep(.25, .75, detail.b + (n3 - .5) * .5));
g = mix(g, earth, .92 * smoothstep(.30, .46, A.r));
float stone = smoothstep(.36, .46, A.g); if (stone > 0.) g = mix(g, cobbles(p), stone);
float rows = .5 - .5 * cos(p.y * 18.8496 + (n2 - .5) * 1.2);
g = mix(g, mix(vec3(.25, .145, .075), vec3(.40, .245, .13), rows) * (.9 + .2 * n4), smoothstep(.40, .5, field));
float shore = vW.y + (n2 - .5) * .09 + (n3 - .5) * .04;
g = mix(g, vec3(.80, .67, .43) * (.94 + .1 * n4), smoothstep(-.07, -.13, shore));
g = mix(g, vec3(.42, .36, .24), smoothstep(-.17, -.24, vW.y));
g *= 1. - .5 * detail.r;
snowy = 1. - .62 * max(smoothstep(.3, .5, max(A.r, field)), smoothstep(.3, .9, detail.b)) - .25 * n3; snowy *= smoothstep(-.16, -.04, shore);
diffuseColor.rgb = g;`;

const WATER_COLOUR = /* glsl */`
vec2 p = vW.xz; float deep = vDeep + (vnoise(p * 1.7) - .5) * .05;
vec2 q = p * 1.5 + vec2(uTime * .16, uTime * .1); float a = vnoise(q + vnoise(q * 1.3 - uTime * .12)), b = vnoise(q * 2.7 - vec2(uTime * .22, 0.));
vec3 w = mix(vec3(.30, .66, .66), vec3(.07, .33, .44), smoothstep(.04, .5, deep));
w = mix(w, uSky, .14) * 1.15; w += .10 * smoothstep(.62, .78, a * .7 + b * .35) * (.35 + uSunColor);
float lap = .5 + .5 * sin(uTime * .9 + vnoise(p * .8) * 9.), foam = smoothstep(.075 + .035 * lap, .03 + .02 * lap, deep + (b - .5) * .05);
foam = max(foam, .6 * smoothstep(.016, .004, abs(deep - .15 - .03 * lap + (a - .5) * .09)));
diffuseColor.rgb = mix(w, vec3(.93, .97, .95), foam);
diffuseColor.a = mix(smoothstep(-.005, .22, deep) * .55 + .38, .9, foam) * smoothstep(-.02, .012, deep);`;

export class Terrain {
  constructor() {
    this.group = new THREE.Group(); this.n = 0; this.key = '';
    this.grass = { value: [new THREE.Color(), new THREE.Color(), new THREE.Color()] };
    this.maskA = { value: null }; this.maskB = { value: null };
    this.ground = new THREE.Mesh(undefined, patch(new THREE.MeshLambertMaterial(), { pars: GROUND, diffuse: GROUND_COLOUR, uniforms: { uMaskA: this.maskA, uMaskB: this.maskB, uGrass: this.grass } }));
    this.water = new THREE.Mesh(undefined, patch(new THREE.MeshLambertMaterial({ transparent: true, depthWrite: false }),
      { snow: 0, vpars: 'attribute float deep; varying float vDeep;', vertex: 'vDeep = deep;', pars: 'varying float vDeep;', diffuse: WATER_COLOUR,
        // Water scatters light: a shadow on it is faint.
        light: 'outgoingLight = mix(outgoingLight, diffuseColor.rgb * (mix(uSky, vec3(.5, .7, .85) * dot(uSky, vec3(.4)), .6) * .5 + dot(uSunColor, vec3(.4)) * .55), .6);' }));
    this.ground.receiveShadow = this.water.receiveShadow = true;
    this.ground.frustumCulled = this.water.frustumCulled = false;
    this.group.add(this.ground, this.water);
    this.season('');
  }
  season(name) {
    const c = { spring: [0x5b8c45, 0x8bb05a, 0xa9b865], summer: [0x54803e, 0x83a352, 0xb3aa62], autumn: [0x76803f, 0xa3984e, 0xbd9452], winter: [0x7a8a62, 0xa3a87c, 0xb5ab84] }[name] || [0x5b8c45, 0x8bb05a, 0xa9b865];
    c.forEach((h, i) => this.grass.value[i].set(h));
  }
  // How much water is around a point, 0..1; the river runs on beyond the map.
  wet(x, z) {
    const n = this.n, fx = x - .5, fz = z - .5, x0 = Math.floor(fx), z0 = Math.floor(fz), a = spline(fx - x0), b = spline(fz - z0);
    let sum = 0;
    for (let j = 0; j < 4; j++) { const r = Math.min(n - 1, Math.max(0, z0 - 1 + j)) * n; for (let i = 0; i < 4; i++) sum += a[i] * b[j] * this.flow[r + Math.min(n - 1, Math.max(0, x0 - 1 + i))]; }
    return sum;
  }
  shape(x, z) { // the height of the land; the grid samples this once
    const n = this.n, s = this.seed, out = Math.max(0, -x, -z, x - n, z - n);
    let h = .03 + noise(x / 11, z / 11, s) * .56 + noise(x / 4.3, z / 4.3, s + 1) * .14; // dry land stays above the sand of the banks
    for (const p of this.pads) { // the ground under a building is level
      const d = Math.hypot(Math.max(0, p.x0 - x, x - p.x1), Math.max(0, p.z0 - z, z - p.z1));
      if (d < 1.6) h += (p.h - h) * (1 - smooth(.1, 1.6, d));
    }
    if (out) h += smooth(2, 34, out) * (1.2 + 6.5 * noise(x / 13, z / 13, s + 2) ** 1.6);
    const m = this.wet(x, z); this.m = m;
    h += (-.02 - h) * smooth(0, .25, m);
    return h + (-.85 - h) * smooth(.26, .85, m);
  }
  build(s, buildings) {
    const key = JSON.stringify([s.size, s.seed, s.bridges, buildings.map(b => [b.x, b.y, b.w, b.h])]) + s.tiles.reduce((h, t, i) => t === WATER ? Math.imul(h ^ i, 16777619) : h, 7);
    if (key === this.key) return false; this.key = key;
    const n = this.n = s.size; this.seed = hashStr(s.seed ?? 1) | 0;
    this.crossings = fords(s.tiles, n);
    this.flow = Float32Array.from(s.tiles, t => t === WATER ? 1 : 0);
    for (const c of this.crossings) for (let k = 0; k < c.w; k++) this.flow[c.across ? c.y * n + c.x + k : (c.y + k) * n + c.x] = 1;
    for (const line of s.bridges || []) if (line.length) {
      const across = line.length > 1 ? line[0] % n !== line[1] % n : s.tiles[line[0] - 1] !== WATER, xs = line.map(i => i % n), ys = line.map(i => Math.floor(i / n));
      this.crossings.push({ x: Math.min(...xs), y: Math.min(...ys), w: line.length, across });
    }
    this.decks = new Map(); // square -> bridge over it, with one square of bank at each end
    for (const c of this.crossings) for (let k = -1; k <= c.w; k++) this.decks.set(c.across ? c.y * n + c.x + k : (c.y + k) * n + c.x, c);
    this.pads = [];
    const pads = buildings.map(b => { const p = { x0: b.x, z0: b.y, x1: b.x + b.w, z1: b.y + b.h }; p.h = Math.max(.02, this.shape(b.x + b.w / 2, b.y + b.h / 2)); return p; });
    this.pads = pads;
    // Grid lines: fine on the map, coarse on the land around it.
    const lines = APRON.map(a => -a).reverse();
    for (let i = 0; i <= n * FINE; i++) lines.push(i / FINE);
    lines.push(...APRON.map(a => n + a));
    const k = lines.length, pos = new Float32Array(k * k * 3), deep = new Float32Array(k * k), wet = new Float32Array(k * k);
    for (let j = 0, i = 0; j < k; j++) for (let c = 0; c < k; c++, i++) {
      const h = this.shape(lines[c], lines[j]); pos[i * 3] = lines[c]; pos[i * 3 + 1] = h; pos[i * 3 + 2] = lines[j]; deep[i] = LEVEL - h; wet[i] = this.m;
    }
    const land = [], river = [];
    for (let j = 0; j < k - 1; j++) for (let c = 0; c < k - 1; c++) {
      const a = j * k + c, b = a + 1, d = a + k, e = d + 1, t = (j + c) & 1 ? [a, d, b, b, d, e] : [a, d, e, a, e, b];
      land.push(...t); if (Math.max(wet[a], wet[b], wet[d], wet[e]) > .2) river.push(...t);
    }
    const geo = new THREE.BufferGeometry(); geo.setAttribute('position', new THREE.BufferAttribute(pos, 3)); geo.setIndex(land); geo.computeVertexNormals();
    const flat = pos.slice(); for (let i = 1; i < flat.length; i += 3) flat[i] = LEVEL;
    const sheet = new THREE.BufferGeometry(); sheet.setAttribute('position', new THREE.BufferAttribute(flat, 3)); sheet.setAttribute('deep', new THREE.BufferAttribute(deep, 1));
    sheet.setAttribute('normal', new THREE.BufferAttribute(new Float32Array(flat.length).map((_, i) => i % 3 === 1 ? 1 : 0), 3)); sheet.setIndex(river);
    this.ground.geometry.dispose(); this.water.geometry.dispose(); this.ground.geometry = geo; this.water.geometry = sheet;
    this.grid = { pos, k, first: APRON.length };
    return true;
  }
  // Height of the drawn ground. On the map it reads the grid.
  heightAt(x, z) {
    const n = this.n; if (!n) return 0;
    if (x < 0 || z < 0 || x >= n || z >= n) return this.shape(x, z);
    const { pos, k, first } = this.grid, fx = x * FINE, fz = z * FINE, i = Math.floor(fx), j = Math.floor(fz), u = fx - i, v = fz - j;
    const a = ((j + first) * k + i + first) * 3 + 1, b = a + 3, c = a + k * 3, d = c + 3;
    return (pos[a] * (1 - u) + pos[b] * u) * (1 - v) + (pos[c] * (1 - u) + pos[d] * u) * v;
  }
  // Where somebody stands: on the ground, on a bridge, never under water.
  floorAt(x, z) {
    const c = this.decks?.get(Math.floor(z) * this.n + Math.floor(x)), h = Math.max(this.heightAt(x, z), LEVEL - .03);
    if (!c) return h;
    const along = c.across ? x - c.x : z - c.y, side = Math.abs((c.across ? z - c.y : x - c.x) - .5), end = Math.min(along + .75, c.w + .75 - along);
    return side < .5 && end > 0 ? Math.max(h, LEVEL + .1 + .2 * Math.min(1, end / .5)) : h;
  }
  // The masks: what covers each square. Cheap, so it runs whenever they change.
  paint(s) {
    const n = s.size, a = new Uint8Array(n * n * 4), b = new Uint8Array(n * n * 4);
    for (const i of s.paths || []) a[i * 4] = 255;
    for (const i of s.stone_paths || []) { a[i * 4 + 1] = 255; a[i * 4] = 255; }
    for (const f of s.field || []) a[(f.y * n + f.x) * 4 + 2] = 255;
    for (const i of s.soil || []) b[i * 4] = 255;
    for (const i of s.stony || []) b[i * 4 + 1] = 255;
    s.tiles.forEach((t, i) => { if (t === 1) b[i * 4 + 2] = 255; });
    for (const [u, d] of [[this.maskA, a], [this.maskB, b]]) {
      u.value?.dispose(); const t = u.value = new THREE.DataTexture(d, n, n); t.minFilter = t.magFilter = THREE.LinearFilter; t.needsUpdate = true;
    }
  }
}

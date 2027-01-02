// The ground and the water. The simulation's squares stay as they are; here
// they become smooth fields: water squares are blurred into a river bed that one
// continuous sheet of water fills, and paths, fields and soil are masks that the
// ground's shader turns into soft, slightly ragged edges.
// Beyond the map the land ends in a beach, and the same sheet of water that fills
// the river is the sea. That is only drawn: the simulation has no coast.
import * as THREE from 'three';
import { noise, hashStr } from './assets.js';
import { patch } from './light.js';

const WATER = 2, FINE = 3; // vertices per square on the map
const APRON = [...Array.from({ length: 32 }, (_, i) => 1 + i), 35, 39, 45, 54, 70, 100, 180, 900]; // grid lines on the coast around it, and out at sea
const PAD = 40, BED = 1.9;             // squares the river is drawn on with beyond the map; water deeper than BED hides the ground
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
uniform sampler2D uMaskA, uMaskB; uniform vec3 uGrass[3]; varying float vSea;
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
float beach = smoothstep(-5.6, -4.4, vSea + (n2 - .5) * 2.4 + (n3 - .5) * .9); // and the sand of the coast, damp where waves reach
g = mix(g, vec3(.84, .72, .49) * (.9 + .08 * n3 + .08 * n4) * (1. - .3 * smoothstep(-1.5, -.7, vSea + (n2 - .5) * .7)), beach);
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
float shown = smoothstep(-.005, .22, deep) * .55 + .38, open = smoothstep(-9., 2.5, vSea), blur = length(fwidth(p)); // open: 0 in the river, 1 at sea
if (open > 0.) {
  float fine = 1. - smoothstep(.2, .7, blur), swell = vnoise(p * .13 + vec2(uTime * .05, -uTime * .03));
  vec3 s = mix(mix(uSea[0], uSea[1], smoothstep(.05, .85, deep)), uSea[2], smoothstep(.8, 4.2, deep)) * (.86 + .28 * swell);
  s = mix(s, uSky, .1 + .55 * pow(1. - normalize(cameraPosition - vW).y, 3.)); s = mix(s, vec3(dot(s, vec3(.34))), .4 * uWet); // the sky lies on it, more so far off
  s += .06 * uSunColor * (1. - uWet) * fine * smoothstep(.62, .78, a * .7 + b * .35) * smoothstep(.45, .7, swell);
  // Rollers: lines of foam that come in over the shallows, torn, and lie down on the sand.
  float far = vSea + (vnoise(p * .3 + 7.) - .5) * 2.6, torn = smoothstep(.38, .62, vnoise(p * .55 + vec2(uTime * .06, 3.)) + (b - .5) * .3 * fine);
  float roll = smoothstep(.80, .97, .5 + .5 * sin(far * 1.75 + uTime * .55)) * torn * smoothstep(6.5 + 3. * uWet, 1.5, far) * smoothstep(-.3, .8, far);
  float caps = .4 * uWet * smoothstep(.80, .92, vnoise(vec2(p.x + p.y, (p.y - p.x) * 2.2) * .4 + uTime * vec2(.1, .4)) + (b - .5) * .1) * smoothstep(.4, .7, swell) * fine * smoothstep(3., 9., vSea); // crests, in the rain
  float white = max(max(roll * .8, caps), .9 * smoothstep(.10 + .03 * lap, .02, deep + (b - .5) * .05 * fine));
  w = mix(w, s, open); foam = mix(foam, white, open); shown = mix(shown, mix(shown, 1., smoothstep(.5, 1.5, deep)), open);
}
diffuseColor.rgb = mix(w, vec3(.93, .97, .95), foam);
diffuseColor.a = mix(shown, .9 + .1 * open, foam) * smoothstep(-.02, .012, deep);`;
// The water rises and falls a little at sea, so its edge runs up the sand and back.
const SWELL = /* glsl */`float heave = smoothstep(-6., 0., sea) * (.03 + .02 * uWet) * (sin(uTime * .7 + (position.x + position.z) * .11) + .5 * sin(uTime * 1.13 + (position.x - position.z) * .17));
transformed.y += heave; vDeep = deep + heave; vSea = sea;`;

export class Terrain {
  constructor() {
    this.group = new THREE.Group(); this.n = 0; this.key = '';
    this.grass = { value: [new THREE.Color(), new THREE.Color(), new THREE.Color()] };
    this.sea = { value: [new THREE.Color(), new THREE.Color(), new THREE.Color()] }; // over sand, farther out, deep
    this.maskA = { value: null }; this.maskB = { value: null };
    this.ground = new THREE.Mesh(undefined, patch(new THREE.MeshLambertMaterial(), { pars: GROUND, diffuse: GROUND_COLOUR, vpars: 'attribute float sea; varying float vSea;', vertex: 'vSea = sea;', uniforms: { uMaskA: this.maskA, uMaskB: this.maskB, uGrass: this.grass } }));
    this.water = new THREE.Mesh(undefined, patch(new THREE.MeshLambertMaterial({ transparent: true, depthWrite: false }),
      { snow: 0, vpars: 'uniform float uWet; attribute float deep, sea; varying float vDeep, vSea;', vertex: SWELL, pars: 'uniform vec3 uSea[3]; varying float vDeep, vSea;', diffuse: WATER_COLOUR, uniforms: { uSea: this.sea },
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
    const w = { summer: [0x74d8cc, 0x2f9fbd, 0x14638f], autumn: [0x8dc0b0, 0x46869a, 0x22506c], winter: [0x9cc9cb, 0x4f8a9c, 0x2f5b73] }[name] || [0x80d0c4, 0x3a96b0, 0x1b5f86];
    w.forEach((h, i) => this.sea.value[i].set(h));
  }
  // How far a point lies out at sea, in squares; below zero it is on land. The coast
  // depends on the seed and the size of the map alone. Every square of the map is at
  // least 9 from it, the sides more than the corners, which makes the island round.
  coast(x, z) {
    const n = this.n, s = this.seed, dx = x - n / 2, dz = z - n / 2, out = Math.hypot(Math.max(0, -x, x - n), Math.max(0, -z, z - n));
    if (!out) return -20;
    const r = Math.hypot(dx, dz), u = dx / r * n / 2, v = dz / r * n / 2, side = (Math.max(Math.abs(dx), Math.abs(dz)) / r - .707) / .293;
    return out - 9 - 4 * side - 13 * noise(u / 13, v / 13, s + 3) ** 1.6 - 4 * noise(u / 5, v / 5, s + 7) - 2.5 * noise(x / 4, z / 4, s + 4);
  }
  // The nearest place to (x, z) from which the camera may look: the sea is not for it.
  ashore(x, z) {
    const c = this.n / 2;
    for (let i = 0; i < 6; i++) { const d = this.n ? this.coast(x, z) - 1 : 0, r = Math.hypot(x - c, z - c); if (d <= 0) break; x -= (x - c) / r * d; z -= (z - c) / r * d; }
    return { x, z };
  }
  // How much water is around a point, 0..1; the river runs on beyond the map.
  wet(x, z) {
    const n = this.n + 2 * PAD, fx = x - .5 + PAD, fz = z - .5 + PAD, x0 = Math.floor(fx), z0 = Math.floor(fz), a = spline(fx - x0), b = spline(fz - z0);
    let sum = 0;
    for (let j = 0; j < 4; j++) { const r = Math.min(n - 1, Math.max(0, z0 - 1 + j)) * n; for (let i = 0; i < 4; i++) sum += a[i] * b[j] * this.flow[r + Math.min(n - 1, Math.max(0, x0 - 1 + i))]; }
    return sum;
  }
  shape(x, z, sea = this.coast(x, z)) { // the height of the land; the grid samples this once
    const n = this.n, s = this.seed, out = Math.max(0, -x, -z, x - n, z - n), beach = sea < 0 ? LEVEL - .07 * sea : Math.max(-6, LEVEL - .05 * sea - .012 * sea * sea);
    if (sea > 5) { this.m = 0; return beach; }
    let h = .03 + noise(x / 11, z / 11, s) * .56 + noise(x / 4.3, z / 4.3, s + 1) * .14; // dry land stays above the sand of the banks
    for (const p of this.pads) { // the ground under a building is level
      const d = Math.hypot(Math.max(0, p.x0 - x, x - p.x1), Math.max(0, p.z0 - z, z - p.z1));
      if (d < 1.6) h += (p.h - h) * (1 - smooth(.1, 1.6, d));
    }
    if (out) { h += smooth(2, 34, out) * (.8 + 3.5 * noise(x / 13, z / 13, s + 2) ** 1.6); h += (beach - h) * smooth(-7.5, -3, sea); }
    const m = this.m = this.wet(x, z) * (1 - smooth(-5, 5, sea)); // the river's bed rises to the shallows
    h += (Math.min(h, -.02) - h) * smooth(0, .25, m);
    return h + (Math.min(h, -.85) - h) * smooth(.26, .85, m);
  }
  // The river, which is the water that goes from one side of the map to the other, runs on
  // to the sea, in squares as on the map, wider and wider. A lake at the edge closes there.
  runOn() {
    const n = this.n, F = n + 2 * PAD, land = this.flow, flow = this.flow = new Float32Array(F * F), in_ = v => Math.min(n - 1, Math.max(0, v));
    for (let z = -2; z < n + 2; z++) for (let x = -2; x < n + 2; x++) flow[(z + PAD) * F + x + PAD] = land[in_(z) * n + in_(x)];
    const from = start => { // all water that hangs together with these squares
      const seen = new Set(start.filter(i => land[i]));
      for (const i of seen) for (const j of [i - n, i + n, i % n ? i - 1 : -1, (i + 1) % n ? i + 1 : -1]) if (land[j]) seen.add(j);
      return seen;
    };
    for (const vertical of [true, false]) for (const end of [0, n - 1]) {
      const at = (a, k) => vertical ? k * n + a : a * n + k, river = from(Array.from({ length: n }, (_, a) => at(a, n - 1 - end)));
      for (let a = 0, w; a < n; a += w + 1) {
        for (w = 0; a + w < n && river.has(at(a + w, end)); w++);
        if (w) for (let k = 3; k <= PAD; k++) {
          const wide = w * (1 + 1.6 * smooth(3, 18, k)), mid = a + w / 2 + 4 * smooth(2, 14, k) * (noise(k / 7, a / 7 + end, this.seed + 6) - .5), along = (end ? end + k : -k) + PAD;
          for (let i = Math.floor(mid - wide / 2); i < mid + wide / 2; i++) { const j = i + PAD; if (j >= 0 && j < F) flow[vertical ? along * F + j : j * F + along] = Math.min(i + 1, mid + wide / 2) - Math.max(i, mid - wide / 2); }
        }
      }
    }
  }
  build(s, buildings) {
    const key = JSON.stringify([s.size, s.seed, s.bridges, buildings.map(b => [b.x, b.y, b.w, b.h])]) + s.tiles.reduce((h, t, i) => t === WATER ? Math.imul(h ^ i, 16777619) : h, 7);
    if (key === this.key) return false; this.key = key;
    const n = this.n = s.size; this.seed = hashStr(s.seed ?? 1) | 0;
    this.crossings = fords(s.tiles, n);
    this.flow = Float32Array.from(s.tiles, t => t === WATER ? 1 : 0);
    for (const c of this.crossings) for (let k = 0; k < c.w; k++) this.flow[c.across ? c.y * n + c.x + k : (c.y + k) * n + c.x] = 1;
    this.runOn();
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
    const isle = n + ',' + this.seed; if (isle !== this.isle) { // the coast is there for good: a new house doesn't make it again
      this.isle = isle; this.offing = new Float32Array(k * k).map((_, i) => this.coast(lines[i % k], lines[Math.floor(i / k)]));
      this.outline = { n, points: Array.from({ length: 90 }, (_, i) => { const a = i / 90 * 2 * Math.PI, u = Math.cos(a), v = Math.sin(a); let r = n / 2; while (this.coast(n / 2 + u * r, n / 2 + v * r) < 0) r += .5; return [n / 2 + u * r, n / 2 + v * r]; }) };
    }
    const sea = this.offing;
    for (let j = 0, i = 0; j < k; j++) for (let c = 0; c < k; c++, i++) {
      const h = this.shape(lines[c], lines[j], sea[i]); pos[i * 3] = lines[c]; pos[i * 3 + 1] = h; pos[i * 3 + 2] = lines[j]; deep[i] = LEVEL - h; wet[i] = this.m;
    }
    const land = [], water = [], shore = new THREE.BufferAttribute(sea, 1);
    for (let j = 0; j < k - 1; j++) for (let c = 0; c < k - 1; c++) {
      const a = j * k + c, b = a + 1, d = a + k, e = d + 1, t = (j + c) & 1 ? [a, d, b, b, d, e] : [a, d, e, a, e, b];
      if (Math.min(deep[a], deep[b], deep[d], deep[e]) < BED) land.push(...t);
      if (Math.max(wet[a], wet[b], wet[d], wet[e]) > .2 || Math.max(sea[a], sea[b], sea[d], sea[e]) > -3) water.push(...t);
    }
    const geo = new THREE.BufferGeometry(); geo.setAttribute('position', new THREE.BufferAttribute(pos, 3)); geo.setAttribute('sea', shore); geo.setIndex(land); geo.computeVertexNormals();
    const flat = pos.slice(); for (let i = 1; i < flat.length; i += 3) flat[i] = LEVEL;
    const sheet = new THREE.BufferGeometry(); sheet.setAttribute('position', new THREE.BufferAttribute(flat, 3)); sheet.setAttribute('deep', new THREE.BufferAttribute(deep, 1)); sheet.setAttribute('sea', shore);
    sheet.setAttribute('normal', new THREE.BufferAttribute(new Float32Array(flat.length).map((_, i) => i % 3 === 1 ? 1 : 0), 3)); sheet.setIndex(water);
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

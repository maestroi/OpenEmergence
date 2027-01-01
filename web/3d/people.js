// The villagers: the Quaternius "Ultimate Modular" men and women, dressed from
// their parts, drawn as instances. Every animation is baked once into a texture
// of bone matrices that the vertex shader reads, so a villager costs one
// instance, not a skeleton: hundreds of them are a couple of dozen draw calls.
// Field and forest work comes from the "Universal Animation Library", whose
// skeleton differs; its clips are carried over bone by bone.
import * as THREE from 'three';
import { loadFile, model, pieces, paint, merge, coarse, hash2, hashStr, PALETTE } from './assets.js';
import { patch } from './light.js';
import { LOGS, CRATE, PEBBLE } from './registry.js';

const PACKS = '/3dassets/', CHAR = { m: PACKS + 'Ultimate Modular Men- Feb 2022/Individual Characters/glTF/', w: PACKS + 'Ultimate Modular Women - April 2022/Individual Characters/glTF/' };
const LIBRARY = PACKS + 'Universal Animation Library 2[Standard]/Unreal-Godot/UAL2_Standard.glb'.replace('[', '%5B').replace(']', '%5D');
const FPS = 15, HEIGHT = .74 / 1.86; // villager height in squares over the model's
// name in our skeleton, its parent, name in the library's skeleton
const BONES = [['Hips', null, 'pelvis'], ['Abdomen', 'Hips', 'spine_01'], ['Torso', 'Abdomen', 'spine_02'], ['Chest', 'Torso', 'spine_03'], ['Neck', 'Chest', 'neck_01'], ['Head', 'Neck', 'Head'],
  ...['L', 'R'].flatMap(s => [['Shoulder' + s, 'Chest', 'clavicle_' + s], ['UpperArm' + s, 'Shoulder' + s, 'upperarm_' + s], ['LowerArm' + s, 'UpperArm' + s, 'lowerarm_' + s], ['Wrist' + s, 'LowerArm' + s, 'hand_' + s], ['UpperLeg' + s, 'Hips', 'thigh_' + s], ['LowerLeg' + s, 'UpperLeg' + s, 'calf_' + s], ['Foot' + s, 'LowerLeg' + s, 'foot_' + s]])]
  .map(([a, b, c]) => [a, b, c.replace(/_[LR]$/, x => x.toLowerCase())]);
const INDEX = Object.fromEntries(BONES.map(([n], i) => [n, i]));
// our name -> [clip, where from, one still frame at this second?]
const CLIPS = { idle: ['Idle_Neutral'], walk: ['Walk'], run: ['Run'], use: ['Interact'], wave: ['Wave'],
  carry: ['Walk_Carry_Loop', 1], chop: ['TreeChopping_Loop', 1], harvest: ['Farm_Harvest', 1], plant: ['Farm_PlantSeed', 1], eat: ['Consume', 1], rest: ['Idle_FoldArms_Loop', 1], nod: ['Yes', 1], hold: ['Idle_Lantern_Loop', 1], lie: ['LayToIdle', 1, 0] };

const bind = (skeleton, name) => { const i = skeleton.bones.findIndex(b => b.name === name); return new THREE.Matrix4().copy(skeleton.boneInverses[i]).invert(); };
const skinOf = scene => { let m; scene.traverse(o => { if (o.isSkinnedMesh) m ||= o; }); return m; };
const rot = m => { const q = new THREE.Quaternion(); m.decompose(new THREE.Vector3(), q, new THREE.Vector3()); return q; };
const pos = m => new THREE.Vector3().setFromMatrixPosition(m);

// Bake one body (man or woman) with a given head size: rows of 3x4 matrices.
function bake(body, library, rows, head) {
  const skeleton = skinOf(body.scene).skeleton, bones = BONES.map(([n]) => skeleton.bones.find(b => b.name === n));
  const rest = BONES.map(([n]) => bind(skeleton, n)), undo = rest.map(m => m.clone().invert()), restQ = rest.map(rot), restP = rest.map(pos);
  const lib = skinOf(library.scene).skeleton, from = BONES.map(([, , n]) => lib.bones.find(b => b.name === n)), fromQ = BONES.map(([, , n]) => rot(bind(lib, n)).invert()), hip = pos(bind(lib, 'pelvis'));
  const ranges = {}, grow = BONES.map(([n]) => n === 'Head' ? head : /Wrist/.test(n) ? 1.25 : /Foot/.test(n) ? 1.12 : 1), m = new THREE.Matrix4(), one = new THREE.Vector3(1, 1, 1);
  for (const [name, [clipName, far, at]] of Object.entries(CLIPS)) {
    const src = far ? library : body, clip = src.animations.find(c => c.name.split('|').pop() === clipName), mixer = new THREE.AnimationMixer(src.scene), start = rows.length;
    const action = mixer.clipAction(clip); action.play();
    const count = at !== undefined ? 1 : Math.max(2, Math.round(clip.duration * FPS));
    for (let f = 0; f <= count; f++) {
      mixer.setTime(at ?? f % count / count * clip.duration); src.scene.updateMatrixWorld(true);
      const row = [], Q = [], P = [];
      BONES.forEach(([, parent], i) => {
        if (!far) m.copy(bones[i].matrixWorld);
        else { // turn each bone as the library's has turned since its own rest pose
          Q[i] = rot(from[i].matrixWorld).multiply(fromQ[i]).multiply(restQ[i]); const k = INDEX[parent];
          P[i] = k === undefined ? restP[i].clone().add(pos(from[i].matrixWorld).sub(hip)) : restP[i].clone().sub(restP[k]).applyQuaternion(restQ[k].clone().invert()).applyQuaternion(Q[k]).add(P[k]);
          m.compose(P[i], Q[i], one);
        }
        if (grow[i] !== 1) m.scale(new THREE.Vector3(grow[i], grow[i], grow[i]));
        const e = m.multiply(undo[i]).elements; row.push(e[0], e[4], e[8], e[12], e[1], e[5], e[9], e[13], e[2], e[6], e[10], e[14]);
      });
      rows.push(row);
    }
    mixer.stopAllAction(); mixer.uncacheRoot(src.scene);
    ranges[name] = { start, count, seconds: count / FPS };
  }
  return ranges;
}

// Clothes. Slots are coloured per villager; everything else has a fixed colour.
const SLOT = { skin: 1, hair: 2, top: 3, bottom: 4 };
const DYE = { Skin: 'skin', Skin_Darker: 'skin', Hair: 'hair', Hair_Blond: 'hair', Hair_Brown: 'hair', Hair_Black: 'hair', Hair_White: 'hair', Moustache: 'hair', Eyebrows: 0x4a3426, Eye: 0x2b2420, Brown: 0x6b4a30, Brown2: 0x5a3c28, Brown_02: 0x8a6844, DarkBrown: 0x513626, LightBrown: 0xc4a277, White: 0xf2e8d5, Grey: 0x5b4a3e, Black: 0x4a3c33, Gold: 0xd9ab4e, Beige: 0xe8cf8f, Red: 0xb9483a, Red_Dark: 0x7c4a34, Metal: 0xa9a59c, Metal_Dark: 0x8a857b, LightGreen: 0xa98f5e, Green: 0x8a7a4a, Purple: 0x6b4a5a, LightBlue: 0x6f8391, Orange: 0xc4803f, Worker_Yellow: 0xd9b25f };
const HAT = [['m', 'Farmer', 'Head', { only: ['Beige', 'Red'] }]];
const OUTFITS = { // [pack, file, part, {material: slot or colour, only: [materials]}]
  farmer_m: [['m', 'Farmer', 'Body', { Brown: 'top', LightBlue: 'bottom' }], ['m', 'Farmer', 'Pants', { LightBlue: 'bottom' }], ['m', 'Farmer', 'Feet'], ['m', 'Farmer', 'Head']],
  plain_m: [['m', 'Casual_2', 'Body', { LightBrown: 'top' }], ['m', 'Farmer', 'Pants', { LightBlue: 'bottom' }], ['m', 'Farmer', 'Feet'], ['m', 'Casual_2', 'Head']],
  tunic_m: [['m', 'Casual_Hoodie', 'Body', { Purple: 'top' }], ['m', 'Worker', 'Legs', { Brown: 'bottom' }], ['m', 'Adventurer', 'Feet'], ['m', 'Casual_Hoodie', 'Head']],
  woods_m: [['m', 'Adventurer', 'Body', { Green: 'top' }], ['m', 'Adventurer', 'Legs', { Brown: 'bottom' }], ['m', 'Adventurer', 'Feet'], ['m', 'Adventurer', 'Head']],
  pack_m: [['m', 'Adventurer', 'Body', { Green: 'top' }], ['m', 'Adventurer', 'Legs', { Brown: 'bottom' }], ['m', 'Adventurer', 'Feet'], ['m', 'Casual_2', 'Head'], ['m', 'Adventurer', 'Backpack']],
  dress_w: [['w', 'Formal', 'Body', { LimeGreen: 'top' }], ['w', 'Formal', 'Legs', { LimeGreen: 'top' }], ['w', 'Formal', 'Feet'], ['w', 'Formal', 'Head', { Red: 'hair' }]],
  robe_w: [['w', 'Witch', 'Body', { Purple: 'top' }], ['w', 'Witch', 'Legs', { Purple: 'top', Brown: 'bottom' }], ['w', 'Witch', 'Feet'], ['w', 'Casual', 'Head']],
  farmer_w: [['w', 'Witch', 'Body', { Purple: 'top' }], ['w', 'Witch', 'Legs', { Purple: 'top', Brown: 'bottom' }], ['w', 'Witch', 'Feet'], ['w', 'Adventurer', 'Head'], ...HAT],
  hood_w: [['w', 'Medieval', 'Body', { LightBrown: 'top' }], ['w', 'Medieval', 'Legs', { Black: 'bottom' }], ['w', 'Medieval', 'Feet'], ['w', 'Medieval', 'Head', { DarkBrown: 'top', White: 'hair' }]],
  plain_w: [['w', 'Casual', 'Body', { White: 'top' }], ['w', 'Worker', 'Legs', { Brown_02: 'bottom' }], ['w', 'Medieval', 'Feet'], ['w', 'Worker', 'Head', { DarkBrown: 'hair', only: ['Skin', 'DarkBrown', 'Brown'] }]],
};
const JOBS = { // who wears what, in which colour, with which tool
  farmer: [['farmer_m'], ['farmer_w'], 0xd9a441, 'hoe'], forager: [['plain_m', 'tunic_m'], ['robe_w', 'dress_w'], 0x6f9e48, 'basket'], woodcutter: [['woods_m'], ['hood_w'], 0xb8503a, 'axe'],
  fisher: [['tunic_m', 'plain_m'], ['plain_w', 'robe_w'], 0x3f83a8, 'rod'], quarrier: [['woods_m', 'plain_m'], ['plain_w'], 0x8d8aa0, 'pick'], builder: [['plain_m', 'farmer_m'], ['plain_w', 'farmer_w'], 0xd77f3a, 'hammer'],
  hauler: [['pack_m'], ['hood_w'], 0x4f9488, null], toolmaker: [['tunic_m'], ['plain_w'], 0x7a5a78, 'hammer'] };
const ANY = [['plain_m', 'tunic_m'], ['dress_w', 'robe_w', 'plain_w']], GAY = [0xc96a5a, 0xe0b050, 0x7fae8a, 0x6c9fc2, 0xb487b8, 0xe39a6b, 0xd9cdb0];
const SKIN = [0xf6cfa8, 0xeab98c, 0xd99f70, 0xb67a4c, 0x8a5a38], HAIR = [0x3b2a22, 0x5d3c28, 0x8a5a34, 0xc08a4a, 0xd9b36a, 0x9c4a2c], GREY = [0xe6e2da, 0xc9c5bd], TROUSERS = [0x6f5a46, 0x5f6e7a, 0x8a7350, 0x54604a];

async function outfit(parts) {
  const at = { p: [], n: [], c: [], s: [] }, c = new THREE.Color(), v = new THREE.Vector3();
  for (const [pack, file, part, dye = {}] of parts) {
    const { scene } = await loadFile(CHAR[pack] + file + '.gltf'); const meshes = [];
    scene.traverse(o => { if (o.isSkinnedMesh && [o, o.parent].some(q => q.name === part || q.name.includes('_' + part))) meshes.push(o); }); // a part of several materials is a group
    if (!meshes.length) console.warn('3D: no part', part, 'in', file);
    for (const o of meshes) {
      const name = o.material.name; if (dye.only && !dye.only.includes(name)) continue;
      const use = dye[name] ?? DYE[name] ?? 0x8a7a66, slot = SLOT[use] || 0; c.set(slot ? 0xffffff : use);
      const g = o.geometry, ix = g.index, { position: P, normal: N, skinIndex: J, skinWeight: W } = g.attributes, n = ix ? ix.count : P.count, bones = o.skeleton.bones;
      const home = bones.map(b => { while (b && !(b.name in INDEX)) b = /^Foot|^PT/.test(b.name) ? null : b.parent; return b ? INDEX[b.name] : 0; });
      for (let k = 0; k < n; k++) {
        const i = ix ? ix.getX(k) : k; at.p.push(P.getX(i), P.getY(i), P.getZ(i)); at.n.push(N.getX(i), N.getY(i), N.getZ(i)); at.c.push(c.r, c.g, c.b);
        const sum = new Map(); for (const a of ['X', 'Y', 'Z', 'W']) { const w = W['get' + a](i); if (w > 0) { const b = home[J['get' + a](i)]; sum.set(b, (sum.get(b) || 0) + w); } }
        const [[b0, w0] = [0, 1], [b1, w1] = [b0, 0]] = [...sum].sort((a, b) => b[1] - a[1]); at.s.push(b0, b1, w0 / (w0 + w1), slot);
      }
    }
  }
  return at;
}
const geometry = ({ p, n, c, s }) => { const g = new THREE.BufferGeometry(); for (const [k, a, z] of [['position', p, 3], ['normal', n, 3], ['color', c, 3], ['aSkin', s, 4]]) g.setAttribute(k, new THREE.Float32BufferAttribute(a, z)); return g; };
const rigid = (geo, bone) => { const n = geo.attributes.position.count, a = new Float32Array(n * 4); for (let i = 0; i < n; i++) a.set([INDEX[bone], INDEX[bone], 1, 0], i * 4); return geo.setAttribute('aSkin', new THREE.BufferAttribute(a, 4)); };

// Tools are held in the right fist, whose stick direction at rest is +z; loads
// are held before the chest. Sizes are in the model's metres, a bit large.
const rod = (r, h, y, c) => paint(new THREE.CylinderGeometry(r, r * 1.1, h, 6).translate(0, y, 0), c), block = (w, h, d, x, y, z, c) => paint(new THREE.BoxGeometry(w, h, d).translate(x, y, z), c);
const IRON = 0xb9bcc0, ASH = 0xa9774a;
const inHand = parts => rigid(merge(parts).rotateX(Math.PI / 2).translate(-.68, 1.41, .1), 'WristR'), onChest = geo => rigid(geo, 'Chest');
async function gear() {
  const fit = (g, s, x, y, z, ry = 0) => { g = g.clone(); g.computeBoundingBox(); const c = g.boundingBox.getCenter(new THREE.Vector3()); return g.translate(-c.x, -c.y, -c.z).scale(s, s, s).rotateY(ry).translate(x, y, z); };
  const [logs, crate, rock] = await Promise.all([LOGS, CRATE, PEBBLE].map(u => model(u))), log = pieces(logs)[0];
  return {
    axe: inHand([rod(.022, .85, .2, ASH), block(.2, .17, .035, .08, .56, 0, IRON), block(.05, .2, .04, .19, .56, 0, 0xdfe3e6)]),
    pick: inHand([rod(.022, .9, .2, ASH), block(.56, .05, .05, 0, .62, 0, IRON), block(.12, .035, .035, .3, .605, 0, 0xdfe3e6), block(.12, .035, .035, -.3, .605, 0, 0xdfe3e6)]),
    hoe: inHand([rod(.02, 1.35, .1, ASH), block(.2, .03, .05, .09, .76, 0, IRON), block(.03, .13, .15, .18, .7, 0, IRON)]),
    hammer: inHand([rod(.022, .45, .1, ASH), block(.24, .12, .12, 0, .33, 0, 0x8d8f94)]),
    rod: inHand([paint(new THREE.CylinderGeometry(.008, .024, 1.9, 5).translate(0, .85, 0), 0xc39a5c)]),
    basket: inHand([paint(new THREE.CylinderGeometry(.2, .15, .2, 9, 1).rotateX(-Math.PI / 2).translate(0, 0, .3), 0xc9a05c), paint(new THREE.IcosahedronGeometry(.14, 0).scale(1, 1, .5).translate(0, 0, .2), 0x8a3f4f), paint(new THREE.TorusGeometry(.17, .016, 4, 10, Math.PI).rotateX(-Math.PI / 2).translate(0, 0, .2), 0x9a7440)]),
    log: onChest(merge([fit(log, .95, 0, 1.24, .36), fit(log, .95, .05, 1.16, .46)])), crate: onChest(fit(crate, 4, 0, 1.2, .44)), stone: onChest(fit(rock, 2.1, 0, 1.2, .42, 1)),
    sheaf: onChest(merge([paint(new THREE.CylinderGeometry(.19, .12, .55, 8).rotateZ(1.4).translate(0, 1.2, .42), PALETTE.Wheat), paint(new THREE.CylinderGeometry(.15, .15, .06, 8).rotateZ(1.4).translate(0, 1.2, .42), 0xb5713f)])),
    fish: onChest(merge([paint(new THREE.CylinderGeometry(.25, .18, .2, 9).translate(0, 1.14, .42), 0xc9a05c), ...[-.1, 0, .1].map((x, i) => paint(new THREE.IcosahedronGeometry(.07, 0).scale(.8, .7, 2.2).rotateY(i).translate(x, 1.27, .42), 0x8fb4c4))])),
    bucket: onChest(merge([paint(new THREE.CylinderGeometry(.18, .14, .26, 9).translate(0, 1.15, .42), PALETTE.Wood), paint(new THREE.CylinderGeometry(.16, .16, .02, 9).translate(0, 1.27, .42), 0x5fb4c4)])),
  };
}
const LOAD = { woodcutter: 'log', quarrier: 'stone', farmer: 'sheaf', fisher: 'fish', builder: 'log' };
const WORK = { chop: ['chop', 'axe'], quarry: ['chop', 'pick'], build: ['use', 'hammer'], toolmake: ['use', 'hammer'], bridge: ['use', 'hammer'], plant: ['plant'], plant_tree: ['plant'], harvest: ['harvest'], gather: ['harvest'], fish: ['hold', 'rod'], eat: ['eat'], deposit: ['use'], deliver: ['use'], take: ['use'], give: ['use'], sleep: ['lie'], care: ['nod'] };

const SKINNING = /* glsl */`
attribute vec4 aSkin; attribute vec3 iAnim; uniform sampler2D uPose;
mat4 boneAt(int b, float f) { int r = int(f); float k = fract(f); ivec2 p = ivec2(b * 3, r), q = p + ivec2(0, 1);
  vec4 x = mix(texelFetch(uPose, p, 0), texelFetch(uPose, q, 0), k), y = mix(texelFetch(uPose, p + ivec2(1, 0), 0), texelFetch(uPose, q + ivec2(1, 0), 0), k), z = mix(texelFetch(uPose, p + ivec2(2, 0), 0), texelFetch(uPose, q + ivec2(2, 0), 0), k);
  return mat4(x.x, y.x, z.x, 0, x.y, y.y, z.y, 0, x.z, y.z, z.z, 0, x.w, y.w, z.w, 1); }
mat4 poseAt(float f) { mat4 m = boneAt(int(aSkin.x), f); return aSkin.z > .99 ? m : m * aSkin.z + boneAt(int(aSkin.y), f) * (1. - aSkin.z); }
mat4 pose() { mat4 m = poseAt(iAnim.x); return iAnim.z > .99 ? m : m * iAnim.z + poseAt(iAnim.y) * (1. - iAnim.z); }`;

export class People {
  constructor(terrain) { this.t = terrain; this.group = new THREE.Group(); this.all = new Map(); this.uPose = { value: null }; this.sets = {}; this.ready = this.load(); }
  async load() {
    const rows = []; this.rigs = {};
    this.material = patch(new THREE.MeshLambertMaterial({ vertexColors: true, side: THREE.DoubleSide }), { snow: .25, uniforms: { uPose: this.uPose },
      diffuse: 'diffuseColor.rgb *= 1.2;', vpars: SKINNING + 'attribute vec3 iSkin, iHair, iTop, iBottom;', normal: 'mat4 body = pose(); objectNormal = normalize(mat3(body) * objectNormal);',
      vertex: 'transformed = (body * vec4(transformed, 1.)).xyz; vColor = aSkin.w < .5 ? color : color * (aSkin.w < 1.5 ? iSkin : aSkin.w < 2.5 ? iHair : aSkin.w < 3.5 ? iTop : iBottom);' });
    this.depth = new THREE.MeshDepthMaterial({ depthPacking: THREE.RGBADepthPacking });
    this.depth.onBeforeCompile = sh => { sh.uniforms.uPose = this.uPose; sh.vertexShader = sh.vertexShader.replace('#include <common>', '#include <common>\n' + SKINNING).replace('#include <begin_vertex>', '#include <begin_vertex>\ntransformed = (pose() * vec4(transformed, 1.)).xyz;'); };
    try {
      const [man, woman, library] = await Promise.all([loadFile(CHAR.m + 'Casual_2.gltf'), loadFile(CHAR.w + 'Casual.gltf'), loadFile(LIBRARY)]);
      for (const [k, body] of [['m', man], ['w', woman]]) { this.rigs[k] = bake(body, library, rows, 1.34); this.rigs[k + 'c'] = bake(body, library, rows, 1.62); }
      const [tools] = await Promise.all([gear(), ...Object.entries(OUTFITS).map(async ([name, parts]) => { const full = await outfit(parts); this.sets[name] = this.kind(geometry(coarse(full, .014))); this.sets[name + '-far'] = this.kind(geometry(coarse(full, .058))); })]);
      for (const [name, geo] of Object.entries(tools)) this.sets[name] = this.kind(geo);
    } catch (e) { // without the pack: pawns in the right colours, so that the village can still be followed
      console.warn('3D: no character models,', e.message); rows.length = 0; this.sets = {};
      for (let f = 0; f < 2; f++) rows.push(BONES.flatMap(() => [1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0]));
      for (const k of ['m', 'mc', 'w', 'wc']) this.rigs[k] = Object.fromEntries(Object.keys(CLIPS).map(c => [c, { start: 0, count: 1, seconds: 1 }]));
      const slot = (g, n) => { rigid(paint(g, 0xffffff), 'Hips'); g.attributes.aSkin.array.forEach((_, i, a) => { if (i % 4 === 3) a[i] = n; }); return g.index ? g.toNonIndexed() : g; }, parts = [slot(new THREE.ConeGeometry(.34, 1.4, 8).translate(0, .7, 0), SLOT.top), slot(new THREE.IcosahedronGeometry(.27, 1).translate(0, 1.5, 0), SLOT.skin)], pawn = new THREE.BufferGeometry();
      for (const [k, z] of [['position', 3], ['normal', 3], ['color', 3], ['aSkin', 4]]) pawn.setAttribute(k, new THREE.Float32BufferAttribute(parts.flatMap(g => [...g.attributes[k].array]), z));
      for (const name in OUTFITS) for (const far of ['', '-far']) this.sets[name + far] = this.kind(pawn);
    }
    const w = BONES.length * 3, data = new Float32Array(w * rows.length * 4); rows.forEach((r, i) => data.set(r, i * w * 4));
    this.uPose.value = new THREE.DataTexture(data, w, rows.length, THREE.RGBAFormat, THREE.FloatType); this.uPose.value.needsUpdate = true;
    this.dressed = true;
  }
  kind(geo) { return { geo, mesh: null, n: 0, room: 0 }; }
  room(set, need) { // grow an instance buffer when a village outgrows it
    if (set.room >= need) return; set.room = Math.max(16, need * 2); const old = set.mesh; if (old) { this.group.remove(old); old.dispose(); old.geometry.dispose(); }
    const g = new THREE.BufferGeometry(); for (const k in set.geo.attributes) g.setAttribute(k, set.geo.attributes[k]);
    for (const [k, z] of [['iAnim', 3], ['iSkin', 3], ['iHair', 3], ['iTop', 3], ['iBottom', 3]]) g.setAttribute(k, new THREE.InstancedBufferAttribute(new Float32Array(set.room * z), z).setUsage(THREE.DynamicDrawUsage));
    const m = set.mesh = new THREE.InstancedMesh(g, this.material, set.room); m.instanceMatrix.setUsage(THREE.DynamicDrawUsage); m.customDepthMaterial = this.depth; m.castShadow = m.receiveShadow = true; m.frustumCulled = false; this.group.add(m);
  }
  dress(v) { // a villager looks the same every day: it all comes from the name
    const h = hashStr(v.name || 'v' + v.id), r = k => hash2(h & 1023, h >>> 10 & 1023, k), woman = r(1) < .5, job = JOBS[v.is_child ? '' : v.job], set = (job || ANY)[woman ? 1 : 0];
    const pick = (a, k) => a[Math.floor(r(k) * a.length)], c = (hex, l, k) => new THREE.Color(hex).offsetHSL((r(k) - .5) * .035, (r(k + 1) - .5) * .12, (r(k + 2) - .5) * l);
    return { key: [v.name, v.job, v.is_child, v.old].join(), outfit: pick(set, 2), rig: (woman ? 'w' : 'm') + (v.is_child ? 'c' : ''), tool: job?.[3], load: LOAD[v.job] || 'crate',
      skin: new THREE.Color(pick(SKIN, 3)), hair: c(pick(v.old ? GREY : HAIR, 4), .05, 5), top: c(job ? job[2] : pick(GAY, 8), .1, 9), bottom: c(pick(TROUSERS, 12), .08, 13), size: HEIGHT * (v.is_child ? .62 : v.old ? .95 : .97 + .08 * r(16)), r: r(17) };
  }
  // A new state: where everybody is heading. `inside` are asleep in their beds.
  set(s, now, inside) {
    const glide = (s.pace?.day_seconds || 72) / 144 + .5; // a tick and a poll, as in the 2D view: nobody stops between two squares
    const n = s.size, here = new Map(), near = (v, f) => { let best = null; for (const [dx, dy] of [[0, -1], [1, 0], [0, 1], [-1, 0], [1, -1], [1, 1], [-1, 1], [-1, -1]]) { const x = v.x + dx, y = v.y + dy; if (x >= 0 && y >= 0 && x < n && y < n && f(y * n + x, x, y)) { best = Math.atan2(dx, dy); break; } } return best; };
    const alive = s.villagers.filter(v => v.action !== 'grave'), where = new Map(alive.map(v => [v.id, v])), stony = this.stony?.of === s.stony ? this.stony : this.stony = Object.assign(new Set(s.stony || []), { of: s.stony }), partner = new Map();
    for (const t of s.talks || []) { partner.set(t.a, t.b); partner.set(t.b, t.a); }
    for (const v of alive) { const k = v.y * n + v.x; if (!inside.has(v.id)) here.get(k)?.push(v) ?? here.set(k, [v]); }
    for (const v of alive) {
      let p = this.all.get(v.id); const crowd = here.get(v.y * n + v.x) || [v], i = crowd.indexOf(v), a = i / crowd.length * 6.283 + .6, far = crowd.length > 1 ? Math.min(.36, .2 + .03 * crowd.length) : 0;
      const look = p && p.look.key === [v.name, v.job, v.is_child, v.old].join() ? p.look : this.dress(v);
      const x = v.x + .5 + Math.cos(a) * far + (look.r - .5) * .16, z = v.y + .5 + Math.sin(a) * far + (look.r * 7 % 1 - .5) * .16;
      if (!p || p.look.key.split(',')[0] !== v.name) this.all.set(v.id, p = { x, z, y: this.t.floorAt(x, z), a: look.r * 6.28, from: { x, z }, to: { x, z }, t: now, span: 0, phase: look.r * 3, clip: 'idle', frame: 0, was: 0, since: -9, speed: 0 });
      p.v = v; p.look = look; p.inside = inside.has(v.id);
      const far2 = Math.hypot(p.to.x - x, p.to.z - z); if (far2 > .01) { p.from = far2 > 14 ? { x, z } : { x: p.x, z: p.z }; p.to = { x, z }; p.t = now; p.span = glide; }
      const mate = where.get(partner.get(v.id)) || (v.action === 'talk' && crowd.find(o => o !== v));
      p.face = mate && (mate.x !== v.x || mate.y !== v.y) ? Math.atan2(mate.x - v.x, mate.y - v.y) : v.action === 'fish' ? near(v, k => s.tiles[k] === 2) : v.action === 'chop' ? near(v, k => s.tiles[k] === 1) : v.action === 'quarry' ? near(v, k => stony.has(k)) : /build|deliver|deposit|take/.test(v.action) ? near(v, k => this.solid?.has(k)) : null;
      if (mate && mate.x === v.x && mate.y === v.y) { const j = crowd.indexOf(mate), b = j / crowd.length * 6.283 + .6; p.face = Math.atan2(Math.cos(b) - Math.cos(a), Math.sin(b) - Math.sin(a)); }
    }
    for (const id of this.all.keys()) if (!where.has(id)) this.all.delete(id);
  }
  // What a villager does with its body: clip, tool, load.
  act(p, moving) {
    const { v, look } = p, work = WORK[v.action];
    if (moving) return v.action === 'carry_water' ? ['carry', null, 'bucket'] : v.carry > 0 ? ['carry', null, look.load] : [p.speed > 3.4 ? 'run' : 'walk', look.tool === 'hammer' ? null : look.tool];
    if (v.action === 'carry_water') return ['hold', null, 'bucket'];
    if (work) return work;
    const beat = Math.floor(this.time / 3.1 + look.r * 9);
    if (v.action === 'talk' || v.action === 'teach') return [['nod', 'idle', 'rest', 'use'][(beat + Math.floor(look.r * 4)) % 4]];
    if (v.focus?.short === 'playing') return [['wave', 'idle', 'nod'][beat % 3]];
    return [v.is_child || look.r > .35 ? 'idle' : 'rest'];
  }
  update(time, dt, frustum, eye, near, grow = 1) { // near: how far the full models go; grow: a hand for the eye from far away
    if (!this.dressed) return; this.time = time;
    for (const k in this.sets) this.sets[k].n = 0;
    const jobs = [], sphere = this.ball ||= new THREE.Sphere(new THREE.Vector3(), .8), ease = 1 - Math.exp(-dt * 10);
    for (const p of this.all.values()) {
      const o = p.from, q = p.to, k = p.span ? Math.min(1, Math.max(0, (time - p.t) / p.span)) : 1, x = o.x + (q.x - o.x) * k, z = o.z + (q.z - o.z) * k;
      const speed = k < 1 ? Math.hypot(q.x - o.x, q.z - o.z) / p.span : 0; p.speed += (speed - p.speed) * (speed ? 1 - Math.exp(-dt * 6) : 1); p.x = x; p.z = z;
      const moving = speed > .2 && !p.inside, turn = speed > .2 ? Math.atan2(q.x - o.x, q.z - o.z) : p.face; if (turn != null) { let e = (turn - p.a) % 6.28319; if (e > Math.PI) e -= 6.28319; if (e < -Math.PI) e += 6.28319; p.a += e * ease; }
      const [clip, tool, load] = this.act(p, moving), c = this.rigs[p.look.rig][clip];
      if (clip !== p.clip) { p.was = p.frame; p.since = time; p.clip = clip; if (!moving) p.phase = p.look.r * c.seconds; }
      p.phase += dt * (moving ? Math.min(2.4, Math.max(.4, p.speed / (clip === 'run' ? 2.6 : 1.15))) : .9 + .2 * p.look.r); p.frame = c.start + p.phase * FPS % c.count;
      if (p.inside) continue; p.y = this.t.floorAt(x, z); sphere.center.set(x, p.y + .4, z); if (!frustum.intersectsSphere(sphere)) continue;
      const far = eye.distanceTo(sphere.center) > near, blend = Math.min(1, (time - p.since) / .28); jobs.push([p.look.outfit + (far ? '-far' : ''), p, blend]);
      for (const held of [tool, load]) if (this.sets[held]) jobs.push([held, p, blend]);
    }
    for (const [name] of jobs) this.sets[name].n++;
    for (const k in this.sets) { const s = this.sets[k]; if (s.n) this.room(s, s.n); if (s.mesh) { s.mesh.count = s.n; s.mesh.visible = s.n > 0; } s.n = 0; }
    for (const [name, p, blend] of jobs) {
      const s = this.sets[name], i = s.n++, m = s.mesh.instanceMatrix.array, a = s.mesh.geometry.attributes, z = p.look.size * grow, c = Math.cos(p.a) * z, d = Math.sin(p.a) * z, lie = p.clip === 'lie' ? .03 : 0;
      m.set([c * 1.12, 0, -d * 1.12, 0, 0, z, 0, 0, d * 1.12, 0, c * 1.12, 0, p.x, p.y + lie, p.z, 1], i * 16); a.iAnim.array.set([p.frame, p.was, blend], i * 3);
      for (const [k, v] of [['iSkin', p.look.skin], ['iHair', p.look.hair], ['iTop', p.look.top], ['iBottom', p.look.bottom]]) v.toArray(a[k].array, i * 3);
    }
    for (const k in this.sets) { const s = this.sets[k]; if (s.n) { s.mesh.instanceMatrix.needsUpdate = true; for (const a of ['iAnim', 'iSkin', 'iHair', 'iTop', 'iBottom']) s.mesh.geometry.attributes[a].needsUpdate = true; } }
  }
  hit(ray) { let best = null, at = Infinity; const c = new THREE.Vector3(); for (const p of this.all.values()) { if (p.inside) continue; c.set(p.x, p.y + .35, p.z); const d = ray.ray.distanceSqToPoint(c), e = c.distanceTo(ray.ray.origin); if (d < .2 && e < at) { at = e; best = p.v.id; } } return best == null ? null : { id: best, at }; }
}

// The 3D view: consumes the same /api/state as the 2D page and holds no rules of
// the simulation. This file owns the camera, the input and the order of work;
// light.js, terrain.js, nature.js, buildings.js and people.js draw the world.
// One unit is one square of the map; x runs east, z south.
import * as THREE from 'three';
import { Daylight, U } from './light.js';
import { Terrain } from './terrain.js';
import { Nature } from './nature.js';
import { Buildings, spanOf } from './buildings.js';
import { People } from './people.js';

const FOV = 27, WIDE = 2 * Math.tan(FOV * Math.PI / 360);
const clamp = (v, a, b) => Math.min(b, Math.max(a, v));
// How far the camera stands for so many squares from top to bottom, and how steeply it
// looks: near the ground along the village, far out down on the map.
const lens = zoom => { const k = clamp(Math.log(zoom / 7) / Math.log(64 / 7), 0, 1); return { far: zoom / WIDE, pitch: (27 + 26 * k * k * (3 - 2 * k)) * Math.PI / 180 }; };
const warn = e => console.warn('3D:', e);

// The house v sleeps in, when it lies in its own bed (as bedOf in app.js).
function bedOf(v, s) {
  const b = v.action === 'sleep' && v.home != null && s.buildings?.[v.home];
  if (!b || !b.done || b.kind !== 'house') return null;
  const door = b.doors?.length ? Math.floor(b.doors[0] / s.size) : b.y;
  return Math.abs(v.x - b.x) + Math.abs(v.y - door) <= 2 ? b : null;
}

export class Renderer3D {
  // manual: no loop of its own; the caller steps the clock (the test scene does)
  constructor(el, hooks = {}, { manual = false } = {}) {
    this.el = el; this.hooks = hooks; this.followId = null; this.time = 0;
    const r = this.renderer = new THREE.WebGLRenderer({ antialias: true, powerPreference: 'high-performance' });
    r.shadowMap.enabled = true; r.shadowMap.type = THREE.PCFSoftShadowMap; r.toneMapping = THREE.CustomToneMapping; r.toneMappingExposure = 1.1;
    r.setPixelRatio(Math.min(devicePixelRatio, 2)); el.appendChild(r.domElement);
    const veil = document.createElement('div'); veil.style.cssText = 'position:absolute;inset:0;pointer-events:none;background:radial-gradient(ellipse at 50% 46%,transparent 58%,rgba(24,18,44,.26) 100%)'; el.appendChild(veil);
    this.scene = new THREE.Scene(); this.camera = new THREE.PerspectiveCamera(FOV, 1, 1, 900); this.day = new Daylight(this.scene);
    this.terrain = new Terrain(); this.nature = new Nature(this.terrain); this.buildings = new Buildings(this.terrain); this.people = new People(this.terrain);
    this.people.ready.catch(warn);
    this.ring = new THREE.Mesh(new THREE.RingGeometry(.3, .38, 28).rotateX(-Math.PI / 2), new THREE.MeshBasicMaterial({ color: 0xffe08a, transparent: true, opacity: .9, depthWrite: false, toneMapped: false })); this.ring.visible = false;
    this.rain = this.makeRain();
    this.scene.add(this.terrain.group, this.nature.group, this.buildings.group, this.people.group, this.ring, this.rain);
    // Where the camera looks, and where it is going.
    this.view = { x: 32, z: 32, zoom: 30, az: Math.PI / 4 }; this.goal = { ...this.view };
    new ResizeObserver(() => this.resize()).observe(el); this.resize(); this.bindInput();
    if (!manual) { let last = performance.now(); const loop = now => { requestAnimationFrame(loop); if (el.style.display === 'none') { last = now; return; } const dt = Math.min(.1, (now - last) / 1000); last = now; this.step(this.time + dt, dt); }; requestAnimationFrame(loop); }
  }
  resize() { const w = this.el.clientWidth, h = this.el.clientHeight; if (!w || !h) return; this.renderer.setSize(w, h); this.camera.aspect = w / h; this.camera.updateProjectionMatrix(); }
  makeRain() {
    const n = 2200, p = new Float32Array(n * 6), end = new Float32Array(n * 2);
    for (let i = 0; i < n; i++) { const a = [Math.random(), Math.random(), Math.random()]; p.set([...a, ...a], i * 6); end[i * 2 + 1] = 1; }
    const g = new THREE.BufferGeometry(); g.setAttribute('position', new THREE.BufferAttribute(p, 3)); g.setAttribute('end', new THREE.BufferAttribute(end, 1));
    const m = new THREE.LineSegments(g, new THREE.ShaderMaterial({ transparent: true, depthWrite: false, uniforms: { uTime: U.uTime, uAt: { value: new THREE.Vector3() }, uWide: { value: 30 } },
      vertexShader: 'attribute float end; uniform float uTime, uWide; uniform vec3 uAt; varying float a; void main(){ vec3 p = position; p.y = fract(p.y - uTime * (1.1 + .5 * p.x)); p = (p - vec3(.5, 0., .5)) * vec3(uWide * 2.2, uWide * .8, uWide * 2.2) + uAt; p.y += end * uWide * .022; p.x -= end * uWide * .004; a = .34 * (1. - end); gl_Position = projectionMatrix * viewMatrix * vec4(p, 1.); }',
      fragmentShader: 'varying float a; void main(){ gl_FragColor = vec4(.82, .9, 1., a + .06); }' })); m.frustumCulled = false; m.visible = false; return m;
  }

  // ---- state -------------------------------------------------------------
  setState(s) {
    if (!s?.tiles) return; const first = !this.state; this.state = s;
    const [h, m] = String(s.time || '12:00').split(':').map(Number), hour = (h || 0) + (m || 0) / 60;
    this.hourGoal = hour; if (first) this.hour = hour;
    this.next = s; if (!this.busy) { this.busy = true; this.work = this.drain().catch(warn).finally(() => { this.busy = false; }); }
    if (first) { Object.assign(this.view, this.settlement()); this.goal = { ...this.view }; }
    return this.work;
  }
  async drain() { while (this.next) { const s = this.next; this.next = null; await this.build(s); } }
  async build(s) {
    const n = s.size, plan = Buildings.plan(s), blocked = new Set([...(s.paths || []), ...(s.stone_paths || []), ...(s.field || []).map(f => f.y * n + f.x), ...(s.bushes || []).map(b => b.y * n + b.x)]), solid = new Set();
    for (const { b } of plan) { const [w, h] = spanOf(b); for (let y = 0; y < h; y++) for (let x = 0; x < w; x++) { blocked.add((b.y + y) * n + b.x + x); solid.add((b.y + y) * n + b.x + x); } for (const d of b.doors || []) blocked.add(d); }
    const g = s.graveyard; if (g) for (let y = 0; y < g.h; y++) for (let x = 0; x < g.w; x++) blocked.add((g.y + y) * n + g.x + x);
    const moved = this.terrain.build(s, plan.map(({ b }) => { const [w, h] = spanOf(b); return { x: b.x, y: b.y, w, h }; })); for (const k of this.terrain.decks.keys()) blocked.add(k);
    const ground = JSON.stringify([s.map, s.paths, s.stone_paths, (s.field || []).map(f => [f.x, f.y])]); if (ground !== this.ground) { this.ground = ground; this.terrain.paint(s); }
    const season = s.season?.name || ''; if (season !== this.season) { this.season = season; this.terrain.season(season); }
    U.uSnow.value = season === 'winter' ? .82 : 0; U.uWet.value = s.rain ? 1 : 0;
    // Who sleeps in a bed is not seen; a house with somebody at home is lit, and
    // in the evening every house that has people.
    const inside = new Set(), home = new Map(), evening = this.hourGoal >= 18 && this.hourGoal < 22.5;
    for (const v of s.villagers || []) {
      const bed = bedOf(v, s), b = v.home != null && s.buildings?.[v.home]; if (bed) { inside.add(v.id); home.set(bed, 1); }
      else if (b && evening || b && v.x >= b.x && v.x < b.x + 2 && v.y >= b.y && v.y < b.y + 2 || b && b.doors?.includes(v.y * n + v.x)) home.set(b, 1);
    }
    this.people.solid = solid; this.people.set(s, this.time, inside);
    const stood = await this.buildings.build(s, blocked, moved).catch(warn), lit = this.buildings.lights(s, home), tiles = s.map + s.size;
    if (stood || lit || tiles !== this.shaded) { this.shaded = tiles; this.buildings.detail(s); }
    await this.nature.build(s, blocked, moved).catch(warn);
  }

  // ---- camera ------------------------------------------------------------
  settlement() { // the heart of the largest village: most of its buildings, not its farthest hut
    const s = this.state; let pts = (s?.buildings || []).filter(b => b.done).map(b => { const [w, h] = spanOf(b); return [b.x + w / 2, b.y + h / 2]; });
    if (!pts.length) for (const v of s?.villagers || []) pts.push([v.x + .5, v.y + .5]);
    if (!pts.length) return { x: (s?.size || 64) / 2, z: (s?.size || 64) / 2, zoom: 34 };
    const near = (p, r) => pts.filter(q => Math.hypot(p[0] - q[0], p[1] - q[1]) < r); let most = []; for (const p of pts) { const q = near(p, 15); if (q.length > most.length) { most = q; most.at = p; } }
    pts = near(most.at, 24); const mid = k => { const a = pts.map(p => p[k]).sort((x, y) => x - y); return (a[a.length >> 1] + a.reduce((x, y) => x + y) / a.length) / 2; };
    const x = mid(0), z = mid(1), far = pts.map(p => Math.hypot(p[0] - x, p[1] - z)).sort((a, b) => a - b)[Math.floor((pts.length - 1) * .7)];
    return { x, z, zoom: clamp(far * 1.55 + 5, 15, 40) };
  }
  settlementFit() { Object.assign(this.goal, this.settlement()); }
  worldFit() { const n = this.state?.size || 64; Object.assign(this.goal, { x: n / 2, z: n / 2, zoom: this.islandZoom() }); }
  islandZoom() { // from how far the whole coast is in the picture, whatever its shape, with sea around it and, below, room for the page's buttons
    if (!this.terrain.outline) return (this.state?.size || 64) * 1.25; // not drawn yet
    const { points, n } = this.terrain.outline, { az } = this.goal, c = Math.cos(az), s = Math.sin(az); let zoom = n;
    const seen = ([x, z]) => { const { far, pitch } = lens(zoom), ahead = -(x - n / 2) * c - (z - n / 2) * s, half = (far + ahead * Math.cos(pitch)) * WIDE / 2, up = ahead * Math.sin(pitch) / half; return Math.abs((x - n / 2) * s - (z - n / 2) * c) < .9 * half * this.camera.aspect && up < .9 && up > -.78; };
    while (!points.every(seen)) zoom *= 1.03;
    return zoom;
  }
  zoomBy(f) { this.goal.zoom = clamp(this.goal.zoom * f, 5, Math.max((this.state?.size || 64) * 1.25, this.islandZoom())); }
  place() {
    const { x, z, zoom, az } = this.view, { far, pitch } = lens(zoom), y = this.terrain.n ? Math.max(-.2, this.terrain.heightAt(x, z)) + .25 : 0; this.eyeY = this.eyeY === undefined || !this.soft ? y : this.eyeY + (y - this.eyeY) * .1;
    this.target = new THREE.Vector3(x, this.eyeY, z);
    this.camera.position.set(x + Math.cos(az) * Math.cos(pitch) * far, this.eyeY + Math.sin(pitch) * far, z + Math.sin(az) * Math.cos(pitch) * far);
    this.camera.lookAt(this.target); this.camera.near = Math.max(.5, far * .15); this.camera.far = far + 260; this.camera.updateProjectionMatrix(); this.camera.updateMatrixWorld();
    this.scene.fog.near = far * 1.04 + 4; this.scene.fog.far = far * 1.5 + 95;
    this.day.aim(this.target, clamp(zoom * this.camera.aspect * .62 + 4, 10, 120));
  }
  onGround(e) { const r = this.renderer.domElement.getBoundingClientRect(), ray = new THREE.Raycaster(); ray.setFromCamera(new THREE.Vector2((e.clientX - r.left) / r.width * 2 - 1, 1 - (e.clientY - r.top) / r.height * 2), this.camera); return { ray, at: ray.ray.intersectPlane(new THREE.Plane(new THREE.Vector3(0, 1, 0), 0), new THREE.Vector3()) }; }
  bindInput() {
    const c = this.renderer.domElement, down = new Map(); let moved = false, grab = null, spread = 0; c.style.touchAction = 'none';
    const gap = () => { const [a, b] = [...down.values()]; return Math.hypot(a.x - b.x, a.y - b.y); };
    c.addEventListener('pointerdown', e => { c.setPointerCapture(e.pointerId); down.set(e.pointerId, { x: e.clientX, y: e.clientY }); if (down.size === 1) { moved = false; grab = this.onGround(e).at; } else if (down.size === 2) { moved = true; spread = gap(); } });
    c.addEventListener('pointermove', e => {
      const p = down.get(e.pointerId); if (!p) return; const dx = e.clientX - p.x, dy = e.clientY - p.y; if (!moved && Math.hypot(dx, dy) < 5) return; moved = true; p.x = e.clientX; p.y = e.clientY;
      if (down.size === 2) { const g = gap(); this.zoomBy(spread / g); spread = g; return; }
      if (e.buttons & 2 || e.shiftKey) { this.goal.az += dx * .006; return; }
      const at = this.onGround(e).at; if (!at || !grab) return; // the ground stays under the pointer, as far as the beach
      const to = this.terrain.ashore(...['x', 'z'].map(k => this.view[k] + clamp(grab[k] - at[k], -20, 20))); Object.assign(this.view, to); Object.assign(this.goal, to); this.place();
    });
    const up = e => { if (down.size === 1 && !moved && e.type === 'pointerup' && down.has(e.pointerId)) this.pick(e); down.delete(e.pointerId); if (!down.size) grab = null; };
    c.addEventListener('pointerup', up); c.addEventListener('pointercancel', up); c.addEventListener('contextmenu', e => e.preventDefault());
    c.addEventListener('wheel', e => { e.preventDefault(); this.zoomBy(Math.exp(clamp(e.deltaY, -120, 120) * .0013)); }, { passive: false });
    addEventListener('keydown', e => { if (e.target.closest?.('input,select,textarea') || e.ctrlKey || e.metaKey || e.altKey || this.el.style.display === 'none') return; if (e.key === 'q') this.goal.az -= Math.PI / 8; if (e.key === 'e') this.goal.az += Math.PI / 8; });
  }
  // Where a villager's head is on the page, for the signs laid over the view.
  headOf(id) {
    const p = this.people.all.get(id); if (!p || p.inside) return null;
    const v = new THREE.Vector3(p.x, p.y + p.look.size * 2.5, p.z).project(this.camera); return { x: (v.x + 1) / 2 * this.el.clientWidth, y: (1 - v.y) / 2 * this.el.clientHeight };
  }
  pick(e) {
    const { ray } = this.onGround(e), v = this.people.hit(ray), b = this.buildings.hit(ray);
    if (v && (!b || v.at < b.at + 2.2) /* somebody just behind a well or a corner is meant */) this.hooks.selectVillager?.(v.id); else if (b) this.hooks.selectBuilding?.(b.b);
  }

  // ---- one frame ---------------------------------------------------------
  step(time, dt) {
    this.time = time; U.uTime.value = time; if (!this.state) return;
    let h = this.hourGoal - this.hour; if (h < -12) h += 24; if (h > 12) h -= 24; this.hour = (this.hour + h * (Math.abs(h) > 3 ? 1 : 1 - Math.exp(-dt * 2.5)) + 24) % 24; this.day.set(this.hour, this.state.rain);
    const who = this.followId != null && this.people.all.get(this.followId); if (who) { this.goal.x = who.x; this.goal.z = who.z; }
    const k = 1 - Math.exp(-dt * 7); this.soft = dt < 1; for (const a of ['x', 'z', 'az']) this.view[a] += (this.goal[a] - this.view[a]) * k; this.view.zoom *= (this.goal.zoom / this.view.zoom) ** k;
    this.place(); this.nature.seen(this.el.clientHeight / this.view.zoom);
    const f = this.frustum ||= new THREE.Frustum(); f.setFromProjectionMatrix((this.pv ||= new THREE.Matrix4()).multiplyMatrices(this.camera.projectionMatrix, this.camera.matrixWorldInverse));
    this.people.update(time, dt, f, this.camera.position, 24, 1 + .3 * clamp((this.view.zoom - 12) / 24, 0, 1)); this.buildings.update(time, this.hour > 17 || this.hour < 9 || this.season === 'winter');
    const chosen = this.people.all.get(this.hooks.selectedId?.()); this.ring.visible = !!chosen && !chosen.inside; if (this.ring.visible) { this.ring.position.set(chosen.x, chosen.y + .05, chosen.z); this.ring.scale.setScalar(1 + .07 * Math.sin(time * 4)); }
    this.rain.visible = !!this.state.rain; if (this.rain.visible) { this.rain.material.uniforms.uAt.value.copy(this.target); this.rain.material.uniforms.uWide.value = this.view.zoom; }
    this.renderer.render(this.scene, this.camera);
  }
}

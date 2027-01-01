// Faces. A portrait is the villager's own model from the world view, drawn once
// by a small second renderer and kept as a picture, so that whoever is in a
// panel is recognizably the one walking outside. It uses of the renderer only
// what that itself uses of its people: set, update and the group. When that is
// not to be had, the page shows an initial instead.
let studio = null, batches = [], batch = null, busy = false;
const made = new Map(), KEEP = 1500; // key -> a promise of an address for <img>; the oldest go first
export const keyOf = v => [v.name, v.job || '', !!v.is_child, !!v.old].join('|');

async function build() {
  const [THREE, { People }, { U }] = await Promise.all([import('three'), import('/3d/people.js'), import('/3d/light.js')]);
  const people = new People({ floorAt: () => 0, heightAt: () => 0 }); await people.ready;
  if (!(people.rigs?.m?.idle?.count > 1)) throw Error('no character models'); // the renderer draws pawns then: they have no face
  const gl = new THREE.WebGLRenderer({ alpha: true, antialias: true }); gl.setSize(224, 224, false); gl.toneMapping = THREE.NeutralToneMapping ?? THREE.NoToneMapping;
  const scene = new THREE.Scene(), sun = new THREE.DirectionalLight(0xfff0d8, 2.9), cam = new THREE.PerspectiveCamera(16, 1, .1, 20);
  sun.position.set(-1.6, 2.2, 3); scene.add(people.group, sun, new THREE.HemisphereLight(0xdfe8ff, 0xa08a66, 1.7));
  const all = { intersectsSphere: () => true }; let n = 0;
  return v => {
    const id = ++n;
    people.set({ size: 4, tiles: [], stony: [], villagers: [{ id, name: v.name, job: v.job || 'none', is_child: !!v.is_child, old: !!v.old, x: 1, y: 1, action: 'idle' }] }, 0, new Set());
    const p = people.all.get(id); p.a = .42; p.look = { ...p.look, tool: null };
    const tall = p.look.size, y = tall * 1.7, far = tall * 3.05;
    people.update(0, 0, all, cam.position, 99); people.update(.5, .016, all, cam.position, 99);
    cam.position.set(p.x, y + far * .06, p.z + far); cam.lookAt(p.x, y, p.z);
    const was = [U.uSnow.value, U.uLamp.value, U.uWet.value]; U.uSnow.value = U.uLamp.value = U.uWet.value = 0; // no weather in here
    gl.render(scene, cam); [U.uSnow.value, U.uLamp.value, U.uWet.value] = was;
    const copy = document.createElement('canvas'); copy.width = copy.height = 224; copy.getContext('2d').drawImage(gl.domElement, 0, 0); // the next one can be drawn while this is packed
    return new Promise(done => copy.toBlob(b => done(b && URL.createObjectURL(b))));
  };
}
// The first one costs a few hundred milliseconds (a context, the models, the
// shaders): better with the rest of the loading than at the first tap on somebody.
export const warm = () => (studio ||= build()).then(draw => draw({ name: '' })).then(u => u && URL.revokeObjectURL(u)).catch(() => {});
async function work() {
  if (busy) return; busy = true;
  let draw = null; try { draw = await (studio ||= build()); } catch (e) { console.warn('portraits:', e.message); }
  while (batches.length) {
    const now = batches.at(-1); // what was asked for last is on the screen
    for (const { v, done } of now.splice(0, 6)) try { done(draw ? draw(v) : null); } catch { done(null); }
    if (!now.length) batches.splice(batches.indexOf(now), 1);
    await new Promise(f => setTimeout(f)); // the page comes first
  }
  busy = false;
}
export function portrait(v) {
  const k = keyOf(v); if (!made.has(k)) { if (!batch) { batches.push(batch = []); setTimeout(() => { batch = null; work(); }); } const to = batch;
    if (made.size >= KEEP) { const [old, url] = made.entries().next().value; made.delete(old); url.then(u => u && setTimeout(() => URL.revokeObjectURL(u), 60000)); }
    made.set(k, new Promise(done => to.push({ v, done }))); }
  return made.get(k);
}

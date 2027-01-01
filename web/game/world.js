// The one place where the interface meets the renderer (web/3d/renderer.js).
// The interface says what to look at and hears what was pointed at; it knows
// nothing of meshes, and the renderer nothing of panels.
//
//   await open(el)         draws the world into el; throws when it can't
//   show(state)            a new /api/state
//   follow(id | null)      the camera stays with a villager
//   goTo(x, z, zoom)       look at a square of the map
//   home() whole() zoom(f) turn(±1)
//   headOf(id)             {x, y} on the page, null when not in sight
//   on.pick(what)          {person: id} | {building: {x, y}} | {ground: {x, y}}
//   on.drag()              somebody moves the camera by hand
//   on.name(x, y)          asked before a pick: whose name is written there, or null
let r = null, heard = false;
export const on = { pick() {}, drag() {}, name: () => null };
let chosen = () => null;

export async function open(el, selectedId) {
  chosen = selectedId;
  const { Renderer3D } = await import('/3d/renderer.js');
  r = window.__oe3d = new Renderer3D(el, {
    selectVillager: id => { heard = true; on.pick({ person: id }); },
    selectBuilding: b => { heard = true; on.pick({ building: { x: b.x, y: b.y } }); },
    selectedId: () => chosen(),
  });
  // The renderer tells of people and buildings. A tap on open ground is ours:
  // which square it was, so that a field or a bush can say what it is.
  let down = null;
  el.addEventListener('pointerdown', e => { heard = false; down = { x: e.clientX, y: e.clientY, n: (down?.n || 0) + 1 }; }, true);
  el.addEventListener('pointermove', e => { if (down && !down.moved && Math.hypot(e.clientX - down.x, e.clientY - down.y) > 5) { down.moved = true; if (!(e.buttons & 2 || e.shiftKey)) on.drag(); } });
  el.addEventListener('pointerup', e => {
    const tap = down && !down.moved && e.button === 0; down = null; if (!tap) return;
    const named = on.name(e.clientX, e.clientY); if (named != null) return on.pick({ person: named }); if (heard) return;
    const at = r.onGround(e).at, n = r.state?.size; if (at && at.x >= 0 && at.z >= 0 && at.x < n && at.z < n) on.pick({ ground: { x: Math.floor(at.x), y: Math.floor(at.z) } });
  });
}
export const show = s => r?.setState(s);
export const ready = () => r?.people.ready;
export const follow = id => { if (r) r.followId = id; };
export const goTo = (x, z, zoom) => { if (r) { r.followId = null; Object.assign(r.goal, { x, z, zoom: zoom ?? Math.min(r.goal.zoom, 16) }); } };
export const closer = (to = 11) => { if (r && r.goal.zoom > to) r.goal.zoom = to; };
export const home = () => r?.settlementFit();
export const whole = () => r?.worldFit();
export const zoom = f => r?.zoomBy(f);
export const turn = d => { if (r) r.goal.az += d * Math.PI / 4; };
export const headOf = id => r?.headOf?.(id) ?? null;
export const nearness = () => r?.view.zoom ?? 99; // squares from the top of the view to the bottom

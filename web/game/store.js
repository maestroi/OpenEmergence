// What the game page knows. One poll of /api/state feeds everything: the world
// view gets each state, and a panel draws again only when the part it asked for
// has changed (useGame). Nothing here decides anything about the village.
import { useState, useEffect, useRef } from '/vendor/preact/standalone.module.js';

const POLL = 500, HIDDEN = 5000; // milliseconds between two looks, and in a tab nobody sees

export const game = {
  state: null,        // the last /api/state, with the tiles kept from the first
  offline: false,
  locked: document.querySelector('meta[name=oe-lock]').hasAttribute('disabled'),
  selected: null,     // {type:'person',id,name} | {type:'life',id,name} | {type:'building',x,y} | {type:'ground',x,y}
  follow: false,
  book: null,         // {page, ...} the page that is open
  quiet: false,       // nothing but the world
  models: true,       // whether the server has the 3D models
  names: localStorage.getItem('oe-names') !== 'off',
  samples: [],        // the stores while this page watched, one each game hour
};
const listeners = new Set();
export const subscribe = f => { listeners.add(f); return () => listeners.delete(f); };
export function set(patch) { Object.assign(game, patch); for (const f of [...listeners]) f(); }

// The same answer twice is no reason to draw again.
export function same(a, b) {
  if (Object.is(a, b)) return true;
  if (typeof a !== 'object' || typeof b !== 'object' || !a || !b || Array.isArray(a) !== Array.isArray(b)) return false;
  const k = Object.keys(a); return k.length === Object.keys(b).length && k.every(x => same(a[x], b[x]));
}
export function useGame(select) {
  const ref = useRef(), [, draw] = useState(0);
  ref.pick = select;
  const now = select(game); if (!same(ref.current, now)) ref.current = now;
  useEffect(() => subscribe(() => { const next = ref.pick(game); if (!same(ref.current, next)) { ref.current = next; draw(n => n + 1); } }), []);
  return ref.current;
}

// A question to the server that is asked again every few seconds while it is on
// the screen. The old answer stays until the new one is there.
export function useQuery(url, every = 0) {
  const [got, put] = useState({});
  useEffect(() => {
    if (!url) return; let on = true, timer;
    const ask = async () => {
      if (!document.hidden) try { const r = await fetch(url); if (!r.ok) throw Error((await r.text()).trim()); const data = await r.json(); if (on) put(o => o.url === url && same(o.data, data) ? o : { url, data }); }
      catch (e) { if (on) put(o => o.data && o.url === url ? o : { url, error: e.message }); }
      if (on && every) timer = setTimeout(ask, every);
    };
    ask(); return () => { on = false; clearTimeout(timer); };
  }, [url, every]);
  return got.url === url ? got : {};
}

// A change to the village. Refused ones say why, in words for the person.
export async function post(url, body) {
  try {
    const r = await fetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: typeof body === 'string' ? body : JSON.stringify(body ?? {}) }), text = (await r.text()).trim();
    if (r.status === 401 && url !== '/api/admin/login') { set({ locked: true }); return { ok: false, text: 'Log in first: this village has an admin password.' }; }
    if (r.status === 403) { set({ locked: true }); return { ok: false, text: 'This village is for watching only.' }; }
    let data = null; try { data = JSON.parse(text); } catch { /* a reason in plain words */ }
    return { ok: r.ok, text, data };
  } catch { return { ok: false, text: 'The village does not answer.' }; }
}

// ---- the village's state ---------------------------------------------------
let map = '', ground = {}, asked = 0;
export function person(id, s = game.state) { return s?.villagers.find(v => v.id === id); }
export const living = s => (s?.villagers || []).filter(v => v.action !== 'grave');
export const buildingAt = (s, x, y) => s?.buildings.find(b => b.x === x && b.y === y);

export async function look() {
  const mine = ++asked, who = game.selected?.type === 'person' ? game.selected.id : 'none';
  try {
    const r = await fetch(`/api/state?detail=${who}${map && '&map=' + map}`); if (!r.ok) throw Error(r.status);
    const text = await r.text(), s = JSON.parse(text); if (mine !== asked) return; // a later one is on its way
    s.seed = /"seed":(-?\d+)/.exec(text)?.[1] ?? s.seed; // longer than a number here can be
    if (s.tiles) { map = s.map; ground = { tiles: s.tiles, soil: s.soil, stony: s.stony }; } else if (s.map !== map) { map = ''; return look(); } // another village
    else Object.assign(s, ground);
    const old = game.state, patch = { state: s, offline: false };
    if (old && (old.seed !== s.seed || s.tick < old.tick)) { patch.samples = []; patch.selected = null; patch.follow = false; }
    // a place among the villagers may have somebody new in it
    const sel = game.selected; if (sel?.type === 'person' && person(sel.id, s)?.name !== sel.name) Object.assign(patch, { selected: sel.life ? { type: 'life', id: sel.life, name: sel.name } : null, follow: false });
    const hour = Math.floor(s.tick / 6), list = patch.samples || game.samples;
    if (list.at(-1)?.hour !== hour) { const { food, wood, stone, fish, tools, population } = s.village; patch.samples = [...list.slice(-479), { hour, food, wood, stone, fish, tools, population }]; }
    set(patch);
  } catch { if (!game.offline) set({ offline: true }); }
}
export function start() {
  fetch('/3dassets/', { method: 'HEAD' }).then(r => r.status === 404 && set({ models: false })).catch(() => {});
  (async function poll() { await look(); setTimeout(poll, document.hidden ? HIDDEN : POLL); })(); }

// ---- what the person at the screen does -------------------------------------
export function select(sel, { follow = false } = {}) { set({ selected: sel, follow: follow && sel?.type === 'person' }); if (sel?.type === 'person') look(); }
export function selectPerson(id, opts) { const v = person(id); if (v) select({ type: 'person', id, name: v.name }, opts); }
// Somebody from the book of lives: on the map when they are still there, else their story.
export function selectLife(p) { const v = p.villager != null && person(p.villager); if (v && v.name === p.name) selectPerson(v.id, { follow: v.action !== 'grave' }); else select({ type: 'life', id: p.id, name: p.name }); }
export const openBook = (page, more = {}) => set({ book: page ? { page, ...more } : null, quiet: false });
export const toggleBook = page => openBook(game.book?.page === page ? null : page);

// ---- my person and my family: kept in this browser, as the 2D page keeps them ----
const KEYS = { person: 'oe-my-person', family: 'oe-my-family' };
const load = k => { try { const m = JSON.parse(localStorage.getItem(KEYS[k])); return typeof m?.village === 'string' && Number.isInteger(m.id) && Number.isInteger(m.seen) ? m : null; } catch { return null; } };
game.mine = { person: load('person'), family: load('family') };
export function claim(kind, who) {
  try { who ? localStorage.setItem(KEYS[kind], JSON.stringify(who)) : localStorage.removeItem(KEYS[kind]); } catch { /* then it lasts as long as the page */ }
  set({ mine: { ...game.mine, [kind]: who } });
}

// Names and small signs over the heads. They are plain elements that are only
// moved, once a frame; who gets one is settled a few times a second. The pointer
// goes through them, so that the map can be dragged anywhere; a tap on one is its villager.
import { game, living } from './store.js';
import { headOf, nearness, on } from './world.js';
import { ICONS } from './icons.js';
import { familyColor } from './ui.js';

const NEAR = 15, MOST = 44; // squares in view from where names show, and how many at most
const SIGN = { birth: 'couple', death: 'sad', fire: 'fire' };
export function startLabels(layer) {
  const shown = new Map(); let settled = 0, state;
  const settle = () => {
    const s = game.state; if (!s) return;
    const want = new Map(), talking = new Set((s.talks || []).flatMap(t => [t.a, t.b])), chosen = game.selected?.type === 'person' ? game.selected.id : null, family = game.mine.family?.id, near = game.names && nearness() < NEAR, list = [];
    if (!game.quiet || chosen != null) for (const v of living(s)) {
      const mine = v.family_id && v.family_id === family, sign = SIGN[v.react] || (talking.has(v.id) ? 'chat' : ''), rank = v.id === chosen ? 0 : mine ? 1 : sign ? 2 : 3;
      if (rank < 3 || near) list.push({ v, sign, rank, mine, named: rank < 2 || near });
    }
    const placed = [];
    for (const l of list.sort((a, b) => a.rank - b.rank || a.v.id - b.v.id)) { // one that would cover another is left out
      if (want.size >= MOST) break; const p = headOf(l.v.id); if (!p || p.x < 0 || p.y < 0 || p.x > innerWidth || p.y > innerHeight) continue;
      const w = l.named ? 14 + l.v.name.length * 7.500 : 24; if (l.rank && placed.some(q => Math.abs(q.x - p.x) < (q.w + w) / 2 && Math.abs(q.y - p.y) < 22)) continue;
      placed.push({ ...p, w }); want.set(l.v.id, l);
    }
    for (const [id, l] of shown) if (!want.has(id)) { l.node.remove(); shown.delete(id); }
    for (const [id, l] of want) {
      const look = [l.named && l.v.name, l.sign, l.rank, l.mine && l.v.family_id].join('|'); let have = shown.get(id);
      if (!have) { const node = document.createElement('span'); layer.append(node); shown.set(id, have = { node }); }
      if (have.look === look) continue; have.look = look;
      have.node.className = 'label' + (l.rank === 0 ? ' chosen' : '') + (l.mine ? ' mine' : '') + (l.named ? '' : ' bare'); have.node.style.setProperty('--dye', l.mine ? familyColor(l.v.family_id) : 'transparent');
      have.node.innerHTML = l.sign ? `<svg class="i ${l.sign}" viewBox="0 0 256 256" fill="currentColor">${ICONS[l.sign]}</svg>` : ''; if (l.named) have.node.append(l.v.name);
    }
  };
  on.name = (x, y) => { for (const [id, l] of shown) { const r = l.node.getBoundingClientRect(); if (x >= r.left && x <= r.right && y >= r.top && y <= r.bottom) return id; } return null; };
  (function frame(now) {
    requestAnimationFrame(frame);
    if (now - settled > 220 || state !== game.selected) { settled = now; state = game.selected; settle(); }
    for (const [id, l] of shown) { const p = headOf(id); if (p) l.node.style.transform = `translate(${p.x.toFixed(1)}px,${p.y.toFixed(1)}px) translate(-50%,-100%)`; l.node.style.opacity = p ? 1 : 0; }
  })(0);
}

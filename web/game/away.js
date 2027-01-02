// "While you were away": what became of my person and my family since this
// browser last looked. The lines are the server's (/api/life, /api/family-news).
import { html, Icon, Button, Crest, Face, useState, useEffect } from './ui.js';
import { game, claim, openBook, selectLife, useGame } from './store.js';

const ask = async url => { const r = await fetch(url); if (!r.ok) throw Error(r.status); return r.json(); };
// The person's news and the family's may tell of one event in two ways.
export function together(a, b) {
  const seen = new Set(), key = l => { const t = l.text.replace(/ \([^)]+\)/, ''), two = /^(.+?) (?:became a couple with |found a partner: )(.+?)\.$/.exec(t); return l.tick + (two ? [two[1], two[2]].sort().join() : t); };
  return [...a, ...b].filter(l => !seen.has(key(l)) && seen.add(key(l))).sort((x, y) => x.tick - y.tick).slice(-8);
}
export function Away() {
  const [note, put] = useState(null), book = useGame(g => !!g.book);
  const check = async () => {
    const { person: p, family: f } = game.mine; if (!p && !f) return;
    const [l, n] = await Promise.all([p && ask(`/api/life?person=${p.id}&since=${p.seen}`).catch(() => null), f && ask(`/api/family-news?family=${f.id}&since=${f.seen}`).catch(() => null)]), other = (l && l.village !== p.village) || (n && n.village !== f.village);
    if (other) { put({ title: 'A new beginning', text: `This village was started again, so ${[p?.name, f && `the ${f.name} family`].filter(Boolean).join(' and ')} ${p && f ? 'are' : 'is'} not here any more. New people live here now.`, lines: [] }); claim('person', null); claim('family', null); return; }
    const lines = together(l?.away || [], n?.away || []); if (lines.length) put({ title: 'While you were away', lines, l, n }); seen();
  };
  const seen = () => { const t = game.state?.tick; if (t == null) return; for (const k of ['person', 'family']) { const m = game.mine[k]; if (m && m.seen !== t) claim(k, { ...m, seen: t }); } };
  useEffect(() => { check(); const turn = () => document.hidden ? seen() : check(); document.addEventListener('visibilitychange', turn); addEventListener('pagehide', seen); return () => { document.removeEventListener('visibilitychange', turn); removeEventListener('pagehide', seen); }; }, []);
  if (!note || book) return null; const p = note.l?.person, next = p && !p.alive ? note.l.family.filter(k => k.alive).slice(0, 2) : [], shut = f => () => { put(null); f?.(); };
  return html`<section class="paper letter" role="dialog" aria-label=${note.title}><button type="button" class="shut" aria-label="Close" onClick=${shut()}><${Icon} name="close" /></button><header>${p && html`<${Face} v=${{ name: p.name, family_id: p.family_id }} gone=${!p.alive} />`}${!p && note.n && html`<${Crest} id=${note.n.family.id} name=${note.n.family.name} />`}<h2>${note.title}</h2></header>${note.text && html`<p>${note.text}</p>`}${p && !p.alive && html`<p>${p.name} is no longer alive. The whole life story is still here to read.</p>`}
    ${note.lines.length > 0 && html`<ol class="story">${note.lines.map(l => html`<li key=${l.tick + l.text}>${l.when && html`<time>${l.when}</time>`}${l.text}</li>`)}</ol>`}<div class="row">${p && html`<${Button} kind="strong" onClick=${shut(() => selectLife(p))}>${p.alive ? `Go to ${p.name}` : 'Read the life story'}<//>`}${next.map(k => html`<${Button} onClick=${shut(() => selectLife(k))}>Follow ${k.name}, ${k.as}<//>`)}${note.n && html`<${Button} onClick=${shut(() => openBook('families', { family: note.n.family.id }))}>The ${note.n.family.name} family<//>`}${note.text && html`<${Button} kind="strong" onClick=${shut(() => openBook('people'))}>Meet the people<//>`}</div></section>`;
}

// The game page: the world fills the window and everything else lies over it.
import { render } from '/vendor/preact/standalone.module.js';
import { html, Icon } from './ui.js';
import { game, set, start, subscribe, select, selectPerson, openBook, toggleBook, post, useGame, useQuery } from './store.js';
import * as world from './world.js';
import { Hud } from './hud.js';
import { Card } from './card.js';
import { Book } from './book.js';
import { Away } from './away.js';
import { startLabels } from './labels.js';
import { warm } from './portrait.js';

const Trouble = () => { const t = useGame(g => g.trouble); return t ? html`<section class="paper trouble" role="alert"><h2>The 3D world can't be drawn here</h2><p>${t}</p><p>The village itself runs on. The 2D page shows it without WebGL.</p><a class="btn strong" href="/classic">Open the 2D page</a></section>` : null; };
const Offline = () => useGame(g => g.offline) ? html`<p class="offline" role="status"><${Icon} name="warning" />The village does not answer. Trying again.</p>` : null;
function App() {
  const quiet = useGame(g => g.quiet), card = useGame(g => !!g.selected), book = useGame(g => !!g.book), here = useGame(g => !!g.state);
  document.body.className = [quiet && 'quiet', card && 'has-card', book && 'has-book'].filter(Boolean).join(' ');
  return html`<${Trouble} /><${Offline} />${!here ? html`<p class="waiting" role="status">Walking to the village</p>` : quiet
    ? html`<button type="button" class="btn back-ui" onClick=${() => set({ quiet: false })}><${Icon} name="eye" />Show the interface <kbd>H</kbd></button>`
    : html`<${Hud} /><${Book} /><${Card} /><${Away} />`}`;
}
render(html`<${App} />`, document.getElementById('game'));

world.on.pick = w => w.person != null ? selectPerson(w.person) : select(w.building ? { type: 'building', ...w.building } : { type: 'ground', ...w.ground });
world.on.drag = () => game.follow && set({ follow: false });
const host = document.getElementById('world');
world.open(host, () => game.selected?.type === 'person' ? game.selected.id : null).then(async () => {
  let drawn, following; const pass = () => { if (game.state && game.state !== drawn) world.show(drawn = game.state); const who = game.follow ? game.selected?.id : null; if (who !== following) { world.follow(following = who); if (who != null) world.closer(); } };
  subscribe(pass); pass(); startLabels(document.getElementById('labels'));
  await world.ready(); await warm(); game.ready = true;
}).catch(e => { console.error('3D:', e); set({ trouble: e.message }); game.ready = true; });
start();
window.game = game; // for the checks, and for whoever is curious

const KEYS = { c: 'chronicle', p: 'people', f: 'families', v: 'settlement', d: 'discoveries', t: 'tools' };
addEventListener('keydown', e => {
  if (e.ctrlKey || e.metaKey || e.altKey || e.target.closest?.('input,select,textarea')) return;
  if (e.key === 'Escape') { if (game.quiet) set({ quiet: false }); else if (game.book) openBook(null); else if (game.selected) select(null); return; }
  if (e.key === ' ' && !e.target.closest?.('button,[role=tab],a')) { e.preventDefault(); if (!game.locked) post(game.state?.paused ? '/api/play' : '/api/pause').then(r => r.ok && set({ state: { ...game.state, paused: !game.state.paused } })); return; }
  const k = e.key.toLowerCase();
  if (k === 'h') set({ quiet: !game.quiet }); else if (k === 'n') { localStorage.setItem('oe-names', game.names ? 'off' : 'on'); set({ names: !game.names }); }
  else if (k === 'home') world.home(); else if (KEYS[k]) toggleBook(KEYS[k]);
});

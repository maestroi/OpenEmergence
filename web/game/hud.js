// What lies over the world all the time: the almanac with the pace, the stores,
// what needs attention, news as it happens, and the way to everything else.
import { html, Icon, Button, Face, Crest, useState, useEffect, useRef } from './ui.js';
import { game, set, useGame, useQuery, post, look, select, selectPerson, selectLife, openBook, toggleBook, living } from './store.js';
import * as world from './world.js';
import { season, num, count, cap, lasts, needs, doing, kindName } from './words.js';

// ---- the almanac: the hour in the middle, the year around it -----------------
const SKY = [[0, [20, 30, 58], [42, 58, 96]], [5, [34, 44, 82], [98, 92, 130]], [6.5, [104, 122, 168], [240, 180, 138]], [9, [122, 178, 206], [214, 232, 220]], [16, [122, 176, 204], [226, 230, 206]], [18.5, [104, 88, 136], [238, 154, 98]], [20.5, [34, 44, 82], [84, 78, 122]], [24, [20, 30, 58], [42, 58, 96]]];
function sky(h) { let i = 1; while (SKY[i][0] < h) i++; const [a, b] = [SKY[i - 1], SKY[i]], k = (h - a[0]) / (b[0] - a[0]); return [1, 2].map(n => `rgb(${a[n].map((c, j) => Math.round(c + (b[n][j] - c) * k)).join()})`); }
const arc = (r, a, b) => { const p = t => `${50 + r * Math.sin(t * 6.2832)} ${50 - r * Math.cos(t * 6.2832)}`; return `M${p(a)}A${r} ${r} 0 0 1 ${p(b)}`; };
const YEAR = ['spring', 'summer', 'autumn', 'winter'];
function Dial({ time, year }) {
  const [hh, mm] = time.split(':').map(Number), h = hh + mm / 60, [top, low] = sky(h), day = h >= 6 && h < 18, k = (day ? h - 6 : (h + 6) % 24) / 12, x = 50 - 27 * Math.cos(k * Math.PI), y = 60 - 30 * Math.sin(k * Math.PI);
  const at = year && (YEAR.indexOf(year.name) + (year.day - 1 + h / 24) / year.of) / 4;
  return html`<svg class="dial" viewBox="0 0 100 100" aria-hidden="true"><defs><linearGradient id="sky" x2="0" y2="1"><stop stop-color=${top} /><stop offset=".8" stop-color=${low} /></linearGradient><clipPath id="disc"><circle cx="50" cy="50" r="37" /></clipPath></defs>
    <circle cx="50" cy="50" r="49" class="rim" />${YEAR.map((s, i) => html`<path class=${'season ' + s + (year?.name === s ? ' now' : '')} d=${arc(43, i / 4 + .008, (i + 1) / 4 - .008)} />`)}
    <g clip-path="url(#disc)"><rect width="100" height="100" fill="url(#sky)" />${!day && html`<g fill="#f4ecd0" opacity=".8"><circle cx="30" cy="30" r=".9" /><circle cx="62" cy="24" r=".7" /><circle cx="72" cy="40" r=".9" /><circle cx="44" cy="20" r=".6" /></g>`}
      ${day ? html`<circle cx=${x} cy=${y} r="8" fill="#ffe7a3" /><circle cx=${x} cy=${y} r="12" fill="#ffe7a3" opacity=".25" />` : html`<path d=${`M${x + 3} ${y - 7}a7.500 7.500 0 1 0 3.500 11a6.500 6.500 0 0 1-3.500-11`} fill="#eef0dc" />`}
      <path d="M8 70c12-9 22-9 34-2s24 5 50-6v40H8Z" fill=${day ? '#4f7a4b' : '#24423a'} /><path d="M8 79c16-7 30-4 44 0s26 2 42-4v30H8Z" fill=${day ? '#2f5a3c' : '#16302a'} /></g>
    ${at != null && html`<g transform=${`rotate(${at * 360} 50 50)`}><path class="hand" d="M50 1.500l4 5.500-4 6.500-4-6.500Z" /></g>`}</svg>`;
}
function Almanac() {
  const s = useGame(g => ({ day: g.state.day, time: g.state.time, rain: g.state.rain, season: g.state.season })), year = season(s);
  return html`<div class="almanac slab"><${Dial} time=${s.time} year=${year} /><div class="when"><strong>${year ? `${cap(year.name)}, year ${year.year}` : `Day ${s.day + 1}`}</strong><span data-tip=${year && `Day ${year.day} of ${year.of} of ${year.name}`}>${year ? `Day ${s.day + 1}, ` : ''}${s.time}${s.rain ? html` <${Icon} name="rain" label="It is raining" />` : ''}</span></div><${Pace} /></div>`;
}
function Pace() {
  const p = useGame(g => ({ paused: g.state.paused, waiting: !!g.state.waiting, pace: g.state.pace, locked: g.locked, ai: g.state.model?.mode && g.state.model.mode !== 'stub' })), [asked, ask] = useState(null), now = asked ?? (p.pace?.mode === 'auto' ? 'auto' : p.pace?.speed);
  const lock = p.locked ? 'Log in to change' : null, go = async (url, body, n) => { if (n) ask(n); const r = await post(url, body); if (r.ok) await look(); ask(null); };
  return html`<div class="pace" role="group" aria-label="Pace of the village"><button type="button" class="play" disabled=${p.locked} data-tip=${lock || (p.paused ? 'Let time pass' : 'Pause')} aria-label=${p.paused ? 'Play' : 'Pause'} onClick=${() => go(p.paused ? '/api/play' : '/api/pause')}><${Icon} name=${p.paused ? 'play' : 'pause'} /></button>
    ${p.ai ? html`<span class="by-ai" data-tip="The villagers think with a language model. It sets the pace.">${p.pace?.text}</span>` : html`${[1, 4, 16].map(n => html`<button type="button" disabled=${p.locked} aria-pressed=${now === n ? 'true' : 'false'} data-tip=${lock || (n === 1 ? 'Normal pace' : `${n} times as fast`)} onClick=${() => go('/api/speed', { speed: n }, n)}>${n}×</button>`)}
    <button type="button" disabled=${p.locked} aria-pressed=${now === 'auto' ? 'true' : 'false'} aria-label="Automatic pace" data-tip=${lock || `Automatic: days as long as the villagers' thinking needs. Now ${p.pace?.text}`} onClick=${() => go('/api/speed', { speed: 'auto' }, 'auto')}><${Icon} name="auto" /></button>`}</div>`;
}

// ---- the stores ---------------------------------------------------------------
function Stores() {
  const v = useGame(g => { const { food, food_days, wood, stone, fish, tools, capacity, population, stage } = g.state.village; return { food, food_days, wood, stone, fish, tools, capacity, population, stage, shop: g.state.buildings.some(b => b.kind === 'workshop') }; });
  const full = v.capacity ? (v.food + v.wood + v.stone + v.fish) / v.capacity : 0, days = v.food_days, stores = () => openBook('settlement', { tab: 'stores' });
  const item = (icon, n, tip, more = '', cls = '') => html`<button type="button" class=${'good ' + cls} data-tip=${tip} aria-label=${tip} onClick=${stores}><${Icon} name=${icon} /><b>${num(n)}</b>${more && html`<small>${more}</small>`}</button>`;
  return html`<div class="stores slab" role="group" aria-label="The village"><button type="button" class="good people" data-tip="Who lives here" onClick=${() => openBook('settlement', { tab: 'people' })}><${Icon} name="people" /><b>${num(v.population)}</b>${v.stage && html`<small>${cap(v.stage.name)}</small>`}</button><i class="gap" />
    ${item('food', v.food, `${num(v.food)} food in store${days != null ? `, enough for ${lasts(days)}` : ''}`, days != null ? days < 1 ? 'under a day' : lasts(days) : '', days != null && days < 3 ? 'low' : '')}
    ${item('wood', v.wood, `${num(v.wood)} wood in store`)}${item('stone', v.stone, `${num(v.stone)} stone in store`)}${item('fish', v.fish, `${num(v.fish)} fish in store`)}${(v.tools > 0 || v.shop) && item('tools', v.tools, `${count(v.tools, 'tool')} in store`)}
    ${v.capacity > 0 && html`<button type="button" class=${'good room' + (full > .95 ? ' low' : '')} data-tip=${`The storehouses are ${Math.round(full * 100)}% full: room for ${num(v.capacity)}`} aria-label="Room in the storehouses" onClick=${stores}><${Icon} name="store" /><span class="bar"><i style=${{ transform: `scaleX(${Math.min(1, full)})` }} /></span></button>`}</div>`;
}

// ---- what needs attention, as long as it does ------------------------------------
function troubles(s) {
  const v = s.village, out = [], people = living(s);
  if (!game.models) out.push({ key: 'models', icon: 'house', text: 'The 3D models are missing: houses are boxes', go: () => openBook('tools') });
  for (const b of s.buildings) if (b.burning) out.push({ key: 'fire' + b.x + b.y, icon: 'fire', bad: 1, text: `${b.burning === 'smoke' ? 'Smoke at' : 'Fire at'} the ${kindName(b).toLowerCase()}`, go: () => { select({ type: 'building', x: b.x, y: b.y }); world.goTo(b.x + 1, b.y + 1, 14); } });
  if (s.waiting) out.push({ key: 'wait', icon: 'pause', text: 'The village waits: ' + s.waiting, go: () => openBook('tools', { tab: 'brain' }) });
  if (v.decline) out.push({ key: 'decline', icon: 'warning', bad: 1, text: v.decline.split(/(?<=\.) /)[0], go: () => openBook('settlement') });
  if (v.food_days != null && v.food_days < 3) out.push({ key: 'food', icon: 'food', bad: v.food_days < 1, text: `Food for ${lasts(v.food_days)}`, go: () => openBook('settlement', { tab: 'stores' }) });
  const weak = people.filter(p => p.health < 30).length; if (weak) out.push({ key: 'weak', icon: 'health', bad: 1, text: `${count(weak, 'person is', 'people are')} in poor health`, go: () => openBook('people', { care: true }) });
  if (v.sleeping_outside) out.push({ key: 'home', icon: 'bed', text: `${count(v.sleeping_outside, 'person has', 'people have')} no home`, go: () => openBook('settlement', { tab: 'homes' }) });
  return out;
}
function Alerts() {
  const list = useGame(g => troubles(g.state).map(({ go, ...t }) => t)); if (!list.length) return null;
  return html`<div class="alerts" role="status">${list.slice(0, 3).map(t => html`<button type="button" key=${t.key} class=${'alert' + (t.bad ? ' bad' : '')} onClick=${() => troubles(game.state).find(x => x.key === t.key)?.go()}><${Icon} name=${t.icon} />${t.text}</button>`)}${list.length > 3 && html`<button type="button" class="alert" onClick=${() => openBook('settlement')}>${list.length - 3} more</button>`}</div>`;
}

// ---- news as it happens: the chronicle's own lines ---------------------------------
const STAY = 11000;
function News() {
  const [list, put] = useState([]), at = useRef(null), mine = useGame(g => g.mine), covered = useGame(g => g.book?.page === 'chronicle');
  useEffect(() => {
    let on = true, timer;
    const ask = async () => {
      const t = game.state.tick; if (at.current == null || t < at.current) at.current = t;
      if (!document.hidden && t > at.current) try { const d = await (await fetch(`/api/chronicle?after=${at.current}&limit=12`)).json(); at.current = d.tick; if (on && d.events.length) put(o => [...d.events.map(e => ({ ...e, until: Date.now() + STAY * (e.big ? 2 : 1) })), ...o].slice(0, 4)); } catch { /* the next look has them */ }
      if (on) { put(o => o.some(e => e.until < Date.now()) ? o.filter(e => e.until >= Date.now()) : o); timer = setTimeout(ask, 2500); }
    };
    ask(); return () => { on = false; clearTimeout(timer); };
  }, []);
  if (covered) return null;
  return html`<div class="news" role="log" aria-label="News of the village">${list.map(e => { const p = e.people[0], own = e.people.some(w => w.id === mine.person?.id || w.family && w.family === mine.family?.id); return html`<button type="button" key=${e.tick + e.text} class=${`newsline ${e.kind}${own ? ' own' : ''}${e.big ? ' big' : ''}`} onClick=${() => p ? selectLife(p) : openBook('chronicle')}>${p ? html`<${Face} v=${{ name: p.name, family: p.family, is_child: e.kind === 'birth', job: game.state.villagers.find(v => v.id === p.villager)?.job }} gone=${!p.alive} />` : html`<span class="mark"><${Icon} name=${e.kind} /></span>`}<span>${own && html`<${Icon} name="star" label="Yours" />`}${e.text}</span></button>`; })}</div>`;
}

// ---- my person and my family ------------------------------------------------------------
function Mine() {
  const { person: p, family: f } = useGame(g => g.mine), life = useQuery(p && `/api/life?person=${p.id}`, 10000).data, news = useQuery(f && `/api/family-news?family=${f.id}`, 10000).data;
  const who = life?.person && life.village === p?.village && life.person.name === p.name ? life.person : null, v = useGame(g => { const v = who?.villager != null && g.state.villagers.find(x => x.id === who.villager); return v && v.name === who.name ? { ...v, doing: doing(v), needs: needs(v) } : null; }), fam = news?.village === f?.village ? news?.family : null;
  if (!who && !fam) return null;
  return html`<div class="mine">${who && html`<button type="button" class=${'own slab' + (v?.needs.length ? ' low' : '')} data-tip=${who.alive ? 'Go to ' + who.name : 'Read the life story'} onClick=${() => selectLife(who)}><${Face} v=${v || { name: who.name, family: who.family_id }} gone=${!who.alive} /><span><b><${Icon} name="star" />${who.name}</b><small>${!who.alive ? 'Has died' : v ? cap(v.needs[0] || v.doing) : ''}</small></span></button>`}
    ${fam && html`<button type="button" class="own slab" data-tip="Your family" onClick=${() => openBook('families', { family: fam.id })}><${Crest} id=${fam.id} name=${fam.name} /><span><b><${Icon} name="star" />${fam.name}</b><small>${fam.died_out ? 'Has died out' : `${num(fam.alive)} living`}</small></span></button>`}</div>`;
}

// ---- the way to everything else -----------------------------------------------------------
const PAGES = [['chronicle', 'Chronicle', 'C'], ['people', 'People', 'P'], ['families', 'Families', 'F'], ['settlement', 'Settlement', 'V'], ['discoveries', 'Discoveries', 'D']];
function Dock() {
  const at = useGame(g => g.book?.page);
  return html`<nav class="dock slab" aria-label="Pages">${PAGES.map(([id, name, key]) => html`<button type="button" key=${id} aria-pressed=${at === id ? 'true' : 'false'} aria-keyshortcuts=${key} onClick=${() => toggleBook(id)}><${Icon} name=${id} /><span>${name}</span></button>`)}<i class="gap" /><button type="button" class="minor" aria-pressed=${at === 'tools' ? 'true' : 'false'} data-tip="World tools: rules, saves, AI, logs (T)" data-side="up" aria-label="World tools" onClick=${() => toggleBook('tools')}><${Icon} name="gear" /></button></nav>`;
}
function View() {
  const names = useGame(g => g.names), full = () => document.fullscreenElement ? document.exitFullscreen() : document.documentElement.requestFullscreen?.();
  return html`<div class="view" role="group" aria-label="Camera"><div class="slab"><${Button} icon="zoomin" tip="Closer" side="left" onClick=${() => world.zoom(.72)} /><${Button} icon="zoomout" tip="Farther" side="left" onClick=${() => world.zoom(1.38)} /></div><div class="slab"><${Button} icon="left" tip="Turn left (Q)" side="left" onClick=${() => world.turn(-1)} /><${Button} icon="right" tip="Turn right (E)" side="left" onClick=${() => world.turn(1)} /></div>
    <div class="slab"><${Button} icon="home" tip="Back to the village (Home)" side="left" onClick=${() => { set({ follow: false }); world.home(); }} /><${Button} icon="world" tip="See the whole island" side="left" onClick=${() => { set({ follow: false }); world.whole(); }} /></div>
    <div class="slab"><${Button} icon="names" tip="Names over the heads, close by (N)" side="left" aria-pressed=${names ? 'true' : 'false'} onClick=${() => { localStorage.setItem('oe-names', names ? 'off' : 'on'); set({ names: !names }); }} /><${Button} icon="hide" tip="Hide the interface (H)" side="left" onClick=${() => set({ quiet: true })} /><${Button} icon="full" tip="Full screen" side="left" onClick=${full} /></div></div>`;
}
export const Hud = () => html`<div class="hud"><div class="left"><${Almanac} /><${Alerts} /><${Mine} /></div><${Stores} /><${News} /><${Dock} /><${View} /></div>`;

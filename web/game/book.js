// The open book: the chronicle, the people, the families, the settlement and
// the discoveries. It leaves the world in sight on both sides, and the card of
// whoever is picked in it opens beside it.
import { html, Icon, Button, Face, Empty, LongList, Page, useState, useEffect, useRef, useLayoutEffect } from './ui.js';
import { useGame, useQuery, openBook, selectPerson, selectLife, living } from './store.js';
import { doing, needs, job, cap, num, count, stageOfLife, mood } from './words.js';
import { Families } from './families.js';
import { Settlement } from './settlement.js';
import { Tools } from './tools.js';

// ---- the chronicle --------------------------------------------------------------
const KINDS = [['', 'Everything', 'chronicle'], ['birth,arrival', 'Births and arrivals', 'birth'], ['grown', 'Coming of age', 'grown'], ['couple', 'Couples', 'couple'], ['death,family', 'Deaths and last of a line', 'death'], ['craft', 'Mastery, ideas and books', 'craft'], ['village', 'Milestones of the village', 'village']];
// The names in a line lead to the people.
export function Named({ text, people }) {
  let parts = [text]; for (const p of people) parts = parts.flatMap(t => { if (typeof t !== 'string') return [t]; const m = new RegExp(`(^|[^\\p{L}\\p{N}-])(${p.name.replace(/[.*+?^${}()|[\]\\/]/g, '\\$&')})(?![\\p{L}\\p{N}-])`, 'u').exec(t); if (!m) return [t]; const i = m.index + m[1].length; return [t.slice(0, i), html`<button type="button" class="whom" onClick=${() => selectLife(p)}>${p.name}</button>`, t.slice(i + p.name.length)]; });
  return html`${parts}`;
}
const Entry = ({ e, looks }) => { const two = e.kind === 'couple', faces = e.kind === 'village' || e.kind === 'family' ? [] : e.people.slice(0, two ? 2 : 1); return html`<li class=${`entry ${e.kind}${e.big ? ' big' : ''}`}>${faces.length ? html`<span class=${'faces' + (faces.length > 1 ? ' two' : '')}>${faces.map(p => html`<${Face} v=${looks[p.villager]?.name === p.name && e.kind !== 'birth' ? looks[p.villager] : { name: p.name, family: p.family, is_child: e.kind === 'birth', old: e.kind === 'death' }} gone=${e.kind === 'death'} />`)}</span>` : html`<span class="mark"><${Icon} name=${e.kind} /></span>`}<p><${Named} text=${e.text} people=${e.people} /></p></li>`; };
function Chronicle() {
  const [kind, pick] = useState(''), [list, put] = useState(null), [more, left] = useState(false), end = useRef(), box = useRef(), busy = useRef(false), decline = useGame(g => g.state.village.decline), looks = useGame(g => Object.fromEntries(g.state.villagers.map(v => [v.id, { name: v.name, job: v.job, is_child: v.is_child, old: v.old, family_id: v.family_id }])));
  const ask = async q => (await fetch(`/api/chronicle?limit=60${kind && '&kind=' + kind}${q}`)).json();
  useEffect(() => { let on = true, timer, last; put(null); box.current?.scrollTo(0, 0);
    ask('').then(d => { if (!on) return; last = d.tick; put(d.events); left(d.more); const again = async () => { if (!document.hidden) try { const n = await ask('&after=' + last); if (!on) return; if (n.tick < last) return pick(k => k); last = n.tick; if (n.events.length) put(o => [...n.events, ...o]); } catch { /* the next look */ } if (on) timer = setTimeout(again, 3000); }; timer = setTimeout(again, 3000); }).catch(() => on && put([]));
    return () => { on = false; clearTimeout(timer); }; }, [kind]);
  useEffect(() => { if (!more || !end.current) return; const see = new IntersectionObserver(async ([e]) => { if (!e.isIntersecting || busy.current) return; busy.current = true; try { const d = await ask('&before=' + list.at(-1).tick); put(o => [...o, ...d.events]); left(d.more); } finally { busy.current = false; } }, { root: box.current, rootMargin: '400px' }); see.observe(end.current); return () => see.disconnect(); }, [more, list, kind]);
  const seasons = []; for (const e of list || []) { const key = e.season ? `${cap(e.season)}, year ${e.year}` : 'The first days', s = seasons.at(-1); let here = s?.key === key ? s : null; if (!here) seasons.push(here = { key, season: e.season, days: [] }); let d = here.days.at(-1); if (d?.day !== e.day) here.days.push(d = { day: e.day, events: [] }); d.events.push(e); }
  return html`<${Page} title="Chronicle" intro="What the village will remember. Everyday work and decisions are in the activity log, under world tools." kind="split"><nav class="side" aria-label="What to read about">${KINDS.map(([k, name, icon]) => html`<button type="button" key=${k} aria-pressed=${k === kind ? 'true' : 'false'} onClick=${() => pick(k)}><${Icon} name=${icon} />${name}</button>`)}</nav>
    <div class="pagebody" ref=${box} tabindex="-1">${decline && !kind && html`<section class="hardship"><${Icon} name="warning" /><p>${decline}</p></section>`}${!list ? html`<p class="hint">Opening the chronicle.</p>` : !list.length ? html`<${Empty} icon="chronicle">Nothing of this kind has happened yet.<//>` : seasons.map(s => html`<section class="season-part" key=${s.key + s.days[0].day}><h3><${Icon} name=${s.season || 'grown'} />${s.key}</h3>${s.days.map(d => html`<div class="day" key=${d.day}><time>Day ${d.day}</time><ol>${d.events.map((e, i) => html`<${Entry} key=${e.tick + e.text + i} e=${e} looks=${looks} />`)}</ol></div>`)}</section>`)}${more && html`<p ref=${end} class="hint">Turning the page.</p>`}</div><//>`;
}

// ---- the people -------------------------------------------------------------------
const ORDER = { name: ['Name', (a, b) => a.name.localeCompare(b.name)], young: ['Youngest first', (a, b) => a.age - b.age], old: ['Oldest first', (a, b) => b.age - a.age], family: ['Family', (a, b) => (a.family_name || '~').localeCompare(b.family_name || '~') || b.age - a.age], need: ['Most in need', (a, b) => b.needs.length - a.needs.length || a.health - b.health || b.hunger - a.hunger] };
function useCols(ref, wide) { const [n, put] = useState(2); useLayoutEffect(() => { const read = () => ref.current && put(Math.max(1, Math.floor(ref.current.clientWidth / (wide * parseFloat(getComputedStyle(document.documentElement).fontSize))))); read(); const o = new ResizeObserver(read); o.observe(ref.current); return () => o.disconnect(); }, []); return n; }
function People({ care }) {
  const people = useGame(g => living(g.state).map(v => ({ id: v.id, name: v.name, family_name: v.family_name, family_id: v.family_id, job: v.job, age: v.age ?? 0, is_child: v.is_child, small: v.small, old: v.old, health: v.health, hunger: Math.round(v.hunger / 10) * 10, home: v.home, needs: needs(v), doing: doing(v), feel: mood(v)?.icon }))), chosen = useGame(g => g.selected?.type === 'person' ? g.selected.id : null);
  const [text, find] = useState(''), [who, only] = useState(care ? 'care' : 'all'), [order, sort] = useState(care ? 'need' : 'name'), box = useRef(), cols = useCols(box, 17);
  useEffect(() => { if (care) { only('care'); sort('need'); } }, [care]);
  const jobs = [...new Set(people.map(job).filter(Boolean))].sort(), word = text.trim().toLowerCase(), is = { all: () => true, child: v => v.is_child, old: v => v.old, care: v => v.needs.length, sad: v => v.feel === 'sad', happy: v => v.feel === 'happy' };
  const list = people.filter(v => (is[who] || (v => v.job === who))(v) && (!word || `${v.name} ${v.family_name || ''} ${v.job || ''}`.toLowerCase().includes(word))).sort(ORDER[order][1]);
  return html`<${Page} title="People" intro=${`${count(people.length, 'person', 'people')}, ${num(people.filter(is.child).length)} of them children and ${num(people.filter(is.old).length)} elders`} kind="column" aside=${html`<div class="filters"><label class="find"><${Icon} name="search" /><input type="search" placeholder="Name, family or trade" aria-label="Find a person" value=${text} onInput=${e => find(e.target.value)} /></label><select aria-label="Who to show" value=${who} onChange=${e => only(e.target.value)}><option value="all">Everybody</option><option value="care">In need</option><option value="child">Children</option><option value="old">Elders</option><option value="happy">Happy</option><option value="sad">Sad</option>${jobs.map(j => html`<option value=${j}>${cap(j)}s</option>`)}</select><select aria-label="Order" value=${order} onChange=${e => sort(e.target.value)}>${Object.entries(ORDER).map(([k, [name]]) => html`<option value=${k}>${name}</option>`)}</select></div>`}>
    <div ref=${box} class="fill">${list.length ? html`<${LongList} items=${list} cols=${cols} row=${4.5} label="People" render=${v => html`<div role="listitem" key=${v.id}><button type="button" class="tile" aria-pressed=${v.id === chosen ? 'true' : 'false'} onClick=${() => selectPerson(v.id, { follow: true })}><${Face} v=${v} /><span><b>${v.name}${v.family_name && html` <em>${v.family_name}</em>`}</b><small>${stageOfLife(v) === 'Grown-up' ? cap(job(v) || 'no trade') : stageOfLife(v) + (job(v) ? ', ' + job(v) : '')}, ${count(v.age, 'day')}</small>${v.needs.length ? html`<small class="need">${cap(v.needs.join(', '))}</small>` : html`<small>${cap(v.doing)}</small>`}</span></button></div>`} />` : html`<${Empty} icon="search">${who === 'care' && !word ? 'Nobody is in need. Everybody has a home, food and rest.' : 'Nobody fits this. Try another name or show everybody.'}<//>`}</div><//>`;
}

// ---- discoveries ---------------------------------------------------------------------
const STAGES = ['wooden camp', 'stone village', 'town'];
function Discoveries() {
  const { data } = useQuery('/api/discoveries', 10000), stage = useGame(g => g.state.village.stage), know = useGame(g => { const all = living(g.state); return { write: all.filter(v => v.can_write).length, all: all.length, books: g.state.buildings.flatMap(b => b.books || []).length }; }), at = STAGES.indexOf(stage?.name);
  return html`<${Page} title="Discoveries" intro=${data && `${data.found} of ${data.possible} found`} kind="pagebody">
    ${at >= 0 && html`<ol class="ladder">${STAGES.map((s, i) => html`<li class=${i < at ? 'past' : i === at ? 'here' : ''} aria-current=${i === at ? 'step' : undefined}><span class="mark"><${Icon} name=${['tree', 'stone_village', 'town'][i]} /></span><div><b>${cap(s)}</b><small>${i < at ? 'Behind them' : i === at ? 'Where the village is now' : i === at + 1 && stage.missing?.length ? 'Still needs ' + stage.missing.join(', ') : 'Later'}</small></div></li>`)}</ol>`}
    ${(know.write > 0 || know.books > 0) && html`<p class="lead">${count(know.write, 'person', 'people')} can write, and the archive holds ${count(know.books, 'book')}.</p>`}
    <ol class="finds">${[...(data?.discoveries || [])].sort((a, b) => (a.found ? 0 : 1) - (b.found ? 0 : 1) || b.day - a.day).map(d => html`<li class=${d.found ? '' : 'hidden'} key=${d.key || d.hint}><span class="mark"><${Icon} name=${d.found ? d.key : 'unknown'} /></span><div><b>${d.found ? d.name : 'Not found yet'}</b>${d.found && html`<time>${d.when}</time>`}<p>${d.found ? d.description : d.hint}</p>${d.by && html`<p class="by">Found by ${d.by}.${d.forgotten ? ' Nobody living knows it any more.' : ''}</p>`}</div></li>`)}</ol><//>`;
}

const PAGES = { chronicle: Chronicle, people: People, families: Families, settlement: Settlement, discoveries: Discoveries, tools: Tools };
export function Book() {
  const book = useGame(g => g.book), at = useRef(), P = book && PAGES[book.page];
  useEffect(() => { if (book) at.current?.focus({ preventScroll: true }); }, [book?.page]);
  return P ? html`<section class=${'paper book ' + book.page} role="dialog" aria-label=${book.page} tabindex="-1" ref=${at}><button type="button" class="shut" aria-label="Close" onClick=${() => openBook(null)}><${Icon} name="close" /></button><${P} key=${book.page} ...${book} /></section>` : null;
}

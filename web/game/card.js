// The page beside the world about what was pointed at: a person, a life that is
// over, a building, or a piece of land.
import { html, Icon, Button, Face, Crest, Meter, Pips, Tabs, Empty, useState, useEffect } from './ui.js';
import { game, set, useGame, useQuery, select, selectPerson, selectLife, openBook, claim, person, living, buildingAt } from './store.js';
import * as world from './world.js';
import { doing, why, did, needs, mood, stageOfLife, job, ageText, cap, plain, num, count, clock, dayOf, DAY, bookAbout, kindName, groundAt } from './words.js';

const ICON_OF = b => b.kind;
export const Who = ({ v, note, gone, onClick }) => html`<button type="button" class=${'who' + (gone ? ' gone' : '')} onClick=${onClick || (() => selectPerson(v.id, { follow: true }))}><${Face} v=${v} gone=${gone} /><span><b>${v.name}</b>${note && html`<small>${note}</small>`}</span></button>`;
const Close = () => html`<button type="button" class="shut" aria-label="Close" onClick=${() => select(null)}><${Icon} name="close" /></button>`;

// ---- a person ---------------------------------------------------------------
const TABS = [['today', 'Today'], ['family', 'Family'], ['self', 'Character'], ['story', 'Story']];
function PersonCard({ id }) {
  const v = useGame(g => person(id, g.state)), follow = useGame(g => g.follow), [tab, go] = useState('today'), life = useQuery(`/api/life?villager=${id}`, 8000).data, about = life?.person?.name === v?.name ? life : null;
  useEffect(() => { if (about && game.selected?.id === id) game.selected.life = about.person.id; }, [about, id]);
  if (!v) return null;
  const dead = v.action === 'grave', lacks = needs(v), feel = mood(v), work = job(v);
  return html`<article class="paper card" aria-label=${v.name}><${Close} /><header class="who-head"><${Face} v=${v} size="big" gone=${dead} /><div><h2>${v.name}</h2>${v.family_name && html`<button type="button" class="link family" onClick=${() => openBook('families', { family: v.family_id })}><${Crest} id=${v.family_id} name=${v.family_name} size="tiny" />${v.family_name}</button>`}<p>${[work && cap(work), dead ? '' : stageOfLife(v)].filter(Boolean).join(', ')}<br />${ageText(v.age)}</p></div></header>
    ${dead ? html`<p class="now">${about?.person.end ? `${cap(about.person.end)}. ${about.person.end_when || ''}` : 'At rest in the graveyard.'}</p>` : html`<p class="now">${cap(doing(v))}.${' '}<span>${why(v)}</span></p>${v.thinking && html`<p class="hint">Thinking about what to do next.</p>`}${feel && html`<p class=${'mood ' + feel.icon}><${Icon} name=${feel.icon} /><span><b>${feel.feel}</b>${feel.about && html`: ${feel.about}`}</span></p>`}${lacks.length > 0 && html`<p class="lacks"><${Icon} name="warning" />${cap(lacks.join(', '))}</p>`}`}
    <div class="row">${!dead && html`<${Button} icon="follow" aria-pressed=${follow ? 'true' : 'false'} onClick=${() => set({ follow: !follow })}>${follow ? 'Following' : 'Follow'}<//>`}<${ClaimPerson} life=${about} /></div>
    ${!dead && html`<div class="needs"><${Meter} icon="fullness" label="Fullness" value=${100 - v.hunger} low=${20} /><${Meter} icon="energy" label="Energy" value=${v.energy} low=${20} /><${Meter} icon="health" label="Health" value=${v.health} /></div>`}
    <${Tabs} tabs=${dead ? TABS.filter(t => t[0] === 'family' || t[0] === 'story') : TABS} at=${dead && tab !== 'family' ? 'story' : tab} go=${go} />
    <div class="body" role="tabpanel">${tab === 'family' ? html`<${Family} v=${v} life=${about} />` : tab === 'story' || dead ? html`<${Story} life=${about} v=${v} />` : tab === 'self' ? html`<${Self} v=${v} />` : html`<${Today} v=${v} />`}</div></article>`;
}
function ClaimPerson({ life }) {
  const mine = useGame(g => g.mine.person), p = life?.person, on = p && mine?.village === life.village && mine.id === p.id; if (!p || p.forgotten) return null;
  return html`<${Button} icon="star" kind=${on ? 'on' : ''} aria-pressed=${on ? 'true' : 'false'} tip=${on ? 'Let go of this life' : 'Keep an eye on this life: you hear what happened when you come back'} side="left" onClick=${() => claim('person', on ? null : { village: life.village, id: p.id, name: p.name, since: p.since, seen: life.tick })}>${on ? 'My person' : 'Make my person'}<//>`;
}

function Today({ v }) {
  const s = useGame(g => ({ day: g.state.day, talk: (g.state.talks || []).find(t => t.a === v.id || t.b === v.id) })), other = s.talk && person(s.talk.a === v.id ? s.talk.b : s.talk.a);
  const lately = []; for (const d of [...(v.last || [])].reverse()) { const day = dayOf(d.tick), text = did(d.action), last = lately.at(-1); if (last && last.text === text && last.reason === d.reason) { last.n++; continue; } lately.push({ tick: d.tick, day, text, reason: d.reason, n: 1 }); }
  return html`${other && html`<${Talk} v=${v} other=${other} since=${s.talk.since} />`}
    ${v.school && html`<p class="fact"><${Icon} name="school" /><span>At school${!v.can_write ? `: learning to write, ${v.school.days} of ${v.school.need} days` : v.school.learns ? `: learning ${bookAbout(v.school.learns)}` : ''}.</span></p>`}${v.home_teacher && html`<p class="fact"><${Icon} name="book" /><span>Learns to write from ${v.home_teacher}, ${v.write_days} of ${v.write_need} days.</span></p>`}${v.teaches?.length > 0 && html`<p class="fact"><${Icon} name="teacher" /><span>Teaches ${v.teaches.join(', ')}.</span></p>`}${v.care?.length > 0 && html`<p class="fact"><${Icon} name="birth" /><span>Looks after ${v.care.join(', ')}.</span></p>`}
    ${v.trying && html`<${Aim} icon="discoveries" line=${v.trying} />`}${v.own_plan && html`<${Aim} icon="wish" line=${v.own_plan} />`}
    ${v.plan?.goal && html`<h3>The plan for today</h3><p>${cap(v.plan.goal)}</p><ol class="plan">${v.plan.steps.map((p, i) => html`<li class=${i < v.plan.current ? 'done' : i === v.plan.current ? 'here' : ''} aria-current=${i === v.plan.current ? 'step' : undefined}>${cap(plain(p.action))}${p.target ? ' ' + plain(p.target) : ''}${p.why && html`<small>${p.why}</small>`}</li>`)}</ol>`}
    <h3>Lately</h3>${lately.length ? html`<ol class="lately">${lately.slice(0, 7).map(d => html`<li key=${d.tick}><time>${d.day === s.day + 1 ? clock(d.tick) : 'Day ' + d.day}</time><span>${d.text}${d.n > 1 ? `, ${d.n} times` : ''}${d.reason && html`<small>${cap(d.reason)}</small>`}</span></li>`)}</ol>` : html`<${Empty}>Nothing decided yet.<//>`}
    ${v.memories?.length > 0 && html`<h3>On their mind</h3><ul class="memories">${v.memories.slice(0, 6).map(m => html`<li><time>Day ${dayOf(m.tick)}</time>${cap(m.text)}</li>`)}</ul>`}`;
}
// An idea in hand, or a wish of their own: "Wants to become a good builder · level 1 of 2 · day 3"
function Aim({ icon, line }) { const [what, ...how] = line.split(' · '); return html`<p class="fact"><${Icon} name=${icon} /><span>${what}.${how.length > 0 && html`<small>${cap(how.join(', '))}</small>`}</span></p>`; }
// The words are fetched when somebody asks to hear them, never before: with a
// model as its brain the village would write each of them for nobody.
function Talk({ v, other, since }) {
  const [lines, put] = useState(null), key = [v.id, other.id, since].join(); useEffect(() => put(null), [key]);
  const listen = async () => { put('wait'); try { put((await (await fetch(`/api/talk?a=${v.id}&b=${other.id}`)).json()).lines || []); } catch { put([]); } };
  return html`<section class="talk"><p><${Icon} name="chat" /><span>Talking with <button type="button" class="link" onClick=${() => selectPerson(other.id)}>${other.name}</button></span>${!lines && html`<${Button} onClick=${listen}>Listen in<//>`}</p>${lines === 'wait' ? html`<p class="hint">Listening.</p>` : lines && (lines.length ? lines.map(l => html`<p class=${'said' + (l.who === v.name ? ' self' : '')}><b>${l.who}</b>${l.words}</p>`) : html`<p class="hint">They have just stopped talking.</p>`)}</section>`;
}

const ORDER = [['partner', 'Partner'], ['child', 'Children'], ['parent', 'Parents'], ['sibling', 'Brothers and sisters'], ['grandchild', 'Grandchildren'], ['child of a sibling', 'Nieces and nephews']];
function Family({ v, life }) {
  const s = useGame(g => ({ people: living(g.state).filter(p => v.home != null && p.home === v.home && p.id !== v.id).map(p => ({ id: p.id, name: p.name, job: p.job, is_child: p.is_child, old: p.old, family_id: p.family_id })), all: Object.fromEntries(g.state.villagers.map(p => [p.id, { name: p.name, job: p.job, is_child: p.is_child, old: p.old, family_id: p.family_id }])) })), kin = life?.family || [], home = useGame(g => v.home != null && g.state.buildings[v.home]);
  const known = new Set(kin.map(k => k.name)), others = s.people.filter(p => !known.has(p.name));
  return html`${ORDER.map(([as, title]) => { const list = kin.filter(k => k.as === as); return list.length > 0 && html`<h3>${title}</h3><div class="whos">${list.map(k => html`<${Who} key=${k.id} v=${(s.all[k.villager]?.name === k.name && s.all[k.villager]) || { name: k.name, family_id: life.person.family_id }} gone=${!k.alive} note=${k.alive ? '' : 'Has died'} onClick=${() => selectLife(k)} />`)}</div>`; })}
    ${!kin.length && html`<${Empty} icon="family">${life ? 'No relatives in the book of lives.' : 'Asking the book of lives.'}<//>`}
    ${home && html`<h3>Under the same roof</h3><p class="fact"><${Icon} name="house" /><button type="button" class="link" onClick=${() => { select({ type: 'building', x: home.x, y: home.y }); world.goTo(home.x + 1, home.y + 1, 13); }}>${kindName(home)}</button></p>${others.length > 0 && html`<div class="whos">${others.map(p => html`<${Who} key=${p.id} v=${p} />`)}</div>`}`}
    <${Bonds} v=${v} />`;
}
function Bonds({ v }) {
  const list = [...(v.relations || [])].sort((a, b) => b.score - a.score), ids = useGame(g => Object.fromEntries(living(g.state).map(p => [p.name, { id: p.id, name: p.name, job: p.job, is_child: p.is_child, old: p.old, family_id: p.family_id }]))), [all, more] = useState(false), part = (kind, title) => { const l = list.filter(r => r.kind === kind && ids[r.name]); return l.length > 0 && html`<h3>${title}</h3><div class="whos">${(all ? l : l.slice(0, 6)).map(r => html`<${Who} key=${r.name} v=${ids[r.name]} note=${kind === 'friend' ? (r.score >= 80 ? 'Very close' : r.score >= 55 ? 'Close' : 'Friendly') : 'At odds'} />`)}</div>${l.length > 6 && html`<button type="button" class="link" onClick=${() => more(!all)}>${all ? 'Show fewer' : `Show all ${l.length}`}</button>`}`; };
  return html`${part('friend', 'Friends')}${part('rival', 'Rivals')}`;
}
function Self({ v }) {
  const p = v.person, home = useGame(g => v.home != null && g.state.buildings[v.home]);
  return html`${(v.trait || p?.likes) && html`<p class="lead">${v.trait ? `${cap(v.trait)}. ` : ''}${p?.likes ? (v.is_child ? `Wants to be a ${p.likes}.` : `Likes the work of a ${p.likes} best.`) : ''}</p>`}
    ${p && html`<h3>Nature</h3><dl class="stats">${p.stats.map(s => html`<div><dt><${Icon} name=${s.name} />${cap(s.name)}</dt><dd><${Pips} n=${s.value} of=${10} /></dd></div>`)}</dl><h3>Skills</h3>${p.levels.length ? html`<dl class="stats">${p.levels.map(l => html`<div><dt><${Icon} name=${l.job} />${cap(l.job)}</dt><dd><${Pips} n=${l.level} of=${5} /></dd></div>`)}</dl>` : html`<${Empty}>No trade learned yet.<//>`}`}
    ${(v.knows?.length > 0 || v.can_write) && html`<h3>Knows</h3><ul class="plainlist">${v.can_write && html`<li>How to write</li>`}${(v.knows || []).map(k => html`<li>${k === 'well' ? 'How to build a well' : cap(bookAbout(k))}</li>`)}</ul>`}
    <h3>Home and belongings</h3><ul class="plainlist"><li>${home ? `Lives in a ${kindName(home).toLowerCase()}` : 'Sleeps outside, without a home'}</li><li>${v.carry ? `Carries ${count(v.carry, 'item')}` : 'Carries nothing'}</li>${v.tool && html`<li>Owns a tool</li>`}</ul>`;
}
function Story({ life }) { return !life ? html`<${Empty} icon="book">Opening the book of lives.<//>` : html`<ol class="story">${[...life.story].reverse().map(l => html`<li key=${l.tick + l.text}><time>${l.when}</time>${l.text}</li>`)}</ol>`; }

// ---- a life that is over --------------------------------------------------------
function LifeCard({ id, name }) {
  const { data, error } = useQuery(`/api/life?person=${id}`, 15000), p = data?.person, all = useGame(g => Object.fromEntries(g.state.villagers.map(v => [v.id, { name: v.name, job: v.job, is_child: v.is_child, old: v.old, family_id: v.family_id }]))), next = data?.family.filter(k => k.alive) || [], gone = data?.family.filter(k => !k.alive) || [];
  const who = k => html`<${Who} key=${k.id} v=${(all[k.villager]?.name === k.name && all[k.villager]) || { name: k.name, family_id: p.family_id }} note=${cap(k.as)} gone=${!k.alive} onClick=${() => selectLife(k)} />`;
  return html`<article class="paper card" aria-label=${name}><${Close} /><header class="who-head"><${Face} v=${{ name, old: true, family_id: p?.family_id }} size="big" gone=${p && !p.alive} /><div><h2>${name}</h2>${p?.family_name && html`<button type="button" class="link family" onClick=${() => openBook('families', { family: p.family_id })}><${Crest} id=${p.family_id} name=${p.family_name} size="tiny" />${p.family_name}</button>`}${p?.end && html`<p>${cap(p.end)}<br />${p.end_when}</p>`}</div></header>
    ${error && html`<${Empty} icon="warning">${error}<//>`}${data && !p && html`<${Empty} icon="book">The book of lives has nobody by this name any more.<//>`}<div class="row"><${ClaimPerson} life=${data} /></div><div class="body"><${Story} life=${data} />${next.length > 0 && html`<h3>${p.alive ? 'Family' : 'Who to follow next'}</h3><div class="whos">${next.map(who)}</div>`}${gone.length > 0 && html`<h3>Family who died</h3><div class="whos">${gone.map(who)}</div>`}</div></article>`;
}

// ---- a building -------------------------------------------------------------------
function BuildingCard({ x, y }) {
  const s = useGame(g => { const b = buildingAt(g.state, x, y), i = g.state.buildings.indexOf(b); return { b, site: g.state.village.sites.find(t => t.x === x && t.y === y), live: b?.kind === 'house' ? living(g.state).filter(v => v.home === i).map(v => ({ id: v.id, name: v.name, job: v.job, is_child: v.is_child, old: v.old, family_id: v.family_id, doing: cap(doing(v)) })) : [], jobs: (g.state.village.jobs || []).find(j => j.job === { fishing_hut: 'fisher', farm_plot: 'farmer', quarry_pit: 'quarrier', workshop: 'toolmaker', school: 'teacher' }[b?.kind]) }; }), { b, site, live } = s;
  if (!b) return html`<article class="paper card"><${Close} /><h2>Gone</h2><p>Nothing stands here any more.</p></article>`;
  const fam = [...new Set(live.map(v => v.family_id))];
  return html`<article class="paper card" aria-label=${kindName(b)}><${Close} /><header class="thing-head"><span class="mark"><${Icon} name=${ICON_OF(b)} /></span><div><h2>${kindName(b)}</h2><p>${b.ruin ? 'Burned down' : !b.done ? 'Being built' : b.task ? `${cap({ upgrade: 'being rebuilt', move: 'moving', demolish: 'coming down' }[b.task] || b.task)}` : b.gives}</p></div></header>
    ${b.burning && html`<p class="lacks"><${Icon} name="fire" />${b.burning === 'smoke' ? 'Smoke rises from the roof.' : 'It is on fire.'}</p>`}
    ${site && html`<${Meter} label="Progress" value=${site.progress} low=${0} text=${site.progress + '%'} /><p class="hint">${site.need ? `Still needs ${site.need}.` : 'All materials are there.'}</p>`}
    <div class="body">${b.done && b.gives && (b.task || b.ruin) && html`<p>${b.gives}</p>`}${b.why && html`<h3>Why here</h3><p>${b.why}</p>`}
    ${b.kind === 'house' && b.done && html`<h3>${live.length ? `Home to ${live.length}` : 'Nobody lives here'}</h3><div class="whos wide">${live.map(v => html`<${Who} key=${v.id} v=${v} note=${v.doing} />`)}</div>`}${fam.length === 1 && live[0]?.family_id && html`<button type="button" class="link" onClick=${() => openBook('families', { family: fam[0] })}>See the family</button>`}
    ${b.kind === 'henhouse' && html`<p class="fact"><${Icon} name="henhouse" /><span>${count(b.hens || 0, 'hen')}, ${count(b.eggs || 0, 'egg')} ready to collect.</span></p>`}${s.jobs && html`<p class="fact"><${Icon} name=${s.jobs.job} /><span>${count(s.jobs.at, s.jobs.job)} at work${s.jobs.of ? ` in the village, of ${s.jobs.of} places` : ' in the village'}.</span></p>`}
    ${b.kind === 'archive' && html`<h3>The books</h3>${b.books?.length ? html`<ul class="books">${b.books.map(k => html`<li class=${k.known ? '' : 'only'}><b>On ${bookAbout(k.subject)}</b><small>By ${k.author}, day ${k.day}${k.known ? '' : '. Only this book still knows it'}</small></li>`)}</ul>` : html`<${Empty} icon="book">No books yet.<//>`}`}</div></article>`;
}

// ---- a piece of land ----------------------------------------------------------------
function GroundCard({ x, y }) {
  const g = useGame(g => groundAt(g.state, x, y)), dead = useGame(s => g?.kind === 'graveyard' ? s.state.deaths : null), field = useGame(s => g?.kind === 'field' ? { all: s.state.field.length, ripe: s.state.field.filter(f => f.ripe).length, grow: s.state.field.filter(f => f.growing).length } : null);
  if (!g) return null;
  return html`<article class="paper card small" aria-label=${g.title}><${Close} /><header class="thing-head"><span class="mark"><${Icon} name=${g.icon} /></span><div><h2>${g.title}</h2>${g.text && html`<p>${g.text}</p>`}</div></header>
    ${field && html`<div class="body"><p>Of the village's ${num(field.all)} field squares, ${num(field.ripe)} are ripe and ${num(field.grow)} are growing.</p></div>`}${dead && html`<div class="body">${dead.length ? html`<ol class="story">${[...dead].reverse().map(d => html`<li key=${d.tick + d.name}><time>Day ${dayOf(d.tick)}</time>${d.name}, ${d.cause}${d.age != null ? `, ${ageText(d.age)}` : ''}</li>`)}</ol>` : html`<${Empty}>Nobody rests here yet.<//>`}</div>`}</article>`;
}

export function Card() {
  const s = useGame(g => g.selected); if (!s) return null;
  return s.type === 'person' ? html`<${PersonCard} key=${'p' + s.id + s.name} id=${s.id} />` : s.type === 'life' ? html`<${LifeCard} key=${'l' + s.id} id=${s.id} name=${s.name} />` : s.type === 'building' ? html`<${BuildingCard} key=${s.x + ',' + s.y} x=${s.x} y=${s.y} />` : html`<${GroundCard} key=${s.x + ',' + s.y} x=${s.x} y=${s.y} />`;
}

// OpenEmergence page script: polls /api/state and draws the world with the
// vendored PixiJS — the only renderer (GOAL.md Success 1; PLAN M1a rung-1
// ruling: the hand-written canvas look-alikes are gone).
const TILE = 16;
// The map is N x N squares and MAP_PX wide. Its size comes with the tiles, see
// takeMap; until then it is one square.
let N = 1, MAP_PX = TILE;

// Spectator toolbar and inspector.
const clock = document.getElementById('clock');
const paceEl = document.getElementById('pace'); // M6a (GOAL.md L6): the current pace
const pauseBtn = document.getElementById('pause');
const speedSel = document.getElementById('speed');
const feedEl = document.getElementById('feed');
const selEl = document.getElementById('sel');
const modelEl = document.getElementById('model');
const versionEl = document.getElementById('version');
const deathsEl = document.getElementById('deaths');
const savedEl = document.getElementById('saved');
let savedTimer;
const villageEl = document.getElementById('village-panel'); // goal-4 M3a (GOAL "How a person uses it")
const listEl = document.getElementById('villager-list'); // goal-4 M4 (GOAL "How a person uses it")
let selected = null, selectedName; // selected villager id, kept across polls
let paused = false;

const byId = id => document.getElementById(id);
const panel = byId('panel');
const more = byId('more');
const mapWrap = byId('mapwrap');
// On a phone the header is one line: what only an admin can use (Pause, speed,
// Rain, Save, Admin) sits in the menu, and two fingers zoom the map, so the
// zoom buttons go. A desktop has Pause and speed in the control row, Admin in
// the nav. Phone detection matches layoutMap's (clientWidth < 700), so the
// headless shim (no matchMedia) works too.
const controlsEl = byId('controls');
const cameraEl = byId('camera');
function placePhoneControls() {
  const phone = document.documentElement.clientWidth < 700;
  const adminBtn = byId('adminToggle'), menuEl = byId('menu');
  if ((pauseBtn.parentNode === menuEl) !== phone) {
    if (phone) menuEl.replaceChildren(pauseBtn, speedSel, byId('rain'), byId('save'), adminBtn, versionEl);
    else {
      controlsEl.insertBefore(pauseBtn, cameraEl);
      controlsEl.insertBefore(speedSel, cameraEl);
      byId('inspect').parentNode.insertBefore(adminBtn, byId('discoveriesBtn'));
      controlsEl.parentNode.appendChild(versionEl);
    }
    more.open = false;
  }
  const modelFooter = byId('model-footer');
  const footerParent = byId(phone ? 'layout' : 'chat-bar');
  if (modelFooter.parentNode !== footerParent) footerParent.appendChild(modelFooter);
  // #admin (fixed) hangs below the header via this variable. Guarded: the headless shim's documentElement
  // has no style API.
  const hdr = controlsEl.parentNode; // the header (the shim has no querySelector)
  if (hdr && hdr.offsetHeight && document.documentElement.style?.setProperty) {
    document.documentElement.style.setProperty('--header-h', hdr.offsetHeight + 'px');
  }
  // Where the map area starts: the phone Families/Discoveries panels
  // are viewport-anchored there, so opening the inspector below the
  // map cannot shrink them (families.css / discoveries.css).
  if (mapWrap && mapWrap.offsetTop && document.documentElement.style?.setProperty) {
    document.documentElement.style.setProperty('--mapwrap-top', mapWrap.offsetTop + 'px');
  }
}
placePhoneControls();
window.addEventListener('resize', placePhoneControls);
byId('menu').addEventListener('click', e => { // on a phone the open menu covers the village
  if (e.target !== speedSel && pauseBtn.parentNode === byId('menu')) more.open = false;
});
let currentTab = 'events';
const tabs = ['events','person','list'];
// goal-4 M4 (GOAL "How a person uses it"): the tab row's labels are owned by
// the page script — the headless proxy sees no static HTML — re-applied to the
// static buttons so desktop and phone share one source.
const tabRow = [['eventsTab','Feed'],['listTab','Villagers'],['personTab','Villager'],['close','×']];
for (const [id, label] of tabRow) byId(id).textContent = label;
byId('tabs').replaceChildren(...tabRow.map(([id]) => byId(id)));

// On a desktop the feed has its own box under the map, so it is no tab there.
const desktop = () => document.documentElement.clientWidth >= 700;
function inspector(open, tab = currentTab) {
  currentTab = tab;
  panel.hidden = !open;
  byId('inspect').setAttribute('aria-expanded', String(open));
  listEl.hidden = tab !== 'list';
  byId('person').hidden = tab !== 'person';
  for (const id of tabs) {
    byId(id + 'Tab').setAttribute('aria-selected', String(open && id === tab));
  }
  layoutMap();
}
byId('inspect').addEventListener('click', () => // also comes back from the admin panel
  inspector(panel.hidden || !!document.body?.classList?.contains('admin-open')));
byId('close').addEventListener('click', () => {
  inspector(false);
  // Closing the panel gives the focus back to the Inspector button
  // that opened it, whichever tab was showing.
  byId('inspect')?.focus?.({ preventScroll: true });
});
for (const tab of tabs) {
  byId(tab + 'Tab').addEventListener('click', () => inspector(true, tab));
}
window.addEventListener('pointerdown', e => {
  if (!more.contains(e.target)) more.open = false;
});
window.addEventListener('keydown', e => {
  if (e.key !== 'Escape') return;
  if (more.open) more.open = false;
  else {
    // Only a focus that would vanish with the panel goes to its button:
    // Discoveries and Families have just put it back on their own.
    const at = document.activeElement;
    const lost = !panel.hidden && (!at || at === document.body || panel.contains?.(at));
    inspector(false);
    if (lost) byId('inspect')?.focus?.({ preventScroll: true });
  }
});

function element(tag, text, className) {
  const node = document.createElement(tag);
  node.className = className;
  node.textContent = text;
  return node;
}

// The chat box under the map: births, deaths, couples, buildings and
// village-wide family news are news, every other line is a villager's.
const NEWS = /^admin:|^Fire:|fought the fire|how to build a well|wonders if|starts a trial|tries again: a|gives up on|trial worked:|'s [a-z ]+ failed: |was the last who knew|learned about  | died:|have a child|have died out|are now the biggest family|^(?:Spring of year \d+|Summer|Autumn|Winter) begins|is grown up|was \d+ days old|are a couple|proposes|finished|^(?:A|The) [a-z ]+(?: is now a | has moved| moves:| is taken down)|\brain\b|fallback:/i;
let chatKind = '';
const chatKinds = [['chatAll',''],['chatPeople','people'],['chatNews','news']];
for (const [id, kind] of chatKinds) {
  byId(id).addEventListener('click', () => {
    chatKind = kind;
    for (const [other] of chatKinds) byId(other).setAttribute('aria-pressed', String(other === id));
    lastFeed = null;
    if (state) renderFeed(state);
  });
}

// The icon of what somebody does or works as: column and row in village.png, or
// the name of a frame in actions.png.
const CHAT_ICONS = {
  chop: [4,6], woodcutter: [4,6], quarry: [5,6], quarrier: [5,6], fish: [6,6], fisher: [6,6],
  farmer: [7,6], try: [0,7], build: [0,7], builder: [0,7], propose: [0,7], toolmaker: [0,7],
  hauler: [1,7], deposit: [1,7], take: [1,7], deliver: [1,7], forager: 'gather', company: 'talk', rest: 'sleep',
};
function chatIcon(action) {
  const node = element('span', '', 'icon');
  if (!action) return node; // keeps the lines straight
  const icon = CHAT_ICONS[action] || action;
  const [x, y] = Array.isArray(icon) ? icon : [art.actions[icon] ?? art.actions.idle, 0];
  node.style.background = 'url(/art/' + (Array.isArray(icon) ? 'village.png' : art.actions.file) + ') ' + -x*16 + 'px ' + -y*16 + 'px';
  node.title = action === 'move_to' ? 'walking' : action;
  node.setAttribute('role', 'img');
  node.setAttribute('aria-label', node.title);
  return node;
}
// A name that selects its villager.
function nameButton(name) {
  const node = element('button', name, 'who');
  node.onclick = () => {
    const v = state?.villagers.find(v => v.name === name);
    if (v) select(v.id);
  };
  return node;
}

// The chat stands still while somebody reads back, holds the pointer down in it
// or walks its names with the keyboard; a button then says there is more.
let lastFeed, feedTick = 0, feedSeed, feedHeld = false;
feedEl.addEventListener('pointerdown', () => { feedHeld = true; });
for (const event of ['pointerup','pointercancel']) window.addEventListener(event, () => { feedHeld = false; });
byId('chatNew').addEventListener('click', () => {
  lastFeed = null;
  if (state) renderFeed(state);
});
function renderFeed(s) {
  const lines = s.feed || [], ticks = s.feed_ticks || [];
  // Feed strings omit dialogue. Match recent talk decisions newest first,
  // and display words only when the speaker remembers saying them.
  const talks = new Map();
  for (const v of s.villagers || []) {
    for (const d of v.last || []) {
      if (d.action !== 'talk') continue;
      const key = v.name + ': talk (' + d.reason + ')';
      const memory = v.memories?.find(m => m.tick === d.tick && m.text.startsWith('told '));
      if (!talks.has(key)) talks.set(key, []);
      talks.get(key).push(memory ? memory.text : null);
    }
  }
  const key = JSON.stringify([lines, ticks, ...talks]);
  if (key === lastFeed) return;
  const asked = lastFeed === null || s.seed !== feedSeed || s.tick < feedTick; // a button, or another world
  const reading = feedEl.scrollTop < -8 || feedHeld || feedEl.querySelector?.(':focus-visible');
  byId('chatNew').hidden = asked || !reading;
  if (!asked && reading) return;
  if (asked) feedEl.scrollTop = 0;
  lastFeed = key;
  feedTick = s.tick;
  feedSeed = s.seed;

  // Newest first. The same line again on one day only counts up.
  const names = new Set((s.villagers || []).map(v => v.name));
  const groups = new Map();
  for (let i = lines.length-1; i >= 0; i--) {
    const [, message, source] = /^(.*?)(?: \((stub|model|routine|plan|fallback(?:: timeout)?)\))?$/s.exec(lines[i]);
    const talk = /: talk\b/i.test(message) && talks.get(message)?.pop();
    const kind = NEWS.test(lines[i]) ? 'news' : 'people';
    if (!kind.startsWith(chatKind)) continue;
    let who, action, text = message;
    const plan = /^([^:]+) plans: (.*)$/s.exec(message);
    const did = /^([^:]+): (.*?)(?: \((.*)\))?$/s.exec(message);
    // A "Name: action" line splits at its colon; a line whose part
    // before the colon is more than one word (a family that died
    // out, a couple having a child) is one whole line, colon and
    // all — splitting it would drop the colon.
    if (plan) [, who, text] = plan, action = 'plans';
    else if (did && !did[1].includes(' ') && (kind === 'people' || names.has(did[1]))) {
      [, who, action] = did;
      text = talk || did[3] || action.replace(/^move_to\b/, 'walking');
    }
    const day = ticks[i] == null ? null : Math.floor(ticks[i]/144);
    const same = JSON.stringify([day, who, action, text]);
    const line = groups.get(same) || {tick: ticks[i], day, kind, who, action, text, count: 0, sources: new Set()};
    line.count++;
    if (source) line.sources.add(source);
    groups.set(same, line);
  }
  const rows = [];
  let day = null;
  const dayLine = () => { if (day !== null) rows.push(element('p', 'Day ' + (day+1), 'day')); };
  for (const g of groups.values()) {
    if (g.day !== day) dayLine();
    day = g.day;
    // a new stage is a moment
    const row = element('p', '', g.kind + (/^The .* is now a .*!$/.test(g.text) ? ' moment' : ''));
    if (g.sources.size) row.title = 'source: ' + [...g.sources].join(', ');
    if (day !== null) row.appendChild(element('time', gameTime(g.tick, day), ''));
    row.appendChild(chatIcon(g.action));
    const body = element('span', '', 'text');
    if (g.who) {
      body.appendChild(names.has(g.who) ? nameButton(g.who) : element('strong', g.who, ''));
      body.appendChild(element('span', ' ' + g.text, ''));
    } else for (const word of g.text.split(/([\p{L}\d]+)/u)) {
      body.appendChild(names.has(word) ? nameButton(word) : element('span', word, ''));
    }
    if (g.count > 1) body.appendChild(element('span', ' ×' + g.count, 'count'));
    row.appendChild(body);
    rows.push(row);
  }
  dayLine();
  feedEl.replaceChildren(...rows);
}

const compactCount = new Intl.NumberFormat('en', { notation: 'compact', maximumFractionDigits: 1 });
const modelStats = ['requests', 'failed', 'prompt_tokens', 'completion_tokens'];

function setText(node, text) {
  if (node.textContent !== text) node.textContent = text;
}

function renderModel(s) {
  const m = s.model || {};
  const stub = !m.mode || m.mode === 'stub';
  speedSel.hidden = !stub; // a real AI sets the pace itself
  const details = byId('model-details');
  if (details.hidden !== stub) {
    details.hidden = stub;
    byId('model-stub').hidden = !stub;
    requestAnimationFrame(layoutMap);
  }
  if (stub) {
    setText(byId('model-stub'), 'stub');
    details.open = false;
    return;
  }
  const sh = m.shares || {};
  const open = m.open || 0, waiting = m.waiting || 0;
  const ms = m.avg_reply_ms || 0;
  const status = open ? 'AI working' : waiting ? 'AI waiting' : ms ? 'AI idle' : 'AI awaiting replies';
  const speed = ms >= 1000 ? (ms / 1000).toFixed(1) + ' s avg' : ms ? Math.round(ms) + ' ms avg' : '';
  setText(modelEl, [status, speed, 'model ' + (sh.model || 0) + '%'].filter(Boolean).join(' · '));
  setText(byId('model-breakdown'), open + ' open · ' + waiting + ' waiting · ' +
    (sh.routine || 0) + '% routine · ' + (sh.fallback || 0) + '% fallback');
  for (const key of modelStats) {
    for (const [period, stats] of [['total', m.stats], ['today', m.today]]) {
      const value = stats?.[key] || 0;
      const cell = byId('model-' + key + '-' + period);
      setText(cell, compactCount.format(value));
      cell.title = value.toLocaleString('en');
    }
  }
}

// M5 (GOAL outcome 6): deaths stay listed in the panel — "Ana died:
// starved (Day 1 19:30)", oldest first. Blank while nobody died.
function renderDeaths(s) {
  const ds = s.deaths || [];
  deathsEl.textContent = ds.map(d => d.name + ' died: ' + d.cause + (d.age == null ? '' : ', ' + d.age + ' days old') + ' (' + gameTime(d.tick,s.day) + ')').join('\n');
}

// goal-4 M3a (GOAL "How a person uses it"): the village panel — the
// storehouse stock (`food 34 · wood 12 · stone 5 · fish 3`), the population
// with births and deaths so far, and the open construction sites with their
// progress and remaining materials. Reads the top-level `village` block
// (PLAN contract, M1a).
let lastVillage;
function renderVillage(s) {
  const v = s.village || {};
  const deaths = deathsEl.textContent;
  const key = JSON.stringify([v, deaths]);
  if (key === lastVillage) return;
  lastVillage = key;
  const item = (label, value, className = '') => {
    const node = element('span', '', className);
    node.appendChild(element('span', label + ' ', 'key'));
    node.appendChild(element('span', String(value || 0), ''));
    return node;
  };
  const row = items => {
    const node = element('div', '', '');
    items.forEach((it, i) => {
      if (i) node.appendChild(element('span', ' · ', 'dot'));
      node.appendChild(it);
    });
    return node;
  };
  const died = item('deaths', v.deaths);
  died.title = deaths;
  const people = [item('population', v.population), item('births', v.births), died];
  if (v.sleeping_outside) people.push(element('span', v.sleeping_outside + ' sleeping outside', 'warn'));
  const goods = ['food','wood','stone','fish'];
  const stock = goods.map(k => item(k, v[k], 'icon-' + k));
  // goal-7 M7 (GOAL "How a person uses it"): the tools in store sit beside
  // the stone once the village has a workshop or a tool already.
  if (v.tools || (s.buildings || []).some(b => b.kind === 'workshop')) {
    stock.splice(goods.indexOf('stone') + 1, 0, item('tools', v.tools));
  }
  if (v.capacity) stock.push(item('stored', goods.reduce((n, k) => n + v[k], 0) + '/' + v.capacity));
  if (v.food_days != null) people.push(element('span', 'food for ' + v.food_days.toFixed(1) + ' days', ''));
  const rows = [row(stock), row(people)];
  if (v.decline) rows.push(row([element('span', v.decline, 'warn decline')]));
  if (v.stage) {
    const {name, next, missing} = v.stage;
    const stage = element('button', name, 'stage');
    stage.id = 'stageBtn'; // stable, so a rebuild can restore focus to it
    stage.onclick = () => { // on a phone the list is off to the right
      whyReset();
      byId('why').textContent = next ? 'For a ' + next + ': ' + missing.join(', ') + '.' : 'The village is a ' + name + '.';
    };
    rows.unshift(row([stage]));
    if (next) rows.push(row([element('span', 'for a ' + next + ':', 'key'), ...missing.map(m => element('span', m, ''))]));
  }
  for (const site of v.sites || []) {
    const what = {upgrade: ' upgrade ', move: ' moving ', demolish: ' coming down '}[site.task] || ' site ';
    rows.push(row([element('span', (site.name || site.kind.replace('_', ' ')) + what + site.progress + '%' + (site.task ? ', ' : ' built, ') +
      (site.need ? 'needs ' + site.need : 'all materials there'), '')]));
  }
  // The strip wraps now, so its height follows the village (a site row,
  // a sleeping-outside line, a shorter missing list), unlike the old
  // fixed 32px row. Re-size the map to the space the strip leaves, or
  // the canvas keeps the size from before the strip grew and taps land
  // against a stale camera.
  // A changed village rebuilds this strip; a rebuild that destroys the
  // stage button drops its keyboard focus to the page body. Restore it.
  const keepStageFocus = document.activeElement?.id === 'stageBtn';
  const heightBefore = villageEl.offsetHeight;
  villageEl.replaceChildren(...rows);
  if (keepStageFocus) byId('stageBtn')?.focus({ preventScroll: true });
  if (villageEl.offsetHeight !== heightBefore) layoutMap();
}

// goal-4 M4 (GOAL "How a person uses it"): the villager list — every villager
// one row: name, job, current action and small hunger/energy/health bars
// (needBar's glyphs), row ids `vrow-<villagerId>`, and a row click selects
// that villager exactly like a map tap (the same select() path). Desktop: the
// rail is always visible; phone: the #tabs Villagers tab reveals it.
let lastList;
function renderVillagerList(s) {
  const key = JSON.stringify([(s.villagers || []).map(v =>
    [v.id, v.name, v.job, v.action, v.hunger, v.energy, v.health, !!v.is_child, !!v.old,
      v.last?.at(-1)?.tick, v.focus?.short]), s.village?.character, s.village?.jobs]);
  if (key === lastList) return;
  lastList = key;
  const rows = (s.villagers || []).map(v => {
    const row = element('div', '', 'villager-row');
    row.id = 'vrow-' + v.id;
    // A pressable row is focusable, so Escape from a villager's
    // panel can return the focus to it and a keyboard user can
    // open it with Enter or Space.
    row.tabIndex = 0;
    row.setAttribute('role', 'button');
    row.setAttribute('aria-label', v.name);
    row.appendChild(villagerArt.portrait(element('span', '', 'portrait'), v, 1));
    const nameEl = element('strong', v.name, '');
    // goal-4 M5 (GOAL "Families and births"): a child's row is marked —
    // the list's lifecycle surface is this marker (the mapshot census reads it).
    if (v.is_child) nameEl.appendChild(element('span', ' child', 'child-tag'));
    else if (v.old) nameEl.appendChild(element('span', ' old', 'child-tag'));
    row.appendChild(nameEl);
    row.appendChild(element('span', v.job || 'none', 'job'));
    row.appendChild(element('span', describe(v.action || 'idle',
      v.action === 'move_to' ? v.last?.at(-1)?.target : '', s, v), 'doing'));
    // goal-6 M2b (GOAL "How a person uses it"): the list shows the same focus
    // line in short — the priority alone (e.g. `hungry (82)`).
    if (v.focus?.short) row.appendChild(element('span', v.focus.short, 'focus'));
    const bars = element('span', '', 'tiny-bars');
    for (const value of [v.hunger, v.energy, v.health]) {
      bars.appendChild(element('span', needBar(value), 'bar'));
    }
    row.appendChild(bars);
    row.addEventListener('click', () => select(v.id));
    row.addEventListener('keydown', e => {
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        select(v.id);
        personView?.name.focus({ preventScroll: true });
      }
    });
    return row;
  });
  const jobs = (s.village?.jobs || []).filter(j => j.at || j.of); // sizes.go
  if (jobs.length) rows.unshift(element('div', 'At work: ' + jobs.map(j => j.job + 's ' + j.at + (j.of ? ' of ' + j.of : '')).join(', ') + '.', 'character jobs'));
  if (s.village?.character) rows.unshift(element('div', s.village.character, 'character')); // people.go
  // A rebuild destroys the focused row and the scroll position;
  // put both back on the row of the same villager.
  const keepFocusId = document.activeElement?.id?.startsWith('vrow-') ? document.activeElement.id : null;
  const keepScroll = listEl.scrollTop;
  listEl.replaceChildren(...rows);
  if (keepScroll) listEl.scrollTop = keepScroll;
  if (keepFocusId) byId(keepFocusId)?.focus?.({ preventScroll: true });
}

// M4 (GOAL.md L8): hunger/energy/health as bars — 10 cells, filled =
// value/10 (needs are 0–100, GOAL.md L24) — plus carry, current action and
// the last 10 decisions with the reason each gave.
function needBar(value) {
  const n = Math.max(0, Math.min(10, Math.round((value || 0) / 10)));
  return '█'.repeat(n) + '░'.repeat(10 - n) + ' ' + (value || 0);
}

// The server clock advances ten game minutes per tick, starting on day 0.
function gameTime(tick, day) {
  const date = Math.floor(tick/144);
  const hh = String(Math.floor(tick/6)%24).padStart(2,'0');
  return (date===day ? '' : 'Day '+(date+1)+' ') + hh + ':' + (tick%6) + '0';
}

function describe(action, target, s, v) {
  if (action === 'carry_water') return 'carrying water'; // goal-9 M4: the fire fight
  if (action === 'care') return 'looking after the children'; // sim/care.go
  if (action !== 'move_to') return action + (target ? ' '+target : '');
  if (!target) return 'walking';
  const point = /^(?:bush )?(\d+),\s*(\d+)$/.exec(target);
  if (!point) return 'walk to ' + (target==='field' ? 'the field' : target);
  const x = Number(point[1]), y = Number(point[2]);
  const here = p => p.x===x && p.y===y;
  // Gathering targets often name the walkable tile beside the bush.
  const adjacent = p => Math.abs(p.x-x)+Math.abs(p.y-y)===1;
  const place = s.field?.some(here) ? 'the field' :
    s.bushes?.some(p => here(p) || adjacent(p)) ? 'the berry bushes' :
    s.field?.some(adjacent) ? 'the field' : s.villagers.find(here)?.name;

  const dx=x-v.x, dy=y-v.y;
  const direction = Math.abs(dx)>Math.abs(dy) ? (dx<0?'west':'east') : (dy<0?'north':'south');
  if (!place) return dx || dy ? 'walk '+direction+' to ('+x+', '+y+')' : 'arrive at ('+x+', '+y+')';
  return 'walk to ' + place + (dx || dy ? ' ('+direction+')' : '');
}

// Newest occurrence sets the time and position. Never collapse across days.
function groupedHistory(items, day, format) {
  const groups = new Map();
  for (const item of items) {
    const text = format(item), date = Math.floor(item.tick/144);
    const key = date + ':' + text;
    if (!groups.has(key)) groups.set(key,{tick:item.tick,text,date,count:0});
    groups.get(key).count++;
  }
  return [...groups].map(([key, {tick,text,date,count}]) => ({
    key, text: gameTime(tick,day)+' '+text+(count>1 ? ' ×'+count+(date===day?' today':'') : ''),
  }));
}

const personSections = [
  ['family', 'Family'],
  ['home', 'Home and belongings'],
  ['character', 'Character and skills'],
  ['knowledge', 'What they know'],
  ['activity', 'Recent activity'],
  ['memories', 'Memories'],
  ['relationships', 'Relationships'],
  ['plan', 'Plan'],
];

const activities = {
  idle: 'resting', build: 'building', chop: 'cutting wood', deliver: 'delivering materials',
  deposit: 'putting supplies in the storehouse', eat: 'eating', fish: 'fishing',
  gather: 'gathering berries', give: 'sharing food', harvest: 'harvesting', plant: 'planting crops',
  plant_tree: 'planting a tree', propose: 'proposing a building', quarry: 'quarrying stone',
  sleep: 'sleeping', take: 'taking food from the storehouse', talk: 'talking',
  toolmake: 'making a tool', write: 'writing', try: 'trying something out', school: 'at school', teach: 'teaching',
};

function sentence(text) {
  return text ? text.charAt(0).toUpperCase() + text.slice(1) + (/[.!?]$/.test(text) ? '' : '.') : '';
}

function buildPerson() {
  const portrait = element('span', '', 'portrait');
  const firstName = element('span', '', '');
  const familyName = element('wa-button', '', 'family-name');
  familyName.id = 'familyNameBtn';
  familyName.tabIndex = 0;
  const name = element('h2', '', 'person-name');
  name.tabIndex = -1;
  name.appendChild(firstName);
  name.appendChild(familyName);
  const identity = element('div', '', 'person-identity');
  const bio = element('p', '', 'person-bio');
  identity.appendChild(name);
  identity.appendChild(bio);
  const title = element('div', '', 'title');
  title.appendChild(portrait);
  title.appendChild(identity);

  const warning = element('p', '', 'person-warning');
  const now = element('p', '', 'person-now');
  const reason = element('p', '', 'focus');
  const mind = element('p', '', 'person-mind');
  const ownplan = element('p', '', 'person-bio person-plan');
  const trying = element('p', '', 'person-bio person-plan');
  trying.id = 'person-trying';
  const school = element('p', '', 'person-bio');
  const facts = element('p', '', 'person-bio');
  const thinking = element('p', 'Waiting for an AI reply (thinking…)', 'person-thinking');
  const needs = element('div', '', 'person-needs');
  const atDeath = element('p', 'At death', 'person-bio');
  const meters = ['Fullness', 'Energy', 'Health'].map(label => {
    const row = element('div', '', 'person-need');
    const meter = element('meter', '', '');
    meter.id = 'person-meter-' + label.toLowerCase();
    meter.min = 0;
    meter.max = 100;
    meter.low = 30;
    meter.high = 60;
    meter.optimum = 100;
    meter.setAttribute('aria-label', label);
    const number = element('span', '', '');
    number.setAttribute('aria-hidden', 'true');
    row.appendChild(element('span', label, ''));
    row.appendChild(meter);
    row.appendChild(number);
    needs.appendChild(row);
    return { meter, number };
  });

  const sections = Object.fromEntries(personSections.map(([key, label]) => {
    const details = element('wa-details', '', 'person-details');
    details.id = 'person-' + key + '-details';
    const heading = element('h3', label, '');
    heading.slot = 'summary';
    const list = element('ul', '', 'person-entries');
    details.appendChild(heading);
    details.appendChild(list);
    return [key, { details, list }];
  }));
  const row = byId('person-row');
  selEl.replaceChildren(title, warning, now, reason, mind, trying, ownplan, school, facts, thinking, atDeath, needs, ...(row ? [row] : []),
    ...Object.values(sections).map(section => section.details));
  return { name, portrait, firstName, familyName, bio, warning, now, reason, mind, trying, ownplan, school, facts, thinking, atDeath, meters, sections };
}

function updatePersonSection(section, entries) {
  const { details, list } = section;
  details.hidden = entries.length === 0;
  const key = JSON.stringify(entries);
  if (key === section.key) return;
  section.key = key;
  const update = (row, entry) => {
    setText(row, entry.text);
    if (entry.current) row.setAttribute('aria-current', 'step');
    else row.removeAttribute?.('aria-current');
  };
  if (window.OEList) {
    window.OEList.sync(list, entries, {
      key: (entry, i) => entry.key ?? i,
      build: () => element('li', '', ''),
      update,
      scrollEl: byId('person'),
    });
  } else {
    // The mapshot harness draws the same panel without browser components.
    list.replaceChildren(...entries.map(entry => {
      const row = element('li', '', '');
      update(row, entry);
      return row;
    }));
  }
}

let personView, personID;
function renderSel(s) {
  window.lifePanel?.(s); // person.js: the life story
  const v = (s.villagers || []).find(x => x.id === selected);
  if (!v) {
    personView = undefined;
    const row = byId('person-row');
    if (row?.parentNode === selEl) byId('person').insertBefore(row, byId('life'));
    selEl.textContent = '';
    if (following) follow(false);
    byId('follow').hidden = true;
    return;
  }

  const panel = byId('person');
  const samePerson = personView && personID === v.id;
  const keepScroll = samePerson ? panel.scrollTop : 0;
  if (!samePerson) {
    personView = buildPerson();
    personID = v.id;
  }
  const view = personView;
  const dead = v.action === 'grave' || v.focus?.short === 'gone';
  const death = dead ? (s.deaths || []).findLast(d => d.name === v.name) : null;
  const age = v.age ?? death?.age;
  const ageGroup = v.small ? 'Small child' : v.is_child ? 'Child' : v.old ? 'Old' : dead ? '' : 'Grown-up';
  const job = v.job && v.job !== 'none' ? v.job : 'No job';
  villagerArt.portrait(view.portrait, v, 2);
  setText(view.firstName, v.name + (v.family_name ? ' ' : ''));
  view.familyName.hidden = !v.family_name;
  setText(view.familyName, v.family_name || '');
  view.familyName.title = 'Show the ' + v.family_name + ' family';
  view.familyName.onclick = () => window.openFamilies?.(v.family_id, 'familyNameBtn');
  setText(view.bio, [ageGroup, age == null ? '' : age + (age === 1 ? ' day' : ' days'), job].filter(Boolean).join(' · '));

  // The simulation reports needs and a priority, plus the actual action.
  // Show both when they differ, for example when a hungry villager is still walking.
  const concerns = [];
  if (!dead) {
    if (v.hunger >= 70) concerns.push('Hungry');
    if (v.energy < 20) concerns.push('Very tired');
    if (v.health < 30) concerns.push('Low health');
    if (v.home == null) concerns.push('No home');
  }
  view.warning.hidden = concerns.length === 0;
  setText(view.warning, concerns.length ? 'Needs attention · ' + concerns.join(' · ') : '');

  const latest = v.last?.at(-1);
  const action = v.action || 'idle';
  const activity = action === 'idle' && v.focus?.short === 'playing' ? 'playing' :
    (activities[action] || describe(action,
    action === 'move_to' && latest?.action === action ? latest.target : '', s, v)
    .replace(/^walk\b/, 'walking').replace(/^arrive\b/, 'arriving').replaceAll('_', ' '));
  const priority = v.focus?.full || '';
  const detail = priority.slice(priority.indexOf(':') + 1).trim();
  const actionLine = v.name + ' is ' + activity;
  const deathLine = death ? 'Died on day ' + (Math.floor(death.tick / 144) + 1) + ' (' + death.cause + ')' :
    detail || 'Died';
  setText(view.now, sentence(dead ? deathLine : actionLine));
  view.thinking.hidden = dead || !v.thinking;

  const why = latest?.action === action && latest.reason?.trim();
  const context = priority.startsWith('hungry') ? 'They need food' :
    priority.startsWith('sleeping') ? (v.energy < 20 ? 'They are low on energy' : 'It is time to rest') :
    priority.startsWith('playing') ? 'Play comes first for children' :
    v.focus?.short === 'school' ? 'Children learn in the morning' :
    action === 'teach' ? 'The children learn in the morning' :
    detail ? 'Their priority is ' + (detail.startsWith('fed,') || detail.startsWith('store under')
      ? (v.focus?.short || 'work') + ' (' + detail + ')' : detail) : '';
  view.reason.hidden = dead || (!context && !why);
  setText(view.reason, sentence(why || context));
  // What is on the person's mind (day talk / reactions): the mood and
  // what happened, as the server words it — "Sad · its friend Per
  // died yesterday". Shown even when it is the person's only line.
  view.mind.hidden = dead || !v.mind;
  setText(view.mind, v.mind || '');
  // The plan of their own (own_plans), near the top of the panel.
  view.ownplan.hidden = dead || !v.own_plan;
  setText(view.ownplan, v.own_plan || '');
  view.trying.hidden = dead || !v.trying; // an idea or a trial (sim/inventions.go)
  setText(view.trying, v.trying || '');
  // school: how far a child is, or whom the teacher teaches, without opening a section
  const lesson = [
    v.school ? 'At school' + (!v.can_write ? ' · ' + v.school.days + ' of ' + v.school.need + ' days, learns to write' :
      v.school.learns ? ' · learns ' + (BOOK_SUBJECTS[v.school.learns] || v.school.learns) : '') : '',
    v.home_teacher ? 'Learns to write from ' + v.home_teacher + ' · ' + v.write_days + ' of ' + v.write_need + ' days' : '',
    v.teaches?.length ? 'Teaches · ' + v.teaches.join(', ') : '',
  ].filter(Boolean).join(' · ');
  view.school.hidden = dead || !lesson;
  setText(view.school, lesson);
  view.atDeath.hidden = !dead;
  [100 - v.hunger, v.energy, v.health].forEach((value, i) => {
    const { meter, number } = view.meters[i];
    meter.value = value;
    setText(number, String(value));
  });

  const rows = (...texts) => texts.filter(Boolean).map(text => ({text}));
  const home = v.home == null ? 'Has no home and sleeps outside' :
    'Home · ' + ((s.buildings || [])[v.home]?.kind || ('#' + v.home));
  // The job and the home stand in the header, not only inside the closed
  // Home section: a watcher who has not opened a section still sees them.
  setText(view.facts, 'Job · ' + job + ' · ' + home);
  const updates = {
    family: rows(...(v.family || []), v.care?.length ? 'Looks after · ' + v.care.join(', ') : ''),
    home: rows(dead && v.home == null ? 'Had no home' : home, 'Food carried · ' + v.carry, v.tool ? 'Has a tool' : ''),
    character: rows(v.trait, ...(v.person ? [(v.is_child ? 'Wants to be · ' : 'Likes best · ') + v.person.likes,
      ...v.person.stats.map(stat => stat.name + ' · ' + stat.value),
      'Levels · ' + (v.person.levels.map(l => l.job + ' ' + l.level).join(', ') || 'none yet') +
      (v.person.levels.length ? ' (of 5)' : '')] : [])),
    knowledge: rows(...(v.knows || []).map(k => k === 'well' ? 'Knows · how to build a well' : 'Knows · ' + (BOOK_SUBJECTS[k] || k)), v.can_write ? 'Can write' : ''),
    activity: [
      ...(priority && !dead ? [{ key: 'priority', text: priority }] : []),
      ...groupedHistory((v.last || []).slice(-10).reverse(), s.day, d =>
        describe(d.action, d.action === 'move_to' ? d.target : '', s, v) + (d.reason ? ' · ' + d.reason : '')),
    ],
    memories: groupedHistory(v.memories || [], s.day, m => m.text),
    relationships: rows(...(v.relations || []).map(r => r.kind + ' ' + r.name + ' ' + (r.score >= 0 ? '+' : '') + r.score)),
    plan: v.plan?.goal ? [
      { key: 'goal', text: v.plan.goal },
      ...(v.plan.steps || []).map((step, i) => ({
        key: i, text: (i === v.plan.current ? 'Current step · ' : '') +
          (i + 1) + '. ' + describe(step.action, step.target, s, v) + (step.why ? ' — ' + step.why : ''),
        current: i === v.plan.current,
      })),
    ] : [],
  };
  const focused = document.activeElement;
  for (const [key, entries] of Object.entries(updates)) updatePersonSection(view.sections[key], entries);
  if ((focused === view.familyName && focused.hidden) ||
      Object.values(view.sections).some(({details}) => details === focused && details.hidden)) {
    view.name.focus({ preventScroll: true });
  }
  if (panel.scrollTop !== keepScroll) panel.scrollTop = keepScroll;
}

pauseBtn.addEventListener('click', () => {
  fetch(paused ? '/api/play' : '/api/pause', { method: 'POST' }).then(() => {
    paused = !paused;
    pauseBtn.className = paused ? 'play' : '';
    pauseBtn.textContent = paused ? 'Play' : 'Pause';
  }).catch(() => { /* server not up yet */ });
});
speedSel.addEventListener('change', () => {
  fetch('/api/speed', { method: 'POST', body: 'speed=' + speedSel.value })
    .catch(() => { /* server not up yet */ });
});
// M5a (GOAL.md L7/L9): the Rain button is the god action — it makes it rain
// for one game day, drawn on the map below while s.rain.
document.getElementById('rain').addEventListener('click', () => {
  fetch('/api/rain', { method: 'POST' }).then(() => { more.open = false; })
    .catch(() => { /* server not up yet */ });
});
// M5b (GOAL.md L10): the Save button writes the world to a file and shows
// the file's path in the panel.
document.getElementById('save').addEventListener('click', () => {
  fetch('/api/save', { method: 'POST' }).then(r => r.json()).then(d => {
    savedEl.textContent = 'saved: ' + (d.path || '');
    clearTimeout(savedTimer); // on a phone the note covers the season
    if (matchMedia('(max-width:699px)').matches) savedTimer = setTimeout(() => { savedEl.textContent = ''; }, 10000);
  }).catch(() => { /* server not up yet */ });
});

const RAIN_COLOR = '#85c1e9', RAIN_DROPS = 3/128; // a square
const views = new Map();
let overlay;
let state, mapG, groundG, villagersL, rainG, night, fireL, fieldL, buildL, pathL;
let landscape, harvest, buildingsKey, pathsKey;
const ripples = [];
// The viewport is in CSS pixels. The camera focus stays in world pixels
// across drawer changes and resizes, even when an axis is temporarily clamped.
let zoom = document.documentElement.clientWidth < 700 ? 1 : 2;
let mapScale = zoom, width, height, centerX = MAP_PX / 2, centerY = centerX;

function positionCamera() {
  const extent = MAP_PX * mapScale;
  function offset(size, center) {
    if (size >= extent) return Math.round((size - extent) / 2);
    return Math.round(Math.max(size - extent, Math.min(0, size/2 - center*mapScale)));
  }
  app.stage.x = offset(width, centerX);
  app.stage.y = offset(height, centerY);
}

function layoutMap() {
  if (!app.renderer) return;
  if (mapWrap.offsetTop && document.documentElement.style?.setProperty) {
    document.documentElement.style.setProperty('--mapwrap-top', mapWrap.offsetTop + 'px');
  }
  width = mapWrap.clientWidth;
  height = mapWrap.clientHeight;
  if (!width || !height) return;
  app.renderer.resize(width, height);
  mapScale = zoom || Math.min(width, height) / MAP_PX;
  app.stage.scale.set(mapScale);
  positionCamera();
  // Refresh Pixi's hit-test transforms before the next pointer event.
  app.render();

  byId('fit').setAttribute('aria-pressed', String(!zoom));
}

// takeMap gives a new state its tiles. They never change while a world lives,
// so the server leaves them out for a page that names the map it has. False: a
// late answer about a map that is gone.
let mapId = '', tiles, soil, stony;
function takeMap(s) {
  const id = s.map || '';
  if (!s.tiles) {
    [s.tiles, s.soil, s.stony] = [tiles, soil, stony];
    return id === mapId;
  }
  [tiles, soil, stony] = [s.tiles, s.soil, s.stony];
  mapId = id;
  const size = Math.sqrt(tiles.length);
  if (size !== N) {
    N = size;
    MAP_PX = N*TILE;
    centerX = centerY = MAP_PX/2;
    coverMap();
    layoutMap();
  }
  return true;
}
// The night and the ground to tap on cover the whole map.
function coverMap() {
  if (!groundG) return; // the page is still loading
  night.clear();
  night.rect(0,0,MAP_PX,MAP_PX).fill(0x101947);
  // Empty-ground tap target (GOAL.md L8): a full-map hit area under the
  // villager sprites whose pointertap clears the selection. The fill is
  // invisible (alpha 0) — PixiJS hit-testing is geometric.
  groundG.clear();
  groundG.beginFill('#222222', 0);
  groundG.rect(0,0,MAP_PX,MAP_PX);
  groundG.endFill();
}
window.addEventListener('resize', () => {
  if (currentTab === 'events' && desktop()) inspector(!panel.hidden, 'list');
  else layoutMap();
});
// The bar on top of the chat box sets its height on a desktop. The style sheet
// keeps the height within its limits (#layout), these are only read aloud.
const chatSize = byId('chatSize'), chatBox = byId('events');
for (const event of ['wa-show', 'wa-hide', 'wa-after-show', 'wa-after-hide']) {
  byId('model-details').addEventListener(event, () => requestAnimationFrame(() => {
    sizeChat();
    layoutMap();
  }));
}
function sizeChat(px) {
  if (px) document.documentElement.style?.setProperty('--chat-h', px + 'px');
  chatSize.setAttribute('aria-valuemin', 96);
  chatSize.setAttribute('aria-valuemax', Math.max(96, window.innerHeight-256));
  chatSize.setAttribute('aria-valuenow', chatBox.offsetHeight);
}
function dragChat(px) {
  sizeChat(Math.max(1, px));
  layoutMap();
}
function keepChat() {
  try { localStorage.setItem('oe-chat-height', chatBox.offsetHeight); } catch { /* private window */ }
}
let stored = 0;
try { stored = Number(localStorage.getItem('oe-chat-height')) || 0; } catch { /* private window */ }
sizeChat(stored);
window.addEventListener('resize', () => sizeChat());
let chatDrag = null; // from the pointer to the bottom of the box
chatSize.addEventListener('pointerdown', e => {
  if (e.button !== 0) return;
  chatSize.setPointerCapture(e.pointerId);
  chatDrag = e.clientY + chatBox.offsetHeight;
});
chatSize.addEventListener('pointermove', e => { if (chatDrag !== null) dragChat(chatDrag - e.clientY); });
chatSize.addEventListener('lostpointercapture', () => {
  chatDrag = null;
  keepChat();
});
chatSize.addEventListener('keydown', e => {
  const now = chatBox.offsetHeight;
  const px = {ArrowUp: now+16, ArrowDown: now-16, PageUp: now+80, PageDown: now-80, Home: 1, End: window.innerHeight}[e.key];
  if (!px) return;
  e.preventDefault();
  dragChat(px);
  keepChat();
});

let drag, following = false;
function follow(enabled) {
  following = enabled;
  if (window.__oe3d) window.__oe3d.followId = enabled ? selected : null;
  byId('follow').textContent = enabled ? 'Stop following' : 'Follow';
  byId('follow').setAttribute('aria-pressed', String(enabled));
}
byId('follow').addEventListener('click', () => follow(!following));
function cameraControls(canvas) {
  function change(z, x = width/2, y = height/2) {
    z = Math.max(0, Math.min(4, z));
    follow(false);
    if (zoom === z) return;
    const focus = (pos, size, offset) => (pos-offset)/mapScale + (size/2-pos)/z;
    centerX = z ? focus(x,width,app.stage.x) : MAP_PX/2;
    centerY = z ? focus(y,height,app.stage.y) : MAP_PX/2;
    zoom = z;
    layoutMap();
  }
  const next = inward => inward ? Math.floor(mapScale)+1 : Math.ceil(mapScale)-1;
  byId('zoomIn').addEventListener('click', () => change(next(true)));
  byId('zoomOut').addEventListener('click', () => change(zoom && next(false)));
  byId('fit').addEventListener('click', () => change(0));
  canvas.addEventListener('wheel', e => {
    if (!e.deltaY || e.ctrlKey || e.metaKey) return;
    e.preventDefault();
    if (zoom || e.deltaY < 0) change(next(e.deltaY < 0), e.offsetX, e.offsetY);
  }, {passive:false});
  // Two fingers zoom, in the same whole steps as the buttons, around the point
  // between them; pinched small, the whole map shows.
  const fingers = new Map();
  let pinch;
  const spread = () => {
    const [a, b] = [...fingers.values()], box = canvas.getBoundingClientRect();
    return { far: Math.hypot(a.x-b.x, a.y-b.y), x: (a.x+b.x)/2 - box.left, y: (a.y+b.y)/2 - box.top };
  };
  canvas.addEventListener('pointerdown', e => {
    if (e.pointerType !== 'touch') return;
    if (e.isPrimary) fingers.clear();
    fingers.set(e.pointerId, { x:e.clientX, y:e.clientY });
    if (fingers.size !== 2) return;
    canvas.setPointerCapture(e.pointerId);
    pinch = { far: spread().far || 1, scale: mapScale };
    drag = { moved: true }; // no panning, and lifting a finger selects nobody
  });
  window.addEventListener('pointermove', e => {
    if (!fingers.has(e.pointerId)) return;
    fingers.set(e.pointerId, { x:e.clientX, y:e.clientY });
    if (!pinch || fingers.size !== 2) return;
    const { far, x, y } = spread(), want = pinch.scale * far / pinch.far;
    const step = Math.max(1, Math.round(want)), whole = Math.min(width, height) / MAP_PX;
    change(want < 0.7 || step <= whole ? 0 : step, x, y);
  });
  for (const event of ['pointerup','pointercancel']) {
    window.addEventListener(event, e => {
      if (!fingers.delete(e.pointerId)) return;
      if (pinch && !fingers.size) pinch = drag = null;
    });
  }
  canvas.addEventListener('pointerdown', e => {
    if (e.button !== 0 || !e.isPrimary) return;
    canvas.setPointerCapture(e.pointerId);
    drag = { id:e.pointerId, x:e.clientX, y:e.clientY,
      cx:(width/2-app.stage.x)/mapScale, cy:(height/2-app.stage.y)/mapScale };
  });
  window.addEventListener('pointermove', e => {
    if (!drag || drag.id !== e.pointerId || !zoom) return;
    const dx = drag.x - e.clientX, dy = drag.y - e.clientY;
    if (Math.hypot(dx,dy) > 4) drag.moved = true;
    if (!drag.moved) return;
    if (following) follow(false);
    if (width < MAP_PX*mapScale) centerX = drag.cx + dx/mapScale;
    if (height < MAP_PX*mapScale) centerY = drag.cy + dy/mapScale;
    positionCamera();
  });
  for (const event of ['pointerup','pointercancel']) {
    window.addEventListener(event, e => { if (drag?.id === e.pointerId) drag = null; });
  }
}

async function loadArt() {
  await Promise.all(Object.values(art).map(async sheet => {
    const {source} = await PIXI.Assets.load('/art/' + sheet.file);
    source.scaleMode = 'nearest';
    const [w,h] = sheet.size;
    sheet.frames = Array.from({length: sheet.columns * source.height / h}, (_,i) =>
      new PIXI.Texture({ source, frame: new PIXI.Rectangle(i % sheet.columns * w,
        Math.floor(i / sheet.columns) * h, w, h) }));
  }));
}

let look = ''; // the season whose colours the map has
function place(layer, sheet, index, x, y, label) {
  const sprite = new PIXI.Sprite((sheet[look] || sheet.frames)[index]);
  sprite.label = label;
  if (label === 'tree') scenery.dress(sprite, look, 'tree' + index);
  if (label === 'fence') scenery.dress(sprite, look, label);
  sprite.anchor.set(sheet.anchor[0] / sheet.size[0], sheet.anchor[1] / sheet.size[1]);
  sprite.x = x;
  sprite.y = y;
  if (layer === villagersL) sprite.zIndex = y;
  layer.addChild(sprite);
  return sprite;
}

const cell = (x,y) => x < 0 || y < 0 || x >= N || y >= N ? -1 : y*N+x;
const at = p => cell(p.x,p.y);
const px = i => (i%N)*TILE + TILE/2;
const foot = i => (Math.floor(i/N)+1)*TILE;

// The snapshot omits fordAt. Match the ends of narrow stretches of
// water separated by a grass strip, in either river orientation.
function crossings(tiles) {
  const bridges = new Map();
  for (const vertical of [true,false]) {
    const index = (x,y) => vertical ? cell(x,y) : cell(y,x);
    const water = (x,y) => tiles[index(x,y)]===2;
    function band(x,y) {
      if (!water(x,y) || water(x-1,y)) return 0;
      if (!water(x+1,y)) return 1;
      return water(x+2,y) ? 0 : 2;
    }
    function continues(x,y,d,w) {
      for (let k=1; k<=3; k++) {
        const shift = [0,-1,1].find(dx => Math.abs(dx)<w && band(x+dx,y+k*d)===w);
        if (shift===undefined) return false;
        x += shift;
      }
      return true;
    }
    for (let y=4; y<N-4; y++) for (let x=0; x<N; x++) {
      const w = band(x,y-1);
      if (!w || water(x,y) || (w===2 && water(x+1,y))) continue;
      if (!continues(x,y-1,-1,w)) continue;
      const shift = [0,-1,1,-2,2].find(dx => Math.abs(dx)<=2*(w-1) &&
        band(x+dx,y+1)===w && continues(x+dx,y+1,1,w));
      if (shift===undefined) continue;
      const start = x + Math.trunc(shift/2);
      for (let j=start; j<start+w; j++) {
        const i = index(j,y);
        if (tiles[i]===0) bridges.set(i, vertical ? art.meadow.across : art.meadow.along);
      }
    }
  }
  return bridges;
}

function bridgesOf(s) {
  const bridges = crossings(s.tiles);
  // Built bridges (bridges.go): the real ones over the water, a straight
  // line of squares, across when they run east-west, along when north-south.
  for (const line of s.bridges || []) {
    if (!line.length) continue;
    const frame = line.length > 1 && line[0] % N !== line[1] % N ? art.meadow.across : art.meadow.along;
    for (const i of line) bridges.set(i, frame);
  }
  return bridges;
}

function variation(i) {
  const mixed = Math.imul(i+1, 0x9e3779b1);
  return Math.imul(mixed ^ (mixed >>> 16), 0x85ebca6b) >>> 0;
}

function terrain(s) {
  ripples.length = 0;
  const {meadow,grove,edges,details} = art;
  const bridges = bridgesOf(s);
  const bushes = new Set(s.bushes?.map(at));
  const saplings = new Set(s.saplings || []); // goal-8 M7: the sapling stands where the tree will
  // land.go: good soil is dark earth, stony ground grey with pebbles.
  const soil = new Set(s.soil), stony = new Set(s.stony);
  s.tiles.forEach((t,i) => {
    // Stable visual variation, independent of the world's RNG.
    const n = variation(i);
    const g = meadow.grass;
    const ground = place(mapG,meadow,g[n%100 < 6 ? 9+n%2 : n%9],px(i),foot(i),['grass','forest','river'][t]);
    const inside = set => [i-1,i+1,i-N,i+N].every(j => set.has(j)); // the edge is paler
    if (soil.has(i)) ground.tint = inside(soil) ? 0xd2a87c : 0xe6cba8;
    else if (stony.has(i)) {
      ground.tint = inside(stony) ? 0xccc8d2 : 0xe2e0e6;
      if (n%3===0) place(mapG,details,details.gravel,px(i),foot(i),'pebbles');
    }
    if (t===1) {
      const x = i%N, y = Math.floor(i/N);
      if (saplings.has(i)) {
        const sp = art.sprite('sapling');
        sp.label = 'sapling';
        sp.anchor.set(.5, 1);
        sp.x = px(i) + n%5-2;
        sp.y = foot(i);
        sp.zIndex = foot(i);
        villagersL.addChild(sp);
      } else {
        const tree = place(villagersL,grove,grove.trees[n%grove.trees.length],px(i)+n%5-2,foot(i),'tree');
        // Keep the berry patch visible through the front row of canopies.
        const nearBush = row => [-1,0,1].some(dx => bushes.has(cell(x+dx,row)));
        if (nearBush(y-1)) tree.scale.set(.58,.47);
        else if (nearBush(y-2)) tree.scale.set(.86,.78);
      }
    }
  });
  // Shift the transition grid by half a cell. All four neighbouring
  // centres contribute to a single rounded corner, including diagonals.
  for (let y=0;y<=N;y++) for (let x=0;x<=N;x++) {
    const corners = [cell(x-1,y-1),cell(x,y-1),cell(x-1,y),cell(x,y)];
    const mask = test => corners.reduce((m,i,k) => test(i) ? m | (1<<k) : m,0);
    const water = mask(i => s.tiles[i]===2 || bridges.has(i));
    if (water) place(mapG,edges,edges.water+water,x*TILE,y*TILE,'bank');
  }
  s.tiles.forEach((t,i) => {
    const n = variation(i);
    if (t===2 && n%3===0) {
      ripples.push(place(mapG,details,details.waves[0],px(i),foot(i),'ripple'));
    }
    if (!t && s.tiles[i+1]===2 && n%3===0)
      place(mapG,details,details.reeds,px(i)+5,foot(i),'reeds');
  });
  const crops = new Set(s.field?.map(at));
  for (const i of crops) {
    if (!crops.has(i-N) && (!crops.has(i-1) || !crops.has(i+1)))
      place(mapG,details,details.fence,px(i),foot(i)-TILE,'fence');
  }
  const yard = s.graveyard;
  if (yard) {
    for (let y = yard.y; y < yard.y + yard.h; y++) {
      for (let x = yard.x; x < yard.x + yard.w; x++) {
        const i = y * N + x;
        if (y === yard.y)
          place(mapG,details,details.fence,px(i),foot(i)-TILE,'fence');
        if (x === yard.x || x === yard.x + yard.w - 1 || y === yard.y + yard.h - 1)
          place(mapG,details,details.posts,px(i),foot(i),'posts');
      }
    }
  }
  for (const [i,frame] of bridges) {
    place(mapG,meadow,frame,px(i),foot(i),'bridge');
    place(mapG,details,details.posts,px(i),foot(i),'posts');
  }
}

// layout.go: a doorstep at every door, and the squares worn to a path in
// the art of the roads. Like there every square paints a quarter of four tiles.
function paths(s) {
  const doors = (s.buildings || []).flatMap(b => b.doors || []);
  const key = JSON.stringify([s.paths, s.stone_paths, doors]);
  if (key === pathsKey) return;
  pathsKey = key;
  pathL.removeChildren().forEach(o => o.destroy());
  const drawCorners = (tiles, base, label) => {
    const corners = new Map();
    for (const i of tiles || []) {
      for (const [dx,dy,bit] of [[0,0,8],[1,0,4],[0,1,2],[1,1,1]]) {
        const at = [i%N+dx, Math.floor(i/N)+dy].join();
        corners.set(at, corners.get(at) | bit);
      }
    }
    for (const [at,mask] of corners) {
      const [x,y] = at.split(',');
      place(pathL,art.edges,base+mask,x*TILE,y*TILE,label);
    }
  };
  drawCorners(s.paths, art.edges.path, 'path');
  // Stone paths: the same corner quarters as a worn path, in grey stone,
  // drawn over it, so the whole width of the street is stone, joined
  // square to square with the same soft edges and corners.
  drawCorners(s.stone_paths, art.edges.stone, 'stone');
  for (const i of doors) place(pathL,art.details,art.details.gravel,px(i),foot(i),'door');
}

// The house v sleeps in, if it lies in its own bed: the game sends people home to
// within two squares of the door. Who sleeps anywhere else stays on the map.
function bedOf(v, s) {
  const b = v.action === 'sleep' && v.home != null && s.buildings?.[v.home];
  if (!b || !b.done || b.kind !== 'house') return null;
  const door = b.doors?.length ? Math.floor(b.doors[0]/N) : b.y;
  return Math.abs(v.x-b.x) + Math.abs(v.y-door) <= 2 ? b : null;
}
const spot = b => b.x + ',' + b.y;
const houses = new Map(); // spot -> its sprite, and its Zzz once somebody slept there
// goal-9 M2: the fire over each burning building, its texture swapped every
// 180 ms in frame(); rebuilt by buildings(s), so it empties with the state.
let fireSprites = [];
const fireTex = label => ({
  smoke: ['smoke_0', 'smoke_1'].map(n => art.sprite(n).texture),
  flames: ['flame_0', 'flame_1', 'flame_2'].map(n => art.sprite(n).texture),
}[label]);
// A house with sleepers is dark and says how many; gold when the selected one is inside.
function darkHouses(s) {
  const inside = new Map();
  for (const v of s.villagers) {
    const b = bedOf(v, s);
    if (b) inside.set(spot(b), [...inside.get(spot(b)) || [], v.id]);
  }
  for (const [key, house] of houses) {
    const ids = inside.get(key) || [];
    house.sprite.tint = ids.length ? 0x66709c : 0xffffff;
    house.count = ids.length;
    if (!ids.length && !house.zzz) continue;
    if (!house.zzz) {
      house.zzz = new PIXI.Text({text: '', style: {fontFamily: 'sans-serif', fontWeight: 'bold', fontSize: 13, lineHeight: 14,
        align: 'center', fill: '#ffffff', stroke: {color: '#162431', width: 3}}});
      house.zzz.anchor.set(.5, .5);
      house.zzz.x = house.sprite.x;
      house.zzz.y = house.sprite.y - TILE;
      overlay.addChildAt(house.zzz, 0); // under every name and picture
    }
    house.zzz.visible = ids.length > 0;
    house.zzz.tint = ids.includes(selected) ? 0xffe468 : 0xd6e6ff;
  }
}
// The sleepers of the tapped house, under its line and up to date while that stands.
let asleep = null;
function listAsleep(s) {
  const names = s.villagers.filter(v => { const b = bedOf(v, s); return b && spot(b) === asleep.spot; }).map(v => v.name);
  if (asleep.names === names.join()) return;
  asleep.names = names.join();
  asleep.node.replaceChildren(...names.length ? [element('span', 'Asleep inside:', ''), ...names.map(nameButton)] : []);
}

// writing: a tap on an archive goes on to list its books — what each is
// about, who wrote it and on which day, and whether anybody living still
// knows it. A subject only the books still know stands out.
const BOOK_SUBJECTS = {farmer: 'farming', forager: 'foraging', fisher: 'fishing', woodcutter: 'woodcutting', quarrier: 'quarrying', builder: 'building', hauler: 'hauling', toolmaker: 'toolmaking', well: 'building a well',
  rotation: 'crop rotation', traps: 'fish traps', drying: 'drying racks', pits: 'grain pits', orchard: 'fruit trees', ovens: 'better ovens'};
function listBooks(b) {
  const books = b.books || [];
  const node = element('span', '', 'books');
  if (!books.length) {
    node.appendChild(element('span', 'No books yet.', 'book'));
    byId('why').appendChild(node);
    return;
  }
  books.forEach((bk, i) => {
    if (i) node.appendChild(document.createElement('br'));
    const about = BOOK_SUBJECTS[bk.subject] || bk.subject;
    const line = 'A book about ' + about + ', written by ' + bk.author + ' on day ' + bk.day +
      (bk.known ? ', still known.' : ', only the books know it.');
    node.appendChild(element('span', line, bk.known ? 'book' : 'book only-book'));
  });
  byId('why').appendChild(node);
}

// The tap line sits at the bottom of the map by default, but a building
// near the bottom (the archive on a phone at fit zoom) would be hidden
// behind it, its name label cut through. Move the line above the tapped
// building — its label sits above the sprite — or below it when there
// is no room above; reset it whenever the line is cleared.
function whyReset() {
  const why = byId('why');
  why.style.top = ''; why.style.bottom = ''; why.style.maxHeight = ''; why.style.overflowY = '';
}
function keepWhyClear(sprite) {
  const why = byId('why');
  if (!why.textContent || !app?.canvas || typeof sprite.getBounds !== 'function') return;
  const wrap = byId('mapwrap');
  const wr = wrap.getBoundingClientRect();
  const cr = app.canvas.getBoundingClientRect();
  const b = sprite.getBounds();
  const sLeft = cr.left + b.x, sRight = sLeft + b.width;
  const sTop = b.y + cr.top - wr.top, sBottom = sTop + b.height;
  const yr = why.getBoundingClientRect();
  if (yr.right <= sLeft || yr.left >= sRight || yr.bottom - wr.top <= sTop || yr.top - wr.top >= sBottom) return;
  const above = sTop - 24 - yr.height - 8; // 24px for the name label over the sprite
  if (above >= 8) {
    why.style.bottom = 'auto'; why.style.top = above + 'px';
    return;
  }
  if (sBottom + 8 + yr.height <= wr.height - 8) {
    why.style.bottom = 'auto'; why.style.top = (sBottom + 8) + 'px';
    return;
  }
  // No room above or below for the whole line: pin it to the top and
  // let it scroll, still clear of the sprite and its label.
  why.style.bottom = 'auto'; why.style.top = '8px';
  why.style.maxHeight = Math.max(60, sTop - 24 - 16) + 'px';
  why.style.overflowY = 'auto';
}

// A tap on a building says what it is, what it gives and why it stands there; a
// tap elsewhere clears the line. The admin's buttons act on the tapped one.
let building = null;
function tapBuilding(sprite, b) {
  const {width: w, height: h} = sprite.texture.frame;
  sprite.eventMode = 'static';
  sprite.cursor = 'pointer';
  scenery.name(sprite, b);
  sprite.hitArea = new PIXI.Rectangle(-w/2-6, -h-14, w+12, h+20); // with its name: 44 px for a finger
  sprite.addEventListener('pointertap', () => {
    if (drag?.moved) return;
    const name = nameOf(b);
    building = {x: b.x, y: b.y, name};
    // goal-9 M2: a tap on a burning building begins with "On fire."
    byId('why').textContent = (b.burning ? 'On fire. ' : '') + name[0].toUpperCase() + name.slice(1) + '. ' + (b.gives ? b.gives + ' ' : '') + b.why;
    asleep = {spot: spot(b), node: element('span', '', 'asleep')};
    listAsleep(state);
    byId('why').appendChild(asleep.node);
    if (b.kind === 'archive') listBooks(b); // writing: the books, who wrote each and whether it is still known
    keepWhyClear(sprite);
  });
}

// goal-4 M3b (GOAL "How a person uses it"): buildings draw with their atlas
// sprites (`house`, `storehouse`, `fishing_hut`, `farm_plot`) and their name;
// an open site draws the matching `_site` sprite with a progress bar.
const BUILDING_NAMES = {
  house: 'house', storehouse: 'storehouse',
  fishing_hut: 'fishing hut', farm_plot: 'farm plot',
  quarry_pit: 'quarry pit', workshop: 'workshop', // goal-7 M7
  henhouse: 'henhouse', // goal-8 M7
  well: 'well', // goal-9 M11
  archive: 'archive', // writing
  school: 'school', // school
};
// A building with its size in squares (w, h).
const nameOf = b => b.w && b.kind==='farm_plot' ? 'farm' : b.name || BUILDING_NAMES[b.kind] || b.kind;
const sizedArt = b => !b.w ? '' : b.kind==='farm_plot' ? 'farm' : b.kind==='well' ? 'small_well' : '';
const sizeUp = (sprite, b) => {
  if (!b.w) return {w: sprite.texture.frame.width, h: sprite.texture.frame.height};
  sprite.setSize(b.w * TILE, b.h * TILE);
  return {w: b.w * TILE, h: b.h * TILE};
};
// Poles and planks in front of a building that is worked on while in use.
function scaffold(sprite, w, h) {
  const g = new PIXI.Graphics(), x = sprite.x - w / 2, y = sprite.y - h;
  for (const at of [1, w / 2 - 1, w - 3]) g.rect(x + at, y + 6, 2, h - 6).fill(0xdc9150);
  for (const at of [10, 19]) g.rect(x, y + at, w, 2).fill(0xffda8b);
  g.label = 'scaffold';
  buildL.addChild(g);
}
function buildings(s) {
  if (!buildL) return;
  const sites = s.village?.sites || [];
  const key = JSON.stringify([look, s.buildings, sites]);
  if (key === buildingsKey) return;
  buildingsKey = key;
  buildL.removeChildren().forEach(o => o.destroy());
  fireL.removeChildren().forEach(o => o.destroy()); // goal-9 M2: nothing burns, nothing glows
  fireSprites = [];
  for (const {zzz, light} of houses.values()) { zzz?.destroy(); light?.destroy(); }
  houses.clear();
  scenery.clearNames();
  for (const b of s.buildings || []) {
    if (!b.done && !b.ruin) continue; // goal-9 M2: a ruin stands drawn in its place
    const own = sizedArt(b);
    const drawn = own ? (look==='winter' ? 'winter_' : '') + own : b.name && b.name !== BUILDING_NAMES[b.kind] ? b.name.replaceAll(' ', '_') : b.kind; // stone_house
    const sprite = scenery.dress(art.sprite(drawn), look, drawn, b);
    sprite.label = drawn;
    const {w, h} = sizeUp(sprite, b);
    sprite.anchor.set(.5, 1); // bottom-centre of the footprint
    sprite.x = b.x * TILE + w / 2;
    sprite.y = (b.y + h / TILE) * TILE;
    buildL.addChild(sprite);
    tapBuilding(sprite, b);
    if (b.burning) { // goal-9 M2: smoke or flames over the roof
      const fs = art.sprite(b.burning === 'flames' ? 'flame_0' : 'smoke_0');
      fs.label = b.burning;
      fs.anchor.set(.5, 1);
      fs.x = sprite.x;
      fs.y = sprite.y - h;
      fireL.addChild(fs);
      fireSprites.push(fs);
    }
    if (b.kind === 'house' && !b.ruin) houses.set(spot(b), {sprite});
    if (b.task && !b.ruin) scaffold(sprite, w, h); // a ruin is no building site
  }
  for (const site of sites) {
    const sprite = art.sprite((sizedArt(site) || site.kind) + '_site');
    sprite.label = site.kind + '_site';
    const {w, h} = sizeUp(sprite, site);
    sprite.anchor.set(.5, 1);
    sprite.x = site.x * TILE + w / 2;
    sprite.y = (site.y + h / TILE) * TILE;
    if (site.task !== 'upgrade') { // that one stands and is drawn above
      buildL.addChild(sprite);
      tapBuilding(sprite, s.buildings?.find(b => b.x === site.x && b.y === site.y) || site);
    }
    const bar = new PIXI.Graphics(); // progress bar over the site
    const bw = w - 4, bx = sprite.x - bw / 2, by = sprite.y - h - 5;
    const done = Math.max(0, Math.min(100, site.progress || 0)) / 100;
    bar.rect(bx, by, bw, 3).fill(0x162431);
    bar.rect(bx, by, bw * done, 3).fill(0xffe468);
    buildL.addChild(bar);
  }
}

function drawMap(s) {
  if (!mapG) return;
  const hour = parseInt(s.time,10);
  byId('time').className = hour>=22 || hour<6 ? 'night' : '';
  night.alpha = hour>=22 || hour<6 ? .56 : hour===21 || hour===6 ? .21 : 0;
  const season = s.season?.name || '';
  if (season !== look) {
    look = season;
    pathsKey = null;
    art.dress(look);
  }
  buildings(s);
  paths(s);
  inventions(s);
  const key = JSON.stringify([look,s.seed,s.tiles,s.soil,s.stony,s.field?.map(at),s.bushes?.map(at),s.saplings?.join(),s.graveyard,s.bridges]);
  if (key !== landscape) {
    landscape = key;
    harvest = null;
    mapG.removeChildren().forEach(o => o.destroy());
    villagersL.children.slice().filter(o => o.label==='tree' || o.label==='sapling').forEach(o => o.destroy());
    terrain(s);
    scenery.foliage(villagersL);
  }
  const status = JSON.stringify([s.field,s.bushes,s.rain]);
  if (harvest === status) return;
  harvest = status;
  villagersL.children.slice().filter(o => o.label==='berries' || o.label==='bush').forEach(o => o.destroy());
  fieldL.removeChildren().forEach(o => o.destroy());
  for (const f of s.field || []) {
    // goal-8 M7: a winter field with roots is drawn as roots, never as resting grain.
    const kind = f.roots ? (f.ripe ? 'roots_ripe' : f.growing ? 'roots_growing' : 'roots_planted')
                         : (f.ripe ? 'ripe' : f.growing ? 'growing' : f.planted ? 'planted' : 'bare');
    const sheet = f.roots ? art.roots : art.crops;
    const frame = sheet[f.roots ? (f.ripe ? 'ripe' : f.growing ? 'growing' : 'planted') : kind];
    const patch = place(fieldL,sheet,frame,px(at(f)),foot(at(f)),kind);
    patch.tint = s.rain ? 0xb9ccef : 0xffe6bc;
  }
  for (const b of s.bushes || []) {
    const kind = b.berries ? 'berries' : 'bush';
    place(villagersL,art.shrubs,art.shrubs[kind],px(at(b)),foot(at(b)),kind);
  }
}

// What the inventions put on the map (sim/inventions.go). A trial stands under a
// red flag. A tap says what it is and whose.
const MADE = {
  rotation: 'field with beans between the grain', traps: 'fish trap', drying: 'drying rack for food',
  pits: 'grain pit', orchard: 'fruit tree', ovens: 'better oven',
};
let inventionsKey;
function inventions(s) {
  const key = JSON.stringify([look, s.seed, s.inventions]);
  if (key === inventionsKey) return;
  inventionsKey = key;
  villagersL.children.slice().filter(o => o.label === 'invention').forEach(o => o.destroy());
  for (const m of s.inventions || []) {
    const sheet = art.inventions;
    const frame = sheet[m.kind + (m.full ? '_full' : m.young || m.trial && m.kind === 'orchard' ? '_young' : '')] ?? sheet[m.kind];
    if (frame === undefined) continue;
    const sprite = place(villagersL, sheet, frame, px(at(m)), foot(at(m)), 'invention');
    sprite.zIndex -= TILE / 2; // who works there stands in front of it
    if (m.trial) {
      const flag = place(villagersL, sheet, sheet.trial, px(at(m)), foot(at(m)) - 4, 'invention');
      flag.zIndex = sprite.zIndex + .1;
    }
    sprite.eventMode = 'static';
    sprite.cursor = 'pointer';
    sprite.hitArea = new PIXI.Rectangle(-TILE, -TILE*1.5, TILE*2, TILE*2);
    sprite.addEventListener('pointertap', () => {
      if (drag?.moved) return;
      select(null);
      byId('why').textContent = m.trial ? m.by + ' tries out an idea here: a ' + MADE[m.kind] + '. It may fail.' :
        'A ' + MADE[m.kind] + ', made by ' + m.by + '.' + (m.young ? ' It bears no fruit yet.' : m.full && m.kind === 'traps' ? ' There is fish in it.' : m.full ? ' The fruit is ripe.' : '');
      keepWhyClear(sprite);
    });
  }
}

// Selection (GOAL.md L8, PLAN M1b): tapping a villager selects it — every
// villager sprite is a PIXI.Container with eventMode 'static' and a
// pointertap listener, so a mouse click and a finger tap both select;
// tapping empty ground (the full-map groundG target) clears the selection.
// Zoomed out to a whole big map a person is a few pixels: a tap on the ground
// then means whoever is within a finger's reach.
function personNear(p) {
  let id = null, reach = 22;
  if (mapScale < 1) for (const [key,{c}] of views) {
    if (!c.visible) continue; // asleep inside, or behind the first of a group
    const d = Math.hypot(app.stage.x+c.x*mapScale-p.x, app.stage.y+(c.y-TILE/2)*mapScale-p.y);
    if (d < reach) [id,reach] = [key,d];
  }
  return id;
}
window.__oeSelect = id => select(id);
window.__oeBuilding = b => { building = { x: b.x, y: b.y, name: b.name || b.kind }; byId('why').textContent = (b.name || b.kind) + (b.why ? ' — ' + b.why : '') + (b.gives ? ' · ' + b.gives : ''); };
function select(id) {
  if (drag?.moved) return;
  byId('why').textContent = '';
  whyReset();
  building = null;
  if (id !== selected) follow(false);
  selected = id;
  selectedName = state?.villagers.find(v => v.id === id)?.name;
  byId('follow').hidden = id === null;
  if (id !== null) {
    inspector(true, 'person');
    byId('person').scrollTop = 0;
  }
  if (state) {
    arrangeVillagers(state);
    renderSel(state);
  }
}

// The picture above somebody who reacts: a heart for a birth, a tear
// for a death, a flame for a fire. badges() lays it right above its
// owner's head and reserves the spot, so a work badge yields to it.
// REACT_EXTENTS has its own size, before badges()' scale.
function reactIcon(kind) {
  const icon = new PIXI.Container();
  icon.label = 'react-' + kind;
  if (kind === 'fire') {
    const flame = art.sprite('flame_0');
    flame.anchor.set(.5, 1);
    flame.scale.set(.8, .8);
    flame.y = 8;
    icon.addChild(flame);
  } else {
    const g = new PIXI.Graphics();
    if (kind === 'birth') {
      // Two lobes with a dip between them and a point below: a heart,
      // not a rounded square. The lobes are far enough apart that the
      // dip survives at Fit zoom.
      g.circle(-5.5, -4.5, 5).circle(5.5, -4.5, 5).poly([-10, -1, 10, -1, 0, 11]).fill(0xe84a5f);
    } else { // death: a tear, pointed at the top and round below
      g.ellipse(0, 1, 6, 8).poly([-4, -4, 4, -4, 0, -12]).fill(0x7ec8ff);
    }
    icon.addChild(g);
  }
  return icon;
}
const REACT_EXTENTS = {
  birth: { top: -9.5, bottom: 11, left: -10.5, right: 10.5 },
  death: { top: -12, bottom: 9, left: -6, right: 6 },
  fire: { top: -17.6, bottom: 8, left: -12.8, right: 12.8 },
};
function updateReactIcon(view, v) {
  const kind = v.react || '';
  if (!kind) {
    if (view.reactIcon) { view.reactIcon.destroy({ children: true }); view.reactIcon = null; view.reactKind = ''; }
    return;
  }
  if (view.reactKind === kind) return;
  if (view.reactIcon) view.reactIcon.destroy({ children: true });
  view.reactKind = kind;
  view.reactIcon = reactIcon(kind);
  overlay.addChild(view.reactIcon);
}

function villagerSprite(v) {
  const c = new PIXI.Container();
  const shadow = new PIXI.Graphics();
  shadow.ellipse(0,-1,7,2).fill({color:0x303443,alpha:.35});
  c.addChild(shadow);
  const figure = v.action === 'grave' ? null : villagerArt.create(c, v);
  if (!figure) place(c,art.gravestones,v.id%3,0,0,'grave');
  // HUD lives above scenery and night tint. Its local units are CSS pixels.
  const badge = new PIXI.Container();
  overlay.addChild(badge);
  const pill = new PIXI.Graphics();
  const labelWidth = Math.max(50, v.name.length*9+16);
  pill.roundRect(-labelWidth/2,-24,labelWidth,24,10).fill(0x162431);
  badge.addChild(pill);
  const name = new PIXI.Text({text:v.name, style:{fontFamily:'sans-serif',fontWeight:'bold',
    fontSize:14,fill:'#fff6ce'}});
  name.anchor.set(.5,.5);
  name.y = -12;
  badge.addChild(name);
  const icon = place(badge,art.actions,art.actions.idle,0,0,'action');
  icon.scale.set(1.25,1.25);
  const marker = new PIXI.Graphics();
  marker.ellipse(0,-1,10,4).stroke({color:0x302339,width:3});
  marker.ellipse(0,-1,10,4).stroke({color:0xffe468,width:1.5});
  overlay.addChild(marker);
  // My family (person.js): a wider gold ring under the selected ellipse,
  // so the family's people stand out on the map, selected or not.
  const ring = new PIXI.Graphics();
  ring.ellipse(0,-1,14,5.5).stroke({color:0xffd278,width:2.5});
  ring.visible = false;
  overlay.addChild(ring);
  c.eventMode = 'static';
  c.cursor = 'pointer';
  const h = art.people.anchor[1];
  c.hitArea = new PIXI.Rectangle(-TILE/2,-h,TILE,h);
  // Repeated taps cycle through a collapsed group.
  c.addEventListener('pointertap', () => {
    const group = views.get(v.id).group;
    select(group && selected === v.id ? group[(group.indexOf(v.id)+1)%group.length] : v.id);
  });
  c.addEventListener('pointerover', () => { c.hovered = true; });
  c.addEventListener('pointerout', () => { c.hovered = false; });
  return {c,figure,name,badge,pill,marker,ring,icon,labelWidth,is:who(v)};
}

// Villagers glide between tiles: each poll sets a new target and the frame
// loop lerps the sprite's position from the last drawn spot (GOAL.md L6:
// move smoothly). The sprites themselves are created by syncSprites when
// the state first reports a villager.
// A change of life stage or a new resident in the same slot needs a new sprite.
const who = v => [v.name, !!v.is_child, !!v.old, v.action === 'grave'].join();
const anim = new Map(); // villager id -> {fx, fy, tx, ty, t0}
const POLL_MS = 500;
// A walker takes one tile a tick, and the page sees it up to one poll late: a
// glide that lasts both never ends before the next tile is known, so nobody
// stands still halfway.
const glideMs = s => (s.pace?.day_seconds || 72) * 1000 / 144 + POLL_MS;
let frameNo = 0;

function syncSprites(s) {
  if (!villagersL) return;
  for (const [id,view] of views) {
    if (!s.villagers.some(v => v.id === id && who(v) === view.is)) {
      view.badge.destroy({children:true});
      view.marker.destroy();
      view.ring?.destroy();
      view.reactIcon?.destroy({children:true});
      view.c.destroy({children:true});
      views.delete(id);
      anim.delete(id);
    }
  }
  s.villagers.forEach(v => {
    if (views.has(v.id)) return;
    const view = villagerSprite(v);
    view.c.x = v.x * TILE + TILE / 2;
    view.c.y = view.c.zIndex = (v.y+1)*TILE;
    views.set(v.id, view);
    villagersL.addChild(view.c);
  });
  arrangeVillagers(s);
}

function speaking(v, tick) {
  return v.action === 'talk' && v.last?.at(-1)?.tick === tick;
}

// Keep world coordinates intact. Only the drawn bodies and their hit areas move.
function arrangeVillagers(s) {
  darkHouses(s);
  scenery.lights(s, houses, night.alpha > 0);
  if (asleep?.node.isConnected) listAsleep(s);
  const tiles = new Map();
  for (const v of s.villagers) {
    const view = views.get(v.id);
    if (view && bedOf(v, s)) {
      view.c.visible = view.c.hovered = false;
      view.group = null;
      view.offsetX = view.offsetY = 0;
      continue;
    }
    const i = at(v);
    if (!tiles.has(i)) tiles.set(i, []);
    tiles.get(i).push(v);
  }
  for (const people of tiles.values()) {
    const group = people.length > 3 ? people.map(v => v.id) : null;
    const lead = people.find(v => v.id === selected) ||
      people.find(v => speaking(v,s.tick)) || people[0];
    people.forEach((v,i) => {
      const view = views.get(v.id);
      if (!view) return;
      view.group = group;
      view.c.visible = !group || v === lead;
      if (!view.c.visible) view.c.hovered = false;
      view.offsetX = group ? 0 : (i - (people.length-1)/2)*10;
      view.offsetY = people.length === 3 ? (i === 1 ? -6 : 2) : 0;
    });
  }
}

// Lay out the selected name first, group counts next, then hovered names and action
// symbols. Crowded symbols yield to names and faces.
function badges(s, now) {
  const occupied = [];
  const visible = [];
  for (const {zzz,count} of houses.values()) {
    if (!count) continue;
    const text = (mapScale < .75 ? '' : 'Zzz\n') + count; // a small house has room for the number only
    if (zzz.text !== text) zzz.text = text;
    zzz.scale.set(1/mapScale, 1/mapScale);
  }
  // Sleepers signs are hard obstacles for pictures and badges alike:
  // a flame or a pill over the dark "3" hides how many sleep inside.
  // Rects are centre-based screen pixels, like `occupied` below.
  const zzzRects = [];
  for (const house of houses.values()) {
    if (!house.count || !house.zzz || !house.zzz.visible) continue;
    try {
      const b = house.zzz.getBounds();
      zzzRects.push({x: b.x + b.width / 2, y: b.y + b.height / 2, w: b.width, h: b.height});
    } catch { /* no bounds yet: the sign cannot be hit */ }
  }
  const overlapsRect = (r, cand) =>
    Math.abs(r.x - cand.x) < (r.w + cand.w) / 2 && Math.abs(r.y - cand.y) < (r.h + cand.h) / 2;
  const familyMark = window.myFamilyMark?.id;
  const marked = [];
  for (const v of s.villagers) {
    const view = views.get(v.id);
    if (!view) continue;
    updateReactIcon(view, v);
    if (view.reactIcon) view.reactIcon.visible = false; // placed below, if at all
    const {badge,marker,ring,c} = view;
    marker.visible = selected===v.id && c.visible;
    marker.x = c.x;
    marker.y = c.y;
    if (ring) {
      ring.visible = !!familyMark && v.family_id === familyMark && c.visible;
      if (ring.visible) { ring.x = c.x; ring.y = c.y; marked.push(v.id); }
    }
    badge.visible = false;
    if (!c.visible) continue;
    const x = app.stage.x + c.x*mapScale, y = app.stage.y + c.y*mapScale;
    if (x<0 || x>width || y<0 || y>height+TILE*mapScale) continue;
    const priority = marker.visible ? 3 : view.group ? 2 : c.hovered ? 1 : 0;
    visible.push({v,view,x,y,priority});
    // Bodies are NOT pushed into `occupied`: a badge that steps up
    // until it clears every body in a crowd climbs away from its own
    // villager (fault 9: Ana's pill 131px above her head). Bodies are
    // consulted only for reaction pictures, below, where a sideways
    // dodge keeps the picture on its owner's head band.
  }
  window.__myFamilyMarked = marked; // the family's people, for a check to see
  visible.sort((a,b) => b.priority-a.priority);
  // Reaction pictures first, right above the head of whoever reacts. A picture
  // that wanders off to keep clear of a crowd says somebody else reacts, or
  // nobody: it may step aside by half its width at most, for another picture
  // before all, then for a sleepers sign or a neighbour's body. About as large
  // on the screen at every zoom, so a name on top of it stays near the head.
  const size = Math.min(2 * mapScale, 1);
  const overlapArea = (r, cand) => {
    const ow = Math.min(r.x + r.w / 2, cand.x + cand.w / 2) - Math.max(r.x - r.w / 2, cand.x - cand.w / 2);
    const oh = Math.min(r.y + r.h / 2, cand.y + cand.h / 2) - Math.max(r.y - r.h / 2, cand.y - cand.h / 2);
    return ow > 0 && oh > 0 ? ow * oh : 0;
  };
  const covers = (rects, cand) => rects.reduce((sum, r) => sum + overlapArea(r, cand), 0);
  const bodies = visible.map(({view, x, y}) =>
    ({view, x, y: y - 12 * mapScale, w: 16 * mapScale, h: 24 * mapScale}));
  const reactTop = new Map(); // view -> screen y of the picture's top
  for (const {view,x,y} of visible) {
    const icon = view.reactIcon, e = REACT_EXTENTS[view.reactKind];
    if (!icon || !e) continue;
    const w = (e.right - e.left) * size, h = (e.bottom - e.top) * size;
    const bottom = y - 24 * mapScale - 3;
    if (bottom - h < 0) continue; // it would run off the map
    const others = bodies.filter(b => b.view !== view);
    let best = null;
    for (const part of [0, -.25, .25, -.5, .5]) {
      const cand = {x: x + part * w, y: bottom - h / 2, w, h};
      if (cand.x - w / 2 < 0 || cand.x + w / 2 > width) continue;
      const score = covers(occupied, cand) * 10 + covers(zzzRects, cand) + covers(others, cand) + Math.abs(part) * w;
      if (!best || score < best.score) best = {cand, score};
    }
    if (!best) continue;
    icon.visible = true;
    icon.scale.set(size / mapScale);
    icon.x = (best.cand.x - app.stage.x) / mapScale;
    icon.y = (bottom - e.bottom * size - app.stage.y) / mapScale;
    reactTop.set(view, bottom - h);
    occupied.push(best.cand);
  }
  const placedBadges = []; // badges only, so a pill never covers another
  for (const {v,view,x,y,priority} of visible) {
    const {badge,pill,name,icon,group} = view;
    const showName = view.marker.visible || view.c.hovered;
    const text = [showName && v.name, group && 'x' + group.length].filter(Boolean).join('  ');
    const talking = speaking(v,s.tick);
    const action = art.actions[v.action] ?? art.actions.idle;
    icon.visible = view.marker.visible || talking ||
      (!group && action !== art.actions.talk && action !== art.actions.idle);
    if (!text && !icon.visible) continue;
    if (text && name.text !== text) {
      name.text = text;
      view.labelWidth = Math.max(34,text.length*9+16);
      pill.clear().roundRect(-view.labelWidth/2,-24,view.labelWidth,24,10).fill(0x162431);
    }
    const labelWidth = view.labelWidth;
    const gap = icon.visible ? 24 : 0;
    if (!priority && !talking && mapScale<.75) continue;
    const w = priority ? labelWidth+gap : 20, h = priority ? 24 : 20;
    const baseCx = Math.round(Math.max(w/2,Math.min(width-w/2,x)));
    // A badge sits directly at its villager: on top of its reaction
    // picture when it has one, else 3px above its head top. It must
    // not climb until it clears every body and building — in a crowd
    // that carried Ana's pill 131px above her head, past flames and
    // work badges (fault 9). On the head band a placed badge is
    // always hard, and for every badge but the selected one pictures
    // are hard too: a work icon must not cover a flame. The selected
    // pill alone scores pictures and sleepers signs instead, because
    // a wide pill always overlaps a "Zzz 3" sign by a pixel or two
    // and dodging for it floats the pill off its flame. Only when
    // every head-band spot is taken does the badge step up (at most
    // two steps, pictures and signs hard again). If no local spot
    // is free, a named/group label goes below its villager and a
    // plain action icon hides rather than covering.
    const idealBottom = Math.round(reactTop.has(view) ? reactTop.get(view) - 3
      : y - art.people.anchor[1] * mapScale - 3);
    const rectFor = (cx, bottom) => ({x: cx, y: bottom - h / 2, w, h});
    const badgeHit = cand => placedBadges.some(r => overlapsRect(r, cand));
    const zzzHit = cand => zzzRects.some(r => overlapsRect(r, cand));
    const iconHit = cand => occupied.some(r => !placedBadges.includes(r) && overlapsRect(r, cand));
    const iconArea = cand => occupied.reduce((a, r) => placedBadges.includes(r) ? a : a + overlapArea(r, cand), 0);
    const dxOrder = [0, -12, 12, -24, 24, -36, 36, -48, 48];
    let placed = null;
    if (idealBottom - h >= 0) {
      // Hard pass first: clear of placed badges and pictures. The
      // selected pill gets a second, soft pass only when every
      // head-band spot is taken, so it stays on its flame instead
      // of climbing; other badges never cover a picture.
      const hardIcons = priority < 3 ? [true] : [true, false];
      for (const iconsHard of hardIcons) {
        if (placed) break;
        let best = null;
        for (const dx of dxOrder) {
          const cx = baseCx + dx;
          if (cx - w / 2 < 0 || cx + w / 2 > width) continue;
          const cand = rectFor(cx, idealBottom);
          if (badgeHit(cand) || (iconsHard && iconHit(cand))) continue;
          // Nearness dominates: a sign's overlap is a sliver against
          // a pill sitting on its flame, and at phone scale every
          // head-band spot overlaps some sign.
          const score = Math.abs(dx) * 10
            + zzzRects.reduce((a, r) => a + overlapArea(r, cand), 0) / 4
            + (iconsHard ? 0 : iconArea(cand) / 4);
          if (!best || score < best.score) best = {cx, bottom: idealBottom, score};
        }
        placed = best;
      }
    }
    if (!placed) for (let dyUp = h + 2; dyUp <= 2 * (h + 2) && !placed; dyUp += h + 2) {
      const bottomUp = idealBottom - dyUp;
      if (bottomUp - h < 0) break;
      let rowBest = null;
      for (const dx of dxOrder) {
        const cx = baseCx + dx;
        if (cx - w / 2 < 0 || cx + w / 2 > width) continue;
        const cand = rectFor(cx, bottomUp);
        if (badgeHit(cand) || zzzHit(cand) || iconHit(cand)) continue;
        const area = iconArea(cand);
        if (!rowBest || area < rowBest.area || (area === rowBest.area && Math.abs(dx) < Math.abs(rowBest.dx)))
          rowBest = {cx, bottom: bottomUp, dx, area};
      }
      placed = rowBest;
    }
    if (!placed) {
      if (!priority) continue;
      const bottom = Math.min(height, y + h + 6);
      if (priority === 1 && (badgeHit(rectFor(baseCx, bottom)) || zzzHit(rectFor(baseCx, bottom)))) continue;
      placed = {cx: baseCx, bottom};
    }
    const {cx, bottom} = placed;
    const badgeRect = rectFor(cx, bottom);
    occupied.push(badgeRect);
    placedBadges.push(badgeRect);
    badge.visible = true;
    badge.scale.set(1/mapScale,1/mapScale);
    badge.x = (cx-app.stage.x)/mapScale;
    badge.y = (bottom-app.stage.y)/mapScale;
    pill.visible = name.visible = !!priority;
    pill.x = name.x = priority ? gap/2 : 0;
    icon.x = priority ? -labelWidth/2 : 0;
    icon.y = priority ? -2 : 0;
    icon.texture = art.actions.frames[action];
    // goal-4 M3b (GOAL): a talking villager's line shows over its head for
    // 3 s in the atlas `bubble`.
    if (talking) {
      view.speakUntil = now + 3000;
      const say = v.last?.at(-1)?.say || '';
      if (!view.bubble) {
        view.bubble = art.sprite('bubble');
        view.bubble.label = 'bubble';
        view.bubble.anchor.set(.5, 1);
        view.bubble.x = priority ? gap/2 : 0;
        view.bubble.y = -30;
        badge.addChild(view.bubble);
        view.say = new PIXI.Text({text: say,
          style: {fontFamily: 'sans-serif', fontSize: 11, fill: '#162431'}});
        view.say.anchor.set(.5, 1);
        view.say.x = priority ? gap/2 : 0;
        view.say.y = -54;
        badge.addChild(view.say);
      }
      if (view.say.text !== say) view.say.text = say;
    }
    if (view.bubble) {
      view.bubble.visible = view.say.visible = view.speakUntil > now;
    }
  }
}

// M8a (GOAL "Villager names never draw on top of each other"): resolve the
// name layout in world units — each name keeps its spot above its villager
// unless that would overlap an already-placed name, in which case it moves up
// until it is clear (villagers-array order decides who is "later") — and
// record the laid-out boxes on window.__nameBoxes in viewport CSS px (PLAN
// contract) so the overlap check can see them. The text itself stays on its
// plate: badges() has already found that a free spot.
function layoutNames() {
  if (!app || !app.canvas || !state || !villagersL) return;
  const rect = app.canvas.getBoundingClientRect();
  const placed = []; // world-unit boxes already placed: {x, y, w, h}
  const boxes = [];
  state.villagers.forEach(v => {
    const view = views.get(v.id);
    if (!view) return;
    const name = view.name;
    const w = name.width, h = name.height;
    let left = view.c.x - w / 2; // anchor (0.5, 1): centred over the villager
    let top = view.c.y + name.y - h;
    let moved = true;
    while (moved) {
      moved = false;
      for (const p of placed) {
        if (left < p.x + p.w && p.x < left + w && top < p.y + p.h && p.y < top + h - .001) { // rounding is no overlap: it moved the name for ever
          top = p.y - h; // sit directly above the offender, then re-test
          moved = true;
        }
      }
    }
    placed.push({ x: left, y: top, w, h });
    boxes.push({
      // Viewport CSS px: the camera pans the stage (PR #5 spectator view),
      // so the world box maps through app.stage + mapScale, not raw world.
      x: rect.left + app.stage.x + left * mapScale,
      y: rect.top + app.stage.y + top * mapScale,
      w: w * mapScale,
      h: h * mapScale,
    });
  });
  window.__nameBoxes = boxes;
}

function frame(now) {
  frameNo++;
  if (state && villagersL && rainG) {
    state.villagers.forEach(v => {
      const view = views.get(v.id);
      if (!view) return;
      const a = anim.get(v.id) || { fx: v.x, fy: v.y, tx: v.x, ty: v.y, t0: now };
      const k = Math.max(0, Math.min(1, (now - a.t0) / glideMs(state)));
      const dx = a.tx-a.fx, dy = a.ty-a.fy;
      view.c.x = (a.fx+dx*k)*TILE+TILE/2+view.offsetX;
      view.c.y = view.c.zIndex = (a.fy+dy*k)*TILE+TILE+view.offsetY;
      villagerArt.animate(view.figure, v, now, k, dx, dy);
      if (following && selected===v.id) {
        centerX = view.c.x;
        centerY = view.c.y-TILE/2;
        positionCamera();
      }
    });
    badges(state, now);
    if (fireSprites.length) { // goal-9 M2: the fire swaps its texture every 180 ms
      const k = Math.floor(now / 180);
      for (const f of fireSprites) {
        const tex = fireTex(f.label);
        f.texture = tex[k % tex.length];
      }
    }
    scenery.showName(building);
    scenery.animate(now, look, houses, ripples);
    layoutNames();
    rainG.clear();
    if (state.rain) { // GOAL.md: rain drawn while the state reports rain
      for (let i = 0; i < RAIN_DROPS*N*N; i++) {
        rainG.beginFill(RAIN_COLOR);
        rainG.rect((i * 53 + frameNo * 29) % (MAP_PX - 4), (i * 97 + frameNo * 17) % (MAP_PX - 8), 2, 6);
        rainG.endFill();
      }
    }
  }
  requestAnimationFrame(frame);
}

function poll() {
  fetch('/api/state' + (mapId && '?map=' + mapId)).then(r => r.json()).then(s => {
    if (!takeMap(s)) return;
    state = s; window.__oeState = s; window.__oeSelected = selected;
    if (window.__oe3d && document.body.classList.contains('view3d')) window.__oe3d.setState(s);
    // goal-6 pause-sync fix: the page starts synced to the server's pause —
    // a reload over a paused world shows "Play" and one click resumes.
    const wantPaused = !!s.paused;
    paused = wantPaused;
    pauseBtn.className = paused ? 'play' : '';
    pauseBtn.textContent = paused ? 'Play' : 'Pause';
    clock.className = paused ? 'paused' : ''; // on a phone the button is in the menu
    clock.textContent = 'Day ' + (s.day + 1) + ' — ' + s.time; // GOAL.md L7: day + time of day
    // M6a (GOAL.md L6): the panel shows the current pace, e.g. `1 day = 4 min (auto)`.
    // while its AI is away the village stands still, and says why (model_watch.go)
    paceEl.textContent = s.waiting ? 'Waiting: ' + s.waiting : (s.pace && s.pace.text) || '';
    paceEl.className = s.waiting ? 'waiting' : '';
    byId('season').textContent = s.season?.text || ''; // years.go: `winter, day 4 of 10, year 2`
    if (s.pace && s.pace.mode === 'auto' && speedSel.value !== 'auto') speedSel.value = 'auto';
    renderFeed(s); // GOAL.md L7: event feed of latest decisions with reasons
    renderVillage(s); // goal-4 M3a: the village panel (stock, births/deaths, sites)
    renderVillagerList(s); // goal-4 M4: one row per villager (name, job, action, bars)
    renderModel(s); // M2a: the model panel (stub or the day's shares)
    if (s.version) versionEl.textContent = 'v' + s.version;
    renderDeaths(s); // M5: deaths stay listed in the panel
    const chosen = s.villagers.find(v => v.id === selected);
    if (chosen && chosen.name !== selectedName) selected = null; // a child has the place of the dead one
    renderSel(s);  // selection follows the villager across polls
    drawMap(s);    // paint the static tile layer
    syncSprites(s); // one PIXI.Container sprite per villager
    s.villagers.forEach(v => {
      const a = anim.get(v.id);
      if (!a || a.tx !== v.x || a.ty !== v.y) {
        const t0 = performance.now(); // from where it is drawn now, which may be between two tiles
        const k = a ? Math.min(1, (t0 - a.t0) / glideMs(s)) : 0;
        const fx = a ? a.fx + (a.tx-a.fx)*k : v.x, fy = a ? a.fy + (a.ty-a.fy)*k : v.y;
        anim.set(v.id, { fx, fy, tx: v.x, ty: v.y, t0 });
      }
    });
  }).catch(() => { /* server not up yet */ });
  setTimeout(poll, POLL_MS);
}

// Boot: the vendored PixiJS v8 Application is the renderer — it creates the
// canvas the map draws into (the page no longer carries a hand-made one).
// v8's init() resolves with a boolean, so the app is referenced via closure.
// M2: no `resizeTo: window` — that spanned the full viewport, so the map
// never filled the phone width and the desktop panel-right assertion failed
// even on the pre-M2 HEAD (wiki [[Phone layout]]). layoutMap sizes the
// canvas to the map area and the window-resize listener keeps it so (GOAL:
// the canvas resizes with the page); autoDensity/resolution render text at
// the device pixel ratio (sharp names on a phone).
const app = new PIXI.Application();
app.init({
  autoDensity: true,
  resolution: window.devicePixelRatio || 1,
  background: '#10282b', antialias: false,
})
  .then(() => Promise.all([loadArt(), scenery.load(), villagerArt.load()]))
  .then(() => art.ready) // goal-4 M3b: the atlas (web/art.js) must be up before buildings draw
  .then(() => {
    mapG = new PIXI.Container();
    fieldL = new PIXI.Container();
    pathL = new PIXI.Container();
    night = new PIXI.Graphics();
    groundG = new PIXI.Graphics();
    villagersL = new PIXI.Container();
    villagersL.sortableChildren = true;
    rainG = new PIXI.Graphics();
    coverMap();
    groundG.eventMode = 'static';
    groundG.addEventListener('pointertap', e => select(personNear(e.global)));
    buildL = new PIXI.Container(); // goal-4 M3b: atlas buildings and sites
    app.stage.addChild(mapG);
    app.stage.addChild(pathL);
    app.stage.addChild(fieldL);
    app.stage.addChild(groundG);
    app.stage.addChild(buildL);
    app.stage.addChild(villagersL);
    app.stage.addChild(rainG);
    app.stage.addChild(night);
    // goal-9 M2 (PLAN M2): the fire glows over the night tint and under the
    // overlay, and never takes a tap — the building under it does.
    fireL = new PIXI.Container();
    fireL.eventMode = 'none';
    app.stage.addChild(fireL);
    overlay = new PIXI.Container();
    overlay.eventMode = 'none';
    app.stage.addChild(overlay);
    cameraControls(app.canvas);
    mapWrap.appendChild(app.canvas);
    layoutMap(); // size the canvas to the map area before the first draw
    if (state) { drawMap(state); syncSprites(state); } // state may have arrived before init resolved
  })
  .catch(err => { console.error('pixi init failed:', err); });

// goal-5 M2a (GOAL "Rules"): the Rules section — every game number with its
// name, unit, default and allowed range, editable while the village runs;
// changed ones are marked and one button puts them back.
const rulesList = byId('admin-rules-list');
const rulesNote = byId('admin-rules-note');
function renderRules(rules) {
  rulesList.textContent = '';
  for (const r of rules) {
    const row = document.createElement('div');
    row.className = 'rule-row';
    const label = document.createElement('span'); // the name, marked when changed
    label.textContent = r.name + (r.changed ? ' — changed' : '');
    if (r.changed) label.className = 'rule-changed';
    const input = document.createElement('input'); // editable while the village runs
    input.type = 'number';
    input.min = r.min;
    input.max = r.max;
    input.value = r.value;
    input.setAttribute('aria-label', r.name);
    input.addEventListener('change', () => setRule(r.name, input.value));
    const meta = document.createElement('span'); // unit, default and allowed range
    meta.className = 'rule-meta';
    meta.textContent = r.unit + ' · default ' + r.default + ' · ' + r.min + '..' + r.max;
    row.append(label, input, meta);
    rulesList.appendChild(row);
  }
}
function setRule(name, value) {
  fetch('/api/admin/rules', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name: name, value: Number(value) }),
  }).then(r => {
    if (r.status === 401) { showAdminNeedsLogin(); throw new Error('needs login'); }
    if (!r.ok) return r.text().then(t => { throw new Error(t); });
  }).then(loadRules).catch(e => { rulesNote.textContent = e.message; loadRules(); });
}
function loadRules() {
  fetch('/api/admin/rules').then(r => {
    if (r.status === 401) { showAdminNeedsLogin(); rulesNote.textContent = 'needs login — enter the admin password'; return null; }
    return r.json();
  }).then(d => { if (d) { rulesNote.textContent = ''; renderRules(d.rules || []); } })
    .catch(() => { /* server not up yet */ });
}
byId('admin-rules-reset').addEventListener('click', () => {
  fetch('/api/admin/rules/reset', { method: 'POST' }).then(loadRules);
});
loadRules();

// goal-5 fix (GOAL outcome 2 "Watchers can't touch it"): the admin panel
// logs in from the browser — the password field POSTs /api/admin/login (the
// server sets the HttpOnly oe_session cookie on success, 429 when slowed);
// any 401 from an admin endpoint puts the panel in its needs-login state
// instead of failing silently.
function showAdminNeedsLogin(msg) {
  const note = byId('admin-login-note');
  if (note) note.textContent = msg || 'needs login — enter the admin password';
  const panel = byId('admin');
  if (panel) panel.classList.add('needs-login');
}
function adminLogin() {
  const pw = byId('admin-login-password');
  fetch('/api/admin/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ password: pw.value }),
  }).then(r => {
    const note = byId('admin-login-note');
    if (r.ok) {
      note.textContent = 'logged in';
      pw.value = '';
      const panel = byId('admin');
      if (panel) panel.classList.remove('needs-login');
      loadRules();
      document.dispatchEvent(new Event('oe-admin-login'));
    } else {
      note.textContent = r.status === 429 ? 'too many wrong passwords — slow down, try again later'
        : r.status === 404 ? 'no admin password is set'
        : 'login refused';
    }
  }).catch(() => { byId('admin-login-note').textContent = 'login failed'; });
}
byId('admin-login-do').addEventListener('click', adminLogin);
byId('admin-login-password').addEventListener('keydown', e => { if (e.key === 'Enter') adminLogin(); });

// goal-5 fix (QA M9 gap 1): the server renders the mutating controls locked
// (disabled, title "log in to change") for a logged-out watcher, so a refused
// change can never look like it happened; a successful login unlocks them.
const oeLockedTitles = { rain: 'Make it rain for one game day', save: 'Write the world to world-save.json' };
document.addEventListener('oe-admin-login', () => {
  for (const el of [pauseBtn, speedSel, byId('rain'), byId('save')]) {
    if (!el || !el.disabled) continue;
    el.disabled = false;
    if (oeLockedTitles[el.id]) el.title = oeLockedTitles[el.id];
  }
});

if (desktop()) inspector(true, 'list');
requestAnimationFrame(frame);
poll();

// "My person": a watcher picks somebody and comes back to see how they are. The
// choice is kept in this browser only. The server keeps everybody's life story
// (GET /api/life); app.js calls lifePanel whenever it draws the selected villager.
(() => {
  const KEY = 'oe-my-person';
  const REFRESH = 10; // seconds between two looks at the story on the screen and at my person

  // {village, id, name, since, seen}: id and since are the person, never the name
  // alone, and seen is the last tick somebody looked at the page.
  let mine = null, memoryOnly = false;
  function load() {
    if (memoryOnly) return;
    try { mine = JSON.parse(localStorage.getItem(KEY)); } catch { mine = null; }
    if (typeof mine?.village !== 'string' || ![mine.id, mine.since, mine.seen].every(Number.isInteger)) mine = null;
  }
  function store() {
    try {
      if (mine) localStorage.setItem(KEY, JSON.stringify(mine));
      else localStorage.removeItem(KEY);
    } catch { memoryOnly = true; } // no storage: it lasts as long as the page
  }
  load();

  const make = (tag, props = {}, ...children) => {
    const node = Object.assign(document.createElement(tag), props);
    node.append(...children); // strings become text, never HTML
    return node;
  };
  const button = (text, onclick, props = {}) => make('button', { type: 'button', onclick, ...props }, text);
  const life = query => fetch('/api/life?' + new URLSearchParams(query)).then(r => {
    if (!r.ok) throw new Error('life ' + r.status);
    return r.json();
  });

  // The elements: a row of buttons and the story in the panel, two things over the map.
  const person = byId('person');
  const mineBtn = button('My person', () => shown?.person && choose(shown), { id: 'mine', hidden: true });
  const row = make('div', { id: 'person-row' }, byId('follow'), mineBtn);
  const box = make('div', { id: 'life' });
  person.prepend(row);
  person.append(box);
  const chip = button('', () => mine && open(mine), { id: 'myChip', hidden: true });
  const card = make('section', { id: 'away', hidden: true });
  card.setAttribute('aria-label', 'While you were away');
  byId('mapwrap').append(chip, card);

  let shown = null;    // the story in the panel
  let past = null;     // {village, id, name} of the dead person whose story is open
  // The family tree this story chain started in, if any: following a
  // relative from the Family list keeps it, so the way back stays
  // with their story too, not only with the first person's.
  let treeFamily = null, lastOpenVillager = null, fromFamilyList = false;
  let asked = '', askedAt = 0, asks = 0, drawn = '';
  let lastTick = 0, checkedAt = 0, away = true; // away: somebody has just come (back)
  let myState = null;  // the last answer about my person

  // A number means somebody else in another village, and after the server went back
  // to an older save maybe in the same one.
  const same = (s, who) => !!who && !!s?.person && s.village === who.village && s.person.id === who.id && s.person.name === who.name;
  const isMine = s => same(s, mine) && s.person.since === mine.since;

  function choose(s) {
    closeCard(); // first: closing one may let go of my person
    if (isMine(s)) mine = null;
    else {
      mine = { village: s.village, id: s.person.id, name: s.person.name, since: s.person.since, seen: s.tick };
      myState = s;
    }
    store();
    drawButtons();
  }

  function drawButtons() {
    const on = isMine(shown);
    mineBtn.hidden = !shown?.person;
    mineBtn.textContent = on ? '★ My person' : '☆ My person';
    mineBtn.title = on ? 'Stop following this life' : 'Keep an eye on this person: the page tells you what happened when you come back';
    mineBtn.setAttribute('aria-pressed', String(on));
    chip.hidden = !mine || !card.hidden;
    if (mine) chip.textContent = '★ ' + mine.name + (myState?.person && !myState.person.alive ? ' (died)' : '');
  }

  // open shows a person: on the map when they, or their grave, are there, else the story.
  window.openLife = who => open(who); // families.js: a tree node
  // Leave a story for the family tree: drop the selection and
  // `past` and clear the box, or the next state poll would fetch
  // the story again and put it back. The panel closes too — the
  // tree, not the story, is what the person came back to.
  // (families.js: the "Back" button)
  window.leaveLife = () => { treeFamily = null; lastOpenVillager = null; window.familyTreeReturn = null; select(null); past = null; clear(); inspector(false); };
  function open(who) {
    if (window.familyTreeReturn) { treeFamily = window.familyTreeReturn.familyId; window.familyTreeReturn = null; }
    else if (!fromFamilyList) treeFamily = null; // a fresh look, not a relative from a tree story
    fromFamilyList = false;
    life({ person: who.id }).then(s => {
      if (!same(s, who)) return; // the village changed a moment ago; the next look tells
      const at = s.person?.villager;
      if (at != null && state?.villagers.some(v => v.id === at && v.name === s.person.name)) {
        document.body.classList.remove('admin-open');
        lastOpenVillager = at; // select() below re-reads the story through lifePanel
        select(at);
        if (s.person.alive) follow(true);
        return;
      }
      document.body.classList.remove('admin-open');
      lastOpenVillager = null;
      select(null);
      past = who;
      show(s);
      inspector(true, 'person');
      person.scrollTop = 0;
    }).catch(() => {});
  }

  // An answer for the panel, unless something else was chosen meanwhile.
  function ask(query) {
    const n = ++asks;
    askedAt = performance.now();
    asked = JSON.stringify(query);
    life(query).then(s => {
      if (n !== asks) return;
      if (past && !same(s, past)) clear();
      else show(s);
    }).catch(() => { asked = ''; });
  }

  function family(s) {
    const living = s.family.filter(k => k.alive), dead = s.family.filter(k => !k.alive);
    const out = [];
    const buttons = list => make('div', { className: 'kin' }, ...list.map(k => {
      const b = button(k.name + ' ', () => { fromFamilyList = true; open({ village: s.village, id: k.id, name: k.name }); });
      b.append(make('small', {}, k.as + (k.alive ? '' : ', died')));
      return b;
    }));
    if (living.length) out.push(make('h4', {}, s.person.alive ? 'Family' : 'Who to follow next'), buttons(living));
    else if (!s.person.alive) out.push(make('h4', {}, 'Who to follow next'), make('p', {}, 'No relatives are left in the village.'), pickButton());
    if (dead.length) out.push(make('h4', {}, 'Family who died'), buttons(dead));
    return out;
  }
  function clear() {
    shown = past = null;
    drawn = asked = '';
    asks++; // an answer that is under way is too late
    box.replaceChildren();
    person.classList.remove('past');
    drawButtons();
  }
  const pickButton = () => make('div', { className: 'kin' }, button('Pick somebody new', pickNew));
  function pickNew() {
    past = null;
    document.body.classList.remove('admin-open');
    select(null);
    inspector(true, 'list');
  }

  function show(s) {
    shown = s;
    person.classList.toggle('past', past !== null);
    drawButtons();
    const key = JSON.stringify([s.person, s.story, s.family, past]);
    if (key === drawn) return; // keep the focus and the text somebody is selecting
    drawn = key;
    if (!s.person) { box.replaceChildren(); return; }
    const nodes = [];
    if (window.familyTreeReturn && window.familyTreeReturn.personId === s.person.id) {
      // Came from a family tree: the way back is at the top of the story.
      treeFamily = window.familyTreeReturn.familyId;
      window.familyTreeReturn = null;
    }
    if (treeFamily != null) { // also for relatives followed from a tree story
      const familyId = treeFamily;
      nodes.push(button('← Back to the family tree', () => window.showFamilyTree?.(familyId), { id: 'treeBack' }));
    }
    if (past === null) {
      nodes.push(make('h3', {}, 'Life story'));
    } else {
      // The full name, with the family name as a button, as the
      // living villager's panel shows it.
      const heading = make('h3', {}, s.person.name);
      if (s.person.family_name) {
        heading.append(make('span', {}, ' '));
        heading.append(button(s.person.family_name, () => window.openFamilies?.(s.person.family_id), {
          className: 'family-name', title: 'Show the ' + s.person.family_name + ' family' }));
      }
      nodes.push(heading);
    }
    if (!s.person.alive) nodes.push(make('p', {}, ending(s.person)));
    nodes.push(make('ol', {}, ...s.story.map(l => make('li', {}, ...(l.when ? [make('time', {}, l.when)] : []), l.text))), ...family(s));
    box.replaceChildren(...nodes);
  }
  const ending = p => p.name + ' ' + p.end + (p.end_when ? ' (' + p.end_when + ')' : '') + '.';

  // Called by app.js with every new state and every choice.
  window.lifePanel = s => {
    const v = selected === null ? null : s.villagers.find(v => v.id === selected);
    // A selection that did not come through open() (a map tap) is a
    // fresh look, not a relative followed from a tree story.
    if (v && v.id !== lastOpenVillager) treeFamily = null;
    if (v) past = null;
    else if (selected !== null && shown?.person && !shown.person.alive && past === null) past = { village: shown.village, id: shown.person.id, name: shown.person.name }; // the grave is gone, the story stays
    if (v && shown && shown.person?.name !== v.name) clear();
    if (!v && past === null) {
      if (shown) clear();
    } else {
      const query = v ? { villager: v.id } : { person: past.id };
      const wait = shown ? REFRESH * 1000 : 1000;
      if (asked !== JSON.stringify(query) || performance.now() - askedAt > wait) ask(query);
    }
    // An earlier tick is another world: started again, or an older save.
    if (s.tick < lastTick) checkedAt = askedAt = 0;
    lastTick = s.tick;
    if (!document.hidden && (!checkedAt || card.hidden && performance.now() - checkedAt > REFRESH * 1000)) check();
  };

  function check() {
    checkedAt = performance.now();
    if (!mine) return;
    const was = mine;
    life({ person: mine.id, since: mine.seen }).then(s => {
      if (mine !== was) return;
      const before = myState;
      myState = s;
      if (s.village !== mine.village) return startedAgain();
      // A forgotten "somebody" is not the person any more, even
      // though the tree stub carries their number and day.
      if (!isMine(s) || s.person.forgotten) return notThere(s);
      if (mine.seen > s.tick) { mine.seen = s.tick; store(); } // the server went back to its last autosave
      const died = !s.person.alive && s.person.end_tick > mine.seen;
      if (card.hidden && (away || died && before?.person?.alive) && s.away?.length) welcome(s, died, away);
      else if (card.hidden) { mine.seen = s.tick; store(); }
      away = false;
      drawButtons();
    }).catch(() => { checkedAt = performance.now() - (REFRESH - 2) * 1000; }); // no answer: soon again
  }

  // The card. Nothing counts as seen while it is open; closing it does that.
  function openCard(title, ...nodes) {
    card.replaceChildren(make('header', {}, make('h2', {}, title), button('×', closeCard, { className: 'shut', ariaLabel: 'Close' })), ...nodes);
    card.hidden = false;
    drawButtons();
  }
  let onClose = null;
  function closeCard() {
    card.hidden = true;
    onClose?.();
    onClose = null;
    drawButtons();
  }
  const act = (text, then) => button(text, () => { closeCard(); then(); });

  function welcome(s, died, away) {
    const p = s.person, who = { village: s.village, id: p.id, name: p.name };
    const list = make('ul');
    let about = '';
    for (const l of s.away) {
      const item = make('li', {}, ...(l.when ? [make('time', {}, l.when)] : []), l.text);
      if (about && l.about !== about) item.className = 'first';
      about = l.about;
      list.append(item);
    }
    const next = p.alive ? [] : s.family.filter(k => k.alive).slice(0, 3);
    openCard(away ? 'While you were away' : 'News of ' + p.name, // or it happened before their eyes
      ...(died ? [make('p', {}, p.name + ' is no longer alive. The whole life story is still here to read.')] : []),
      list,
      make('div', { className: 'do' },
        act(p.alive ? 'Go to ' + p.name : 'Read the life story', () => open(who)),
        ...next.map(k => act('Follow ' + k.name + ' (' + k.as + ')', () => adopt({ village: s.village, id: k.id, name: k.name }))),
        ...(p.alive || next.length ? [] : [act('Pick somebody new', pickNew)])));
    onClose = () => { if (mine?.id === p.id) { mine.seen = s.tick; store(); } };
  }

  // adopt makes a relative my person.
  function adopt(who) {
    life({ person: who.id }).then(s => {
      if (!same(s, who)) return;
      if (!isMine(s)) choose(s);
      open(who);
    }).catch(() => {});
  }

  function startedAgain() {
    const name = mine.name;
    openCard('A new beginning',
      make('p', {}, 'This village was started again, so ' + name + ' is not here any more. It was good that somebody looked after them.'),
      make('p', {}, 'New people live here now. Would you like to pick one of them?'),
      make('div', { className: 'do' }, act('Pick somebody new', pickNew)));
    onClose = () => { mine = myState = null; store(); };
  }

  function notThere(s) {
    const back = s.tick < mine.seen;
    openCard(mine.name + ' is not here',
      make('p', {}, back ? 'The village went back to an earlier day, from before ' + mine.name + ' was there.'
        : mine.name + ' lived so long ago that the village does not know the story any more.'),
      make('div', { className: 'do' }, act('Pick somebody new', pickNew)));
    onClose = () => { mine = myState = null; store(); };
  }

  // Leaving and coming back, also with a tab that stayed open.
  function leave() {
    if (mine && card.hidden && !away && lastTick) { mine.seen = lastTick; store(); }
  }
  window.addEventListener('pagehide', leave);
  document.addEventListener('visibilitychange', () => {
    if (document.hidden) return leave();
    card.hidden = true; // one that nobody closed comes back with what is new by now
    away = true;
    checkedAt = 0;
  });
  // Another tab of this browser chose somebody else.
  window.addEventListener('storage', e => {
    if (e.key !== KEY) return;
    const old = mine?.id;
    load();
    if (mine?.id !== old) { myState = null; onClose = null; card.hidden = true; }
    drawButtons();
  });
  drawButtons();
})();

// "My person": a watcher picks somebody and comes back to see how they are. The
// choice is kept in this browser only. The server keeps everybody's life story
// (GET /api/life); app.js calls lifePanel whenever it draws the selected villager.
(() => {
  const KEY = 'oe-my-person';
  const FKEY = 'oe-my-family';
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

  // My family: {village, id, name, seen} — the family number, never the
  // name alone, and seen is the last tick somebody looked at the page.
  // Kept in this browser only, like my person.
  let myFamily = null, familyMemoryOnly = false;
  function loadFamily() {
    if (familyMemoryOnly) return;
    try { myFamily = JSON.parse(localStorage.getItem(FKEY)); } catch { myFamily = null; }
    if (typeof myFamily?.village !== 'string' || ![myFamily.id, myFamily.seen].every(Number.isInteger)) myFamily = null;
  }
  function storeFamily() {
    try {
      if (myFamily) localStorage.setItem(FKEY, JSON.stringify(myFamily));
      else localStorage.removeItem(FKEY);
    } catch { familyMemoryOnly = true; }
  }
  loadFamily();
  // app.js marks the family's people on the map from this.
  function publishFamilyMark() {
    window.myFamilyMark = myFamily ? { id: myFamily.id, village: myFamily.village, name: myFamily.name } : null;
  }
  publishFamilyMark();

  const make = (tag, props = {}, ...children) => {
    const node = Object.assign(document.createElement(tag), props);
    node.append(...children); // strings become text, never HTML
    return node;
  };
  // Every pressable in the villager's panel is a Web Awesome button
  // (see web/PANELS.md); the host keeps the id, class and aria-*
  // attributes the rest of the page and the checks use, and the
  // click bubbles up from its shadow button. `ariaLabel` becomes an
  // attribute, as it was for a plain button.
  // `tabIndex: 0` on the host: the inner shadow button is tabbable
  // too, but a host left at -1 reads as untabbable to anything that
  // looks at the host (and was the pre-Web-Awesome default for a
  // plain button). Setting it does not add a second Tab stop.
  const button = (text, onclick, props = {}) => {
    const { ariaLabel, ...rest } = props;
    const node = make('wa-button', { appearance: 'filled-outlined', variant: 'neutral', onclick, tabIndex: 0, ...rest },
      ...(text === '' || text == null ? [] : [text]));
    if (ariaLabel) node.setAttribute('aria-label', ariaLabel);
    return node;
  };
  const iconButton = (onclick, props = {}) => {
    const { ariaLabel, ...rest } = props;
    const icon = document.createElement('wa-icon');
    icon.setAttribute('name', 'xmark'); icon.setAttribute('aria-hidden', 'true');
    const node = make('wa-button', { appearance: 'plain', onclick, tabIndex: 0, ...rest }, icon);
    if (ariaLabel) node.setAttribute('aria-label', ariaLabel);
    return node;
  };
  const life = query => fetch('/api/life?' + new URLSearchParams(query)).then(r => {
    if (!r.ok) throw new Error('life ' + r.status);
    return r.json();
  });

  // The elements: a row of buttons and the story in the panel, two things over the map.
  const person = byId('person');
  const mineBtn = button('My person', () => shown?.person && choose(shown), { id: 'mine', hidden: true });
  const familyBtn = button('☆ My family', openFamilyPicker, { id: 'myFamily', title: 'Choose a family to keep an eye on: the page remembers it, marks its people on the map and tells you what happened when you come back' });
  const row = make('div', { id: 'person-row' }, byId('follow'), mineBtn, familyBtn);
  const box = make('div', { id: 'life' });
  person.append(row, box);
  const chip = button('', () => mine && open(mine), { id: 'myChip', hidden: true });
  const familyChip = button('', () => myFamily && window.showFamilyTree?.(myFamily.id), { id: 'myFamilyChip', hidden: true });
  const card = make('section', { id: 'away', hidden: true });
  card.setAttribute('aria-label', 'While you were away');
  const picker = make('section', { id: 'familyPicker', hidden: true });
  picker.setAttribute('aria-label', 'Choose my family');
  byId('mapwrap').append(chip, familyChip, card, picker);

  let shown = null;    // the story in the panel
  let past = null;     // {village, id, name} of the dead person whose story is open
  // The family tree this story chain started in, if any: following a
  // relative from the Family list keeps it, so the way back stays
  // with their story too, not only with the first person's.
  let treeFamily = null, lastOpenVillager = null, fromFamilyList = false;
  let asked = '', askedAt = 0, asks = 0, drawn = '';
  let lastTick = 0, checkedAt = 0, away = true; // away: somebody has just come (back)
  let myState = null;  // the last answer about my person
  let familyState = null; // the last answer about my family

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
    chip.hidden = !mine || !card.hidden || !picker.hidden;
    if (mine) chip.textContent = '★ ' + mine.name + (myState?.person && !myState.person.alive ? ' (died)' : '');
    familyBtn.textContent = myFamily ? '★ My family' + (familyState?.family && familyState.family.name !== myFamily.name ? ' — ' + familyState.family.name : ' — ' + myFamily.name) : '☆ My family';
    familyBtn.setAttribute('aria-pressed', String(!!myFamily));
    familyChip.hidden = !myFamily || !card.hidden || !picker.hidden;
    if (myFamily) familyChip.textContent = '★ ' + (familyState?.family?.name || myFamily.name) + (familyState?.died_out ? ' (died out)' : '');
  }

  // The chooser: every family of the village, living first as the
  // list has them. Choosing one remembers it in this browser and
  // marks its people on the map; choosing a family that has died
  // out shows its tree, the story that is left of it.
  // Closing the picker (by its cross, by choosing, or by Escape)
  // gives the focus back to the "My family" button that opened it.
  function closePicker() {
    if (picker.hidden) return;
    picker.hidden = true;
    drawButtons();
    familyBtn.focus({ preventScroll: true });
  }
  // Move the focus into the chooser when it opens: the chooser sits
  // in #mapwrap, long before the villager's panel in the tab order,
  // so a keyboard user who Tabs from ☆ My family would otherwise
  // walk the whole page (including the feed's names) before the
  // first pick. The Tab trap below keeps Tab inside it once there.
  const focusPickerFirst = () => {
    const first = picker.querySelector('.family-pick wa-button') || picker.querySelector('.shut');
    if (!first) return;
    const tryFocus = () => {
      try { first.focus({ preventScroll: true }); } catch { /* not rendered yet */ }
      // A just-built wa-button throws on focus() until its shadow
      // has rendered, and the focus stays where it was — so retry
      // on the next frame until it actually lands on the pick.
      if (document.activeElement !== first && first.isConnected && !picker.hidden)
        requestAnimationFrame(tryFocus);
    };
    tryFocus();
  };
  document.addEventListener('keydown', e => {
    if (e.key !== 'Tab' || picker.hidden) return;
    const items = [...picker.querySelectorAll('wa-button')].filter(el => el.getClientRects().length);
    if (!items.length) return;
    if (!picker.contains(document.activeElement)) {
      e.preventDefault();
      (e.shiftKey ? items[items.length - 1] : items[0]).focus({ preventScroll: true });
    } else if (e.shiftKey && document.activeElement === items[0]) {
      e.preventDefault(); items[items.length - 1].focus({ preventScroll: true });
    } else if (!e.shiftKey && document.activeElement === items[items.length - 1]) {
      e.preventDefault(); items[0].focus({ preventScroll: true });
    }
  });
  function openFamilyPicker() {
    if (!picker.hidden) { closePicker(); return; }
    closeCard();
    picker.replaceChildren(make('header', {}, make('h2', {}, 'Choose my family'), iconButton(closePicker, { className: 'shut', ariaLabel: 'Close' })));
    picker.hidden = false;
    fetch('/api/families').then(r => {
      if (!r.ok) throw new Error('families ' + r.status);
      return r.json();
    }).then(data => {
      if (picker.hidden) return;
      const list = make('ul', { className: 'family-pick' });
      picker.append(list, make('div', { className: 'do' }, button('Choose no family', () => {
        myFamily = familyState = null; storeFamily(); publishFamilyMark(); closePicker();
      })));
      // The chooser's list goes through the one list helper, like
      // every refreshed list: a row that survives keeps its node.
      window.OEList?.sync(list, data.families, {
        key: f => 'family:' + f.id,
        build(f) {
          const b = button('', () => chooseFamily(f, data), { id: 'familyPick-' + f.id });
          return make('li', {}, b);
        },
        update(li, f) {
          const b = li.firstElementChild;
          const text = f.name + ' — ' + f.alive + ' alive · ' + f.ever + ' ever' + (f.died_out ? ' · died out, last was ' + f.last_name + ', day ' + f.last_day : '');
          if (b.textContent !== text) b.textContent = text;
          if (myFamily?.id === f.id) b.setAttribute('aria-pressed', 'true');
          else b.removeAttribute('aria-pressed');
        },
      });
      focusPickerFirst();
    }).catch(() => { if (!picker.hidden) { picker.append(make('p', {}, 'The families are not here yet.')); focusPickerFirst(); } });
    drawButtons();
  }
  function chooseFamily(f, data) {
    myFamily = { village: data.village, id: f.id, name: f.name, seen: data.tick };
    familyState = null;
    storeFamily();
    publishFamilyMark();
    closePicker();
    if (f.died_out) window.showFamilyTree?.(f.id);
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
    const tree = window.familyTreeReturn ? window.familyTreeReturn.familyId
      : fromFamilyList ? treeFamily : null; // null: a fresh look, not a relative from a tree story
    window.familyTreeReturn = null;
    fromFamilyList = false;
    life({ person: who.id }).then(s => {
      if (!same(s, who)) return; // the village changed a moment ago; the next look tells
      asks++; // an answer for the story still shown is under way: it must not clear this one
      treeFamily = tree; // only now: a refresh of the story still shown would clear it meanwhile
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
      // Stale answer for a person open() has already replaced: drop
      // it, do not clear the story open() put up (clear() would
      // drop `past` too, and lifePanel would never fetch it again).
      if (past && !same(s, past)) {
        if (s.village !== past.village) clear(); // started again: that story is over
        return;
      }
      show(s);
    }).catch(() => { asked = ''; });
  }

  // The story and the kin lists refresh with every life answer, so
  // both go through the one list helper: rows that survive keep
  // their node, so focus stays on the same relative, the panel
  // keeps its scroll position and marked text in an unchanged
  // story line is not disturbed. The heading and the way back are
  // built once per person (the skeleton), not on every answer.
  let storyOl = null, kinBox = null, skeletonKey = null, lastKin = '';
  function clear() {
    shown = past = null;
    drawn = asked = '';
    asks++; // an answer that is under way is too late
    box.replaceChildren();
    storyOl = kinBox = skeletonKey = null; lastKin = '';
    person.classList.remove('past');
    drawButtons();
  }
  function pickNew() {
    past = null;
    document.body.classList.remove('admin-open');
    select(null);
    inspector(true, 'list');
  }
  function renderKin(s) {
    const living = s.family.filter(k => k.alive), dead = s.family.filter(k => !k.alive);
    const sig = JSON.stringify([s.person.alive, living, dead]);
    if (sig === lastKin) return;
    lastKin = sig;

    const rows = [];
    if (living.length || !s.person.alive) {
      rows.push({ key: 'living', tag: 'h4', text: s.person.alive ? 'Family' : 'Who to follow next' });
      rows.push(...living.map(kin => ({ key: 'kin:' + kin.id, kin })));
      if (!living.length) {
        rows.push({ key: 'no-kin', tag: 'p', text: 'No relatives are left in the village.' }, { key: 'pick' });
      }
    }
    if (dead.length) {
      rows.push({ key: 'dead', tag: 'h4', text: 'Family who died' });
      rows.push(...dead.map(kin => ({ key: 'kin:' + kin.id, kin })));
    }
    window.OEList.sync(kinBox, rows, {
      scrollEl: person,
      build(row) {
        if (row.tag) return make(row.tag);
        if (!row.kin) return button('Pick somebody new', pickNew);
        const b = button('', null, { id: 'kin-' + row.kin.id });
        b.append(make('span'), make('small'));
        return b;
      },
      update(node, row) {
        if (row.tag) setText(node, row.text);
        if (!row.kin) return;
        const k = row.kin;
        setText(node.firstElementChild, k.name + ' ');
        setText(node.lastElementChild, k.as + (k.alive ? '' : ', died'));
        node.onclick = () => {
          fromFamilyList = true;
          open({ village: s.village, id: k.id, name: k.name });
        };
      },
    });
  }

  function show(s) {
    shown = s;
    person.classList.toggle('past', past !== null);
    drawButtons();
    const key = JSON.stringify([s.person, s.story, s.family, past]);
    if (key === drawn) return; // keep the focus and the text somebody is selecting
    drawn = key;
    if (!s.person) { box.replaceChildren(); storyOl = kinBox = skeletonKey = null; return; }
    if (window.familyTreeReturn && window.familyTreeReturn.personId === s.person.id) {
      // Came from a family tree: the way back is at the top of the story.
      treeFamily = window.familyTreeReturn.familyId;
      window.familyTreeReturn = null;
    }
    const skelKey = JSON.stringify([s.person.id, s.person.name, s.person.family_name, s.person.family_id,
      s.person.alive, s.person.end, s.person.end_when, past?.id, treeFamily]);
    if (skelKey !== skeletonKey) {
      skeletonKey = skelKey; lastKin = '';
      const keepScroll = person.scrollTop;
      const nodes = [];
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
          heading.append(button(s.person.family_name, () => window.openFamilies?.(s.person.family_id, 'familyNameBtn'), {
            id: 'familyNameBtn', className: 'family-name', title: 'Show the ' + s.person.family_name + ' family' }));
        }
        nodes.push(heading);
      }
      if (!s.person.alive) nodes.push(make('p', {}, ending(s.person)));
      storyOl = make('ol', {});
      kinBox = make('div', { className: 'kin' });
      nodes.push(storyOl, kinBox);
      box.replaceChildren(...nodes);
      if (keepScroll) person.scrollTop = keepScroll;
    }
    if (window.OEList) {
      window.OEList.sync(storyOl, s.story, {
        key: (l, i) => 'story:' + i + ':' + (l.when || '') + ':' + l.text,
        scrollEl: person,
        build(l) {
          return make('li', {}, ...(l.when ? [make('time', {}, l.when)] : []), l.text);
        },
        update(li, l) {
          let timeEl = li.querySelector('time');
          if (l.when) {
            if (!timeEl) { timeEl = make('time', {}); li.prepend(timeEl); }
            if (timeEl.textContent !== l.when) timeEl.textContent = l.when;
          } else if (timeEl) timeEl.remove();
          const textNode = [...li.childNodes].find(n => n.nodeType === 3);
          if (!textNode) li.append(l.text);
          else if (textNode.textContent !== l.text) textNode.textContent = l.text;
        },
      });
    } else {
      storyOl.replaceChildren(...s.story.map(l => make('li', {}, ...(l.when ? [make('time', {}, l.when)] : []), l.text)));
    }
    renderKin(s);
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

  const familyNews = query => fetch('/api/family-news?' + new URLSearchParams(query)).then(r => {
    if (!r.ok) throw new Error('family news ' + r.status);
    return r.json();
  });

  function check() {
    checkedAt = performance.now();
    if (!mine && !myFamily) return;
    const was = mine, wasFamily = myFamily;
    const personFetch = was ? life({ person: was.id, since: was.seen }).catch(() => null) : Promise.resolve(null);
    const familyFetch = wasFamily ? familyNews({ family: wasFamily.id, since: wasFamily.seen }).catch(() => null) : Promise.resolve(null);
    Promise.all([personFetch, familyFetch]).then(([s, f]) => {
      if (was && mine !== was) return;
      if (wasFamily && myFamily !== wasFamily) return;
      const before = myState;
      if (s) {
        myState = s;
        if (s.village !== was.village) return startedAgain();
        // A forgotten "somebody" is not the person any more, even
        // though the tree stub carries their number and day.
        if (!isMine(s) || s.person.forgotten) return notThere(s);
        if (was.seen > s.tick) { was.seen = s.tick; store(); } // the server went back to its last autosave
      }
      if (f && wasFamily) {
        familyState = f;
        if (f.village !== wasFamily.village) return familyStartedAgain();
        if (wasFamily.name !== f.family.name) { wasFamily.name = f.family.name; storeFamily(); publishFamilyMark(); } // a rename
        if (wasFamily.seen > f.tick) { wasFamily.seen = f.tick; storeFamily(); } // the server went back to its last autosave
      }
      const died = !!(s && !s.person.alive && s.person.end_tick > (was?.seen ?? 0));
      const familyDied = !!(f && wasFamily && f.died_out && f.last_tick > wasFamily.seen);
      const lines = mergeAway(s?.away || [], f?.away || []);
      if (card.hidden && lines.length && (away || died && before?.person?.alive || familyDied)) {
        welcome(s, f, died, familyDied, away);
      } else if (card.hidden) {
        if (s) { was.seen = s.tick; store(); }
        if (f && wasFamily) { wasFamily.seen = f.tick; storeFamily(); }
      }
      away = false;
      drawButtons();
    }).catch(() => { checkedAt = performance.now() - (REFRESH - 2) * 1000; }); // no answer: soon again
  }

  // Six lines at most together: the person's and the family's news
  // share one card. The heaviest first (a death, a couple, a birth),
  // then in the order they happened.
  function mergeAway(personLines, familyLines) {
    const seen = new Set(), out = [];
    for (const l of [...personLines, ...familyLines]) {
      // The person news tells of a relative as "Hzunu (child) became a
      // couple with Llie." and the family news as "Llie found a
      // partner: Hzunu.": the same event, so the "(child)"-style
      // qualifier must not keep the two apart, and neither may
      // which partner is named first or which of the two ways of
      // saying a coupling was picked for that person. A coupling
      // keys on its tick and its two people, in either order.
      const text = l.text.replace(/([^\s(]+) \([^)]+\) /g, '$1 ');
      const couple = /^(.+?) (?:became a couple with |found a partner: )(.+?)\.$/.exec(text);
      const key = couple ? l.tick + '|couple|' + [couple[1], couple[2]].sort().join(' & ') : l.tick + '|' + text;
      if (!seen.has(key)) { seen.add(key); out.push(l); }
    }
    const score = l => /have died out/.test(l.text) ? 110 : /died/.test(l.text) ? 100
      : /became a couple|found a partner/.test(l.text) ? 80
      : /had a child|was born/.test(l.text) ? 70
      : /grew up/.test(l.text) ? 55 : 30;
    out.sort((a, b) => score(b) - score(a) || b.tick - a.tick);
    return out.slice(0, 6).sort((a, b) => a.tick - b.tick);
  }

  // The card. Nothing counts as seen while it is open; closing it does that.
  function openCard(title, ...nodes) {
    card.replaceChildren(make('header', {}, make('h2', {}, title), iconButton(closeCard, { className: 'shut', ariaLabel: 'Close' })), ...nodes);
    card.hidden = false;
    drawButtons();
  }
  let onClose = null;
  function closeCard() {
    if (card.hidden) return;
    card.hidden = true;
    onClose?.();
    onClose = null;
    drawButtons();
    // Focus returns to the chip for the person or family the card
    // was about, or to the "My family" button when there is none.
    if (mine && !chip.hidden) chip.focus({ preventScroll: true });
    else if (myFamily && !familyChip.hidden) familyChip.focus({ preventScroll: true });
  }
  const act = (text, then) => button(text, () => { closeCard(); then(); });

  function welcome(s, f, died, familyDied, away) {
    const p = s?.person, who = p ? { village: s.village, id: p.id, name: p.name } : null;
    const fam = f?.family;
    let lines = mergeAway(s?.away || [], f?.away || []);
    // The heading paragraphs below already say a person or a family
    // died, so the list must not say it again, and the heading counts
    // toward the six lines: at most six text lines in total.
    if (familyDied && fam) lines = lines.filter(l => !/have died out/.test(l.text));
    const headings = (died && p ? 1 : 0) + (familyDied && fam ? 1 : 0);
    if (headings) lines = lines.slice(0, 6 - headings);
    const list = make('ul');
    let about = '';
    for (const l of lines) {
      const item = make('li', {}, ...(l.when ? [make('time', {}, l.when)] : []), l.text);
      if (about && l.about !== about) item.className = 'first';
      about = l.about;
      list.append(item);
    }
    const next = p && !p.alive ? s.family.filter(k => k.alive).slice(0, 3) : [];
    const title = away ? 'While you were away' : familyDied && !p ? 'The ' + fam.name + ' have died out' : p ? 'News of ' + p.name : 'News of the ' + fam.name + ' family';
    const actions = [];
    if (p) actions.push(act(p.alive ? 'Go to ' + p.name : 'Read the life story', () => open(who)));
    actions.push(...next.map(k => act('Follow ' + k.name + ' (' + k.as + ')', () => adopt({ village: s.village, id: k.id, name: k.name }))));
    if (fam) actions.push(act('Show the ' + fam.name + ' family', () => window.showFamilyTree?.(fam.id)));
    if (!p && !next.length) actions.push(act('Pick a family', openFamilyPicker));
    if (p && !p.alive && !next.length && !fam) actions.push(act('Pick somebody new', pickNew));
    openCard(title, // or it happened before their eyes
      ...(died && p ? [make('p', {}, p.name + ' is no longer alive. The whole life story is still here to read.')] : []),
      ...(familyDied && fam ? [make('p', {}, 'The ' + fam.name + ' have died out: ' + fam.last_name + ' was the last, on day ' + fam.last_day + '. The family tree is still here to read — the story that is left of them.')] : []),
      list,
      make('div', { className: 'do' }, ...actions));
    onClose = () => {
      if (s && mine?.id === p.id) { mine.seen = s.tick; store(); }
      if (f && myFamily?.id === fam.id) { myFamily.seen = f.tick; storeFamily(); }
    };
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
    onClose = () => { mine = myState = null; store(); myFamily = familyState = null; storeFamily(); publishFamilyMark(); };
  }

  function familyStartedAgain() {
    const name = myFamily?.name || 'that family';
    openCard('A new beginning',
      make('p', {}, 'This village was started again, so the ' + name + ' family is not here any more.'),
      make('p', {}, 'New people live here now. Would you like to choose another family?'),
      make('div', { className: 'do' }, act('Choose a family', openFamilyPicker)));
    onClose = () => { myFamily = familyState = null; storeFamily(); publishFamilyMark(); };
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
    if (card.hidden && !away && lastTick) {
      if (mine) { mine.seen = lastTick; store(); }
      if (myFamily) { myFamily.seen = lastTick; storeFamily(); }
    }
  }
  window.addEventListener('pagehide', leave);
  document.addEventListener('visibilitychange', () => {
    if (document.hidden) return leave();
    card.hidden = true; picker.hidden = true; // one that nobody closed comes back with what is new by now
    away = true;
    checkedAt = 0;
  });
  // Escape goes back one step in the villager's panel, in the
  // capture phase so it wins over app.js's close-the-inspector
  // handler: the away card or the family chooser first, then the
  // panel itself. A story opened from a family tree is left to
  // families.js, which sends Escape back to the families list.
  // Going back one step from a villager's panel shows the villager
  // list and gives the focus to the villager's row there; only the
  // x button (or a second Escape, from the list) closes the panel
  // and returns the focus to Inspector.
  document.addEventListener('keydown', e => {
    if (e.key !== 'Escape') return;
    // A drawer opened on top of the panel (Families from the
    // family-name button, Discoveries) takes the first Escape: its
    // own handler goes one step back from there.
    if (!document.getElementById('families')?.hidden || !document.getElementById('discoveries')?.hidden) return;
    if (!card.hidden) {
      e.preventDefault(); e.stopImmediatePropagation(); closeCard(); return;
    }
    if (!picker.hidden) {
      e.preventDefault(); e.stopImmediatePropagation(); closePicker(); return;
    }
    if (document.getElementById('treeBack')) return; // families.js: back to the list
    if (!document.getElementById('person').hidden && (selected != null || shown)) {
      e.preventDefault(); e.stopImmediatePropagation();
      const id = selected;
      if (id != null) {
        // The row lives in the list tab, so the panel has to show
        // that tab before the row can take focus; focusing it while
        // the list was hidden dropped the focus to Inspector.
        inspector(true, 'list');
        const row = document.getElementById('vrow-' + id);
        if (row) row.focus({ preventScroll: true });
        else byId('inspect').focus({ preventScroll: true });
      } else {
        inspector(false);
        byId('inspect').focus({ preventScroll: true });
      }
    }
  }, true);
  // Another tab of this browser chose somebody else.
  window.addEventListener('storage', e => {
    if (e.key === KEY) {
      const old = mine?.id;
      load();
      if (mine?.id !== old) { myState = null; onClose = null; card.hidden = true; }
    } else if (e.key === FKEY) {
      const old = myFamily?.id;
      loadFamily();
      publishFamilyMark();
      if (myFamily?.id !== old) { familyState = null; onClose = null; card.hidden = true; }
    } else return;
    drawButtons();
  });
  drawButtons();
})();

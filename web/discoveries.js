// Discoveries: what the village has found, and when. The list comes from
// GET /api/discoveries, which sends a hint only for what is not found
// yet. What has been seen is kept in this browser only: a finding that
// came since the last look is marked new until the page is closed again.
// There are no accounts, and looking changes nothing in the village.
(() => {
  const KEY = 'oe-discoveries';
  const POLL = 1000; // milliseconds between two looks at the list

  let stored = null, memoryOnly = false;
  function load() {
    if (memoryOnly) return;
    try { stored = JSON.parse(localStorage.getItem(KEY)); } catch { stored = null; }
    if (typeof stored?.village !== 'string' || !Array.isArray(stored.seen) ||
        !stored.seen.every(k => typeof k === 'string')) stored = null;
  }
  function store() {
    try {
      if (stored) localStorage.setItem(KEY, JSON.stringify(stored));
      else localStorage.removeItem(KEY);
    } catch { memoryOnly = true; }
  }
  load();

  const byId = id => document.getElementById(id);
  const make = (tag, props = {}, ...children) => {
    const node = Object.assign(document.createElement(tag), props);
    node.append(...children); // strings become text, never HTML
    return node;
  };
  const box = byId('discoveries');
  if (!box) return;
  const btn = byId('discoveriesBtn'), closeBtn = byId('discoveriesClose');
  const count = byId('discoveriesCount'), headingCount = byId('discoveriesHeadingCount');
  const list = byId('discoveriesList');

  let open = false, lastData = null, lastVillage = null;
  let snapshot = null;     // the keys that were seen when this look began
  let snapshotPending = false; // no poll had landed yet when this look began
  let pendingStored = undefined; // what was stored when this look began

  const foundKeys = data => data.discoveries.filter(d => d.found).map(d => d.key);

  // A village that is not the one stored has no look yet: everything it
  // has found is simply there, not new. The same village keeps its look.
  // The snapshot is what was seen when the look began, not what the first
  // poll after opening happens to bring back: a finding that arrives while
  // the list is open must stay new even if it is in that first response.
  function takeSnapshot(data, baseline) {
    if (baseline && baseline.village === data.village) {
      snapshot = new Set(baseline.seen);
    } else if (!stored || stored.village !== data.village) {
      snapshot = new Set(foundKeys(data));
      stored = { village: data.village, seen: [...snapshot] };
      store();
    } else {
      snapshot = new Set(stored.seen);
    }
  }

  function draw(data) {
    lastData = data;
    if (data.village !== lastVillage) {
      lastVillage = data.village;
      snapshotPending = true; // the look for this village has not begun
    }
    if (snapshotPending && open) {
      takeSnapshot(data, pendingStored);
      snapshotPending = false;
      pendingStored = undefined;
    }
    const text = data.found + ' of ' + data.possible;
    if (count) count.textContent = text;
    if (headingCount) headingCount.textContent = text;
    if (!open) return;
    // The poll redraws the list every second; keep the person's own
    // scroll position instead of letting replaceChildren reset it.
    const keepScroll = box.scrollTop;
    const nodes = data.discoveries.map(d => {
      if (d.found) {
        const kids = [make('strong', {}, d.name), make('time', {}, d.when)];
        if (snapshot && !snapshot.has(d.key)) kids.push(make('span', { className: 'new' }, 'New'));
        if (d.by) kids.push(make('p', { className: 'by' }, 'Found by ' + d.by + (d.forgotten ? '. Nobody living knows it any more.' : '.')));
        if (d.description) kids.push(make('p', {}, d.description));
        return make('li', { className: 'found' }, ...kids);
      }
      return make('li', { className: 'unfound' }, make('span', { className: 'unknown' }, '???'), make('p', { className: 'hint' }, d.hint));
    });
    list.replaceChildren(...nodes);
    box.scrollTop = keepScroll;
  }

  function ask() {
    fetch('/api/discoveries').then(r => {
      if (!r.ok) throw new Error('discoveries ' + r.status);
      return r.json();
    }).then(draw).catch(() => {}); // the server is not up yet
  }

  function openPage() {
    open = true;
    box.hidden = false;
    btn.setAttribute('aria-expanded', 'true');
    // Take the snapshot now, from the last poll before this look: what was
    // already found is not new, and what arrives after this click is.
    // Waiting for the first poll after opening would let an arrival in
    // that response count as already seen.
    if (lastData) {
      takeSnapshot(lastData);
      snapshotPending = false;
      pendingStored = undefined;
    } else {
      // No poll has landed yet: remember what was stored when the look
      // began, so the first response cannot widen it with arrivals.
      pendingStored = stored ? { village: stored.village, seen: [...stored.seen] } : null;
      snapshot = null;
      snapshotPending = true;
    }
    ask();
    closeBtn.focus();
  }
  function closePage() {
    open = false;
    box.hidden = true;
    btn.setAttribute('aria-expanded', 'false');
    if (lastData) { // closing is having seen it
      stored = { village: lastData.village, seen: foundKeys(lastData) };
      store();
    }
    btn.focus();
  }
  btn.addEventListener('click', () => (open ? closePage : openPage)());
  closeBtn.addEventListener('click', closePage);
  document.addEventListener('keydown', e => {
    if (open && e.key === 'Escape') closePage();
  });
  // Going away counts as having seen what the page showed.
  window.addEventListener('pagehide', () => {
    if (lastData) {
      stored = { village: lastData.village, seen: foundKeys(lastData) };
      store();
    }
  });
  // Another tab writing the stored look does not change this look's
  // snapshot: dropping it would un-mark findings that arrived while open.
  window.addEventListener('storage', e => {
    if (e.key === KEY) load();
  });

  ask();
  setInterval(ask, POLL);
})();

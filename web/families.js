// Families: the list of every family name of the village, the
// living first, biggest on top, then the ones that died out, and
// the tree of one family — generations from its first people down,
// couples beside each other, children under their parents. Both
// come from GET /api/families and GET /api/family-tree; it is for
// watching only, and looking changes nothing in the village.
// Choosing a family opens its tree; choosing somebody in the tree
// opens their life story, with a way back to the tree.
(() => {
  const POLL = 1000; // milliseconds between two looks at the list

  const byId = id => document.getElementById(id);
  const make = (tag, props = {}, ...children) => {
    const node = Object.assign(document.createElement(tag), props);
    node.append(...children); // strings become text, never HTML
    return node;
  };
  const box = byId('families'); // a <wa-drawer>: sheet on a phone, at the side on a wide window
  if (!box) return; // wa.js upgrades it a moment later; whenWa waits for that
  const panel = byId('familiesPanel'); // the scrollable inside of the drawer
  if (!panel) return;
  const btn = byId('familiesBtn'), closeBtn = byId('familiesClose');
  // Panel code opens a drawer by setting its `open` property, not by
  // calling show() (see web/wa.js). `hidden` is kept in step so the
  // checks and the rest of the page see the same open/closed state
  // as before; it is only set again once the drawer has closed.
  let focusBtnOnHide = true, hiding = false;
  // The button that opened the drawer, when it is not the Families
  // button in the header (the family-name button in a villager's
  // panel): closing gives the focus back to it, not to the header.
  let returnFocusId = null;
  // wa-drawer always calls showModal(), which puts the rest of the
  // page behind a backdrop and makes it inert — the header included.
  // On a wide window the panel stands at the side below the header
  // and the header buttons must stay usable, so there the drawer's
  // dialog is shown without a modal: showModal is shimmed to show()
  // for this drawer only, while the window is wide. A phone sheet
  // keeps the modal backdrop and its light dismissal.
  let showModalShimmed = false;
  const ensureDesktopDialog = () => {
    if (showModalShimmed || !customElements.get('wa-drawer')) return;
    if (document.documentElement.clientWidth < 700) return;
    const orig = HTMLDialogElement.prototype.showModal;
    HTMLDialogElement.prototype.showModal = function () {
      if (this.getRootNode()?.host === box && document.documentElement.clientWidth >= 700) return this.show();
      return orig.call(this);
    };
    showModalShimmed = true;
  };
  const placementFor = () => document.documentElement.clientWidth < 700 ? 'bottom' : 'end';
  const openDrawer = () => {
    ensureDesktopDialog();
    // A hide already under way finishes by setting open back to
    // false, so reopening mid-hide would be stomped: wait it out.
    if (hiding) {
      const reopen = () => { box.removeEventListener('wa-after-hide', reopen); openDrawer(); };
      box.addEventListener('wa-after-hide', reopen);
      return;
    }
    box.placement = placementFor();
    box.hidden = false;
    box.open = true;
  };
  // Placement is a property of the window, not of the opening: the
  // drawer decides its shape (side panel vs sheet from below, and
  // modal vs not) from `placement` and from whether showModal()
  // was used, both fixed when the drawer opened. Without this, an
  // open panel keeps the wide-window side panel on a phone (running
  // past the bottom of the window) or a full-width bar when widened
  // back. On crossing the 700px line while open, move it to the
  // placement for the new size and re-show the underlying dialog
  // the way a fresh opening at that size would: modal on a phone,
  // plain on a wide window (the showModal shim above only takes
  // effect for drawers opened while wide, so close and show again
  // here; the component keeps its listeners and its `open` state
  // through the re-show). Within one side of the line nothing
  // changes, so dragging a corner does not churn the dialog.
  window.addEventListener('resize', () => {
    if (!open || hiding || box.hidden || !customElements.get('wa-drawer')) return;
    const want = placementFor();
    if (box.placement === want) return;
    box.placement = want;
    const dialog = box.shadowRoot?.querySelector('dialog');
    if (!dialog?.open || dialog.matches(':modal') === (want === 'bottom')) return;
    const active = document.activeElement;
    const focusId = active && box.contains(active) && active.id && active.id !== 'families' ? active.id : null;
    try {
      dialog.close();
      if (want === 'bottom') dialog.showModal(); // narrow: the shim passes through
      else dialog.show(); // wide: non-modal, header stays usable
    } catch { /* the placement above already moves the panel */ }
    if (focusId && document.activeElement?.id !== focusId) {
      document.getElementById(focusId)?.focus({ preventScroll: true });
    }
  });
  const closeDrawer = () => { hiding = true; box.open = false; };
  box.addEventListener('wa-after-hide', () => {
    hiding = false;
    // A hide that was already under way when the drawer reopened
    // (Escape from a story) must not hide the reopened drawer.
    if (box.open) return;
    // The drawer may have closed itself (Escape, the backdrop):
    // closePage never ran, so keep the page's view of it in step,
    // or the next Families-button click would think it is still
    // open and close it again. `suspended` stays: openLife sets it
    // after closing, for the Escape-from-a-story path.
    open = false; view = 'list'; highlight = 0;
    box.classList.remove('tree');
    btn.setAttribute('aria-expanded', 'false');
    box.hidden = true;
    // Focus returns to the button that opened the drawer — the
    // family-name button, when Families was opened from a villager's
    // panel, and the Families button in the header otherwise —
    // except when a life story is taking the focus.
    if (focusBtnOnHide) {
      const opener = returnFocusId ? document.getElementById(returnFocusId) : null;
      if (opener && opener.getClientRects().length) {
        // A family-name button rebuilt by a poll throws on focus()
        // until its wa-button shadow has rendered.
        try { opener.focus({ preventScroll: true }); } catch {
          requestAnimationFrame(() => {
            if ((document.activeElement === document.body || document.activeElement === document.documentElement) && opener.isConnected) {
              try { opener.focus({ preventScroll: true }); } catch { /* not rendered yet */ }
            }
          });
        }
      } else btn.focus();
    }
    returnFocusId = null;
    focusBtnOnHide = true;
  });
  box.addEventListener('wa-after-show', () => {
    if (view === 'list') highlight ? focusFamilyRow(highlight) : closeBtn.focus();
  });
  const whenWa = fn => customElements.get('wa-drawer') ? fn() : customElements.whenDefined('wa-drawer').then(fn);
  const headingCount = byId('familiesHeadingCount');
  const list = byId('familiesList');
  const treeBox = byId('familyTree'), treeName = byId('familyTreeName'), treeCount = byId('familyTreeCount');
  const treeScroll = byId('familyTreeScroll'), treeInner = byId('familyTreeInner');
  const backBtn = byId('familyTreeBack');
  if (!treeBox || !treeScroll || !treeInner || !backBtn) return;

  let open = false, view = 'list', lastData = null, highlight = 0, treeId = 0, treeVillage = '';
  // On a phone the Families box closes when a tree person opens a life
  // story, so the box looks closed by choice. `suspended` remembers
  // the family whose tree was closed that way, so Escape can still
  // go back to the list, as it does on a desktop.
  let suspended = 0;
  let highlightScrolled = false; // the highlighted row is scrolled to once per opening


  function draw(data) {
    lastData = data;
    const alive = data.families.filter(f => !f.died_out).length;
    if (headingCount) headingCount.textContent = alive + ' alive · ' + (data.families.length - alive) + ' died out';
    if (!open || view !== 'list') return; // the tree keeps its own look
    // The list refreshes every second, but OEList.sync keeps the row
    // of the same family and patches only what changed, so focus
    // stays on the row a keyboard user is tabbing through and the
    // panel keeps its scroll position.
    const items = [];
    let lastAlive = true;
    for (const f of data.families) {
      if (f.died_out && lastAlive) { items.push({ divider: true }); lastAlive = false; }
      items.push(f);
    }
    window.OEList.sync(list, items, {
      key: item => item.divider ? 'divider:died-out' : 'family:' + item.id,
      scrollEl: panel,
      build(item) {
        if (item.divider) {
          const li = make('li', { className: 'divider' });
          li.append(make('wa-divider', {}), make('span', {}, 'Died out'));
          return li;
        }
        const row = make('wa-button', { className: 'family-row', id: 'family-row-' + item.id, tabIndex: 0,
          appearance: 'filled-outlined', variant: 'neutral', onclick: () => openTree(item.id) });
        const li = make('li', { id: 'family-' + item.id }, row);
        return li;
      },
      update(li, item) {
        if (item.divider) return;
        const row = li.firstElementChild;
        row.setAttribute('aria-label', item.name + ', ' + item.alive + ' alive, ' + item.ever + ' ever, since day ' + item.since_day);
        li.className = item.died_out ? 'died-out' : 'alive';
        const setText = (sel, text) => { const el = row.querySelector(sel); if (el && el.textContent !== text) el.textContent = text; };
        let strong = row.querySelector('strong');
        if (!strong) { strong = make('strong', {}); row.prepend(strong); }
        setText('strong', item.name);
        let count = row.querySelector('.count');
        if (!count) { count = make('span', { className: 'count' }); row.append(count); }
        setText('.count', item.alive + ' alive · ' + item.ever + ' ever');
        let when = row.querySelector('time');
        if (!when) { when = make('time', {}); row.append(when); }
        setText('time', 'since day ' + item.since_day);
        // A wa-badge slotted inside a wa-button becomes a corner
        // overlay, not an inline label, so it sits beside the row
        // button inside the same <li>, on the row's own line.
        const badge = li.querySelector('.here');
        if (item.id === highlight && !badge) {
          li.append(make('wa-badge', { className: 'here', variant: 'neutral', appearance: 'filled-outlined' }, 'this family'));
        } else if (item.id !== highlight && badge) badge.remove();
        let note = li.querySelector('p');
        if (item.died_out) {
          const text = 'last was ' + item.last_name + ', day ' + item.last_day;
          if (!note) { note = make('p', {}); note.setAttribute('data-for', String(item.id)); li.append(note); }
          if (note.textContent !== text) note.textContent = text;
        } else if (note) note.remove();
      },
    });
    if (highlight && !highlightScrolled) {
      highlightScrolled = true;
      const row = byId('family-row-' + highlight);
      if (row) row.scrollIntoView({ block: 'nearest' });
    }
  }

  function ask() {
    fetch('/api/families').then(r => {
      if (!r.ok) throw new Error('families ' + r.status);
      return r.json();
    }).then(draw).catch(() => {}); // the server is not up yet
  }

  function showList() {
    view = 'list';
    box.classList.remove('tree');
    treeBox.hidden = true;
    list.hidden = false;
    if (lastData) draw(lastData);
    else ask();
  }

  function openPage(id = 0, returnFocus = null) {
    whenWa(() => {
      returnFocusId = returnFocus || null;
      suspended = 0;
      highlight = id || 0;
      highlightScrolled = false;
      open = true;
      box.classList.remove('tree');
      btn.setAttribute('aria-expanded', 'true');
      openDrawer();
      showList();
    });
  }
  function closePage(focusBtn = true) {
    suspended = 0;
    open = false;
    view = 'list';
    highlight = 0;
    box.classList.remove('tree');
    btn.setAttribute('aria-expanded', 'false');
    focusBtnOnHide = focusBtn;
    if (!focusBtn) returnFocusId = null; // a life story is taking the focus
    box.hidden = true; // at once, so the panel under it is usable while the drawer fades
    closeDrawer(); // the focus return follows on wa-after-hide
  }

  // The tree: one fetch, drawn once until somebody goes back.
  function openTree(id) {
    if (!id) return;
    treeId = id;
    fetch('/api/family-tree?family=' + id).then(r => {
      if (!r.ok) throw new Error('family tree ' + r.status);
      return r.json();
    }).then(data => {
      if (!open || treeId !== id) return;
      treeVillage = data.village || '';
      view = 'tree';
      box.classList.add('tree');
      list.hidden = true;
      treeBox.hidden = false;
      treeName.textContent = data.family.name;
      const total = data.generations.reduce((n, row) => n + row.length, 0);
      const count = (n, one, many) => n + ' ' + (n === 1 ? one : many);
      treeCount.textContent = count(total, 'person', 'people') + ' · ' + count(data.generations.length, 'generation', 'generations');
      drawTree(data);
      treeScroll.scrollTop = treeScroll.scrollLeft = 0;
      backBtn.focus();
    }).catch(() => {}); // the server is not up yet
  }
  window.openFamilies = openPage; // the villager panel's family button
  window.showFamilyTree = id => { // the life story's way back
    // Let go of the story first: on a desktop the tree stays beside
    // the panel, so a story nobody cleared would sit there over the
    // tree the person came back to.
    window.leaveLife?.();
    suspended = 0;
    highlight = id || 0;
    highlightScrolled = false;
    open = true;
    btn.setAttribute('aria-expanded', 'true');
    openDrawer();
    openTree(id);
  };
  function focusFamilyRow(id) {
    const row = byId('family-row-' + id);
    if (!row) { closeBtn.focus(); return; }
    // A row just built through OEList.sync throws on focus() until
    // its wa-button shadow has rendered; retry on the next frame
    // if the focus was lost in the meantime.
    try { row.focus(); } catch {
      requestAnimationFrame(() => {
        if ((document.activeElement === document.body || document.activeElement === document.documentElement) && row.isConnected) {
          try { row.focus(); } catch { /* not rendered yet */ }
        }
      });
    }
  }
  btn.addEventListener('click', () => (open ? closePage : openPage)());
  closeBtn.addEventListener('click', () => closePage());
  // The drawer's modal trap lets one Tab slip to the page body when
  // leaving the last row, so keep Tab inside the panel ourselves:
  // past the last focusable goes to the first, before the first
  // goes to the last.
  document.addEventListener('keydown', e => {
    if (e.key !== 'Tab' || !open) return;
    const items = [...panel.querySelectorAll('#familiesClose, #familyTreeBack, #familiesList .family-row, #familyTreeInner .tree-node, #familyTreeScroll')]
      .filter(el => !el.closest('[hidden]') && el.getClientRects().length);
    if (!items.length) return;
    if (e.shiftKey && document.activeElement === items[0]) { e.preventDefault(); items[items.length - 1].focus(); }
    else if (!e.shiftKey && document.activeElement === items[items.length - 1]) { e.preventDefault(); items[0].focus(); }
  });
  backBtn.addEventListener('click', () => { showList(); focusFamilyRow(treeId); });
  // Capture phase, so this runs before the drawer's own document
  // keydown handler (added when the drawer opens): the two listeners
  // sit on the same node, so stopPropagation alone would not stop
  // the drawer's handler, and it would close the drawer on the same
  // Escape this step back is meant to use.
  document.addEventListener('keydown', e => {
    if (e.key !== 'Escape') return;
    if (open) {
      if (view === 'tree') {
        // Leave the story, if one is open over the tree: a story
        // nobody cleared would sit in the panel, or come back with
        // the next state poll, while the list is on screen. This
        // step back is ours, so the drawer's own Escape handling
        // must not also close the drawer.
        e.preventDefault();
        e.stopImmediatePropagation();
        window.leaveLife?.();
        showList();
        focusFamilyRow(treeId);
      }
      // In the list the drawer itself handles Escape: it closes and
      // returns focus to the button that opened it.
      return;
    }
    // A phone closed the box to show a tree person's story. Escape
    // goes back to the list of families, as on a desktop, and only
    // then does the next Escape close it — provided the story is
    // still on screen, so a story closed by hand does not bring
    // the families back.
    if (suspended && document.querySelector('#treeBack, #life h3')) {
      // Reopening here must not let this same Escape reach the
      // drawer's own Escape handling, which would close the drawer
      // it has just opened.
      e.preventDefault();
      e.stopImmediatePropagation();
      const id = suspended;
      suspended = 0;
      window.leaveLife?.();
      highlight = id;
      highlightScrolled = false;
      open = true;
      btn.setAttribute('aria-expanded', 'true');
      openDrawer();
      showList();
      focusFamilyRow(id);
    }
  }, true);

  function drawTree(data) {
    const inTree = new Set();
    for (const row of data.generations) for (const p of row) inTree.add(p.id);
    const nodes = [];
    const place = new Map(); // person id -> the button, for the links
    // Every parent set whose lines cross a generation needs its own
    // horizontal lane in the gaps above and below that generation's
    // heading (drawLinks), so widen those gaps to fit the lanes —
    // the gaps in families.css only fit one.
    const genIndex = new Map();
    data.generations.forEach((row, gi) => row.forEach(p => genIndex.set(p.id, gi)));
    const crossing = data.generations.map(() => new Set()); // generation -> parent-set keys crossing it
    data.generations.forEach(row => row.forEach(p => {
      const key = [...(p.parents || [])].sort((a, b) => a - b).join('+');
      if (!key) return;
      for (const pid of p.parents || []) {
        const pg = genIndex.get(pid), cg = genIndex.get(p.id);
        if (pg === undefined || cg === undefined || cg <= pg) continue;
        for (let g = pg + 1; g <= cg; g++) crossing[g].add(key);
      }
    }));
    const gapFor = n => n > 1 ? (n + 1) * 6 + 'px' : null;
    data.generations.forEach((row, gi) => {
      const gen = make('div', { className: 'gen' });
      const above = gi + 1 < data.generations.length ? gapFor(crossing[gi + 1].size) : null;
      if (above) gen.style.marginBottom = above;
      const label = make('p', { className: 'gen-label' }, 'Generation ' + ((row[0]?.generation ?? gi) + 1));
      const below = gapFor(crossing[gi].size);
      if (below) label.style.marginBottom = below;
      gen.append(label);
      const genRow = make('div', { className: 'gen-row' });
      let unit = null, unitLast = -1;
      const flush = () => {
        if (unit) { if (unit.children.length <= 1) unit.className = 'single'; genRow.append(unit); unit = null; }
      };
      row.forEach((p, idx) => {
        const isPartner = unit && p.partners?.includes(unitLast);
        if (!isPartner) flush();
        if (!unit) unit = make('div', { className: 'couple' });
        const b = make('wa-button', { className: 'tree-node' + (p.alive ? '' : ' dead') + (p.forgotten ? ' forgotten' : ''),
          id: 'tree-' + p.id, tabIndex: 0, 'aria-label': p.name + (p.alive ? ', alive' : ', died') + (p.forgotten ? ', forgotten by the book' : '') + ', generation ' + p.generation,
          appearance: 'filled-outlined', variant: 'neutral', onclick: () => openLife(p) });
        b.append(make('span', { className: 'who' }, p.name));
        b.append(make('span', { className: 'when' }, p.alive ? 'alive' : (p.forgotten ? 'forgotten' : 'died')));
        const external = (p.parent_names || []).some((name, i) => !p.parents?.[i]);
        if (external || (p.parents || []).some(id => !inTree.has(id))) {
          const names = (p.parent_names || []).filter(Boolean);
          if (names.length) b.append(make('span', { className: 'parents' }, 'child of ' + names.join(' and ')));
        }
        unit.append(b);
        place.set(p.id, b);
        unitLast = p.id;
        if (idx === row.length - 1) flush();
      });
      gen.append(genRow);
      nodes.push(gen);
    });
    treeInner.replaceChildren(...nodes);
    requestAnimationFrame(() => drawLinks(data, place));
  }

  // Links inside the scrolling box: a line from each parent down to
  // each child, and a dashed line between partners in the same row.
  // Measured in the box, so they scroll with the tree.
  // A parent-to-child line does not go straight down: a heading is
  // a solid band across its text, so a straight line at the child's
  // x would vanish behind it (and behind any person in a generation
  // in between). Instead the line travels generation by generation
  // in the gaps — above a heading, below it, and between rows —
  // detouring to the side of a heading when its x lies under the
  // text, and into a gap between person boxes when it must cross
  // a row on the way to a child further down. Every segment then
  // stays in open space, clear of headings and of person boxes.
  // The horizontal runs take a lane of their own for each parent
  // set crossing that generation: two couples' lines at one height
  // would merge into a single line, and a child would look like
  // either couple's. Parents of one child share a lane — that is
  // the couple's own line, and drawTree widened the gaps to fit
  // the lanes of every generation.
  function drawLinks(data, place) {
    if (!treeInner.isConnected) return;
    const base = treeInner.getBoundingClientRect();
    const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    svg.setAttribute('class', 'links');
    svg.setAttribute('width', treeInner.scrollWidth);
    svg.setAttribute('height', treeInner.scrollHeight);
    svg.setAttribute('aria-hidden', 'true');
    const rectOf = b => {
      const r = b.getBoundingClientRect();
      // Inside the scrollable box: positions relative to the inner
      // content, which already moves with the scroll.
      return { x: r.left - base.left + r.width / 2, y: r.top - base.top + r.height / 2,
        top: r.top - base.top, bottom: r.top - base.top + r.height,
        left: r.left - base.left, right: r.right - base.left };
    };
    const center = rectOf;
    // One entry per .gen, in the same order as data.generations:
    // the heading band and the person boxes of that row.
    const gens = [...treeInner.querySelectorAll('.gen')].map(gen => ({
      label: rectOf(gen.querySelector('.gen-label')),
      nodes: [...gen.querySelectorAll('.tree-node')].map(rectOf),
    }));
    const genIndex = new Map();
    data.generations.forEach((row, gi) => row.forEach(p => genIndex.set(p.id, gi)));
    // The nearest x that crosses a row without entering a person
    // box: a gap between two boxes, or the empty space to the right
    // of the last one when the row is narrower than the tree.
    const gapX = (nodes, x) => {
      if (!nodes.some(nd => x > nd.left - 2 && x < nd.right + 2)) return x;
      const candidates = [];
      for (let i = 0; i + 1 < nodes.length; i++) {
        const gap = (nodes[i].right + nodes[i + 1].left) / 2;
        if (gap > nodes[i].right + 2 && gap < nodes[i + 1].left - 2) candidates.push(gap);
      }
      const last = nodes[nodes.length - 1];
      if (last.right + 8 < treeInner.scrollWidth) candidates.push(last.right + 8);
      if (!candidates.length) return x;
      return candidates.reduce((best, c) => Math.abs(c - x) < Math.abs(best - x) ? c : best);
    };
    // One lane per parent set crossing each generation, in the
    // order the sets first appear; both parents of a child and all
    // of a couple's children share the couple's lane.
    const lanes = data.generations.map(() => new Map());
    data.generations.forEach(row => row.forEach(p => {
      const key = [...(p.parents || [])].sort((a, b) => a - b).join('+');
      if (!key) return;
      for (const pid of p.parents || []) {
        const pg = genIndex.get(pid), cg = genIndex.get(p.id);
        if (pg === undefined || cg === undefined || cg <= pg) continue;
        for (let g = pg + 1; g <= cg; g++) if (!lanes[g].has(key)) lanes[g].set(key, lanes[g].size);
      }
    }));
    const path = (a, b, key) => {
      const p = document.createElementNS('http://www.w3.org/2000/svg', 'path');
      const pg = genIndex.get(a.id), cg = genIndex.get(b.id);
      const pts = [[a.x, a.bottom]];
      let curX = a.x, curY = a.bottom;
      const push = (x, y) => {
        if (x !== curX || y !== curY) pts.push([x, y]);
        curX = x; curY = y;
      };
      if (pg === undefined || cg === undefined || cg <= pg || !gens[pg] || !gens[cg]) {
        // Fallback for a pair with no row geometry: the old mid lane.
        const mid = (a.bottom + b.top) / 2;
        push(a.x, mid); push(b.x, mid); push(b.x, b.top);
      } else {
        for (let g = pg + 1; g <= cg; g++) {
          const lane = lanes[g].get(key) ?? 0;
          if (g > pg + 1) {
            // Crossing the row above: move, in the gap below its
            // heading, into a gap between its person boxes.
            push(gapX(gens[g - 1].nodes, curX), curY);
          }
          push(curX, gens[g].label.top - (6 + lane * 6)); // the gap above the heading
          if (curX >= gens[g].label.left - 4 && curX <= gens[g].label.right + 4)
            push(gens[g].label.right + 8, curY); // to the side of the heading
          push(curX, gens[g].label.bottom + (6 + lane * 6)); // the gap below the heading
          if (g === cg) { push(b.x, curY); push(b.x, b.top); }
        }
      }
      p.setAttribute('d', `M ${pts[0][0]} ${pts[0][1]}` + pts.slice(1).map(pt => ` L ${pt[0]} ${pt[1]}`).join(''));
      svg.append(p);
    };
    for (const row of data.generations) {
      for (const p of row) {
        const child = place.get(p.id);
        if (!child) continue;
        const c = { ...center(child), id: p.id };
        const key = [...(p.parents || [])].sort((a, b) => a - b).join('+');
        for (const pid of p.parents || []) {
          const parent = place.get(pid);
          if (parent) path({ ...center(parent), id: pid }, c, key);
        }
        for (const pid of p.partners || []) {
          const partner = place.get(pid);
          if (partner && pid > p.id && partner.getBoundingClientRect().top === child.getBoundingClientRect().top) {
            const a = center(child), b = center(partner);
            // Below both boxes, in the gap before the next generation:
            // inside a box the link (z-index 0) would sit behind the
            // solid box (z-index 1) and show only in the gaps, and a
            // line through the middle would cross the name.
            const y = Math.max(a.bottom, b.bottom) + 6;
            const l = document.createElementNS('http://www.w3.org/2000/svg', 'path');
            l.setAttribute('d', `M ${a.x} ${y} L ${b.x} ${y}`);
            l.setAttribute('class', 'partner');
            svg.append(l);
          }
        }
      }
    }
    if (svg.childNodes.length) treeInner.prepend(svg);
  }

  function openLife(p) {
    if (typeof window.openLife !== 'function') return;
    // The drawer is modal: it would cover the inspector panel that
    // the life story opens in, so let go of it first, on a phone
    // and on a wide window alike. The story's "Back to the family
    // tree" button (familyTreeReturn) opens it again, and Escape
    // goes back to the list through `suspended`.
    closePage(false); // no focus return: the story takes the focus
    suspended = treeId;
    window.familyTreeReturn = { familyId: treeId, personId: p.id };
    window.openLife({ village: treeVillage, id: p.id, name: p.name });
  }

  ask();
  setInterval(ask, POLL);
})();

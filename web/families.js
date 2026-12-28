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
  const box = byId('families');
  if (!box) return;
  const btn = byId('familiesBtn'), closeBtn = byId('familiesClose');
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
  let drawnKey = ''; // the list last drawn: a poll that brings it back must not rebuild it

  function draw(data) {
    lastData = data;
    const alive = data.families.filter(f => !f.died_out).length;
    if (headingCount) headingCount.textContent = alive + ' alive · ' + (data.families.length - alive) + ' died out';
    if (!open || view !== 'list') return; // the tree keeps its own look
    // A poll that brings back the same list must not rebuild it:
    // rebuilding destroys the row a keyboard user is tabbing through,
    // so focus falls to the page body and the next Tab restarts at
    // the top instead of moving on. (person.js keeps its focus the
    // same way.) A changed list, or a new highlight, still redraws.
    const key = JSON.stringify(data.families) + '|' + highlight;
    if (key === drawnKey) return;
    drawnKey = key;
    // The poll redraws the list every second; keep the person's own
    // scroll position, instead of letting replaceChildren reset it
    // (and instead of scrolling back to the highlighted row each poll).
    // Keep the focused row too: a redraw that drops focus makes Tab
    // restart from the body, even when the list itself has changed.
    const keepScroll = box.scrollTop;
    const focused = document.activeElement;
    const focusId = focused && list.contains(focused) && focused.id?.startsWith('family-row-') ? focused.id : '';
    const nodes = [];
    let lastAlive = true;
    for (const f of data.families) {
      if (f.died_out && lastAlive) {
        nodes.push(make('li', { className: 'divider' }, 'Died out'));
        lastAlive = false;
      }
      const row = make('button', { type: 'button', className: 'family-row', id: 'family-row-' + f.id,
        'aria-label': f.name + ', ' + f.alive + ' alive, ' + f.ever + ' ever, since day ' + f.since_day,
        onclick: () => openTree(f.id) });
      row.append(make('strong', {}, f.name));
      if (f.id === highlight) row.append(make('span', { className: 'here' }, 'this family'));
      row.append(make('span', { className: 'count' }, f.alive + ' alive · ' + f.ever + ' ever'));
      row.append(make('time', {}, 'since day ' + f.since_day));
      nodes.push(make('li', { className: f.died_out ? 'died-out' : 'alive', id: 'family-' + f.id }, row));
      if (f.died_out) {
        const note = make('p', {}, 'last was ' + f.last_name + ', day ' + f.last_day);
        note.setAttribute('data-for', String(f.id));
        nodes[nodes.length - 1].append(note);
      }
    }
    list.replaceChildren(...nodes);
    box.scrollTop = keepScroll;
    if (highlight && !highlightScrolled) {
      highlightScrolled = true;
      const row = byId('family-row-' + highlight);
      if (row) row.scrollIntoView({ block: 'nearest' });
    }
    if (focusId) {
      const row = byId(focusId);
      if (row) row.focus({ preventScroll: true });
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

  function openPage(id = 0) {
    suspended = 0;
    highlight = id || 0;
    highlightScrolled = false;
    open = true;
    box.hidden = false;
    btn.setAttribute('aria-expanded', 'true');
    showList();
    closeBtn.focus();
  }
  function closePage() {
    suspended = 0;
    open = false;
    view = 'list';
    highlight = 0;
    box.hidden = true;
    box.classList.remove('tree');
    btn.setAttribute('aria-expanded', 'false');
    btn.focus();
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
      box.hidden = false;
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
    box.hidden = false;
    btn.setAttribute('aria-expanded', 'true');
    openTree(id);
  };
  function focusFamilyRow(id) {
    const row = byId('family-row-' + id);
    if (row) row.focus(); else closeBtn.focus();
  }
  btn.addEventListener('click', () => (open ? closePage : openPage)());
  closeBtn.addEventListener('click', closePage);
  backBtn.addEventListener('click', () => { showList(); focusFamilyRow(treeId); });
  document.addEventListener('keydown', e => {
    if (e.key !== 'Escape') return;
    if (open) {
      if (view === 'tree') {
        // Leave the story, if one is open over the tree: a story
        // nobody cleared would sit in the panel, or come back with
        // the next state poll, while the list is on screen.
        window.leaveLife?.();
        showList();
        focusFamilyRow(treeId);
      } else closePage();
      return;
    }
    // A phone closed the box to show a tree person's story. Escape
    // goes back to the list of families, as on a desktop, and only
    // then does the next Escape close it — provided the story is
    // still on screen, so a story closed by hand does not bring
    // the families back.
    if (suspended && document.querySelector('#treeBack, #life h3')) {
      const id = suspended;
      suspended = 0;
      window.leaveLife?.();
      highlight = id;
      highlightScrolled = false;
      open = true;
      box.hidden = false;
      btn.setAttribute('aria-expanded', 'true');
      showList();
      focusFamilyRow(id);
    }
  });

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
        const b = make('button', { type: 'button', className: 'tree-node' + (p.alive ? '' : ' dead') + (p.forgotten ? ' forgotten' : ''),
          id: 'tree-' + p.id, 'aria-label': p.name + (p.alive ? ', alive' : ', died') + (p.forgotten ? ', forgotten by the book' : '') + ', generation ' + p.generation,
          onclick: () => openLife(p) });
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
            // In the bottom padding of the boxes, below every line of
            // text: a line through the middle would cross the name.
            const y = Math.min(a.bottom, b.bottom) - 3;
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
    // On a phone the Families box is viewport-anchored and would
    // cover the inspector panel that the life story opens in, so
    // let go of it first; the story's "Back to the family tree"
    // button (familyTreeReturn) opens it again. On a desktop the
    // panel sits beside the map, so the tree stays visible.
    if (document.documentElement.clientWidth < 700) {
      closePage();
      suspended = treeId; // Escape goes back to the list from the story
    }
    window.familyTreeReturn = { familyId: treeId, personId: p.id };
    window.openLife({ village: treeVillage, id: p.id, name: p.name });
  }

  ask();
  setInterval(ask, POLL);
})();

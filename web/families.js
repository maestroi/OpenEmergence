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

  function draw(data) {
    lastData = data;
    const alive = data.families.filter(f => !f.died_out).length;
    if (headingCount) headingCount.textContent = alive + ' alive · ' + (data.families.length - alive) + ' died out';
    if (!open || view !== 'list') return; // the tree keeps its own look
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
    if (highlight) {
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

  function openPage(id = 0) {
    highlight = id || 0;
    open = true;
    box.hidden = false;
    btn.setAttribute('aria-expanded', 'true');
    showList();
    closeBtn.focus();
  }
  function closePage() {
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
      treeCount.textContent = total + ' people · ' + data.generations.length + ' generations';
      drawTree(data);
      treeScroll.scrollTop = treeScroll.scrollLeft = 0;
      backBtn.focus();
    }).catch(() => {}); // the server is not up yet
  }
  window.openFamilies = openPage; // the villager panel's family button
  window.showFamilyTree = id => { // the life story's way back
    highlight = id || 0;
    open = true;
    box.hidden = false;
    btn.setAttribute('aria-expanded', 'true');
    openTree(id);
  };
  btn.addEventListener('click', () => (open ? closePage : openPage)());
  closeBtn.addEventListener('click', closePage);
  backBtn.addEventListener('click', () => { showList(); const row = byId('family-row-' + treeId); if (row) row.focus(); else closeBtn.focus(); });
  document.addEventListener('keydown', e => {
    if (!open || e.key !== 'Escape') return;
    if (view === 'tree') { showList(); const row = byId('family-row-' + treeId); if (row) row.focus(); }
    else closePage();
  });

  function drawTree(data) {
    const inTree = new Set();
    for (const row of data.generations) for (const p of row) inTree.add(p.id);
    const nodes = [];
    const place = new Map(); // person id -> the button, for the links
    data.generations.forEach((row, gi) => {
      const gen = make('div', { className: 'gen' });
      gen.append(make('p', { className: 'gen-label' }, 'Generation ' + ((row[0]?.generation ?? gi) + 1)));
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
  function drawLinks(data, place) {
    if (!treeInner.isConnected) return;
    const base = treeInner.getBoundingClientRect();
    const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    svg.setAttribute('class', 'links');
    svg.setAttribute('width', treeInner.scrollWidth);
    svg.setAttribute('height', treeInner.scrollHeight);
    svg.setAttribute('aria-hidden', 'true');
    const center = b => {
      const r = b.getBoundingClientRect();
      // Inside the scrollable box: positions relative to the inner
      // content, which already moves with the scroll.
      return { x: r.left - base.left + r.width / 2, y: r.top - base.top + r.height / 2, top: r.top - base.top, bottom: r.top - base.top + r.height };
    };
    const path = (a, b, cls) => {
      const p = document.createElementNS('http://www.w3.org/2000/svg', 'path');
      const mid = (a.bottom + b.top) / 2;
      p.setAttribute('d', `M ${a.x} ${a.bottom} L ${a.x} ${mid} L ${b.x} ${mid} L ${b.x} ${b.top}`);
      if (cls) p.setAttribute('class', cls);
      svg.append(p);
    };
    for (const row of data.generations) {
      for (const p of row) {
        const child = place.get(p.id);
        if (!child) continue;
        const c = center(child);
        for (const pid of p.parents || []) {
          const parent = place.get(pid);
          if (parent) path(center(parent), c);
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
    window.familyTreeReturn = { familyId: treeId, personId: p.id };
    window.openLife({ village: treeVillage, id: p.id, name: p.name });
  }

  ask();
  setInterval(ask, POLL);
})();

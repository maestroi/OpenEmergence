// Families, part 1: the list of every family name of the village, the
// living first, biggest on top, then the ones that died out. The list
// comes from GET /api/families; it is for watching only, and looking
// changes nothing in the village. Choosing a family opens its story in
// a later part — for now the list is the whole page, and the family
// button in a villager's panel opens it on that family.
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

  let open = false, lastData = null, highlight = 0;

  function draw(data) {
    lastData = data;
    const alive = data.families.filter(f => !f.died_out).length;
    const text = alive + ' alive · ' + (data.families.length - alive) + ' died out';
    if (headingCount) headingCount.textContent = text;
    if (!open) return;
    const nodes = [];
    let lastAlive = true;
    for (const f of data.families) {
      if (f.died_out && lastAlive) {
        nodes.push(make('li', { className: 'divider' }, 'Died out'));
        lastAlive = false;
      }
      const kids = [make('strong', {}, f.name)];
      if (f.id === highlight) kids.push(make('span', { className: 'here' }, 'this family'));
      kids.push(make('span', { className: 'count' }, f.alive + ' alive · ' + f.ever + ' ever'));
      kids.push(make('time', {}, 'since day ' + f.since_day));
      if (f.died_out) kids.push(make('p', {}, 'last was ' + f.last_name + ', day ' + f.last_day));
      nodes.push(make('li', { className: f.died_out ? 'died-out' : 'alive', id: 'family-' + f.id }, ...kids));
    }
    list.replaceChildren(...nodes);
    if (highlight) {
      const row = byId('family-' + highlight);
      if (row) row.scrollIntoView({ block: 'nearest' });
    }
  }

  function ask() {
    fetch('/api/families').then(r => {
      if (!r.ok) throw new Error('families ' + r.status);
      return r.json();
    }).then(draw).catch(() => {}); // the server is not up yet
  }

  function openPage(id = 0) {
    highlight = id || 0;
    open = true;
    box.hidden = false;
    btn.setAttribute('aria-expanded', 'true');
    ask();
    closeBtn.focus();
  }
  function closePage() {
    open = false;
    highlight = 0;
    box.hidden = true;
    btn.setAttribute('aria-expanded', 'false');
    btn.focus();
  }
  window.openFamilies = openPage; // the villager panel's family button
  btn.addEventListener('click', () => (open ? closePage : openPage)());
  closeBtn.addEventListener('click', closePage);
  document.addEventListener('keydown', e => {
    if (open && e.key === 'Escape') closePage();
  });

  ask();
  setInterval(ask, POLL);
})();

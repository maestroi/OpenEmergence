// Conversations: two who talk get a small sign over the map; tapping it, or
// following one of them, opens what they say (/api/talk). Uses app.js's state,
// views, app, mapScale, width, height, selected and following. Whatever the
// server sends goes on the page as text.
const talkSigns = new Map(); // key of a conversation -> its button
const talksSeen = new Set(); // following somebody opens each of them once
let talkOpen = null; // the key of the conversation in the box
const talkBox = element('section', '', 'talk');
talkBox.id = 'talk';
talkBox.hidden = true;
talkBox.setAttribute('aria-label', 'Conversation');
const talkTitle = element('strong', '');
const talkClose = element('button', '×');
talkClose.setAttribute('aria-label', 'Close conversation');
const talkLines = element('div', '', 'lines');
talkLines.setAttribute('role', 'log');
const talkHead = element('div', '', 'head');
talkHead.append(talkTitle, talkClose);
talkBox.append(talkHead, talkLines);
mapWrap.append(talkBox);
talkClose.addEventListener('click', () => { talkOpen = null; talkBox.hidden = true; });

const talkKey = t => [state.map, t.a, t.b, t.since].join(' ');
const pause = ms => new Promise(done => setTimeout(done, ms));

async function openTalk(t) {
  const key = talkKey(t);
  talksSeen.add(key);
  if (talkOpen === key) return;
  talkOpen = key;
  const named = id => state.villagers.find(v => v.id === id)?.name || '';
  const first = named(t.a);
  whyReset();
  byId('why').textContent = '';
  talkTitle.textContent = first + ' and ' + named(t.b);
  const note = element('p', 'Listening…', 'note');
  talkLines.replaceChildren(note);
  talkBox.hidden = false;
  let lines = [];
  try {
    lines = (await (await fetch(`/api/talk?a=${t.a}&b=${t.b}`)).json()).lines;
  } catch { /* said below */ }
  if (talkOpen !== key) return; // closed, or another one was opened meanwhile
  if (!lines.length) {
    note.textContent = 'They have just stopped talking.';
    return;
  }
  note.remove();
  for (const l of lines) {
    const p = element('p', '', l.who === first ? 'one' : 'two');
    p.append(element('strong', l.who), ' ' + l.words);
    talkLines.append(p);
    talkLines.scrollTop = talkLines.scrollHeight;
    await pause(900 + 40*l.words.length); // time to read it
    if (talkOpen !== key) return;
  }
}

// A sign stands above the heads of its two, and moves with them.
function placeSigns() {
  requestAnimationFrame(placeSigns);
  if (!state || !app.stage || !width) return;
  const talks = state.talks || [];
  const now = new Set(talks.map(talkKey));
  for (const [key, sign] of talkSigns) {
    if (!now.has(key)) { sign.remove(); talkSigns.delete(key); }
  }
  const placed = [];
  for (const t of talks) {
    const a = views.get(t.a)?.c, b = views.get(t.b)?.c;
    if (!a || !b) continue;
    const key = talkKey(t);
    let sign = talkSigns.get(key);
    if (!sign) {
      sign = element('button', '', 'talk-sign');
      sign.append(element('span', '…'));
      const names = [t.a, t.b].map(id => state.villagers.find(v => v.id === id)?.name);
      sign.setAttribute('aria-label', 'Listen to ' + names.join(' and '));
      sign.addEventListener('click', () => openTalk(t));
      mapWrap.insertBefore(sign, talkBox);
      talkSigns.set(key, sign);
    }
    sign.setAttribute('aria-pressed', String(key === talkOpen));
    let x = app.stage.x + (a.x + b.x)/2*mapScale;
    let y = app.stage.y + (Math.min(a.y, b.y) - 1.5*TILE)*mapScale - 12;
    const in3d = document.body.classList.contains('view3d') && window.__oe3d;
    if (in3d) { // the 3D view has a camera of its own
      const [p, q] = [t.a, t.b].map(id => in3d.headOf(id));
      if (!p || !q) { sign.hidden = true; continue; }
      x = (p.x + q.x)/2; y = Math.min(p.y, q.y) - 16;
    }
    // the name of the selected one stands there already
    if (!in3d && (selected === t.a || selected === t.b)) y -= 26;
    for (let i = 0; i < placed.length; i++) { // above the signs that are in its way
      const p = placed[i];
      if (Math.abs(p.x-x) < 34 && Math.abs(p.y-y) < 26) { y = p.y - 26; i = -1; }
    }
    // Above a heart, tear or flame too: a sign that is laid blind
    // would cover the picture badges() has just placed clear.
    for (let tries = 0; !in3d && tries < 10; tries++) {
      let hit = null;
      for (const view of views.values()) {
        const icon = view.reactIcon;
        if (!icon?.visible) continue;
        let b; try { b = icon.getBounds(); } catch { continue; }
        if (Math.abs(b.x + b.width / 2 - x) < b.width / 2 + 12 &&
            Math.abs(b.y + b.height / 2 - y) < b.height / 2 + 12) { hit = b.y; break; }
      }
      if (hit === null) break;
      y = hit - 12;
    }
    sign.hidden = x < 0 || x > width || y < 0 || y > height;
    if (sign.hidden) continue;
    placed.push({x, y});
    sign.style.transform = `translate(${Math.round(x)}px,${Math.round(y)}px) translate(-50%,-50%)`;
    if (following && (selected === t.a || selected === t.b) && !talksSeen.has(key)) openTalk(t);
  }
}
placeSigns();

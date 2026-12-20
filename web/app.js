// OpenEmergence page script: polls /api/state and draws the world with the
// vendored PixiJS — the only renderer (GOAL.md Success 1; PLAN M1a rung-1
// ruling: the hand-written canvas look-alikes are gone).
const TILE = 16, N = 64;

// Spectator toolbar and inspector.
const clock = document.getElementById('clock');
const paceEl = document.getElementById('pace'); // M6a (GOAL.md L6): the current pace
const pauseBtn = document.getElementById('pause');
const speedSel = document.getElementById('speed');
const feedEl = document.getElementById('feed');
const selEl = document.getElementById('sel');
const modelEl = document.getElementById('model');
const deathsEl = document.getElementById('deaths');
const savedEl = document.getElementById('saved');
let selected = null; // selected villager id, kept across polls
let paused = false;

const byId = id => document.getElementById(id);
const panel = byId('panel');
const more = byId('more');
const mapWrap = byId('mapwrap');
let currentTab = 'events';

function inspector(open, tab = currentTab) {
  currentTab = tab;
  panel.hidden = !open;
  byId('inspect').setAttribute('aria-expanded', String(open));
  for (const id of ['events','person']) {
    byId(id).hidden = id !== tab;
    byId(id + 'Tab').setAttribute('aria-selected', String(id === tab));
  }
  layoutMap();
}
byId('inspect').addEventListener('click', () => inspector(panel.hidden));
byId('close').addEventListener('click', () => inspector(false));
for (const tab of ['events','person']) {
  byId(tab + 'Tab').addEventListener('click', () => inspector(true, tab));
}
window.addEventListener('pointerdown', e => {
  if (!more.contains(e.target)) more.open = false;
});
window.addEventListener('keydown', e => {
  if (e.key !== 'Escape') return;
  if (more.open) more.open = false;
  else inspector(false);
});

function element(tag, text, className) {
  const node = document.createElement(tag);
  node.className = className;
  node.textContent = text;
  return node;
}

let lastFeed;
function renderFeed(s) {
  const lines = s.feed || [];
  // Feed strings omit dialogue. Match recent talk decisions newest first,
  // and display words only when the speaker remembers saying them.
  const talks = new Map();
  for (const v of s.villagers || []) {
    for (const d of v.last || []) {
      if (d.action !== 'talk') continue;
      const key = v.name + ': talk (' + d.reason + ')';
      const memory = v.memories?.find(m => m.tick === d.tick && m.text.startsWith('told '));
      if (!talks.has(key)) talks.set(key, []);
      talks.get(key).push(memory ? v.name + ' ' + memory.text : null);
    }
  }
  const key = JSON.stringify([lines, ...talks]);
  if (key === lastFeed) return;
  lastFeed = key;
  const rows = lines.slice().reverse().map(line => {
    const talk = /: talk\b/i.test(line);
    const notable = / died:|: (give|harvest)\b|fallback:|\brain\b/i.test(line);
    const row = element('p', '', talk ? 'talk' : notable ? 'notable' : '');
    const message = line.replace(/ \((?:stub|model|routine|plan)\)$/, '');
    const dialogue = talk && talks.get(message)?.pop();
    if (dialogue) row.appendChild(element('strong', dialogue, ''));
    else if (talk || notable) row.appendChild(element('strong', talk ? 'Conversation' : 'Notable', ''));
    row.appendChild(element('span', line.replace(': move_to ', ': walking '), dialogue ? 'context' : ''));
    return row;
  });
  feedEl.replaceChildren(...rows);
}

// M2a (GOAL "How a person uses it"): the model panel — `stub` with no model
// URL, else the last game day's decision shares and the live request numbers
// (open/waiting/average reply time). Updates with the rest of the page.
function renderModel(s) {
  const m = s.model || {};
  if (m.mode === 'stub' || !m.mode) { modelEl.textContent = 'stub'; return; }
  const sh = m.shares || {};
  modelEl.textContent = 'model ' + (sh.model || 0) + '% · routine ' + (sh.routine || 0) +
    '% · fallback ' + (sh.fallback || 0) + '% · open ' + (m.open || 0) +
    ' · waiting ' + (m.waiting || 0) + ' · ' + Math.round(m.avg_reply_ms || 0) + ' ms';
}

// M5 (GOAL outcome 6): deaths stay listed in the panel — "Ana died:
// starved (tick 261)", oldest first. Blank while nobody died.
function renderDeaths(s) {
  const ds = s.deaths || [];
  deathsEl.textContent = ds.map(d => d.name + ' died: ' + d.cause + ' (tick ' + d.tick + ')').join('\n');
}

// M4 (GOAL.md L8): hunger/energy/health as bars — 10 cells, filled =
// value/10 (needs are 0–100, GOAL.md L24) — plus carry, current action and
// the last 10 decisions with the reason each gave.
function needBar(value) {
  const n = Math.max(0, Math.min(10, Math.round((value || 0) / 10)));
  return '█'.repeat(n) + '░'.repeat(10 - n) + ' ' + (value || 0);
}

function renderSel(s) {
  const v = (s.villagers || []).find(x => x.id === selected);
  if (!v) { selEl.textContent = ''; return; }

  const portrait = element('span', '', 'portrait');
  const p = art.people;
  const index = p.characters[v.id % p.characters.length] + p.down + p.idle[0];
  const [w,h] = p.size.map(n => n*2);
  Object.assign(portrait.style, {
    width:w+'px', height:h+'px', backgroundImage:'url(/art/'+p.file+')',
    backgroundSize:p.columns*w+'px auto',
    backgroundPosition:-(index%p.columns)*w+'px '+(-Math.floor(index/p.columns)*h)+'px'
  });
  const title = element('div', '', 'title');
  title.appendChild(portrait);
  const identity = element('div', v.name, '');
  const action = v.thinking ? 'thinking…' : v.action === 'move_to' ? 'walking' : v.action;
  identity.appendChild(element('span', action + ' · carry ' + v.carry, 'action'));
  title.appendChild(identity);
  const nodes = [title];
  for (const label of ['Hunger','Energy','Health']) {
    const row = element('div', label + ' ', 'need');
    row.appendChild(element('span', needBar(v[label.toLowerCase()]), 'bar'));
    nodes.push(row);
  }
  const heading = text => nodes.push(element('div', text, 'heading'));
  const entry = text => nodes.push(element('div', text, 'entry'));
  if (v.plan?.goal) {
    heading('Plan: ' + v.plan.goal);
    (v.plan.steps || []).forEach((st,i) => {
      const mark = i === v.plan.current ? '> ' : '  ';
      entry(mark + (i+1) + '. ' + st.action + (st.target ? ' ' + st.target : '') +
        (st.why ? ' — ' + st.why : ''));
    });
  }
  if (v.last?.length) heading('Recent activity');
  for (const d of (v.last || []).slice(-10).reverse()) {
    const activity = d.action === 'move_to' ? 'walking' : d.action;
    entry('t' + d.tick + '  ' + activity + (d.reason ? ' · ' + d.reason : ''));
  }
  if (v.memories?.length) heading('Memories');
  for (const m of v.memories || []) entry('t' + m.tick + ' ' + m.text);
  if (v.relations?.length) heading('Relationships');
  for (const r of v.relations || []) {
    entry(r.kind + ' ' + r.name + ' ' + (r.score >= 0 ? '+' : '') + r.score);
  }
  selEl.replaceChildren(...nodes);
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
  }).catch(() => { /* server not up yet */ });
});

const RAIN_COLOR = '#85c1e9', RAIN_DROPS = 96;
const MAP_PX = N * TILE;
const views = new Map();
let state, mapG, groundG, villagersL, rainG, night, fieldL;
let landscape, harvest;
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
  width = mapWrap.clientWidth;
  height = mapWrap.clientHeight;
  if (!width || !height) return;
  app.renderer.resize(width, height);
  mapScale = zoom || Math.min(width, height) / MAP_PX;
  app.stage.scale.set(mapScale);
  positionCamera();
  // Refresh Pixi's hit-test transforms before the next pointer event.
  app.render();
  byId('level').textContent = Math.round(mapScale * 100) + '%';
  byId('fit').setAttribute('aria-pressed', String(!zoom));
}
window.addEventListener('resize', layoutMap);
let drag;
function cameraControls(canvas) {
  function change(z, x = width/2, y = height/2) {
    z = Math.max(0, Math.min(4, z));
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

function place(layer, sheet, index, x, y, label) {
  const sprite = new PIXI.Sprite(sheet.frames[index]);
  sprite.label = label;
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

function trails(s) {
  const roads = new Set(), bridges = crossings(s.tiles), crops = new Set(s.field?.map(at));
  const open = i => s.tiles[i] === 0 && !crops.has(i);
  s.tiles.forEach((t,i) => {
    if (!open(i)) return;
    if ([1,-1,N,-N,N-1,N+1,-N-1,-N+1].some(d => crops.has(i+d))) roads.add(i);
  });
  // Flood out from the farm once, then trace the shortest approaches.
  const queue = [...roads], parent = new Map();
  for (let k=0; k<queue.length; k++) {
    const i=queue[k], x=i%N, y=Math.floor(i/N);
    for (const j of [cell(x-1,y),cell(x+1,y),cell(x,y-1),cell(x,y+1)]) {
      if (!open(j) || roads.has(j) || parent.has(j)) continue;
      parent.set(j,i);
      queue.push(j);
    }
  }
  for (const [i,frame] of bridges) {
    const step = frame === art.meadow.across ? 1 : N;
    for (let j=i; parent.has(j); j=parent.get(j)) roads.add(j);
    for (const sign of [-1,1]) {
      for (let d=1; d<=3; d++) {
        const j = i+d*step*sign;
        if (!open(j) || (step===1 && Math.floor(i/N)!==Math.floor(j/N))) break;
        roads.add(j);
      }
    }
  }
  return {roads,bridges};
}

function variation(i) {
  const mixed = Math.imul(i+1, 0x9e3779b1);
  return Math.imul(mixed ^ (mixed >>> 16), 0x85ebca6b) >>> 0;
}

function terrain(s) {
  ripples.length = 0;
  const {meadow,grove,edges,details} = art;
  const {roads,bridges} = trails(s);
  s.tiles.forEach((t,i) => {
    // Stable visual variation, independent of the world's RNG.
    const n = variation(i);
    const g = meadow.grass;
    place(mapG,meadow,g[n%100 < 6 ? 9+n%2 : n%9],px(i),foot(i),['grass','forest','river'][t]);
    if (t===1) place(villagersL,grove,grove.trees[n%grove.trees.length],px(i)+n%5-2,foot(i),'tree');
  });
  // Shift the transition grid by half a cell. All four neighbouring
  // centres contribute to a single rounded corner, including diagonals.
  for (let y=0;y<=N;y++) for (let x=0;x<=N;x++) {
    const corners = [cell(x-1,y-1),cell(x,y-1),cell(x-1,y),cell(x,y)];
    const mask = test => corners.reduce((m,i,k) => test(i) ? m | (1<<k) : m,0);
    const path = mask(i => roads.has(i));
    const water = mask(i => s.tiles[i]===2 || bridges.has(i));
    if (path) place(mapG,edges,edges.path+path,x*TILE,y*TILE,'trail');
    if (water) place(mapG,edges,edges.water+water,x*TILE,y*TILE,'bank');
  }
  s.tiles.forEach((t,i) => {
    const n = variation(i);
    if (t===2 && n%3===0) {
      ripples.push(place(mapG,details,details.waves[0],px(i),foot(i),'ripple'));
    }
    if (!t && !roads.has(i) && s.tiles[i+1]===2 && n%3===0)
      place(mapG,details,details.reeds,px(i)+5,foot(i),'reeds');
    if (roads.has(i) && n%3!==0)
      place(mapG,details,details.gravel,px(i),foot(i),'gravel');
  });
  const crops = new Set(s.field?.map(at));
  for (const i of crops) {
    if (!crops.has(i-N) && (!crops.has(i-1) || !crops.has(i+1)))
      place(mapG,details,details.fence,px(i),foot(i)-TILE,'fence');
  }
  for (const [i,frame] of bridges) {
    place(mapG,meadow,frame,px(i),foot(i),'bridge');
    place(mapG,details,details.posts,px(i),foot(i),'posts');
  }
}

function drawMap(s) {
  if (!mapG) return;
  const hour = parseInt(s.time,10);
  byId('time').className = hour>=22 || hour<6 ? 'night' : '';
  night.alpha = hour>=22 || hour<6 ? .34 : hour===21 || hour===6 ? .15 : 0;
  const key = JSON.stringify([s.seed,s.tiles,s.field?.map(at)]);
  if (key !== landscape) {
    landscape = key;
    harvest = null;
    mapG.removeChildren().forEach(o => o.destroy());
    villagersL.children.slice().filter(o => o.label==='tree').forEach(o => o.destroy());
    terrain(s);
  }
  const status = JSON.stringify([s.field,s.bushes]);
  if (harvest === status) return;
  harvest = status;
  villagersL.children.slice().filter(o => o.label==='berries' || o.label==='bush').forEach(o => o.destroy());
  fieldL.removeChildren().forEach(o => o.destroy());
  for (const f of s.field || []) {
    const kind = f.ripe ? 'ripe' : 'bare';
    place(fieldL,art.meadow,art.meadow[kind],px(at(f)),foot(at(f)),kind);
  }
  for (const b of s.bushes || []) {
    const kind = b.berries ? 'berries' : 'bush';
    place(villagersL,art.grove,art.grove[kind],px(at(b)),foot(at(b)),kind);
  }
}

// Selection (GOAL.md L8, PLAN M1b): tapping a villager selects it — every
// villager sprite is a PIXI.Container with eventMode 'static' and a
// pointertap listener, so a mouse click and a finger tap both select;
// tapping empty ground (the full-map groundG target) clears the selection.
function select(id) {
  if (drag?.moved) return;
  selected = id;
  if (id !== null) {
    inspector(true, 'person');
    byId('person').scrollTop = 0;
  }
  if (state) renderSel(state);
}

function villagerSprite(v) {
  const c = new PIXI.Container();
  const p = art.people;
  const base = p.characters[v.id % p.characters.length];
  const shadow = new PIXI.Graphics();
  shadow.ellipse(0,-1,7,2).fill({color:0x303443,alpha:.35});
  c.addChild(shadow);
  const body = place(c,p,base+p.down,0,0,'villager');
  const name = new PIXI.Text({text:v.name, style:{fontFamily:'sans-serif',fontSize:10,
    fill:'#fff6ce',stroke:{color:'#362639',width:3}}});
  name.anchor.set(.5,1);
  name.y = -p.anchor[1];
  name.visible = false;
  c.addChild(name);
  c.eventMode = 'static';
  c.cursor = 'pointer';
  c.hitArea = new PIXI.Rectangle(-TILE/2,-p.anchor[1],TILE,p.anchor[1]);
  c.addEventListener('pointertap', () => select(v.id));
  c.addEventListener('pointerover', () => { c.hovered = true; });
  c.addEventListener('pointerout', () => { c.hovered = false; });
  return {c,body,name,base,direction:p.down};
}

// Villagers glide between tiles: each poll sets a new target and the frame
// loop lerps the sprite's position from the last drawn spot (GOAL.md L6:
// move smoothly). The sprites themselves are created by syncSprites when
// the state first reports a villager.
const anim = new Map(); // villager id -> {fx, fy, tx, ty, t0}
let frameNo = 0;

function syncSprites(s) {
  if (!villagersL) return;
  for (const [id,view] of views) {
    if (!s.villagers.some(v => v.id === id)) {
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
}

function frame(now) {
  frameNo++;
  if (state && villagersL && rainG) {
    state.villagers.forEach(v => {
      const view = views.get(v.id);
      if (!view) return;
      const a = anim.get(v.id) || { fx: v.x, fy: v.y, tx: v.x, ty: v.y, t0: now };
      const k = Math.max(0, Math.min(1, (now - a.t0) / 450));
      const dx = a.tx-a.fx, dy = a.ty-a.fy;
      view.c.x = Math.round((a.fx+dx*k)*TILE)+TILE/2;
      view.c.y = view.c.zIndex = Math.round((a.fy+dy*k)*TILE)+TILE;
      const p = art.people;
      if (dx || dy) view.direction = Math.abs(dx)>Math.abs(dy)
        ? (dx>0 ? p.right : p.left) : (dy>0 ? p.down : p.up);
      const walking = k<1 && (dx || dy);
      const frames = walking ? p.walk : p.idle;
      const phase = walking ? k*frames.length : now/650+v.id*.37;
      view.body.texture = p.frames[view.base+view.direction+frames[Math.floor(phase)%frames.length]];
      view.name.visible = selected===v.id || view.c.hovered;
      view.name.scale.set(1/mapScale);
    });
    const waves = art.details.waves;
    ripples.forEach((sprite,i) => {
      sprite.texture = art.details.frames[waves[Math.floor(now/580+i)%waves.length]];
      sprite.alpha = .65 + .3*Math.sin(now/600+i);
    });
    rainG.clear();
    if (state.rain) { // GOAL.md: rain drawn while the state reports rain
      for (let i = 0; i < RAIN_DROPS; i++) {
        rainG.beginFill(RAIN_COLOR);
        rainG.rect((i * 53 + frameNo * 29) % (N * TILE - 4), (i * 97 + frameNo * 17) % (N * TILE - 8), 2, 6);
        rainG.endFill();
      }
    }
  }
  requestAnimationFrame(frame);
}

function poll() {
  fetch('/api/state').then(r => r.json()).then(s => {
    state = s;
    clock.textContent = 'Day ' + s.day + ' — ' + s.time; // GOAL.md L7: day + time of day
    // M6a (GOAL.md L6): the panel shows the current pace, e.g. `1 day = 4 min (auto)`.
    paceEl.textContent = (s.pace && s.pace.text) || '';
    if (s.pace && s.pace.mode === 'auto' && speedSel.value !== 'auto') speedSel.value = 'auto';
    renderFeed(s); // GOAL.md L7: event feed of latest decisions with reasons
    renderModel(s); // M2a: the model panel (stub or the day's shares)
    renderDeaths(s); // M5: deaths stay listed in the panel
    renderSel(s);  // selection follows the villager across polls
    drawMap(s);    // paint the static tile layer
    syncSprites(s); // one PIXI.Container sprite per villager
    s.villagers.forEach(v => {
      const a = anim.get(v.id);
      if (!a || a.tx !== v.x || a.ty !== v.y) {
        const fx = a ? a.tx : v.x, fy = a ? a.ty : v.y;
        anim.set(v.id, { fx, fy, tx: v.x, ty: v.y, t0: performance.now() });
      }
    });
  }).catch(() => { /* server not up yet */ });
  setTimeout(poll, 500);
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
  .then(loadArt)
  .then(() => {
    mapG = new PIXI.Container();
    fieldL = new PIXI.Container();
    night = new PIXI.Graphics();
    night.rect(0,0,MAP_PX,MAP_PX).fill(0x282858);
    groundG = new PIXI.Graphics();
    villagersL = new PIXI.Container();
    villagersL.sortableChildren = true;
    rainG = new PIXI.Graphics();
    // Empty-ground tap target (GOAL.md L8): a full-map hit area under the
    // villager sprites whose pointertap clears the selection. The fill is
    // invisible (alpha 0) — PixiJS hit-testing is geometric.
    groundG.beginFill('#222222', 0);
    groundG.rect(0, 0, N * TILE, N * TILE);
    groundG.endFill();
    groundG.eventMode = 'static';
    groundG.addEventListener('pointertap', () => select(null));
    app.stage.addChild(mapG);
    app.stage.addChild(fieldL);
    app.stage.addChild(groundG);
    app.stage.addChild(villagersL);
    app.stage.addChild(rainG);
    app.stage.addChild(night);
    cameraControls(app.canvas);
    mapWrap.appendChild(app.canvas);
    layoutMap(); // size the canvas to the map area before the first draw
    if (state) { drawMap(state); syncSprites(state); } // state may have arrived before init resolved
  })
  .catch(err => { console.error('pixi init failed:', err); });

requestAnimationFrame(frame);
poll();

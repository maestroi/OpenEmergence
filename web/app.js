// OpenEmergence page script: polls /api/state and draws the world with the
// vendored PixiJS — the only renderer (GOAL.md Success 1; PLAN M1a rung-1
// ruling: the hand-written canvas look-alikes are gone).
const TILE = 8, N = 64;

// Side panel (goal 1's desktop layout, unchanged): clock, Pause/Play, speed,
// Rain, Save, selection and feed.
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

function renderFeed(s) {
  feedEl.textContent = (s.feed || []).slice(-8).join('\n');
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
  const v = selected === null ? null : (s.villagers || []).find(x => x.id === selected);
  if (!v) { selEl.textContent = ''; return; }
  // M5b (GOAL.md L10): while the villager waits its model reply the panel
  // says `thinking…`; the action it keeps doing is the sim's business.
  const lines = [v.name + ': ' + (v.thinking ? 'thinking…' : v.action) + ' — carry ' + v.carry];
  lines.push('Hunger ' + needBar(v.hunger));
  lines.push('Energy ' + needBar(v.energy));
  lines.push('Health ' + needBar(v.health));
  // M2a (GOAL "Day plan"): the selected villager's today plan — the goal
  // line and its 3-6 steps, with the current step marked `>`.
  if (v.plan && v.plan.goal) {
    lines.push('Plan: ' + v.plan.goal);
    (v.plan.steps || []).forEach((st, i) => {
      const mark = i === v.plan.current ? '> ' : '  ';
      lines.push(mark + (i + 1) + '. ' + st.action +
        (st.target ? ' ' + st.target : '') +
        (st.why ? ' — ' + st.why : ''));
    });
  }
  (v.last || []).slice(-10).forEach(d => {
    lines.push('  t' + d.tick + ' ' + d.action + (d.reason ? ' (' + d.reason + ')' : ''));
  });
  // M4a (GOAL.md L9): the selected villager's memories, newest first.
  (v.memories || []).forEach(m => {
    lines.push('  t' + m.tick + ' ' + m.text);
  });
  // M4b (GOAL.md L9): the selected villager's friends and rivals with their
  // scores (≥30 a friend, ≤−30 a rival).
  (v.relations || []).forEach(r => {
    lines.push('  ' + r.kind + ' ' + r.name + ' ' + (r.score >= 0 ? '+' + r.score : '' + r.score));
  });
  selEl.textContent = lines.join('\n');
}

pauseBtn.addEventListener('click', () => {
  fetch(paused ? '/api/play' : '/api/pause', { method: 'POST' }).then(() => {
    paused = !paused;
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
  fetch('/api/rain', { method: 'POST' })
    .catch(() => { /* server not up yet */ });
});
// M5b (GOAL.md L10): the Save button writes the world to a file and shows
// the file's path in the panel.
document.getElementById('save').addEventListener('click', () => {
  fetch('/api/save', { method: 'POST' }).then(r => r.json()).then(d => {
    savedEl.textContent = 'saved: ' + (d.path || '');
  }).catch(() => { /* server not up yet */ });
});

// Tile kinds from the sim (grass, tree, water); bushes and field tiles are
// drawn on top from the state's bushes/field lists.
const TILE_COLORS = ['#3a7d2c', '#1f4d1f', '#2b5f8a'];
const VILLAGER_COLORS = ['#e8c34a', '#e07a5f', '#81b29a', '#f2cc8f', '#9a8ec7',
  '#d67dab', '#7fb3d5', '#b5e0a5', '#e59866', '#aeb6bf'];
// Rain on the map (GOAL.md L9): 96 droplet streaks per frame while the state
// reports rain — fixed count so the headless draw proof can assert it.
const RAIN_COLOR = '#85c1e9', RAIN_DROPS = 96;

// PixiJS layers (GOAL.md Success 1: PIXI.Application + PIXI.Graphics +
// PIXI.Text + PIXI.Container): mapG the static tile layer, redrawn only
// when the tick changes; groundG the full-map empty-ground tap target
// (eventMode 'static'); villagersL the villager sprites — one
// PIXI.Container per villager holding its body + PIXI.Text name; rainG
// the rain streaks, redrawn every frame while state.rain.
let mapG = null, groundG = null, villagersL = null, rainG = null;
const views = new Map(); // villager id -> { c: PIXI.Container, name: PIXI.Text }
let state = null, mapTick = -1;

// M2 (GOAL Success 2, DIRECTION): the canvas is the map area — a square the
// page sizes itself to (phone: the full width; desktop: the space left of
// the panel, capped by the viewport height) — and the stage is scaled so the
// whole 512-world-px map fills it: the item check's tap math
// (tile = canvas.width/64) lands on the right tile, and names stay readable
// because layoutMap renders them at a fixed screen size (NAME_PX).
const MAP_PX = N * TILE, NAME_PX = 11;
let mapScale = 1;

function layoutMap() {
  if (!app || !app.renderer) return;
  // fix item (measured 2026-12-19): size to the page's own layout width, not
  // window.innerWidth — under phone mobile emulation (390×844, dsf 2) active
  // at load, chromium reported innerWidth 600 while documentElement.clientWidth
  // and visualViewport.width were 390; a 600px canvas grew #mapwrap (the
  // container is align-items: flex-start, so it fits its content) and the page
  // gained horizontal scroll. clientWidth is the page width GOAL's "map fills
  // the page width" means; in ordinary browsers it equals innerWidth.
  const vw = (document.documentElement && document.documentElement.clientWidth) || window.innerWidth;
  const phone = vw < 700; // GOAL: a page narrower than 700 CSS px
  const side = phone ? vw
    : Math.min(vw - 200, window.innerHeight); // 200: panel + margins
  app.renderer.resize(side, side);
  mapScale = side / MAP_PX;
  app.stage.scale.set(mapScale);
  views.forEach(v => {
    v.name.style.fontSize = NAME_PX / mapScale;
    v.name.y = -6 / mapScale;
  });
}
window.addEventListener('resize', layoutMap);

function drawMap(s) {
  if (!mapG || s.tick === mapTick) return;
  mapTick = s.tick;
  mapG.clear();
  mapG.beginFill('#222');
  mapG.rect(0, 0, N * TILE, N * TILE);
  mapG.endFill();
  s.tiles.forEach((tl, i) => {
    mapG.beginFill(TILE_COLORS[tl] || '#000');
    mapG.rect((i % N) * TILE, Math.floor(i / N) * TILE, TILE, TILE);
    mapG.endFill();
  });
  (s.bushes || []).forEach(b => {
    mapG.beginFill('#274e13');
    mapG.circle(b.x * TILE + TILE / 2, b.y * TILE + TILE / 2, TILE * 0.4);
    mapG.endFill();
    if (b.berries > 0) {
      mapG.beginFill('#c0392b');
      mapG.circle(b.x * TILE + TILE / 2, b.y * TILE + TILE / 2, TILE * 0.18);
      mapG.endFill();
    }
  });
  (s.field || []).forEach(f => { // farm field tiles, once the world has one
    mapG.beginFill(f.ripe ? '#d4ac0d' : '#6e4b1f');
    mapG.rect(f.x * TILE, f.y * TILE, TILE, TILE);
    mapG.endFill();
  });
}

// Selection (GOAL.md L8, PLAN M1b): tapping a villager selects it — every
// villager sprite is a PIXI.Container with eventMode 'static' and a
// pointertap listener, so a mouse click and a finger tap both select;
// tapping empty ground (the full-map groundG target) clears the selection.
function select(id) {
  selected = id;
  if (state) renderSel(state);
}

// A villager sprite: a PIXI.Container with the coloured body and the
// PIXI.Text name over it (GOAL.md Success 1: villagers as PIXI.Container
// sprites with PIXI.Text names over them).
function villagerSprite(v) {
  const c = new PIXI.Container();
  const body = new PIXI.Graphics();
  body.beginFill(VILLAGER_COLORS[v.id % VILLAGER_COLORS.length]);
  body.circle(0, 0, TILE * 0.45);
  body.endFill();
  // Names render at a fixed screen size (readable on a phone, GOAL Success
  // 2): fontSize and the offset above the body divide by the map scale, and
  // anchor (0.5,1) centres the name over the villager. layoutMap keeps them
  // in step when the canvas resizes.
  const name = new PIXI.Text(v.name, { fontFamily: 'sans-serif', fontSize: NAME_PX / mapScale, fill: '#ffffff' });
  name.anchor.set(0.5, 1);
  name.x = 0;
  name.y = -6 / mapScale; // the name sits over the villager at a fixed screen offset
  c.addChild(body);
  c.addChild(name);
  c.eventMode = 'static'; // mouse click and finger tap both select (GOAL L8)
  // GOAL L8: "A tap within one tile of a villager counts, so a finger can
  // hit a villager on a small map" — the hit area is the villager's own
  // tile; adjacent tiles' areas only touch, they never overlap.
  c.hitArea = new PIXI.Rectangle(-TILE / 2, -TILE / 2, TILE, TILE);
  c.addEventListener('pointertap', () => select(v.id));
  return { c, name };
}

// Villagers glide between tiles: each poll sets a new target and the frame
// loop lerps the sprite's position from the last drawn spot (GOAL.md L6:
// move smoothly). The sprites themselves are created by syncSprites when
// the state first reports a villager.
const anim = new Map(); // villager id -> {fx, fy, tx, ty, t0}
let frameNo = 0;

function syncSprites(s) {
  if (!villagersL) return;
  s.villagers.forEach(v => {
    if (views.has(v.id)) return;
    const view = villagerSprite(v);
    view.c.x = v.x * TILE + TILE / 2;
    view.c.y = v.y * TILE + TILE / 2;
    views.set(v.id, view);
    villagersL.addChild(view.c);
  });
}

// M8a (GOAL "Villager names never draw on top of each other"): resolve the
// name layout in world units — each name keeps its spot above its villager
// unless that would overlap an already-placed name, in which case it moves up
// until it is clear (villagers-array order decides who is "later") — and
// record the laid-out boxes on window.__nameBoxes in viewport CSS px (PLAN
// contract) so the overlap check can see them.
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
        if (left < p.x + p.w && p.x < left + w && top < p.y + p.h && p.y < top + h) {
          top = p.y - h; // sit directly above the offender, then re-test
          moved = true;
        }
      }
    }
    name.y = top + h - view.c.y;
    placed.push({ x: left, y: top, w, h });
    boxes.push({
      x: rect.left + left * mapScale,
      y: rect.top + top * mapScale,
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
      const k = Math.min(1, (now - a.t0) / 450);
      view.c.x = (a.fx + (a.tx - a.fx) * k) * TILE + TILE / 2;
      view.c.y = (a.fy + (a.ty - a.fy) * k) * TILE + TILE / 2;
    });
    layoutNames();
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
  background: '#222222', antialias: false,
})
  .then(() => {
    mapG = new PIXI.Graphics();
    groundG = new PIXI.Graphics();
    villagersL = new PIXI.Container();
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
    app.stage.addChild(groundG);
    app.stage.addChild(villagersL);
    app.stage.addChild(rainG);
    document.getElementById('mapwrap').appendChild(app.canvas);
    layoutMap(); // size the canvas to the map area before the first draw
    if (state) { drawMap(state); syncSprites(state); } // state may have arrived before init resolved
  })
  .catch(err => { console.error('pixi init failed:', err); });

requestAnimationFrame(frame);
poll();

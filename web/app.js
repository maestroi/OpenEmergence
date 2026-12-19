// OpenEmergence page script: polls /api/state and draws the world with the
// vendored PixiJS — the only renderer (GOAL.md Success 1; PLAN M1a rung-1
// ruling: the hand-written canvas look-alikes are gone).
const TILE = 8, N = 64;

// Side panel (goal 1's desktop layout, unchanged): clock, Pause/Play, speed,
// Rain, Save, selection and feed.
const clock = document.getElementById('clock');
const pauseBtn = document.getElementById('pause');
const speedSel = document.getElementById('speed');
const feedEl = document.getElementById('feed');
const selEl = document.getElementById('sel');
const savedEl = document.getElementById('saved');
let selected = null; // selected villager id, kept across polls
let paused = false;

function renderFeed(s) {
  feedEl.textContent = (s.feed || []).slice(-8).join('\n');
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
  const lines = [v.name + ': ' + v.action + ' — carry ' + v.carry];
  lines.push('Hunger ' + needBar(v.hunger));
  lines.push('Energy ' + needBar(v.energy));
  lines.push('Health ' + needBar(v.health));
  (v.last || []).slice(-10).forEach(d => {
    lines.push('  t' + d.tick + ' ' + d.action + (d.reason ? ' (' + d.reason + ')' : ''));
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
// PIXI.Text): mapG is the static tile layer, redrawn only when the tick
// changes; liveG the villagers + rain, redrawn every frame; each villager's
// name is a PIXI.Text moved with it.
let mapG = null, liveG = null;
const nameTexts = new Map(); // villager id -> PIXI.Text
let state = null, mapTick = -1;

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

// Clicking a villager selects it (GOAL.md L8): the nearest villager whose
// tile centre lies within 1.5 tiles of the click point. (M1b replaces this
// canvas-level click with per-villager pointertap targets.)
function onMapClick(ev) {
  if (!state) return;
  const ox = ev.offsetX || 0, oy = ev.offsetY || 0;
  let best = null, bd = TILE * 1.5 * (TILE * 1.5);
  state.villagers.forEach(v => {
    const dx = v.x * TILE + TILE / 2 - ox, dy = v.y * TILE + TILE / 2 - oy;
    const d2 = dx * dx + dy * dy;
    if (d2 < bd) { bd = d2; best = v; }
  });
  selected = best ? best.id : null;
  renderSel(state);
}

// Villagers glide between tiles: each poll sets a new target and the frame
// loop lerps from the last drawn position (GOAL.md L6: move smoothly).
const anim = new Map(); // villager id -> {fx, fy, tx, ty, t0}
let frameNo = 0;

function frame(now) {
  frameNo++;
  if (liveG && state) {
    liveG.clear();
    state.villagers.forEach(v => {
      const a = anim.get(v.id) || { fx: v.x, fy: v.y, tx: v.x, ty: v.y, t0: now };
      const k = Math.min(1, (now - a.t0) / 450);
      const x = (a.fx + (a.tx - a.fx) * k) * TILE + TILE / 2;
      const y = (a.fy + (a.ty - a.fy) * k) * TILE + TILE / 2;
      liveG.beginFill(VILLAGER_COLORS[v.id % VILLAGER_COLORS.length]);
      liveG.circle(x, y, TILE * 0.35);
      liveG.endFill();
      let t = nameTexts.get(v.id);
      if (!t) {
        t = new PIXI.Text(v.name, { fontFamily: 'sans-serif', fontSize: 9, fill: '#ffffff' });
        nameTexts.set(v.id, t);
        app.stage.addChild(t);
      }
      t.x = x - 9;
      t.y = y - TILE * 0.55;
    });
    if (state.rain) {
      for (let i = 0; i < RAIN_DROPS; i++) {
        liveG.beginFill(RAIN_COLOR);
        liveG.rect((i * 53 + frameNo * 29) % (N * TILE - 4), (i * 97 + frameNo * 17) % (N * TILE - 8), 2, 6);
        liveG.endFill();
      }
    }
  }
  requestAnimationFrame(frame);
}

function poll() {
  fetch('/api/state').then(r => r.json()).then(s => {
    state = s;
    clock.textContent = 'Day ' + s.day + ' — ' + s.time; // GOAL.md L7: day + time of day
    renderFeed(s); // GOAL.md L7: event feed of latest decisions with reasons
    renderSel(s);  // selection follows the villager across polls
    drawMap(s);    // paint the static tile layer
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
const app = new PIXI.Application();
app.init({ width: N * TILE, height: N * TILE, background: '#222222', antialias: false })
  .then(() => {
    mapG = new PIXI.Graphics();
    liveG = new PIXI.Graphics();
    app.stage.addChild(mapG);
    app.stage.addChild(liveG);
    document.getElementById('layout').insertBefore(app.canvas, document.getElementById('panel'));
    app.canvas.addEventListener('click', onMapClick);
    if (state) drawMap(state); // state may have arrived before init resolved
  })
  .catch(err => { console.error('pixi init failed:', err); });

requestAnimationFrame(frame);
poll();

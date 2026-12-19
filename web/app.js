// OpenEmergence page script: polls /api/state and draws the 64x64 map and
// the villagers on a native canvas — hand-written Graphics/Text helpers and
// simple coloured shapes (GOAL.md L6; PLAN Rulings: nothing downloaded).
const cv = document.getElementById('map'), ctx = cv.getContext('2d');
const TILE = 8, N = 64;

// Hand-written PixiJS-shaped helpers: the item's Graphics/Text identifiers.
class Graphics {
  constructor(c) { this.c = c; }
  rect(x, y, w, h, color) { this.c.fillStyle = color; this.c.fillRect(x, y, w, h); }
  circle(x, y, r, color) { this.c.fillStyle = color; this.c.beginPath(); this.c.arc(x, y, r, 0, 6.2832); this.c.fill(); }
}
class Text {
  constructor(c) { this.c = c; }
  draw(str, x, y, color) { this.c.font = '9px sans-serif'; this.c.fillStyle = color; this.c.fillText(str, x, y); }
}
const g = new Graphics(ctx), text = new Text(ctx);

// Side panel (GOAL.md L7): day + time of day, Pause/Play, speed selector.
const clock = document.getElementById('clock');
const pauseBtn = document.getElementById('pause');
const speedSel = document.getElementById('speed');
// M4a (GOAL.md L7-8): the event feed of latest decisions with reasons, and
// the selected villager's name, current action and carry.
const feedEl = document.getElementById('feed');
const selEl = document.getElementById('sel');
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

// Clicking a villager selects it (GOAL.md L8): the nearest villager whose
// tile centre lies within 1.5 tiles of the click point.
cv.addEventListener('click', ev => {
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
});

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
const savedEl = document.getElementById('saved');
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

// Static map layer, redrawn only when the tick changes; villagers animate
// every frame on top of it.
const mapCv = document.createElement('canvas');
mapCv.width = cv.width; mapCv.height = cv.height;
const mapG = new Graphics(mapCv.getContext('2d'));
let mapTick = -1, state = null;

function drawMap(s) {
  if (s.tick === mapTick) return;
  mapTick = s.tick;
  mapG.rect(0, 0, mapCv.width, mapCv.height, '#222');
  s.tiles.forEach((tl, i) => {
    mapG.rect((i % N) * TILE, Math.floor(i / N) * TILE, TILE, TILE, TILE_COLORS[tl] || '#000');
  });
  (s.bushes || []).forEach(b => {
    mapG.circle(b.x * TILE + TILE / 2, b.y * TILE + TILE / 2, TILE * 0.4, '#274e13');
    if (b.berries > 0) mapG.circle(b.x * TILE + TILE / 2, b.y * TILE + TILE / 2, TILE * 0.18, '#c0392b');
  });
  (s.field || []).forEach(f => { // farm field tiles, once the world has one
    mapG.rect(f.x * TILE, f.y * TILE, TILE, TILE, f.ripe ? '#d4ac0d' : '#6e4b1f');
  });
}

// Villagers glide between tiles: each poll sets a new target and the frame
// loop lerps from the last drawn position (GOAL.md L6: move smoothly).
const anim = new Map(); // villager id -> {fx, fy, tx, ty, t0}
function poll() {
  fetch('/api/state').then(r => r.json()).then(s => {
    state = s;
    clock.textContent = 'Day ' + s.day + ' — ' + s.time; // GOAL.md L7: day + time of day
    renderFeed(s); // GOAL.md L7: event feed of latest decisions with reasons
    renderSel(s);  // selection follows the villager across polls
    drawMap(s); // paint the static map layer (QA: it was defined, never called)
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

// Rain on the map (GOAL.md L9: "Rain shows on the map"): 96 droplet streaks
// per frame while the state reports rain — fixed count so the headless draw
// proof can assert it.
const RAIN_COLOR = '#85c1e9', RAIN_DROPS = 96;
let frameNo = 0;

function drawRain() {
  for (let i = 0; i < RAIN_DROPS; i++) {
    g.rect((i * 53 + frameNo * 29) % (cv.width - 4), (i * 97 + frameNo * 17) % (cv.height - 8), 2, 6, RAIN_COLOR);
  }
}

function frame(now) {
  frameNo++;
  ctx.clearRect(0, 0, cv.width, cv.height);
  ctx.drawImage(mapCv, 0, 0);
  if (state) state.villagers.forEach(v => {
    const a = anim.get(v.id) || { fx: v.x, fy: v.y, tx: v.x, ty: v.y, t0: now };
    const k = Math.min(1, (now - a.t0) / 450);
    const x = (a.fx + (a.tx - a.fx) * k) * TILE + TILE / 2;
    const y = (a.fy + (a.ty - a.fy) * k) * TILE + TILE / 2;
    g.circle(x, y, TILE * 0.35, VILLAGER_COLORS[v.id % VILLAGER_COLORS.length]);
    text.draw(v.name, x - 9, y - TILE * 0.55, '#fff');
  });
  if (state && state.rain) drawRain();
  requestAnimationFrame(frame);
}
requestAnimationFrame(frame);
poll();
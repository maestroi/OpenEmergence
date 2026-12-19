// OpenEmergence page script: polls /api/state and draws the map and
// villager dots on a native canvas. Plain same-origin JavaScript, no
// library, no bundler (GOAL.md conventions).
const cv = document.getElementById('map'), ctx = cv.getContext('2d');
const TILE = 8, COLORS = ['#3a7d2c', '#1f4d1f', '#2b5f8a']; // grass, tree, water
async function poll() {
  try {
    const s = await (await fetch('/api/state')).json();
    ctx.fillStyle = '#222'; ctx.fillRect(0, 0, cv.width, cv.height);
    s.tiles.forEach((t, i) => {
      ctx.fillStyle = COLORS[t] || '#000';
      ctx.fillRect((i % 64) * TILE, Math.floor(i / 64) * TILE, TILE, TILE);
    });
    ctx.font = '8px sans-serif';
    s.villagers.forEach(v => {
      ctx.fillStyle = '#e8c34a';
      ctx.beginPath(); ctx.arc(v.x * TILE + 4, v.y * TILE + 4, 3, 0, 7); ctx.fill();
      ctx.fillStyle = '#fff'; ctx.fillText(v.name, v.x * TILE - 6, v.y * TILE - 2);
    });
  } catch (e) { /* server not up yet */ }
  setTimeout(poll, 1000);
}
poll();

// The village as the pages ask for it. The first answer is the whole state; after
// that the page names the one it has, and the server sends what changed in it
// (cmd/openemergence/lighter.go). What didn't change is the same object as before,
// so nobody may write into a state. A plain script, which the 2D page loads before
// app.js and the game page imports: both find globalThis.askState.
(() => {
let last = null, ground = {}, asks = 0, newest = 0;

// patched is old with a patch on it; old itself stays as it is.
function patched(old, p) {
  if (Array.isArray(p)) return p[0];
  const list = Array.isArray(old), now = list ? (p[''] || [[0, old.length]]).flatMap(([from, n]) => from < 0 ? Array(n).fill(null) : old.slice(from, from + n)) : { ...old };
  for (const k in p) if (k || !list) { if (p[k] === 0) delete now[k]; else now[k] = patched(now[k], p[k]); }
  return now;
}

// askState gives the state now, or null when a later question was answered first.
// detail: the one villager whose memories and plans are wanted, or 'none'; left
// out, everybody's are sent.
async function askState(detail) {
  const mine = ++asks, from = last, r = await fetch('/api/state?since=' + (from?.tag || '') + (from ? '&map=' + from.state.map : '') + (detail ? '&detail=' + detail : ''));
  if (!r.ok) throw Error(r.status);
  const text = await r.text(), a = JSON.parse(text); if (mine < newest) return null; newest = mine;
  if (a.state) { a.state.seed = /"seed":(-?\d+)/.exec(text)?.[1] ?? a.state.seed; // longer than a number here can be
    if (a.ground) ground = { soil: [], stony: [], ...a.ground }; }
  last = { tag: a.tag, state: a.state || (a.patch ? patched(from.state, a.patch) : from.state) };
  return { ...last.state, ...ground };
}
globalThis.askState = askState;
})();

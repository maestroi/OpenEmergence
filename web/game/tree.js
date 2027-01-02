// Where everybody stands in a family tree. Partners stand side by side, their
// children below them, and no two branches share a column.
// ponytail: each branch gets its full width, so a very wide family scrolls; pack by contour if that hurts.
export function layTree(generations) {
  const all = new Map(generations.flat().map(p => [p.id, p])), at = new Map(), parents = p => (p.parents || []).filter(id => all.has(id));
  const kids = new Map(); for (const p of all.values()) for (const id of parents(p)) kids.set(id, [...(kids.get(id) || []), p]);
  const unit = first => { const group = [first]; at.set(first.id, null); for (const p of group) for (const id of p.partners || []) if (all.has(id) && !at.has(id)) { at.set(id, null); group.push(all.get(id)); } return group; };
  // puts a couple and all who came from it from column x on; gives back how many columns that took
  const place = (group, x, row) => {
    const below = [...new Set(group.flatMap(p => kids.get(p.id) || []))].filter(p => !at.has(p.id)).sort((a, b) => a.day - b.day); let w = 0;
    for (const k of below) if (!at.has(k.id)) w += place(unit(k), x + w, row + 1);
    const wide = Math.max(w, group.length), start = w > group.length ? x + (w - group.length) / 2 : x;
    group.forEach((p, i) => at.set(p.id, { x: start + i, row })); return wide;
  };
  let width = 0; for (const p of all.values()) if (!at.has(p.id)) width += place(unit(p), width, p.generation || 0);
  // one line per pair of parents, so brothers and sisters hang on the same one
  const lines = new Map();
  for (const p of all.values()) { const from = parents(p); if (!from.length) continue; const key = from.join(), a = from.map(id => at.get(id)); if (!lines.has(key)) lines.set(key, { lane: [...lines.values()].filter(l => l.row === Math.max(...a.map(q => q.row))).length, x: a.reduce((s, q) => s + q.x, 0) / a.length, row: Math.max(...a.map(q => q.row)), pair: a.length > 1 && a[0].row === a[1].row && Math.abs(a[0].x - a[1].x) === 1, to: [] }); lines.get(key).to.push(at.get(p.id)); }
  const pairs = []; for (const p of all.values()) for (const id of p.partners || []) if (id > p.id && all.has(id)) pairs.push([at.get(p.id), at.get(id)]);
  return { at, width, rows: 1 + Math.max(0, ...[...at.values()].map(q => q.row)), lines: [...lines.values()], pairs };
}

// tree-facts.mjs URL: the family and the people the family tree checks use, as
// JSON, asked from the village that is being served. Which family is the biggest
// and who is in it differs with every change to how villages live.
//   big      the biggest living family: id, name, people, generations
//   founder  a dead founder of it with a partner: id, name, partner
//   living   somebody alive in it with a parent, partner or child alive in it: id, name
//   single   a family that was one person: id, name
//   couples  the family with the most couples with children: id, name, people
//   alive, died: how many families live and have died out
const url = process.argv[2];
const get = async path => (await fetch(url + path)).json();
const families = (await get('/api/families')).families;
const people = async f => (await get('/api/family-tree?family=' + f.id)).generations;
const big = families.filter(f => f.alive > 0).sort((a, b) => b.ever - a.ever);
const size = gens => gens.reduce((n, row) => n + row.length, 0);
const couples = gens => new Set(gens.flat().filter(p => p.parents?.length).map(p => [...p.parents].sort((a, b) => a - b).join('+'))).size;
let best = null, most = null;
for (const f of big) {
  const gens = await people(f), all = gens.flat(), by = new Map(all.map(p => [p.id, p]));
  const once = name => all.filter(p => p.name === name).length === 1;
  const n = couples(gens);
  if (!most || n > most.n) most = { n, id: f.id, name: f.name, people: size(gens) };
  const f0 = gens[0].find(p => !p.alive && p.id === f.id && p.partners?.some(id => by.has(id) && once(by.get(id).name)) && once(p.name));
  const kin = p => [...(p.parents || []), ...(p.partners || []), ...all.filter(c => c.parents?.includes(p.id)).map(c => c.id)];
  const living = all.find(p => p.alive && kin(p).some(id => by.get(id)?.alive));
  if (best || !f0 || !living || gens.length < 4) continue;
  best = {
    big: { id: f.id, name: f.name, people: size(gens), generations: gens.length },
    founder: { id: f0.id, name: f0.name, partner: by.get(f0.partners.find(id => by.has(id) && once(by.get(id).name))).name },
    living: { id: living.id, name: living.name },
  };
}
let single = null;
for (const f of families) if (!single && f.ever === 1 && size(await people(f)) === 1) single = { id: f.id, name: f.name };
if (!best || !single) { console.error('no suitable family: ' + JSON.stringify({ best, single })); process.exit(1); }
console.log(JSON.stringify({ ...best, single, couples: most, alive: families.filter(f => !f.died_out).length, died: families.filter(f => f.died_out).length }));

// How the page puts the village into words. Everything comes from /api/state;
// where that says nothing, neither does this. Checked by words.test.mjs.
export const DAY = 144; // ticks

const DOING = { idle: 'taking a moment', try: 'trying something out', build: 'building', chop: 'cutting wood', deliver: 'bringing materials', deposit: 'filling the storehouse', eat: 'eating', fish: 'fishing',
  gather: 'gathering berries', give: 'sharing food', harvest: 'bringing in the harvest', plant: 'planting', plant_tree: 'planting a tree', propose: 'proposing a building', quarry: 'breaking stone',
  sleep: 'sleeping', take: 'fetching food from the storehouse', talk: 'talking', toolmake: 'making a tool', write: 'writing', school: 'at school', teach: 'teaching', carry_water: 'carrying water to a fire', care: 'looking after the children', bridge: 'building a bridge', move_to: 'walking' };
export const cap = s => s ? s[0].toUpperCase() + s.slice(1) : '';
export const plain = s => String(s || '').replaceAll('_', ' ');
export const num = n => Math.round(n || 0).toLocaleString('en');
// how long the food lasts: 0.0 days would be a number, not an answer
export const lasts = d => d < 1 ? 'less than a day' : d < 10 ? `${d.toFixed(1)} days` : `${num(d)} days`;
export const count = (n, one, many = one + 's') => `${num(n)} ${n === 1 ? one : many}`;

// "hungry (73): walking to the storehouse, 1612 food there" -> the way and the reason
export function doing(v) {
  if (v.action === 'grave') return 'at rest';
  const full = v.focus?.full || '', rest = full.slice(full.indexOf(':') + 1).trim();
  if (v.action === 'idle' && v.focus?.short === 'playing') return 'playing';
  if (v.action === 'move_to' && /^walking to /.test(rest)) return rest.split(',')[0];
  return DOING[v.action] || plain(v.action);
}
export function why(v) {
  const full = (v.focus?.full || '').replace(/, food for \d+ days? in store$/, ''), i = full.indexOf(':'); if (i < 0) return '';
  const head = full.slice(0, i).trim(), rest = full.slice(i + 1).trim(), now = doing(v), put = t => t ? cap(t) + (/[.!?]$/.test(t) ? '' : '.') : '';
  if (/^hungry/.test(head)) return 'Needs something to eat.';
  if (/^tired/.test(rest)) return v.energy < 20 ? 'Worn out after the day.' : 'Needs some rest.';
  if (/^spending time/.test(head)) return put(head);
  if (rest === 'fed' || rest === head || /^walking to [^,]*$/.test(rest)) return '';
  if (rest.toLowerCase().startsWith(now)) return put(rest.slice(now.length).replace(/^,/, '').trim()); // what it does is said already
  return now === 'walking' && /^\w+ing /.test(rest) ? `Busy ${rest}.` : put(rest);
}
// A decision of the day, as somebody would tell it in the evening.
export function did(action) {
  const d = { company: 'Spent time with others', 'work on': 'Kept working', 'go there': 'Went there', 'carry on': 'Carried on', move_to: 'Walked', teach: 'Made up their mind to teach' }[action]; if (d) return d;
  const wish = /^(closer|near|trade):(.+)$/.exec(action); // a plan of their own, just begun
  if (wish) return { closer: 'Made up their mind to get closer to ', near: 'Made up their mind to live near ', trade: 'Made up their mind to get better as a ' }[wish[1]] + wish[2];
  return JOBS.has(action) ? `Worked as a ${action}` : cap(plain(action));
}
const JOBS = new Set(['farmer', 'forager', 'fisher', 'woodcutter', 'quarrier', 'builder', 'hauler', 'toolmaker', 'teacher']);

export const stageOfLife = v => v.small ? 'Small child' : v.is_child ? 'Child' : v.old ? 'Elder' : 'Grown-up';
export const job = v => v.job && v.job !== 'none' ? v.job : '';
export const fullName = v => v.name + (v.family_name ? ' ' + v.family_name : '');
export const ageText = n => n == null ? '' : count(n, 'day') + ' old';

// What somebody lacks, worst first. Everybody goes to bed tired, at 15 energy:
// only who can't get there is in need.
export function needs(v) {
  if (v.action === 'grave') return [];
  return [v.health < 30 && 'poor health', v.hunger >= 85 && 'very hungry', v.energy < 5 && 'exhausted', v.home == null && 'no home'].filter(Boolean);
}
// "Sad · its friend Per died yesterday"
export function mood(v) { const [feel, about] = (v.mind || '').split(' · '); return feel ? { feel, about: about || '', icon: /sad|griev|afraid|worr/i.test(feel) ? 'sad' : /happy|glad|proud/i.test(feel) ? 'happy' : 'meh' } : null; }

export function season(s) { const m = /^(\w+), day (\d+) of (\d+), year (\d+)$/.exec(s?.season?.text || ''); return m ? { name: m[1], day: +m[2], of: +m[3], year: +m[4] } : null; }
export function clock(tick) { const t = ((tick % DAY) + DAY) % DAY; return String(Math.floor(t / 6)).padStart(2, '0') + ':' + t % 6 + '0'; }
export const dayOf = tick => Math.floor(tick / DAY) + 1;

const ABOUT = { farmer: 'farming', forager: 'foraging', fisher: 'fishing', woodcutter: 'woodcutting', quarrier: 'quarrying', builder: 'building', hauler: 'hauling', toolmaker: 'toolmaking', well: 'building a well',
  rotation: 'crop rotation', traps: 'fish traps', drying: 'drying racks', pits: 'grain pits', orchard: 'fruit trees', ovens: 'better ovens' };
export const bookAbout = s => ABOUT[s] || plain(s);
// What the village finds out by trying (sim/inventions.go), as it stands on the map.
const MADE = { rotation: 'Field with beans between the grain', traps: 'Fish trap', drying: 'Drying rack', pits: 'Grain pit', orchard: 'Fruit tree', ovens: 'Better oven' };
export const KINDS = { house: 'House', storehouse: 'Storehouse', fishing_hut: 'Fishing hut', farm_plot: 'Farm', quarry_pit: 'Quarry pit', workshop: 'Workshop', henhouse: 'Henhouse', well: 'Well', archive: 'Archive', school: 'School' };
export const kindName = b => cap(b.name && b.kind !== 'farm_plot' ? b.name : KINDS[b.kind] || plain(b.kind));

// A line of the feed: who, what, why, and which mind decided it.
export function feedLine(line, names) {
  const [, text, source] = /^(.*?)(?: \((stub|model|routine|plan|fallback(?:: timeout)?)\))?$/s.exec(line);
  const plan = /^([^:]+) plans: (.*)$/s.exec(text); if (plan) return { who: plan[1], action: 'plans', text: plan[2], source };
  const did = /^([^:]+): (.*?)(?: \((.*)\))?$/s.exec(text);
  if (did && names.has(did[1])) return { who: did[1], action: plain(did[2].split(' ')[0]), text: did[3] || plain(did[2]), source };
  return { who: null, action: 'village', text, source };
}

// The square somebody pointed at, when there is something to say about it.
export function groundAt(s, x, y) {
  const i = y * s.size + x, at = p => p.x === x && p.y === y;
  const m = s.inventions?.find(at); if (m) return { kind: 'made', title: MADE[m.kind] || cap(plain(m.kind)), icon: m.kind, text: m.trial ? `${m.by} tries out an idea here. It may fail.` : `Made by ${m.by}.${m.young ? ' It bears no fruit yet.' : m.full ? m.kind === 'traps' ? ' There is fish in it.' : ' The fruit is ripe.' : ''}` };
  const g = s.graveyard; if (g && x >= g.x && x < g.x + g.w && y >= g.y && y < g.y + g.h) return { kind: 'graveyard', title: 'Graveyard', icon: 'death' };
  const f = s.field?.find(at); if (f) return { kind: 'field', title: f.roots ? 'Winter roots' : 'Field', icon: 'food', text: f.ripe ? 'Ripe, and waiting for the harvest.' : f.growing ? 'Growing well.' : f.planted ? 'Planted a short while ago.' : 'Bare soil, ready to be planted.' };
  const b = s.bushes?.find(at); if (b) return { kind: 'bush', title: 'Berry bush', icon: 'forager', text: b.berries ? count(b.berries, 'berry is', 'berries are') + ' ripe.' : 'Picked bare. The berries grow back.' };
  if (s.bridges?.some(a => a.includes(i))) return { kind: 'bridge', title: 'Bridge', icon: 'bridges', text: 'People cross the water here.' };
  if (s.saplings?.includes(i)) return { kind: 'sapling', title: 'Sapling', icon: 'grown', text: 'Somebody planted this tree. It is still growing.' };
  if (s.tiles[i] === 1) return { kind: 'tree', title: 'Forest', icon: 'tree', text: 'Woodcutters fell trees here for the village.' };
  if (s.tiles[i] === 2) return { kind: 'water', title: 'Water', icon: 'wave', text: 'Fishers work along the shore.' };
  if (s.stony?.includes(i)) return { kind: 'stony', title: 'Stony ground', icon: 'stone', text: 'Good for quarrying, poor for crops.' };
  if (s.stone_paths?.includes(i)) return { kind: 'path', title: 'Stone path', icon: 'stone_paths', text: 'It never fades, and walking on it is faster.' };
  return null;
}

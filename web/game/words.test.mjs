// node web/game/words.test.mjs
import assert from 'node:assert/strict';
import { doing, why, did, needs, mood, season, clock, lasts, feedLine, groundAt, kindName } from './words.js';
const v = { name: 'Ana', action: 'move_to', hunger: 73, energy: 90, health: 90, home: 1, focus: { full: 'hungry (73): walking to the storehouse, 1612 food there', short: 'hungry (73)' } };
assert.equal(doing(v), 'walking to the storehouse'); assert.equal(why(v), 'Needs something to eat.'); assert.deepEqual(needs(v), []); 
for (const [action, full, text, energy] of [['school', 'school: at school, food for 13 days in store', ''], ['move_to', 'farmer: harvesting the field, food for 2 days in store', 'Busy harvesting the field.'], ['sleep', 'sleeping: tired (energy 9)', 'Worn out after the day.', 9], ['talk', 'spending time with family: fed, food for 4 days in store', 'Spending time with family.'], ['chop', 'woodcutter: cutting wood, food for 9 days in store', ''], ['fish', 'fisher: fishing for food, food for 9 days in store', 'For food.'], ['move_to', 'school: walking to the school, food for 1 day in store', '']]) assert.equal(why({ action, energy, focus: { full } }), text, full);
assert.equal(did('fisher'), 'Worked as a fisher'); assert.equal(did('plant_tree'), 'Plant tree'); assert.equal(did('closer:Nils'), 'Made up their mind to get closer to Nils');
assert.deepEqual(needs({ ...v, hunger: 90, health: 10, home: null }), ['poor health', 'very hungry', 'no home']);
assert.equal(doing({ action: 'grave' }), 'at rest'); assert.equal(doing({ action: 'new_thing' }), 'new thing'); assert.equal(why({ action: 'idle' }), '');
assert.deepEqual(mood({ mind: 'Sad · its friend Per died yesterday' }), { feel: 'Sad', about: 'its friend Per died yesterday', icon: 'sad' }); assert.equal(mood({}), null);
assert.deepEqual(season({ season: { text: 'autumn, day 3 of 10, year 5' } }), { name: 'autumn', day: 3, of: 10, year: 5 }); assert.equal(season({}), null);
assert.equal(clock(144 * 3 + 41), '06:50');
const names = new Set(['Ana']);
assert.deepEqual(feedLine('Ana: gather berries (hungry) (stub)', names), { who: 'Ana', action: 'gather', text: 'hungry', source: 'stub' });
assert.deepEqual(feedLine('Ana plans: a day by the river (model)', names), { who: 'Ana', action: 'plans', text: 'a day by the river', source: 'model' });
assert.equal(feedLine('The Terns have died out: Per was the last.', names).who, null);
const s = { size: 3, tiles: [0, 1, 2, 0, 0, 0, 0, 0, 0], stony: [3], field: [{ x: 1, y: 1, ripe: true }], bushes: [{ x: 2, y: 2, berries: 1 }] };
assert.equal(groundAt(s, 1, 0).kind, 'tree'); assert.equal(groundAt(s, 2, 0).kind, 'water'); assert.equal(groundAt(s, 0, 1).kind, 'stony'); assert.match(groundAt(s, 1, 1).text, /^Ripe/); assert.equal(groundAt(s, 2, 2).text, '1 berry is ripe.'); assert.equal(groundAt(s, 0, 0), null);
assert.equal(kindName({ kind: 'house', name: 'stone house' }), 'Stone house'); assert.equal(kindName({ kind: 'farm_plot', name: 'farm plot' }), 'Farm');
assert.deepEqual([0.02, 1, 9.24, 14.3].map(lasts), ['less than a day', '1.0 days', '9.2 days', '14 days']);
const land = { size: 4, tiles: Array(16).fill(0), inventions: [{ kind: 'traps', x: 1, y: 2, by: 'Per', full: true }, { kind: 'pits', x: 2, y: 2, by: 'Ana', trial: true }] };
assert.equal(groundAt(land, 1, 2).text, 'Made by Per. There is fish in it.'); assert.equal(groundAt(land, 2, 2).text, 'Ana tries out an idea here. It may fail.'); assert.equal(groundAt(land, 3, 3), null);
console.log('words: ok');
// A family tree: nobody on top of anybody, and everybody below their parents.
import { layTree } from './tree.js';
const gens = [[{ id: 1, generation: 0, day: 0, partners: [2] }, { id: 2, generation: 0, day: 0, partners: [1, 3] }, { id: 3, generation: 0, day: 0, partners: [2] }],
  [{ id: 4, generation: 1, day: 6, parents: [1, 2], partners: [5] }, { id: 5, generation: 1, day: 6, parents: [9, 3], partners: [4] }, { id: 6, generation: 1, day: 9, parents: [1, 2] }], [{ id: 7, generation: 2, day: 20, parents: [4, 5] }, { id: 8, generation: 2, day: 21, parents: [4, 5] }]];
const t = layTree(gens), spots = [...t.at.values()].map(p => p.x + ',' + p.row);
assert.equal(new Set(spots).size, 8); assert.equal(t.rows, 3); for (const [id, up] of [[4, 1], [6, 1], [7, 4], [8, 5]]) assert.equal(t.at.get(id).row, t.at.get(up).row + 1);
assert.equal(t.lines.length, 3); assert.equal(t.pairs.length, 3); assert.equal(layTree([]).width, 0);
console.log('tree: ok');

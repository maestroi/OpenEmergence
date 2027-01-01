// Frame numbers are zero-based, left to right then top to bottom.
// Anchors are pixels from the top left to the bottom centre of the tile.
const art = {
  gravestones: { file:"gravestones.png", size:[16,16], anchor:[8,16], columns:3, rounded:0, cross:1, flowers:2 },
  shrubs: { file:"shrubs.png", size:[20,16], anchor:[10,16], columns:2, bush:0, berries:1 },
  crops: { file:"crops.png", size:[16,16], anchor:[8,16], columns:4, bare:0, planted:1, growing:2, ripe:3 },
  roots: { file:"roots.png", size:[16,16], anchor:[8,16], columns:3, planted:0, growing:1, ripe:2 }, // goal-8 M7: the winter crop
  inventions: { file:"inventions.png", size:[16,24], anchor:[8,24], columns:10, // tools/gen_inventions_art.py
    rotation:0, traps:1, traps_full:2, drying:3, pits:4, orchard_young:5, orchard:6, orchard_full:7, ovens:8, trial:9 },
  actions: { file:"actions.png", size:[16,16], anchor:[8,16], columns:9,
    gather:0, plant:1, sleep:2, talk:3, eat:4, move_to:5, give:6, harvest:7, idle:8 },
  details: { file: "details.png", size: [16,16], anchor: [8,16], columns: 6,
    gravel: 0, waves: [1,2], fence: 3, posts: 4, reeds: 5 },
  meadow: { file: 'meadow.png', size: [16,16], anchor: [8,16], columns: 16,
    grass: [0,1,2,3,4,5,6,7,8,9,10], bare: 11, ripe: 12, across: 13, along: 14 },
  edges: { file: 'edges.png', size: [16,16], anchor: [8,8], columns: 16,
    path: 0, water: 16, stone: 32 }, // add corner mask NW=1 NE=2 SW=4 SE=8
  grove: { file: 'grove.png', size: [32,40], anchor: [16,40], columns: 6,
    trees: [0,1,2,3], bush: 4, berries: 5 },
  people: { file: 'villagers.png', size: [16,24], anchor: [8,24], columns: 4,
    characters: [0,16,32,48,64,80,96,112,128,144], down: 0, left: 4, right: 8, up: 12,
    idle: [0,3], walk: [0,1,0,2] }
};

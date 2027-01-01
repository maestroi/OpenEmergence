// What the simulation's things look like: building and nature kinds -> models of
// the Quaternius "Ultimate Fantasy RTS" pack (CC0, see its License.txt).
// Every model stands with its front to +z unless `turn` says otherwise.
const BASE = '/3dassets/Ultimate Fantasy RTS - Aug 2022/glTF/';
export const rts = name => BASE + name + '.gltf';

const THATCH = [0xd9b46c, 0xc7a165, 0xdfc389, 0xb9935c], TILES = [0xc4614a, 0xa9503f, 0xcb7655, 0x9c5a4c], PLASTER = [0xf3e6c9, 0xf0dcb8, 0xe9e2cf];
// body: the material whose bounds are the house itself, without the crates around
// it, or its size in model units; it is scaled to the footprint. over: how far the
// roof may hang over it. panes: windows [x, y, z, width, height] in model units.
const COTTAGES = [
  { file: 'Houses_SecondAge_1_Level1', body: 'Main', panes: [[-.295, .26, .15, .09, .08], [.105, .26, .15, .09, .08], [-.095, .45, .15, .1, .1]] },
  { file: 'Houses_SecondAge_2_Level1', body: 'Main', panes: [[-.725, .26, .16, .09, .08], [-.275, .26, .16, .09, .08], [-.405, .445, .16, .1, .07]] },
  { file: 'Houses_SecondAge_3_Level1', body: 'Main', turn: -Math.PI / 2, panes: [[.26, .33, .575, .09, .11], [.65, .33, .575, .09, .11]] },
];
const BARN = { file: 'Houses_FirstAge_1_Level3', thatch: .34 };
const KINDS = {
  storehouse: { file: 'Storage_FirstAge_Level2', over: .98, tint: { Wood: 0x9c6a3f }, roof: 0xb98a55 },
  'big storehouse': { file: 'Storage_SecondAge_Level2', body: 'Main', over: .92 },
  fishing_hut: { file: 'Port_FirstAge_Level1', over: 1.1, pier: true, tint: { Fabric: 0x8cc3c4 } },
  quarry_pit: { file: 'Mine', over: 1.06 },
  workshop: { file: 'Barracks_FirstAge_Level1', only: ['Wood', 'Stone', 'Wood_Light', 'Stone_Light', 'Main'], tint: { Main: 0x4f8a94 }, thatch: .40, roof: 0x8d8a86 },
  henhouse: { file: 'Houses_FirstAge_3_Level3', over: .95, thatch: .40, tint: { Wood: 0xa86a3c } },
  archive: { file: 'Temple_SecondAge_Level1', tint: { Main: 0x3f7f97 } },
  school: { file: 'Houses_SecondAge_3_Level3', body: 'Main', over: .92, tint: { Main: 0x4b8f86 }, panes: [[-.57, .33, .6, .1, .12], [-.19, .33, .6, .1, .12]] },
};
const WINDMILL = { file: 'Windmill_SecondAge', body: 'Main', over: .78, mill: true };

// The look of a building; `r` in 0..1 picks a variant and is the building's own.
export function lookOf(b, r) {
  const pick = a => a[Math.floor(r * 977) % a.length];
  if (b.kind === 'house') {
    const stone = /stone|big/.test(b.name || ''), c = COTTAGES[Math.floor(r * 2.6)];
    return { ...c, tint: { Main: pick(stone ? TILES : THATCH), Walls: stone ? 0xd6d2c4 : pick(PLASTER) } };
  }
  if (b.kind === 'farm_plot') return r < .2 ? WINDMILL : { ...BARN, roof: pick(THATCH), tint: { Wood: pick([0xa5623f, 0x94593a, 0xb0704a]) } };
  return KINDS[/big/.test(b.name || '') ? 'big ' + b.kind : b.kind] || KINDS[b.kind] || null; // well: built in buildings.js
}

export const TREES = ['Resource_Tree1', 'Resource_Tree2', 'Resource_PineTree'].map(rts);
export const ROCKS = ['Resource_Rock_1', 'Resource_Rock_2', 'Resource_Rock_3'].map(rts);
export const PEBBLE = rts('Rock'), WHEAT = rts('Farm_FirstAge_Level1_Wheat');
export const MOUNTAINS = ['Mountain_Group_1', 'Mountain_Group_2', 'MountainLarge_Single'].map(rts);
export const STUMPS = rts('Resource_Tree_Group_Cut'), DOCK = rts('Dock_FirstAge'), FENCE = rts('TownCenter_FirstAge_Level1');
export const CRATE = rts('Crate'), CRATES = rts('Crate_Big_Stack2'), BARREL = rts('Barrel'), LOGS = rts('Logs');

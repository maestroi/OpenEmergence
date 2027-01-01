# 3D renderer

A second view of the same world: it reads the `/api/state` the 2D page reads and
holds no rules of the simulation. On the 2D page the **3D** button switches
(kept in `localStorage oe-view`, or `?view=3d`); it is there when the server has the
models. Three.js 0.160 is vendored in
`web/vendor/three/`.

| file (`web/3d/`) | what it does |
| --- | --- |
| `renderer.js` | camera, input, the order of work, one frame |
| `light.js` | the one material all shapes share, tone mapping, the day |
| `terrain.js` | land, river, coast and sea, bridges' places, the masks for paths, fields, soil |
| `nature.js` | trees, grass, stones, crops, berries, graves, groves between the map and the beach |
| `buildings.js` | houses, sites, ruins, lamps, smoke, fire, hens, mills |
| `people.js` | the villagers: clothes, movements, tools, loads |
| `registry.js` | which model stands for what, and the colours of roofs and walls |
| `assets.js` | loading, recolouring, cutting and thinning models |
| `scenario.js`, `scene.html` | the test scene, below |

## How it works

- **The squares stay as they are.** Water squares are blurred into a river bed
  that one sheet of water fills. Paths, fields, soil and stone are small
  textures, one texel a square, which the ground's shader gives soft edges.
- **The island is only drawn.** The simulation has no coast: its map ends at its
  edge, and every square of it is drawn as it would be without a sea. Beyond the edge
  come grass, a beach and the sea, 9 to 35 squares out. `coast(x, z)` says how far a
  point lies out at sea; it follows from the seed and the size of the map and nothing
  else. The sea is the river's own sheet of water, so there is no seam where they meet.
  The water that goes from one side of the map to the other runs on to the sea; a lake
  at the edge closes there. Colour, rollers and crests are in the water's shader: depth,
  hour, season and rain decide. The camera can go as far as the beach.
  Pictures: [day](island/day.jpg), [evening](island/evening.jpg), [winter](island/winter.jpg).
- **One palette.** The packs' materials are turned into vertex colours
  (`PALETTE` in `assets.js`), so nearly everything shares a material and a look
  is one draw call however many there are.
- **Layers rebuild on their own.** Each keeps a key of what it was made from; a
  felled tree rebuilds the woods and nothing else. Every placement depends only
  on its own square and the seed, so nothing else moves.
- **People are instances.** The clips are baked once into a texture of bone
  matrices that the vertex shader reads. Farm, wood and carrying clips come from
  the Universal Animation Library, carried over bone by bone. Clothes and colour
  follow job and name. Beyond 24 squares a coarser body is drawn.
- **Lamps are a texture, not lights** (`uDetail`, 4 x 4 texels a square), so a
  lit town costs what a dark one does. A window is lit while somebody is in,
  and in the evening in every house that has people.
- **The sun is an artist's.** It always stands left of the default view, so
  houses have a lit and a shaded side. The hour sets its height and colour.

## The test scene

`/3d/scene.html` draws a made-up village (`scenario.js`) without a simulation: one
of everything, 60 villagers at work. With `t` it draws that one moment, always the
same picture; without it the village moves.

    /3d/scene.html?t=3&view=close&hour=18.5
    view=village|close|street|farm|river|forest|coast|world   or x= z= zoom= az=
    hour=0..24  season=spring|summer|autumn|winter  rain=1  fire=1
    villagers=300  blocks=2   four villages on a 128 map
    size=96  seed=7           a bigger map around one village, another coast
    state=/api/state          the running world instead, hour and season as given

`sh checks/scene3d-page.sh` opens it in a real browser: no page errors, everybody
there, same address same picture, few draw calls, an even walk; and the island, on real
worlds of 64, 96 and 128: no square touched, the river in the sea at both ends, the whole
of it in the picture, by day, in the evening, in winter and in the rain. Pictures land in
`.git/openloop-evidence/`. It is not in `ci-list.json`, because the packs are not
in the repository.

## Assets

Quaternius, CC0, served from a folder at `/3dassets/` (`OE_3DASSETS`, default
`./3dassets`), not embedded. That is either the full packs (797 MB), of which the
view loads 40 files, or the small folder `tools/pack-3d-models.py` makes of them
(`GAME-UI.md`, "The models"). Without them land, water and paths are drawn as
always, houses are boxes, villagers are pawns in the colours of their jobs, and
there are no plants.

## Limits

- No sky: the camera never looks above the horizon.
- On a fast world a villager glides straight between two polls, as in 2D, and can
  cut a corner through a house.
- Names over heads, hearts, tears and other signs are only in the 2D view; the
  speech signs are in both.

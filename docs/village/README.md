# The river farm

Run from the repository root with `go run ./cmd/openemergence serve -seed 6 -llm stub`. Open the URL printed by the server. The [spectator layout](../spectator/README.md) starts at 2× on desktop and 1× on phones. Drag the map to pan. Scroll to zoom around the pointer or use the − and + buttons for integer magnifications up to 4×. Fit centers the whole map. Hover or select for a name. Tap the ground to clear the selection.

On seed 6 the renderer fits three cottages and a pantry around the field. It looks for clear ground and can omit buildings where space is tight. The doors connect to the trail network. Villagers still sleep and gather wherever their existing rules take them. Buildings fade to reveal anyone passing through.

[Morning at tick 36](day.png) · [Night at tick 9](night.png) · [Ten ripe plots at tick 345](harvest.png) · [Picked and laden bushes at tick 468](berries.png)

To reproduce the morning capture with time to pause, run

```sh
go run ./cmd/openemergence run -seed 6 -llm stub -ticks 36 -save /tmp/river-farm.json
go run ./cmd/openemergence serve -load /tmp/river-farm.json -day 1h
```

These four crops from the original art pass show the same viewport region as the frontend receives consecutive seed 6 stub snapshots. Follow Ana in violet going west from (36,35) to (34,35). At tick 182 the tree at (35,36) covers her.

![Tick 180](walk180.png) ![Tick 181](walk181.png) ![Tick 182](walk182.png) ![Tick 183](walk183.png)

The public snapshot has grass, trees and water. The renderer infers fords from gaps between narrow water bands. Trails follow grass from those gaps to the field. Planks, rails and paths are decorative. Unusual shore shapes may give ambiguous crossings. The field snapshot includes planted and growing flags alongside ripe. Sprouts appear at one third of the existing ripening interval. Rain cools the dry soil tint. The visual stages never affect the growth calculation.

## Art credits and replacement guide

All nine PNGs in [web/art](../../web/art/) are original pixel art drawn programmatically for OpenEmergence in this pass. They are released under [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/). No third-party artwork, purchased packs, or runtime asset services are used. The existing PixiJS renderer remains under its [MIT license](../../web/vendor/LICENSE).

Export untrimmed transparent PNG grids without padding. Edit [manifest.js](../../web/art/manifest.js) for filenames, columns, frame sizes, pixel anchors and frame indices. Frames start at zero in row-major order. Keep the world grid at 16 pixels. The edge sheet is placed at tile intersections, action icons in screen space and the remaining sheets at tile feet.

| Priority | Sheet | Frame | Custom art brief |
|---|---|---|---|
| 1 | villagers.png | 16 × 24 | Ten character variants. Each character has down, left, right, up rows with rest, left step, right step and idle dip. Keep the boots aligned. |
| 2 | grove.png | 32 × 40 | Four leafy canopy variants with visible trunks. The legacy bush frames are unused. Preserve transparent gaps for passing villagers. |
| 3 | meadow.png | 16 × 16 | Eleven meadow variants and two bridge orientations. The old crop frames are unused. |
| 4 | details.png | 16 × 16 | Gravel, two ripple phases, fence, posts and reeds. |
| 5 | edges.png | 16 × 16 | Keep until the palette changes. Path and water each use 16 corner masks in NW, NE, SW, SE bit order. Match seams across masks. |
| 6 | cottages.png | 64 × 64 | Three homes and one pantry. Window offsets in the manifest position the warm night lights. |
| 7 | shrubs.png | 20 × 16 | Picked twigs and red berry clusters. |
| 8 | crops.png | 16 × 16 | Bare soil, planted rows, green shoots and ripe grain. |
| 9 | actions.png | 16 × 16 | Berries, hoe, sleep, speech, food, walking, gift, harvest and idle. |

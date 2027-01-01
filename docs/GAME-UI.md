# The game page

`/` is the game: the 3D world fills the window and everything else floats over
it. `/classic` is the 2D page, unchanged. `OPENEMERGENCE_PAGE=classic` puts the
2D page back at `/`; the older page checks need that (`checks/ci-part.py` sets
it, a check run by hand wants it in front).

The models come from the asset pack (`OE_3DASSETS`, see `3D-RENDERER.md`). It is
neither in the repository nor in the binary. Without it houses are boxes and
people pawns; the page says so and World tools links to the 2D page.

## Three parts that know little of each other

    /api/state ──> store.js ──> world.js ──> web/3d/renderer.js
                      │  ^          │
                      v  └── picks ─┘
                hud, card, book, labels

- **The simulation** is the only truth. The page shows what the server says and
  sends the same requests the 2D page sends. Looking never asks a model: only
  **Listen in** on a card does, as tapping a talk does in the 2D page.
- **`store.js`** reads the state twice a second and holds what is chosen, open
  and claimed. `useGame(selector)` redraws a part only when what it selected has
  changed, so nothing in the interface runs at the speed of the picture.
- **`world.js`** is the only file that touches the renderer. It calls
  `setState`, `followId`, `goal`, `zoomBy`, `settlementFit`, `worldFit`,
  `headOf`, `onGround`, and hears `selectVillager` and `selectBuilding`. A change in the
  renderer's insides has to be met here and in `portrait.js` and nowhere else.

| file (`web/game/`) | what it does |
| --- | --- |
| `hud.js` | date, pace, stores, alerts, news, my person and family, the bar |
| `card.js` | the card of a villager, a building, a grave or a piece of land |
| `book.js`, `families.js`, `settlement.js` | the pages of the book |
| `tools.js` | world, rules, saves, AI, the log of every decision |
| `labels.js` | names over heads; moved once a frame, without the store |
| `portrait.js` | faces, drawn once each from the renderer's own people |
| `words.js`, `tree.js` | the state in words, the family tree; no page needed |

## What the server adds

- `GET /api/chronicle?before=&after=&limit=&kind=`: what the village remembers
  (births, arrivals, deaths, couples, coming of age, crafts, milestones, ends of
  a line), a page at a time. Read from what the world already keeps.
- `GET /api/population`: living, born and died for every day.
- `GET /api/state?detail=ID|none`: leaves out the last answer, memories,
  relations and plan of everybody but ID.
- `pace.speed` in the state, for the speed buttons.

## Keys

Space stops and starts time. C, P, F, V, D and T open chronicle, people,
families, settlement, discoveries and tools. N shows names, H hides the
interface, Home goes to the village, Escape closes.

## Checks

    node web/game/words.test.mjs     the words and the tree
    sh checks/game-page.sh           a real browser and a real mouse; needs the asset pack

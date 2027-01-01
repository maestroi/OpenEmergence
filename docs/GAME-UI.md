# The game page

The game page fills the window with the 3D world and everything else floats over
it. It is `/` on a server that has the 3D models; on one that has not, `/` is the
2D page. Both are always there, at `/game` and `/classic`, and
`OPENEMERGENCE_PAGE=game` or `=classic` puts one at `/` by hand.

The older page checks open `/` and mean the 2D page. In a checkout without the
models they find it there. Where `./3dassets` lies beside them, run them with
`OPENEMERGENCE_PAGE=classic`; `checks/ci-part.py` always does.

## The models

They are not in the repository, the binary or the image. From the full packs

    python3 tools/pack-3d-models.py          3dassets -> 3dmodels

copies the 43 files the page uses, with the packs' licences (CC0), and leaves out
textures and movements nobody sees: 15 MB of 797, 4 MB on the way to a browser,
which keeps them for a week. A server gets the folder like this:

- started by hand: put it in the folder the server starts in, named `3dassets`, or
  name its place: `OE_3DASSETS=/path/to/3dmodels ./openemergence serve`;
- a container: `docker run -v /path/to/3dmodels:/models:ro -e OE_3DASSETS=/models ...`;
- a swarm: an image of your own, so that every node has it, and its name in the
  stack file:

      FROM ghcr.io/OWNER/openemergence:VERSION
      COPY 3dmodels /models
      ENV OE_3DASSETS=/models

No restart is needed when the folder is put there later. If one of four files
that every village needs is missing, the folder counts as not there.

## What goes over the line

`cmd/openemergence/lighter.go`. Text is sent compressed (gzip), and a browser that
has an answer already gets 304. The pages ask `/api/state?since=TAG`, where TAG
names the state they have: the server remembers the last ones it sent and answers
with what changed (`patchOf`), or with the whole state when it no longer knows that
one. `web/state.js` puts it together, for both pages; what didn't change is the
same object as before, so nothing may write into a state. Without `since` the
answer is the whole state, as always.

On a phone, with an empty cache and a town of 60: 4.8 MB in the first 20 seconds,
4.1 of it models, then 0.12 MB a minute. `sh checks/phone-bytes.sh` measures it
and fails above 7 MB and 1 MB a minute. A browser's network list shows 9 MB more:
those are `data:` addresses inside the models, which come from memory.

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
    sh checks/phone-bytes.sh         what a phone downloads; without the models only the 2D page
    sh checks/game-page.sh           a real browser and a real mouse; needs the full packs or the small folder

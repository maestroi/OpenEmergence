# Changelog

Sections are keyed to the root `VERSION` file — the manifest of record. A
release tag `v<version>` must match the manifest, and the GitHub Release notes
are that version's section below (the release workflow extracts it verbatim).

## 0.2.0

The living village: a real landscape, villagers who remember and like or
dislike each other, a PixiJS page that works on a phone, and a language-model
mode that keeps the world running while the model thinks.

- **Real landscape**: every seed builds 2–4 lakes, one river (1–2 tiles wide)
  with fords, 3–6 forests and fully connected grass;
  `run --seed N --ticks 0 --metrics m.json` reports the terrain counts (the
  rule checks run for seeds 1–20).
- **Memory and relationships**: each villager remembers up to 20 events (meals,
  meetings, empty bushes, rain, food given, berries stolen, deaths seen) and
  keeps a score for every other villager — 30 or more a friend, −30 or less a
  rival. The stub avoids bushes it remembers as empty and hands food (`give`)
  to a hungry friend; `run --no-memory` switches memory off for the comparison.
- **New action `give`**: hand one carried item to an adjacent villager.
- **PixiJS page, phone-ready**: `web/vendor/pixi.min.js` (MIT) draws the map,
  names and rain. Below 700 CSS pixels the map fills the width, the controls
  sit in one row, every button is at least 44 px, a tap within one tile
  selects a villager, and the selected panel shows memories, friends and
  rivals plus `thinking…` while the model works.
- **Background model requests**: `serve` asks the model without freezing the
  clock — `--llm-parallel N` (default 2) caps open requests, `--llm-timeout D`
  (default 30s) bounds each; replies apply at their arrival tick, the feed
  marks `(model)`/`(stub)`/`(fallback: …)`, and saves still replay exactly.

## 0.1.0

The first OpenEmergence release: a village simulation you watch in your web
browser — ten villagers fed by a language model, and one god power: rain.

- `openemergence serve [--seed N] [--port P] [--load FILE]` starts a new world
  (the same seed always builds the same world) and prints `seed N`, then
  `open http://localhost:P`; Ctrl+C stops it; `--load FILE` continues a saved
  world where it stopped.
- The embedded page shows the 64×64 map — grass, water, trees, berry bushes,
  farm field — with 10 named villagers, and a side panel: day and time,
  Pause/Play, speed (1×/4×/16×), Rain, Save (shows the saved file's path) and
  an event feed of the latest decisions with their reasons. Clicking a
  villager selects it: hunger/energy/health bars, what it carries, its current
  action and its last 10 decisions with reasons.
- **Rain** makes it rain for one game day: rain shows on the map and crops on
  the field grow twice as fast while it lasts.
- Villager decisions come from a language model: `--llm stub` (the default)
  needs no model; `--llm http://HOST:PORT/v1 --model NAME` uses any
  OpenAI-compatible chat completions server (e.g. llama-server). A server that
  is down, slow or returns nonsense triggers a safe fallback action, the feed
  says so, and the world keeps running.
- Headless: `openemergence run --seed N --ticks T [--llm ...] [--rain-at
  TICK] [--save FILE] [--metrics FILE]` and `openemergence replay FILE` (the
  state hash plus `replay ok`, or the first tick where the state differs).
  Saves hold every decision, so a replay never calls the model.
- `openemergence --version` prints the VERSION manifest content exactly.
- A Dockerfile builds and runs `openemergence serve`; pushing a `v0.1.0` tag
  builds the linux x86_64 binary and publishes the GitHub Release whose notes
  are this section.

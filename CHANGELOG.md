# Changelog

Sections are keyed to the root `VERSION` file — the manifest of record. A
release tag `v<version>` must match the manifest, and the GitHub Release notes
are that version's section below (the release workflow extracts it verbatim).

## 0.3.0

The planning village: each villager asks the model for a day plan each
morning and runs its own routine in between, so the model server is asked
far less often; time runs as fast as the model keeps up; and a village can
run for days, surviving restarts.

- **Day plans**: at 06:00 (or when a villager wakes after it) the model
  returns a goal and 3–6 steps; the selected villager's panel shows the
  plan with the current step marked, and the feed prints
  `Mira plans: stock up berries for Ana (model)`. A refused step is
  skipped and noted; an empty or invalid plan triggers a decision, then
  the fallback.
- **Routine actions** need no model: eating when hunger is above 70 and
  food is carried, sleeping 22:00–06:00 or when energy is below 15 — the
  feed marks them `(routine)`, and a careless model can't starve the
  village.
- **Fewer asks**: `run --metrics m.json` reports `classes` (plan step,
  routine, decision, fallback) and `asks` per game day — at most 80 asks
  a day for 10 villagers, against goal 2's ~245.
- **Slots are used**: with a model URL `serve` asks the server its slot
  count (`GET /props` on the server root, llama.cpp's `llama-server`) and
  prints `model server: 8 slots` (or `slot count unknown, using 2`);
  `--llm-parallel` still overrides. Every request carries `max_tokens`
  and `chat_template_kwargs: {"enable_thinking": false}` unless
  `--llm-think on` (`--llm-max-tokens N`, default 300, doubles for a day
  plan).
- **Model panel**: requests open and waiting, average reply time and the
  last game day's shares (`model 82% · routine 12% · fallback 6%`), or
  `stub` without a model.
- **Auto speed**: `--day auto` retunes the day length every 10 real
  seconds from the model requests (waits over 3 s or waiting over slots →
  +25% to `--day-max`; none waited and under half busy → −25% to
  `--day-min`); in auto a villager never falls back for slowness, only on
  a timeout or an invalid reply. The speed selector gains an **auto**
  choice and the panel shows the pace, e.g. `1 day = 4 min (auto)`.
- **Autosave and resume**: `serve --autosave DIR` writes the whole world
  (map, villagers, needs, plans, memories, relationships, clock, RNG) at
  06:00 every game day, keeps the newest 7, and `serve --resume DIR`
  continues from the newest — no replay of history, exact replay still
  holds from any autosave onward.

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

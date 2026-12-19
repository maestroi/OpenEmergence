# Changelog

Sections are keyed to the root `VERSION` file — the manifest of record. A
release tag `v<version>` must match the manifest, and the GitHub Release notes
are that version's section below (the release workflow extracts it verbatim).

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

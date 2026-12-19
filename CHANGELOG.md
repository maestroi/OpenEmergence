# Changelog

Sections are keyed to the root `VERSION` file — the manifest of record. A
release tag `v<version>` must match the manifest, and the GitHub Release notes
are that version's section below (the release workflow extracts it verbatim).

## 0.1.0

Walking skeleton (M1) — the first buildable, runnable OpenEmergence.

- `openemergence serve [--seed N] [--port P]` starts the world server: prints
  `seed N`, then `open http://localhost:P`; Ctrl+C (SIGINT/SIGTERM) stops it;
  the same `--seed N` twice builds the same world.
- A seeded 64×64 world — grass, water, trees, berry bushes, a farm field —
  with 10 named villagers whose needs (hunger, energy, health) tick over.
- A seeded stub brain decides villager actions from fallback rules; no model
  is required to play.
- A minimal plain-JS page embedded in the binary and served at `/`: villager
  dots polled from `GET /api/state` (the full map, feed and controls arrive in
  later milestones).
- `openemergence --version` prints the VERSION manifest content exactly.

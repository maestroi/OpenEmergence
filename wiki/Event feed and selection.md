# Event feed and selection (M4a)

GOAL.md L7-8: the side panel shows an event feed of latest decisions
("Mira: gather berries (hungry)"); clicking a villager selects it and the
panel shows its name, current action and carry.

- `/api/state` `feed[]` entries are strings `Name: action (reason)` — the
  item check requires `(` and `)` inside every entry, which object entries
  cannot satisfy. **verified** against GOAL.md L7's example shape and the
  run-output regexp pinned by `m2_metrics_test.go` (reference shape, not our
  output).
- `villagers[].last[]` is populated from the sim's per-villager
  `Recent(i)` history (`internal/sim`: `RecentDecision{Tick,Action,Target,
  Say,Reason}`, capped 10, recorded in `askMany`). Before M4a it was always
  `[]`, so the item check's `all(... for x in v['last'])` passed vacuously.
  **verified** by `TestM4aLastDecisionsCarryReason` (our build) against the
  PLAN contract `last[{tick, action, target, say, reason}]`.
- Page: `#feed` div renders `s.feed.slice(-8)`; each villager is a `PIXI.Container`
  sprite (`eventMode 'static'` + `pointertap`) that selects it, and a full-map
  invisible `groundG` hit target clears the selection on an empty-ground tap
  (GOAL.md L8, M1b); `#sel` shows `name: action — carry N`, re-rendered each
  poll (selection persists by id).
  **verified** by `TestM4aPanelFeedAndSelectHeadless` (our build): oe-mapshot
  `--tap 84 84` on a fixed state selects Mira with gather/carry 3 — oe-mapshot
  gained `--tap <x> <y>` (world-coordinate hit-test over the Pixi tree, the
  pointertap bubbles to ancestors) for this; the old canvas `click` handler is
  gone (M1b).
- Dead end: `TestIndexServedAtRoot` did a single `Body.Read(4096)` and went
  flaky once the page grew (~1KB → 1.1KB split a chunk); fixed to `io.ReadAll`.
  **verified** by repeated `go test ./cmd/openemergence` runs (our build).
- Stale-serve trap recurred: an old deleted-exe process held port 8905 and
  served the pre-M4a feed shape, failing the item check until killed by exact
  PID (LESSONS "stale serves squat ports"). **verified** via
  `/proc/<pid>/exe` → `(deleted)` and the check passing after the kill.

Related: [[M3 MVP panel]], [[Living world serve]], [[Headless run]], [[Serve probe]].

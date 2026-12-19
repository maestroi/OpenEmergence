# wiki/INDEX

- [[Walking skeleton]] — M1, go.mod, serve, embed, /api/state, sim, llm stub
- [[Checks yardstick]] — checks/M1–M7.sh, goal-2 yardsticks, M8 retired, tile-pixel census, fake model servers, M2–M7 red until milestones close
- [[Version manifest]] — VERSION, --version, embed, manifest of record
- [[Headless run]] — M2a, M2 metrics, run --seed --ticks --metrics, event ticks, BFS paths, berry economy, state hash
- [[Serve probe]] — tools/oe-probe, OE_PROBE_URL/LOG/PID, port polling, SIGTERM kill, serve-probe job
- [[Living world serve]] — M3a, serve paces 2 ticks/s, stepWorld, newHandlerLocked, /app.js was missing
- [[Map render]] — M3b, app.js Graphics/Text helpers, tiles, bushes, villager circles, smooth motion, no farm field in sim
- [[M3 MVP panel]] — M3, side panel day/time, Pause/Play, speed 1×/4×/16×, paceCtrl, /api/pause /api/play /api/speed, oe-mapshot --click/--select
- [[Spawn night sleep]] — spawn 00:00 night, tick-1 ask event, need re-arm (hunger ≥ 70 / energy < 20 while awake+idle), one-shot edges strand villagers, M2 seed-1 survival
- [[Event feed and selection]] — M4a, feed strings Name: action (reason), last[] from sim Recent(i), pointertap selection on villager PIXI.Container sprites, oe-mapshot --tap
- [[Villager panel]] — M4, hunger/energy/health as 10-cell bars (value/10), last-10 decisions with reasons, #sel pre-line, needs change after a game day
- [[Rain and field]] — M5a/M5, World.Rain() one game day, 16-tile field at (30,30), ripen 288 dry / 144 rain, --rain-at, /api/rain, rain droplets on the map, stub field work (plant/harvest/patrol), outcome 3 rain 121 > dry 107
- [[Save and load]] — M5b, M6, POST /api/save, save JSON contract, serve --load, run --save, replay, Save button path in panel
- [[Model client and fallback]] — M7, --llm/--model, OpenAI chat completions, L29 fallback rule, starvation math (idle dies ~170, fallback ~260), checks/M7.sh rewritten per ruling (exit 0 + ticks to end + reason/fallback in feed + model-run save replays), HTTPClient built and httptest-verified
- [[Docker and docs]] — M8, Dockerfile multi-stage golang→alpine serve, README controls/llama-server/headless/rules, TRY-IT.md quickstart, docker daemon unavailable on this box
- [[Phone layout]] — M2/M2a, viewport meta, 699px media query, controls row, 44px buttons, layoutMap map-area canvas, one-tile hitArea, M2 green
- [[Terrain generation]] — M3, terrain.go, lakes, river fords, forests, keepsGrassConnected, seeds 1-20, M3 green
- [[Villager memory]] — goal-2 M4a, Memory kinds, cap 20 oldest dropped, model view 8 newest + adjacent, /api/state memories[], renderSel, not goal 1's M4a

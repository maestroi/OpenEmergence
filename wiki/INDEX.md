# wiki/INDEX

- [[Walking skeleton]] — M1, go.mod, serve, embed, /api/state, sim, llm stub
- [[Rules registry]] — goal-5 M2a/M3a, internal/sim/rules.go, 13 rules, World.Rule, admin/rules API, openemergence rules command
- [[Admin login]] — goal-5 M4a/M4b, GOAL outcome 2, page lock disabled title "log in to change", --admin-password-file, POST /api/admin/login, oe_session cookie HttpOnly+SameSite=Strict, 401 without login, adminAuth gate, watching stays open, 429 wrong-password slowdown, --addr, watch-only 403
- [[Checks yardstick]] — checks/M1–M8.sh + donegate.sh done-gate yardstick, goal-2 yardsticks, G6M1–G6M10 goal-6 yardsticks + sweep contract, tile-pixel census, fake model servers
- [[Version manifest]] — VERSION, --version, embed, manifest of record
- [[Headless run]] — M2a, M2 metrics, run --seed --ticks --metrics, event ticks, BFS paths, berry economy, state hash
- [[Serve probe]] — tools/oe-probe, OE_PROBE_URL/LOG/PID, port polling, SIGTERM kill, serve-probe job
- [[Metrics ledger tool]] — tools/oe-metrics, per-day ledger decode, supply-vs-demand at hunger+1/tick / EatRelief 30, exits non-zero on missing/malformed
- [[Living world serve]] — M3a, serve paces 2 ticks/s, stepWorld, newHandlerLocked, /app.js was missing
- [[Map render]] — M3b, app.js Graphics/Text helpers, tiles, bushes, villager circles, smooth motion, no farm field in sim; goal-4 M3b atlas buildings/sites/children/bubble; M8a name overlap layout, window.__nameBoxes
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
- [[Villager relationships]] — goal-2 M4b, one-sided pair scores −100..100 from 0, talk +5 both, give +15 receiver→giver, stolen berries −10 walker→taker, friends ≥30 rivals ≤−30, /api/state relations[], AdjacentRelations model view, not goal 1's M4b
- [[Give and stub memory]] — goal-2 M4c/M4, give action hands 1 carried item to adjacent, stub gives friend hunger >70 + carry ≥3, empty-bush skip 36 ticks, --no-memory, feed "bush empty", seed-1 10000 = 10/10 alive (M4 closed: harvest-before-seek + pantry stocking StockCap 5)
- [[Background model requests]] — goal-2 M5a/M5b, --llm-parallel/--llm-timeout absent (M5a false green: tick commit touched only PLAN.md), feed source marks + json_object + thinking surface landed (our build), live thinking needs M5a background asks
- [[Stub day plans]] — goal-3 M1a, Plan/PlanStep/Planner/validPlan (3-6 steps), engine plan loop (step = recorded decision; refusal skipped + noted; finished plan cleared, ask RETURNs — replay parity), re-plan clears (clock/spawn/needs/arrival/meeting), Stub.Plan mirrors decide priorities, classes/asks metrics, seed-1 10/10 @10000
- [[Plans on the page]] — goal-3 M2a, /api/state plan{goal,steps,current}, model panel stub/shares, feed plans line + (routine), renderSel plan current step, HTTPClient.Plan max_tokens 600, target forms [31,18] {"x":31,"y":18}, PlanArrival/ErrPlanPending, TestPlanSurface
- [[Ask budget]] — goal-3 M1b-2, ask rules (06:00/wake plan, failed step/finished plan/meeting/need decision, 6-tick spacing), nap wake EnergyWakeAt=30, shared-bush avoidance, live-brain one ask vs replay drain, seed-1 per_day 55.4 @1440 and 10/10 @10000
- [[Panel width and wrapping]] — side panel fixed 170px desktop width, overflow-wrap anywhere, Pause/Play speed Rain Save don't drift, saved/feed wrap, phone flex:none
- [[Model server slots]] — goal-3 M3a, GET /props total_slots on server root, --llm-parallel default asks slots, startup line `model server: N slots` / `slot count unknown, using 2`, ProbeSlots, wireModelSlots, TestSlotsLine
- [[Model panel]] — goal-3 M4a, model panel, requests open/waiting, avg reply time, last-day shares, phone layout
- [[Careless model starvation]] — goal-3 M5 / outcome 6, empty-target model gather fulfilled by the engine (walk + arrival pick, one decision), deaths[] surface, G3M5 green
- [[Load-test knobs]] — T1, --villagers/--resource-scale on run+serve, NewWorldScaled, bush count F^2 (contention binds, not supply), walker death sentence ruled-out fixes
- [[Auto pace]] — M6a, --day/--day-min/--day-max, speed selector auto choice, /api/state pace:{mode,day_seconds,text}, panel `1 day = 4 min (auto)`, stub auto = day-min (rung 1); M6b 10s request-window tuning verified
- [[Village world]] — goal-4 M1a, stock world 20 villagers + storehouse 20 food/10 wood beside the field, Village/Building/Job ride save+hash, /api/state village block, 10→20 blast radius + yardstick alignment
- [[Village panel]] — goal-4 M3a, #village-panel renderVillage, stock/births/deaths/sites lines, g4-m3a.json fixture, mapshot proof
- [[Villager list]] — goal-4 M4/M5, #villager-list rows (name/job/action/needBar bars), vrow-<id> click-select, phone #tabs Villagers tab, g4-m4/g4-m5.json fixtures, child `child` marker, oe-mapshot created-element ids
- [[Bad proposals]] — goal-4 M6, GOAL outcome 3, propose `<kind>,<x>,<y>`, refusal order cap→footprint→distance→materials, rock/stump overlays + storehouse footprint not in tile values, SiteCap 2, TestBadProposals, G4M6.sh
- [[M7 choices and cost]] — goal-4 M7, GOAL outcome 5, asks 112.5/day ≤ 10×pop, TestVillageAskBudget, renderSel job/home/sleeps outside/family, g4-m7.json fixture, G4M7.sh closed
- [[Save confirmation]] — #saved innerText, closed details never renders, Save button nav confirmation, role=status aria-live, oe-mapshot textContent blind spot, phone header grid cell ellipsized (ux-phone-savenote.sh)
- [[Fake model server]] — g5fake.py, goal-5 fixture fake, g5m5/g5m6 fixtures, --capture, OpenAI-compatible stdlib server
- [[Brain panel]] — goal-5 M5b, brainPanel routes stub/model per villager, POST /api/admin/brain mode+id, /api/state brain block + root avg_reply_ms/failures/last_prompt/last_answer, HTTPClient LastPrompt/LastAnswer

- [[State of M1]] — read first for M1: what all its attempts show together (rewritten by the loop)

- [[State of M5]] — read first for M5: what all its attempts show together (rewritten by the loop)

- [[State of M6]] — read first for M6: what all its attempts show together (rewritten by the loop)
- [[Sweep command]] — goal-6 M1a, sweep --vary/--rules/--seeds/--ticks/--jobs/--out, rules registry overrides before first tick, rows equal single runs, G6M1 contract pinned, eat_relief 5 @1440 collapses seed 1
- [[Focus line]] — goal-6 M2a, World.Focus, focus:{full,short} in /api/state, `hungry (82): walking to the storehouse, 23 food there`, `building the house: fed, food for 3 days in store`, run prints `focus: Name: …` for the feed's villagers
- [[Stub survival order]] — goal-6 M3a, routine-layer food errand (soonestFood/survivalErrand, survivalReach 32, claimed bush tiles), 70<h≤90 errand branch, starving (h>90) wakes at night, sleep yields above the health line, seed-1 16 survivors, re-recorded rain-harvest and deaths goldens

- [[M3-pre combination]] — goal-6 M3-pre, errand coverage + walkers re-decide + GOAL-L37 rebalance as one set, starting-stock 20 guard resolution, m1dump death shape
- [[Village order]] — goal-6 M3b, the routine village order below survival (village_order.go rung 2-5), the walker keeper fix (walkEndsAtFood gate), rung-2 contention root cause + sourceIdle claim-aware source pick fix, modelBacked replay-gate fix (M7 parity), M4 golden dead ends (D sweep, give overlap 0)
- [[State of M3]] — read first for M3: what all its attempts show together (rewritten by the loop)
- [[T3 merge jobs system]] — T3 item 1, merge origin/main e3d7a01 into the goal-6 branch, conflict resolutions (24 rules, main's page structure + the branch's focus line), merge repairs (BushRegrowEvery, StartingStock), goldens re-recorded (tick hashes, harvest_food 3, rules-file replay config), admin panel starts closed on desktop+phone (TICKETS T3 item 6 reverts the 65e1f37 opens-on-load guard fix; G5M2b clicks Admin first), births gated at PopulationCap 60 (T3 item 4)
- [[T3a default world thriving]] — T3a, rules-less world lives by rules/thriving.json (shifts 1, storehouse_cap 300, catch_fish 2 defaults in rules.go/sim.go), TestG6T3DefaultWorldLivesByThriving, ask-driven goldens pin shifts 0 (shiftTick replaces event asks), G4M1 survivors 41
- [[Replay parity limit]] — sync stub day plans never ride the save, full-history stub replay is setup-luck (main 251, merged tree: eat_relief 70 exact, 30/40/60 + carry_cap 5/9 diverge), StateHash covers no plans/paths, the parked real fix
- [[M3 M4 M5 merged gate]] — merged goal-6 economy item: G6M5.sh one sweep run asserts all three column sets (T5), measured green + negative control 2026-12-25

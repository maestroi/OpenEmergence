# TRY-IT — check this goal yourself

What you need: Go 1.22+ to build from source (or the `openemergence-linux-x86_64`
asset from this repository's Releases page) and a browser — desktop or phone.
Run every command below from a fresh clone of this repository
(`git clone <repo> && cd <repo>`).

The quoted outputs are real: the headless lines were re-run on 2026-12-19 in a
fresh clone (the log is in NOTES.md), the yardstick lines come from the goal's
checks under `.git/openloop-evidence/`, the page screenshots from the goal's
play tests under `.git/openloop-evidence/ux/`. Steps 3–5 and 9 are the
"Success looks like" outcomes of GOAL.md.

1. Build: `go build -o openemergence ./cmd/openemergence` prints nothing;
   `./openemergence --version` prints `0.2.0`.
2. Start a world: `./openemergence serve --seed 1 --port 8080` prints

       seed 1
       open http://localhost:8080

   (If 8080 is taken, any free port works: `--port P`.)
3. Open the URL. The map is drawn with PixiJS: 2–4 lakes, one river with
   fords, 3–6 forests, berry bushes and the 16-tile field, ten named
   villagers, and the panel's clock ticks at 2 ticks a second at 1×. Match the
   desktop layout against `.git/openloop-evidence/ux/M4-1219-1632-A-full-session-as-a/02-after-select-villager.png`
   (map left, panel right). The landscape rules for seeds 1–20 are checked by
   `sh checks/M3.sh` (evidence `.git/openloop-evidence/M3.txt`).
4. Click a villager (on a phone, tap within one tile of it). The panel shows
   its hunger/energy/health bars, what it carries and its last 10 decisions
   with reasons — as in `02-after-select-villager.png` above ("Mira: sleep —
   carry 3", the bars, "t1 sleep (sleepy)") — plus, once a few game days have
   passed, its **memories** (newest first) and its **friends and rivals** with
   their scores. Tapping empty ground clears the selection.
5. On a phone (or a window narrower than 700 CSS pixels): the map fills the
   page width at the top, Pause/1×/Rain/Save sit in one row under it, then the
   selected villager, then the feed — no sideways scrolling, every button at
   least 44 px. Match against
   `.git/openloop-evidence/ux/M4-1219-1632-A-full-session-as-a/08-phone-start.png`
   (layout) and `09-phone-select.png` (a tap selects).
6. Headless landscape counts: `./openemergence run --seed 1 --ticks 0 --metrics m.json`
   prints

       seed 1
       survivors: 10
       state: 50b0e45e40e598e7

   and `m.json`'s `terrain` is `{"grass": 3679, "tree": 222, "water": 195}`
   (fresh-clone re-run, 2026-12-19).
7. Memory, relationships and `give`: `./openemergence run --seed 1 --ticks 10000 --metrics m.json`
   ends with `survivors: 10` (fresh-clone re-run); `sh checks/M4.sh` shows a
   friend pair at score 100, 79 `give` actions and memory avoiding empty
   bushes — 71 failed gathers with memory vs 1508 with `--no-memory`
   (evidence `.git/openloop-evidence/M4.txt`).
8. Rain, save and exact replay: `./openemergence run --seed 1 --ticks 2000 --rain-at 0 --save s.json`
   ends with `survivors: 10` and `state: 9e18bd59108605db`;
   `./openemergence replay s.json` prints

       state: c7903326fa016918
       replay ok

   (fresh-clone re-run; the hash is the save's last recorded per-tick hash).
   Replay never calls a model — evidence `.git/openloop-evidence/M6.txt`,
   including "tampered save: 'tick N differs', exit 1".
9. A slow model doesn't stop the world: point `serve` at any OpenAI-compatible
   server, e.g. `./openemergence serve --llm http://localhost:8081/v1 --model my-model`.
   While a villager waits its panel says `thinking…` and the clock keeps
   running; the feed marks each decision `(model)`, `(stub)` or
   `(fallback: timeout)`. The automated slow-fake version is `sh checks/M5.sh`:
   against a server answering every request after 3 s the clock still advances
   ~2 ticks/s, at most two requests are open at once, and a prose reply counts
   as failed (evidence `.git/openloop-evidence/M5.txt`).
10. Quit: Ctrl+C in the serve terminal stops the server — the port stops
    accepting connections. Headless `run` exits by itself after its ticks.

Optional, same world in a container: `docker build -t openemergence . && docker run --rm -p 8080:8080 openemergence`.

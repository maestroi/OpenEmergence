# TRY-IT — a two-minute quickstart

1. Build: `go build -o openemergence ./cmd/openemergence`
2. Start: `./openemergence serve --seed 1` — prints `seed 1`, then
   `open http://localhost:8080`.
3. Open the URL: the 64×64 map with 10 named villagers; the panel's clock ticks
   (2 ticks/s at 1×; one tick is 10 game minutes).
4. Click a villager — the panel shows its hunger/energy/health bars, what it
   carries and its last 10 decisions with reasons.
5. Press **Rain** — white streaks on the map; crops on the field grow twice as
   fast for one game day.
6. Press **Save** — the panel shows the file's path; continue that world with
   `./openemergence serve --load world-save.json`.
7. Ctrl+C stops the server.

Headless, no page:

    ./openemergence run --seed 1 --ticks 10000 --metrics m.json   # survivors: 10
    ./openemergence run --seed 1 --ticks 2000 --rain-at 0 --save s.json
    ./openemergence replay s.json                                 # state: <hex> + replay ok

With a language model — any OpenAI-compatible server, e.g. llama-server:

    ./openemergence serve --llm http://localhost:8081/v1 --model my-model

With Docker (`openemergence serve` inside):

    docker build -t openemergence . && docker run --rm -p 8080:8080 openemergence

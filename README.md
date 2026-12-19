# OpenEmergence

A tiny village simulation: a seeded 64×64 world with named villagers, served by
a single self-contained Go binary with an embedded web page.

## Install

Building from source needs Go 1.22+; the built binary has no runtime
dependencies (standard library only).

**From Releases** (recommended): download the `openemergence-linux-x86_64`
asset of the release you want from this repository's Releases page and make it
executable:

    chmod +x openemergence-linux-x86_64

**From source** (from a fresh clone of this repository):

    go build -o openemergence ./cmd/openemergence

## Run

    ./openemergence serve --seed 42 --port 8080

The server prints the world seed, then the URL to open:

    seed 42
    open http://localhost:8080

Open that URL in a browser — if 8080 is taken, any free port works:
`--port P`. Ctrl+C stops the server, and the same `--seed N` always rebuilds
the same world. `./openemergence --version` prints the version (the root
`VERSION` file).

This is an early build (walking skeleton): `serve` is the only command today.
Headless `run`/`replay`, the full map page and model-driven play arrive in
later milestones (see PLAN.md).

## Development

    ./verify.sh   # gofmt, go vet, go build, go test — the gate every change passes

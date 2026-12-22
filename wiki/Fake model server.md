# Fake model server (g5fake)

The goal-5 checks' only model — PLAN rule: never a real model.

- **verified** (our build, this tree): `checks/g5fake.py` is a stdlib-only
  `ThreadingHTTPServer` on 127.0.0.1: `python3 checks/g5fake.py PORT FIXTURE
  [--capture FILE]`. GET `/` serves a readiness body; POST
  `/v1/chat/completions` replies with the next fixture decision as
  `choices[0].message.content` — the `{"action","target","say","reason"}`
  JSON `internal/llm` parses (target may be null; engine fulfils empty
  gather targets, wiki [[Careless model starvation]]).
- **verified**: fixtures `checks/fixtures/g5m5.json` (5 decisions cycling
  gather/eat/sleep/talk/idle, wrapped after the last) and `g5m6.json` (single
  always-idle decision — the safety-net-off steer for M6b). Test data, never
  goldens (PLAN ruling).
- **verified**: `--capture FILE` overwrites the file with the last request
  body (M6a greps the captured prompt for hunger/energy/… words).
- **theory**: M5a/M5b/M6a/M6b yardsticks will talk to this server via
  `--llm http://localhost:PORT/v1`; the decision shape was taken from
  `internal/llm/llm.go` `complete()` and `sim.ActionNames`, so replies the
  real client accepts are the fixture's contract.
- Gate: `python3 checks/test_g5fake.py` (CHECKS.md "Fake model server unit
  gate"); seen to fail pre-implementation and on a non-JSON-content copy.
- Related: [[Checks yardstick]], [[Model client and fallback]].
# REFERENCES — goal 5 "a village you can play with"

OpenEmergence is an original game (GOAL.md: "this section is the game's own rules"), so the
primary documentation for the game itself lives in this repo — `goals/04-*/GOAL.md` +
`RESULT.md` (the closed predecessor), `wiki/INDEX.md` (verified knowledge per area),
`checks/G4M1.sh` (the goal-4 regression yardstick), `world-save.json` + `autosave/`
(real save traces), and `checks/g4-m*.json` (state fixtures). The external references
below are the two interfaces goal 5 must speak, where the loop can download the raw spec:

- https://raw.githubusercontent.com/openai/openai-openapi/master/openapi.yaml `openapi.yaml` — the official OpenAI OpenAPI spec; the authoritative shape of the `/v1/chat/completions` surface `--llm`, `compare` and the fake model `checks/g5fake.py` must match (GOAL.md "Facts about the target": any OpenAI-compatible server).
- https://raw.githubusercontent.com/compose-spec/compose-spec/main/deploy.md `deploy.md` — the Compose Spec deploy-key reference (the docker/compose repo no longer carries docs/reference/compose-file/deploy.md — its docs/reference holds only CLI pages; verified via the GitHub contents API 2026-12-22); the field-level truth for `deploy/stack.yml` (replicas, resources/limits, healthcheck, update) validated by `docker stack config`; secrets live beside it in `09-secrets.md` of the same repo.
- https://doc.traefik.io/traefik/reference/routing-configuration/other-providers/docker/ `traefik-docker.md` — Traefik's Docker provider labels (the old `/traefik/routing/providers/docker/` path 301-redirects here; re-verified 200, 2026-12-23); the label names `deploy/stack.yml` must carry for the proxy on the external network (GOAL.md outcome 6).
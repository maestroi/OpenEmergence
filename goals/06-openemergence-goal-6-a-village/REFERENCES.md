# REFERENCES — primary documentation and known-good data for this target

The target is this repo's own original Go village simulation (no ROMs or
external games); its own files are the primary spec, so the links below are
the repo's documentation of record plus the two external contracts the product
speaks (the OpenAI-compatible chat API and the vendored PixiJS v8).

- `https://github.com/maestroi/OpenEmergence` — the target repo itself: source of truth for every default number goal 6 may re-default (sim rules, buildings, birth gates).
- `https://raw.githubusercontent.com/maestroi/OpenEmergence/main/README.md` — the project's usage documentation of record (commands, controls, rules, model setup): the document M10's order-of-needs + sweep chapters extend.
- `https://raw.githubusercontent.com/maestroi/OpenEmergence/main/VERSION` — the version manifest of record (0.6.0 on this goal's branch — M10 re-recorded the five pins in the same increment; a release tag must match it, and release.yml guards that).
- `https://raw.githubusercontent.com/maestroi/OpenEmergence/main/checks/g5fake.py` — the fixture fake OpenAI server the goal-5 checks use (known-good test data for `compare`/`sweep`-with-model runs; never a real model).
- `https://platform.openai.com/docs/api-reference/chat` — the chat-completions API the game's `internal/llm` HTTPClient speaks (`json_object` response format, `max_tokens`): the external contract sweep/compare ride.
- `https://docs.pixijs.com/` — PixiJS v8 documentation for the vendored renderer (`web/vendor/pixi.min.js`), the frontend constraint GOAL names (plain JS, no bundler, no CDN at runtime).
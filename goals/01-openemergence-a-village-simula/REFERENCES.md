# References

- The four PixiJS links formerly listed here (package.json, README, the cdn.jsdelivr.net prebuilt
  file, LICENSE) are dropped (2026-12-19, release prep): they answered GOAL.md L51's "commit
  PixiJS's prebuilt file under `web/vendor/`", which the no-downloaded-library ruling in PLAN.md
  overrides — the page is hand-written plain JavaScript on a native `<canvas>` (`web/index.html` +
  `web/app.js`, embedded via `assets.go`), there is no `web/vendor/` in the tree, and QA rejected
  committing that downloaded file once already. Nothing in the shipped product needs them.
- https://platform.openai.com/docs/api-reference/chat/create — the chat completions request (`model`, `messages`, `response_format`) and response (`choices[0].message.content`).
- https://raw.githubusercontent.com/ggml-org/llama.cpp/master/tools/server/README.md — llama-server: OpenAI-compatible `/v1/chat/completions`, "Schema-constrained JSON response format", and `--json-schema`. Look up the exact `response_format` syntax and the default port here.
- No reference picture exists, because OpenEmergence is an original game. The screen layout in GOAL.md ("How a person uses it") is the reference: map, named villagers, a side panel with clock, Pause/Play, speed, Rain, Save, event feed, and the selected villager's bars.

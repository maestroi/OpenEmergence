# Save confirmation

The Save button's visible confirmation (`#saved`).

- **verified (our build, 2026-12-22)**: app.js's save handler (`web/app.js` ~L320) POSTs `/api/save` and sets `#saved.textContent = 'saved: <path>'`; the endpoint answers `{"path": ...}` (server.go `/api/save`). The bug was never the handler: `#saved` lived inside `<details id="more">` (closed by default), which never renders, so `innerText` — what a person reads — stayed `""` while `textContent` was set. Measured on a fresh build of the old tree: after click, textContent = `saved: /…/world-save.json`, innerText = `""`, menu `open:false`.
- **verified (our build, fix)**: `#saved` moved into the always-visible `<nav>` (`<span id="saved" role="status" aria-live="polite">`, CSS max-width 34vw so a long path cannot squeeze the nav). Item check now prints `saved:"saved: /home/openloop/openloop-projects/openemergence/world-save.json"` rc 0; `TestSaveConfirmationVisible` (cmd, CDP-driven real page) red pre-fix → green post-fix.
- **ruled out**: the endpoint or app.js handler — the file was always written (ux play saw the mtime move) and the fetch answered 200 with the path.
- **noted**: `tools/oe-mapshot` reads textContent, so it cannot see render-only bugs like this one — the M5b headless test stayed green through the defect.

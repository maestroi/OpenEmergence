# Plan archive (finished increments moved out of PLAN.md)

## The ladder

- [x] [devops] Delivery plumbing for goal 4 — CI on push + pull_request keeps running `./verify.sh`
  (gofmt/vet/build/test) plus goal 3's yardsticks and will carry goal 4's outcome gates in M8;
  release.yml publishes the linux x86_64 binary on a `v*` tag matching `VERSION` with that version's
  CHANGELOG section as notes — proved locally, never by a tag push (Rulings): both workflows parse,
  a `GOOS=linux` build prints the manifest version, and a fresh clone builds and prints it;
  `VERSION` stays the manifest of record (0.3.0 until M8 bumps it to 0.4.0) (check: python3 -c
  "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" .github/workflows/ci.yml
  .github/workflows/release.yml && v=$(cat VERSION) && GOOS=linux GOARCH=amd64 go build -trimpath
  -o /tmp/opencode/oe-g4-rel ./cmd/openemergence && /tmp/opencode/oe-g4-rel --version | grep -qxF
  "$v" && rm -f /tmp/opencode/oe-g4-rel && rm -rf /tmp/opencode/oe-g4-clone && git clone -q .
  /tmp/opencode/oe-g4-clone && go build -C /tmp/opencode/oe-g4-clone -o oe
  ./cmd/openemergence && /tmp/opencode/oe-g4-clone/oe --version | grep -qxF "$v" && grep -q tags:
  .github/workflows/release.yml && grep -q action-gh-release
  .github/workflows/release.yml && grep -q pull_request .github/workflows/ci.yml && grep -q
  verify.sh .github/workflows/ci.yml)
- [x] [fix] Rework the page-assertion surface against the merged atlas palette as one whole: the
  committed-file gate in `checks/M7.sh` (the `\.png$` scan over `git ls-files`, line 55) now
  contradicts the GOAL-mandated atlas `web/art/*.png` + `web/art/atlas.json` that PR #5 merged and
  `web/app.js` loads at runtime, so the gate is aligned with the product — the atlas stays tracked
  source art while stray binaries, saves and metrics files stay forbidden — with that ruling
  recorded in the Rulings above, and the census/page asserts re-recorded against the merged palette
  in the same increment: the python census blocks of `checks/M1.sh` and `checks/M3.sh`, the color
  asserts of `checks/M2.sh`, `checks/G3M4.sh`, `checks/G3M6.sh`, `checks/G3M8.sh` where they
  shifted, and the page tests `TestM3PanelHeadless` (`cmd/openemergence/m3_test.go`) and
  `cmd/openemergence/m3b_map_test.go` against `web/app.js`; gate change, census re-record and test
  updates land together so the whole yardstick surface is green at HEAD with the atlas committed
  (check: ./verify.sh && for c in M1 M2 M3 M4 M5 M6 M7 M8 G3M1 G3M2 G3M3 G3M4 G3M5 G3M6 G3M7
  G3M8; do sh checks/$c.sh || exit 1; done)

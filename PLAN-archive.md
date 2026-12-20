# Plan archive (finished increments moved out of PLAN.md)

## The ladder

- [x] [devops] Delivery plumbing for goal 3 — CI on push + pull_request keeps running `./verify.sh`
  (gofmt/vet/build/test) plus goal 2's terrain and slow-model steps and will carry M8's outcome
  gates; release.yml publishes the linux x86_64 binary on a `v*` tag matching `VERSION` with that
  version's CHANGELOG section as notes — proved locally, never by a tag push (Rulings): both
  workflows parse, a `GOOS=linux` build prints the manifest version, and a fresh clone builds and
  prints it; `VERSION` stays the manifest of record (0.2.0 until M8 bumps it to 0.3.0) (check:
  python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" .github/workflows/ci.yml .github/workflows/release.yml && v=$(cat VERSION) && GOOS=linux GOARCH=amd64 go build -trimpath -o /tmp/opencode/oe-g3-rel ./cmd/openemergence && /tmp/opencode/oe-g3-rel --version | grep -qxF "$v" && rm -f /tmp/opencode/oe-g3-rel && rm -rf /tmp/opencode/oe-g3-clone && git clone -q . /tmp/opencode/oe-g3-clone && go build -C /tmp/opencode/oe-g3-clone -o oe ./cmd/openemergence && /tmp/opencode/oe-g3-clone/oe --version | grep -qxF "$v" && grep -q pull_request .github/workflows/ci.yml && grep -q verify.sh .github/workflows/ci.yml && grep -q "tags:" .github/workflows/release.yml && grep -q action-gh-release .github/workflows/release.yml)

#!/bin/sh
# checks/M4.sh — goal-2 M4 yardstick: memory, relationships, give.
# GOAL outcome 4 + ACCEPTANCE M4: `run --seed 1 --ticks 10000` (stub) ends
# all 10 alive, with >=1 friend pair (score >=30), >=1 `give` action, and
# gathers that fail on an empty bush fewer than with `--no-memory`; the save
# covers memories and relationship scores (PLAN save contract: memories,
# relations, decisions[].source). Unit gates: sim Memory/Relation tests and
# cmd Memory tests (M4a/M4b pins). Red until M4 closes. Headless, no human
# action; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/M4.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/M4.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-m4-g2

go build -o "$BIN" ./cmd/openemergence || die "go build failed"

# Unit gates: memory (sim + cmd) and relation (sim) tests must exist and pass.
go test ./internal/sim -run 'Memory|Relation' -v -count=1 \
	>/tmp/opencode/oe-m4-g2-sim.log 2>&1
for t in TestMemory TestRelation; do
	grep -q -- "--- PASS: $t" /tmp/opencode/oe-m4-g2-sim.log \
		|| { sed -n '1,5p' /tmp/opencode/oe-m4-g2-sim.log >> "$R"; \
		     die "go test sim Memory|Relation: $t missing or not passing"; }
done
go test ./cmd/openemergence -run 'Memory' -v -count=1 \
	>/tmp/opencode/oe-m4-g2-cmd.log 2>&1
grep -q -- "--- PASS: TestMemory" /tmp/opencode/oe-m4-g2-cmd.log \
	|| { sed -n '1,5p' /tmp/opencode/oe-m4-g2-cmd.log >> "$R"; \
	     die "go test cmd Memory: test missing or not passing (panel memories)"; }
ok "unit gates: sim Memory + Relation, cmd Memory (panel newest-first)"

"$BIN" run --seed 1 --ticks 10000 --villagers 10 --save /tmp/opencode/oe-m4-g2-save.json \
	>/tmp/opencode/oe-m4-g2-run.log 2>&1 \
	|| die "run --seed 1 --ticks 10000 failed"
grep -q '^survivors: 10$' /tmp/opencode/oe-m4-g2-run.log \
	|| die "not all 10 villagers survived 10000 ticks"
grep -q '^state: ' /tmp/opencode/oe-m4-g2-run.log || die "no state hash line"
ok "run: all 10 alive after 10000 ticks"

python3 - <<'PY' >>"$R" 2>&1 || die "save does not show friends/give/memories"
import json
d = json.load(open('/tmp/opencode/oe-m4-g2-save.json'))
assert 'memories' in d, "save lacks memories"
mem = d['memories']
assert isinstance(mem, list) and mem, "memories empty"
assert 'relations' in d, "save lacks relations"
def scores(x):
    if isinstance(x, dict):
        for v in x.values(): yield from scores(v)
    elif isinstance(x, list):
        for v in x: yield from scores(v)
    elif isinstance(x, (int, float)) and not isinstance(x, bool):
        yield x
top = max(scores(d['relations']), default=None)
assert top is not None and top >= 30, "no friend pair (best score %r)" % top
dec = d['decisions']
assert dec and all('source' in x for x in dec), "decisions lack source (PLAN contract)"
gives = [x for x in dec if x['action'] == 'give']
assert gives, "no give action in 10000 ticks"
print("memories %d entries; best relation score %s; gives %d" % (len(mem), top, len(gives)))
PY
ok "save: memories, a friend pair (score >=30), >=1 give, decisions carry source"

"$BIN" run --seed 1 --ticks 10000 --villagers 10 --no-memory \
	>/tmp/opencode/oe-m4-g2-nomem.log 2>&1 \
	|| die "run --no-memory failed (flag missing?)"
mem_empty=$(grep -c 'empty' /tmp/opencode/oe-m4-g2-run.log || true)
nom_empty=$(grep -c 'empty' /tmp/opencode/oe-m4-g2-nomem.log || true)
[ "$nom_empty" -gt 0 ] || die "no empty-bush failures to compare (--no-memory run)"
[ "$mem_empty" -lt "$nom_empty" ] \
	|| die "empty-bush gathers not fewer with memory ($mem_empty vs $nom_empty)"
ok "memory avoids empty bushes: $mem_empty failures vs $nom_empty without (--no-memory)"

printf 'M4.sh: PASS (all checks)\n' | tee -a "$R"

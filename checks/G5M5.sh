#!/bin/sh
# checks/G5M5.sh — goal-5 M5 yardstick: stub and model side by side, complete
# (ACCEPTANCE M5 + PLAN.md M5 item): the Brain panel switches the village and
# a single villager between stub and model while the village runs and shows
# the live numbers (model, avg reply ms, failures, last prompt/answer,
# per_villager), and compare prints both columns for every seed against the
# fixture fake (checks/g5fake.py + checks/fixtures/g5m5.json — never a real
# model). Headless, artifacts under /tmp/opencode, report to
# $(git rev-parse --git-dir)/openloop-evidence/G5M5.txt. Red until M5 closes.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G5M5.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g5-m5
FAKEPID=/tmp/opencode/oe-g5-m5-fake.pid
SERVPID=/tmp/opencode/oe-g5-m5.pid
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
( python3 checks/g5fake.py 8996 checks/fixtures/g5m5.json > /tmp/opencode/oe-g5-m5-fake.log 2>&1 & echo $! > "$FAKEPID" )
( "$BIN" serve --seed 1 --port 8997 --llm http://localhost:8996/v1 --model fake > /tmp/opencode/oe-g5-m5.log 2>&1 & echo $! > "$SERVPID" )
i=0
until curl -sf http://localhost:8996/ >/dev/null 2>&1 && curl -sf http://localhost:8997/api/state >/dev/null 2>&1; do
	i=$((i+1))
	if [ "$i" -ge 50 ]; then
		kill "$(cat "$FAKEPID")" "$(cat "$SERVPID")" 2>/dev/null
		die "the fake or the server did not come up (see /tmp/opencode/oe-g5-m5-fake.log / /tmp/opencode/oe-g5-m5.log)"
	fi
	for p in "$FAKEPID" "$SERVPID"; do
		kill -0 "$(cat "$p")" 2>/dev/null \
			|| { kill "$(cat "$FAKEPID")" "$(cat "$SERVPID")" 2>/dev/null; die "a process died before it answered (see the logs)"; }
	done
	sleep 0.2
done
S="http://localhost:8997"

# 1. The Brain panel switches the whole village and one villager while the
#    village runs, and shows the live numbers (PLAN's brain contract).
curl -sf -X POST "$S/api/admin/brain" -d '{"mode":"model"}' >/dev/null \
	|| { kill "$(cat "$FAKEPID")" "$(cat "$SERVPID")" 2>/dev/null; die "POST /api/admin/brain {mode:model} refused"; }
m1=$(curl -sf "$S/api/state" | jq -r '.brain.mode')
[ "$m1" = "model" ] || { kill "$(cat "$FAKEPID")" "$(cat "$SERVPID")" 2>/dev/null; die "the village did not switch to the model (brain.mode=$m1)"; }
curl -sf -X POST "$S/api/admin/brain" -d '{"mode":"stub","id":2}' >/dev/null \
	|| { kill "$(cat "$FAKEPID")" "$(cat "$SERVPID")" 2>/dev/null; die "POST /api/admin/brain {mode:stub,id:2} refused"; }
pv=$(curl -sf "$S/api/state" | jq -r '.brain.per_villager["2"]')
curl -sf -X POST "$S/api/admin/brain" -d '{"mode":"stub"}' >/dev/null \
	|| { kill "$(cat "$FAKEPID")" "$(cat "$SERVPID")" 2>/dev/null; die "POST /api/admin/brain {mode:stub} refused"; }
m2=$(curl -sf "$S/api/state" | jq -r '.brain.mode')
st=$(curl -sf "$S/api/state" | jq -e '.brain|has("model") and has("avg_reply_ms") and has("failures") and has("last_prompt") and has("last_answer") and has("per_villager")' >/dev/null && echo ok)
kill "$(cat "$FAKEPID")" "$(cat "$SERVPID")" 2>/dev/null
{ [ "$pv" = "stub" ] && [ "$m2" = "stub" ] && [ "$st" = "ok" ]; } \
	|| die "the brain panel lacks the live numbers (villager 2: $pv, mode after reset: $m2, fields: $st)"
ok "brain panel: village and villager 2 switch (model -> stub, per_villager[2]=stub), fields model/avg_reply_ms/failures/last_prompt/last_answer/per_villager present"

# 2. compare prints both columns for every seed against the fixture fake.
( python3 checks/g5fake.py 8996 checks/fixtures/g5m5.json > /tmp/opencode/oe-g5-m5-fake2.log 2>&1 & echo $! > "$FAKEPID" )
i=0
until curl -sf http://localhost:8996/ >/dev/null 2>&1; do
	i=$((i+1))
	if [ "$i" -ge 50 ]; then kill "$(cat "$FAKEPID")" 2>/dev/null; die "the fake did not come up (see /tmp/opencode/oe-g5-m5-fake2.log)"; fi
	sleep 0.2
done
"$BIN" compare --llm http://localhost:8996/v1 --model fake --seeds 1-5 --ticks 1440 \
	> /tmp/opencode/oe-g5-m5-compare.out 2>&1
rc=$?
kill "$(cat "$FAKEPID")" 2>/dev/null
[ "$rc" -eq 0 ] || { sed -n '1,5p' /tmp/opencode/oe-g5-m5-compare.out >> "$R"; die "compare exited $rc"; }
n=$(grep -c '^seed ' /tmp/opencode/oe-g5-m5-compare.out)
[ "$n" -eq 5 ] || die "compare printed $n seed rows (want 5)"
grep -q 'stub' /tmp/opencode/oe-g5-m5-compare.out && grep -q 'model' /tmp/opencode/oe-g5-m5-compare.out \
	|| die "compare lacks the stub/model columns"
grep -Eq 'alive=.*starved=.*houses=.*births=' /tmp/opencode/oe-g5-m5-compare.out \
	|| die "compare's rows lack alive/starved/houses/births numbers"
ok "compare: 5 seed rows, stub and model columns, alive/starved/houses/births numbers"

printf 'G5M5.sh: PASS (all checks)\n' | tee -a "$R"
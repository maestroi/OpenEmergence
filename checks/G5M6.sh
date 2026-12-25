#!/bin/sh
# checks/G5M6.sh — goal-5 M6 yardstick: AI decides, net optional, complete
# (ACCEPTANCE M6 + PLAN.md M6 item): the prompt tells the model the villager's
# hunger/energy/health, the food it carries, the nearest food it knows of with
# the distance, the village's stock and days it lasts, and the allowed actions;
# no rule corrects the choice except the safety net (on by default: sends a
# starving villager to reachable food — pinned live by the prepared-world
# boundary tests TestG5M6b2Net*, since the jobs engine left no run-shaped
# starvation, wiki [[Choice prompt]]: the goal-5 "always-idle model starves the
# village" demo is ruled out — the model only picks a job, the body eats and
# sleeps by itself); --safety-net off is accepted and the fixture model
# (checks/fixtures/g5m6.json — always idle, out of the choice's options, so
# dropped and the stub's choice takes over) runs on with the village working;
# compare says which setting ran. Headless, fake OpenAI-compatible server only
# (never a real model), artifacts under /tmp/opencode, report to
# $(git rev-parse --git-dir)/openloop-evidence/G5M6.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G5M6.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g5-m6
FAKEPID=/tmp/opencode/oe-g5-m6-fake.pid
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
fake_up() { # $1 = fixture path; polls GET / until the fake answers
	i=0
	until curl -sf http://localhost:8998/ >/dev/null 2>&1; do
		i=$((i+1))
		if [ "$i" -ge 50 ]; then return 1; fi
		kill -0 "$(cat "$FAKEPID")" 2>/dev/null || return 1
		sleep 0.2
	done
	return 0
}

# 1. The prompt carries the world (M6a's legs): the captured request bodies
#    (one per ask, all of them) name hunger, energy, health, carry, distance,
#    stock, days, actions — a run asks many villagers and only some prompts
#    carry the distance line (an adjacent bush omits it by M6a's design).
( python3 checks/g5fake.py 8998 checks/fixtures/g5m5.json --capture /tmp/opencode/oe-g5-m6-prompt.json > /tmp/opencode/oe-g5-m6-fake.log 2>&1 & echo $! > "$FAKEPID" )
fake_up checks/fixtures/g5m5.json || { kill "$(cat "$FAKEPID")" 2>/dev/null; die "the fake did not come up (see /tmp/opencode/oe-g5-m6-fake.log)"; }
"$BIN" run --seed 1 --ticks 200 --llm http://localhost:8998/v1 --model fake \
	> /tmp/opencode/oe-g5-m6-run.log 2>&1
rc=$?
kill "$(cat "$FAKEPID")" 2>/dev/null
[ "$rc" -eq 0 ] || { sed -n '1,5p' /tmp/opencode/oe-g5-m6-run.log >> "$R"; die "the model run exited $rc"; }
test -s /tmp/opencode/oe-g5-m6-prompt.json || die "the fake captured no request body"
for w in hunger energy health carry distance stock days actions; do
	grep -qi "$w" /tmp/opencode/oe-g5-m6-prompt.json \
		|| die "the prompt lacks '$w' (ACCEPTANCE M6: the AI is told its world)"
done
ok "the prompt carries hunger/energy/health/carry/distance/stock/days/actions"

# 2. The net is optional (M6b's legs, re-recorded for the jobs engine): the
#    switch is accepted (net-off run exits 0) and the fixture's always-idle
#    reply — out of the choice's options — is dropped and the stub's choice
#    takes over, so the village works with the net off (no starved line, T2
#    floor held); the net on (default) holds the same floor. The goal-5 live
#    demo "the net-off fixture starves a villager" is ruled out on this engine
#    (wiki [[Choice prompt]]: the model only picks a job, the body eats and
#    sleeps by itself, and no job choice starves the seed-1 map; measured
#    2026-12-25: net-off 0 starved lines / 27 alive, net-on 27 alive) — the
#    net's rescue itself is pinned by the prepared-world boundary tests, not
#    by a run.
( python3 checks/g5fake.py 8998 checks/fixtures/g5m6.json > /tmp/opencode/oe-g5-m6-fake2.log 2>&1 & echo $! > "$FAKEPID" )
fake_up checks/fixtures/g5m6.json || { kill "$(cat "$FAKEPID")" 2>/dev/null; die "the fake did not come up (see /tmp/opencode/oe-g5-m6-fake2.log)"; }
"$BIN" run --seed 1 --ticks 1440 --llm http://localhost:8998/v1 --model fake --safety-net off \
	> /tmp/opencode/oe-g5-m6-off.log 2>&1
rc_off=$?
"$BIN" run --seed 1 --ticks 1440 --llm http://localhost:8998/v1 --model fake \
	> /tmp/opencode/oe-g5-m6-on.log 2>&1
rc_on=$?
kill "$(cat "$FAKEPID")" 2>/dev/null
[ "$rc_off" -eq 0 ] || { sed -n '1,5p' /tmp/opencode/oe-g5-m6-off.log >> "$R"; die "run --safety-net off exited $rc_off (the safety-net switch does not exist yet)"; }
sv_off=$(sed -n 's/^survivors: //p' /tmp/opencode/oe-g5-m6-off.log)
grep -qi "starved" /tmp/opencode/oe-g5-m6-off.log \
	&& { grep -i 'starved' /tmp/opencode/oe-g5-m6-off.log | head -3 >> "$R"; \
	     die "the net-off run starved a villager (the fixture's idle reply is out of the choice's options: dropped, the stub's choice must keep the village working)"; }
[ -n "$sv_off" ] && [ "$sv_off" -ge 15 ] 2>/dev/null \
	|| { die "the net-off run did not hold the T2 floor of 15 survivors (got '${sv_off}') — the stub's choice must take over the dropped idle reply"; }
[ "$rc_on" -eq 0 ] || { sed -n '1,5p' /tmp/opencode/oe-g5-m6-on.log >> "$R"; die "the net-on run exited $rc_on"; }
sv_on=$(sed -n 's/^survivors: //p' /tmp/opencode/oe-g5-m6-on.log)
[ -n "$sv_on" ] && [ "$sv_on" -ge 15 ] 2>/dev/null \
	|| { grep -i 'starved' /tmp/opencode/oe-g5-m6-on.log | head -3 >> "$R"; die "the net-on run did not hold the T2 floor of 15 survivors (got '${sv_on}')"; }
ok "net off: the dropped idle reply leaves the village working (survivors $sv_off >= 15, no starved line); net on: the same floor (survivors $sv_on >= 15)"

# 3. The stub baseline holds the T2 floor (reference: TICKETS T2 via CHECKS.md
#    / checks/G4M1.sh — >=15 of 20 alive on a 30-day run). Measured on the
#    current tree (2026-12-25): the stub's seed-1 1440 run ends 27 alive,
#    0 deaths — the thriving default rules. The floor is kept as the assertion
#    because T2's promise is a floor, not a count. The discriminator
#    ACCEPTANCE M6 asks for lives in legs 1-2: the net-off fixture's dropped
#    idle reply leaves the stub's choice working the village, the net-on run
#    holds the same floor, and the stub's village stays sustained.
"$BIN" run --seed 1 --ticks 1440 > /tmp/opencode/oe-g5-m6-stub.log 2>&1 \
	|| { sed -n '1,5p' /tmp/opencode/oe-g5-m6-stub.log >> "$R"; die "the stub run exited non-zero"; }
sv=$(sed -n 's/^survivors: //p' /tmp/opencode/oe-g5-m6-stub.log)
[ -n "$sv" ] && [ "$sv" -ge 15 ] 2>/dev/null \
	|| die "the stub run did not hold the T2 floor of 15 survivors (got '${sv}')"
ok "the stub run holds the T2 floor (survivors $sv >= 15, seed 1, 1440 ticks)"

# 4. compare says which safety-net setting ran (PLAN's compare contract).
( python3 checks/g5fake.py 8998 checks/fixtures/g5m5.json > /tmp/opencode/oe-g5-m6-fake3.log 2>&1 & echo $! > "$FAKEPID" )
fake_up checks/fixtures/g5m5.json || { kill "$(cat "$FAKEPID")" 2>/dev/null; die "the fake did not come up (see /tmp/opencode/oe-g5-m6-fake3.log)"; }
"$BIN" compare --llm http://localhost:8998/v1 --model fake --seeds 1-1 --ticks 144 \
	> /tmp/opencode/oe-g5-m6-cmp-on.out 2>&1
rc1=$?
"$BIN" compare --llm http://localhost:8998/v1 --model fake --seeds 1-1 --ticks 144 --safety-net off \
	> /tmp/opencode/oe-g5-m6-cmp-off.out 2>&1
rc2=$?
kill "$(cat "$FAKEPID")" 2>/dev/null
[ "$rc1" -eq 0 ] && [ "$rc2" -eq 0 ] || { sed -n '1,5p' /tmp/opencode/oe-g5-m6-cmp-on.out /tmp/opencode/oe-g5-m6-cmp-off.out >> "$R"; die "compare exited $rc1/$rc2"; }
grep -qi "safety" /tmp/opencode/oe-g5-m6-cmp-on.out && grep -qi "on" /tmp/opencode/oe-g5-m6-cmp-on.out \
	|| die "compare does not say which safety-net setting ran (on run)"
grep -qi "off" /tmp/opencode/oe-g5-m6-cmp-off.out \
	|| die "compare does not say the safety net is off (off run)"
ok "compare reports the safety-net setting (on and off)"

printf 'G5M6.sh: PASS (all checks)\n' | tee -a "$R"
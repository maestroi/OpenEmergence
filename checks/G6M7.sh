#!/bin/sh
# checks/G6M7.sh — goal-6 M7 yardstick: the village lasts a year (ACCEPTANCE
# M7 + GOAL outcome 6). Takes one leg argument: `day90` (seeds 1-10,
# --ticks 12960: >=20 alive and >=1 born after day 30), `day180` (--ticks
# 25920: >=20 alive, >=1 born after day 90), or no argument = all three legs
# including the year (day 365, --ticks 52560: >=20 alive, >=1 born after day
# 180); each leg on >=8 of seeds 1-10 with the same default rules, and the
# report shows the births (the row's births column is the per-seed sum).
# PLAN §Rulings: the "born after day N" legs are asserted per seed from the
# per-seed lines' births_by_day series (the row's births column is cumulative).
# Jobs 10 keeps the full three-leg run inside the 10m item limit.
# Red until M7 closes. Headless, stub only; artifacts under /tmp/opencode;
# report to $(git rev-parse --git-dir)/openloop-evidence/G6M7.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G6M7.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g6m7
W=/tmp/opencode
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
printf '[{"name":"default"}]\n' > "$W/oe-g6m7-vary.json"

# runleg <name> <ticks> <born-after day> — one sweep, one leg's assertions.
runleg() {
	"$BIN" sweep --vary "$W/oe-g6m7-vary.json" --seeds 1-10 --ticks "$2" --llm stub \
		--jobs 10 --out "$W/oe-g6m7-$1.csv" > "$W/oe-g6m7-$1.out" 2> "$W/oe-g6m7-$1.err" \
		|| die "the $1 sweep failed (rc $?)"
	good=0; badseeds=""; sum=0
	for S in 1 2 3 4 5 6 7 8 9 10; do
		line=$(grep "^default seed $S: " "$W/oe-g6m7-$1.err") || die "the $1 leg has no per-seed line for seed $S"
		a=$(printf '%s' "$line" | sed 's/.*alive=\([0-9]*\) .*/\1/')
		b=$(printf '%s' "$line" | sed 's/.*births=\([0-9]*\) births_by_day=.*/\1/')
		bb=$(printf '%s' "$line" | sed 's/.*births_by_day=\([^ ]*\) run=.*/\1/')
		after=$(printf '%s' "$bb" | awk -F, -v d="$3" '{s=0;for(i=1;i<=NF;i++) if (i-1>d) s+=$i; print s}')
		sum=$((sum + b))
		if [ "$a" -ge 20 ] && [ "$after" -ge 1 ]; then
			good=$((good + 1))
		else
			badseeds="$badseeds $S(alive=$a,born_after_day_$3=$after)"
		fi
	done
	[ "$good" -ge 8 ] || die "the $1 leg: only $good of seeds 1-10 last (>=20 alive, >=1 born after day $3) — failing:$badseeds (ACCEPTANCE M7)"
	rb=$(awk -F, 'NR==2{print $6}' "$W/oe-g6m7-$1.csv")
	[ "$rb" = "$sum" ] || die "the $1 leg's report does not show the births: row $rb, per-seed sum $sum"
	ok "the $1 leg: $good of seeds 1-10 (>=20 alive at $2 ticks, >=1 born after day $3); report births $rb"
}

leg="${1:-all}"
case "$leg" in
	day90)  runleg day90 12960 30 ;;
	day180) runleg day180 25920 90 ;;
	all)
		runleg day90 12960 30
		runleg day180 25920 90
		runleg year 52560 180
		;;
	*) die "unknown leg '$leg' (day90 | day180 | default all)" ;;
esac

printf 'G6M7.sh: PASS (all checks)\n' | tee -a "$R"

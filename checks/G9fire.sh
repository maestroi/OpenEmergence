#!/bin/sh
# checks/G9fire.sh — goal-9 M15 yardstick: fires often but fair (GOAL outcomes
# 1 and 2). Builds the binary, plays seeds 1-20 for 400 days at the
# `disasters` levels 0-3 with the stub and a rules file that sets only
# `disasters`, keeping each metrics file under
# /tmp/opencode/g9fire/<sha256 of the binary>/L<level>-S<seed>-D<days>.json
# (written to a temporary name, then mv), so modes share runs and a changed
# binary never reads old ones; what is missing is played with
# `xargs -P "$(nproc)"`. A failed run fails the check. Mode `well` (goal-9
# M16) reads only the level 2 runs and requires with jq: a well standing in
# the last day row of at least 15 of the 20 villages; no day row before the
# day of the village's first fire record with `wells` or `knowers` above 0;
# no ruin older than 40 days at the end (the last row's `oldest_ruin`, from
# the M16 `ruins`/`oldest_ruin` day fields); and it prints per seed the day
# of the first fire, of the first who knew and of the first well. Mode `fair`
# requires
# with jq: fires per year (all records / 20 seeds x 10 years) 0.2-0.5, 0.7-1.3
# and 2-4 at levels 1, 2, 3 and none at 0; no record with a day before 20;
# `population` on day 200 of 20 or more in at least 18 villages at level 2 and
# in at least 14 at level 3; no fire death at level 1, at most one per record and
# in fewer than a fifth of the records at level 2; at most 1, 2, 5 buildings
# lost per record at levels 1, 2, 3. One line per village and one per level.
# A wrong mode or no jq exits 1. Headless, stub only; artifacts under
# /tmp/opencode; report to $(git rev-parse --git-dir)/openloop-evidence/G9fire.fair.txt.
# Mode `ci` (goal-9 M17) takes seeds as arguments and plays them for 200 days
# at the levels 0, 2 and 3, requiring the GOAL short form: no fire at 0, none
# before day 20, at least one fire at 2 and at 3 in every seed, 20 or more
# people on day 200 in every seed at level 2, and the caps for losses and
# deaths (at most 2 lost and 1 died per record at 2, at most 5 lost and 2 died
# at 3).
set -u
cd "$(dirname "$0")/.." || exit 1

command -v jq >/dev/null 2>&1 || { echo "FAIL: jq missing" >&2; exit 1; }

# the hidden one-village job (OE_G9FIRE_JOB=one LEVEL SEED DAYS), before the
# mode switch so the worker recursion needs no mode word
if [ "${OE_G9FIRE_JOB:-}" = one ]; then
	BIN=/tmp/opencode/g9fire/openemergence
	sha=$(sha256sum "$BIN" | cut -d" " -f1) || exit 1
	cache=/tmp/opencode/g9fire/$sha
	L=$1; S=$2; D=${3:-400}; out="$cache/L$L-S$S-D$D.json"
	"$BIN" run --seed "$S" --ticks "$((D * 144))" --llm stub \
		--rules "$cache/rules/L$L.json" --metrics "$out.tmp" >/dev/null 2>&1 || exit 1
	mv "$out.tmp" "$out" || exit 1
	exit 0
fi

MODE=${1:-}
case "$MODE" in
fair|well)
	if [ $# -gt 1 ]; then
		echo "FAIL: the $MODE mode takes no seed arguments" >&2
		exit 1
	fi
	SEEDS="1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20"
	DAYS=400
	;;
ci)
	shift
	[ $# -ge 1 ] || { echo "usage: sh checks/G9fire.sh ci SEED [SEED...]" >&2; exit 1; }
	for s in "$@"; do
		case $s in ''|*[!0-9]*) echo "FAIL: seed '$s' is not a number" >&2; exit 1 ;; esac
		[ "$s" -ge 1 ] && [ "$s" -le 20 ] || { echo "FAIL: seed $s is outside 1-20" >&2; exit 1; }
	done
	SEEDS="$*"
	DAYS=200
	;;
*) echo "usage: sh checks/G9fire.sh fair|well|ci [SEED...]" >&2; exit 1 ;;
esac

GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode/g9fire
R="$EV/G9fire.$MODE.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
# the levels this mode reads: well needs only the level 2 runs, ci the short
# form's 0, 2 and 3
if [ "$MODE" = well ]; then LEVELS="2"; elif [ "$MODE" = ci ]; then LEVELS="0 2 3"; else LEVELS="0 1 2 3"; fi

BIN=/tmp/opencode/g9fire/openemergence
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
SHA=$(sha256sum "$BIN" | cut -d" " -f1) || die "sha256sum failed"
CACHE=/tmp/opencode/g9fire/$SHA
mkdir -p "$CACHE/rules"
printf 'binary sha256 %s, cache %s\n' "$SHA" "$CACHE" >> "$R"

# the rules files: only `disasters`, one per level
for L in 0 1 2 3; do
	printf '{"rules": [{"name": "disasters", "value": %d}]}\n' "$L" > "$CACHE/rules/L$L.json"
done

# play what is missing, 8 jobs at a time
todo=""
for L in $LEVELS; do
	for S in $SEEDS; do
		[ -s "$CACHE/L$L-S$S-D$DAYS.json" ] || todo="$todo $L $S"
	done
done
if [ -n "$todo" ]; then
	printf '%s\n' $todo | xargs -P "$(nproc)" -n 2 \
		sh -c 'OE_G9FIRE_JOB=one exec sh checks/G9fire.sh "$0" "$1" '"$DAYS" \
		|| die "a village run failed (see $CACHE)"
fi

# the readers (jq over a level's metrics files)
need_all() {
	for L in $LEVELS; do
		for S in $SEEDS; do
			[ -s "$CACHE/L$L-S$S-D$DAYS.json" ] || die "missing metrics file $CACHE/L$L-S$S-D$DAYS.json"
		done
	done
}
files() {
	for S in $SEEDS; do
		printf '%s ' "$CACHE/L$1-S$S-D$DAYS.json"
	done
}
band() { # LEVEL TOTAL MIN MAX — fires a year = TOTAL / (20 seeds x 10 years)
	jq -e -n --argjson t "$2" --argjson lo "$3" --argjson hi "$4" \
		'($t / 200) >= $lo and ($t / 200) <= $hi' >/dev/null
}

need_all

# mode ci (goal-9 M17, GOAL outcomes 1 and 2 short form): the given seeds for
# 200 days at levels 0, 2 and 3. No fire at 0, none before day 20, at least one
# fire at 2 and at 3 in every seed, 20 or more people on day 200 in every seed
# at level 2, and the caps for losses and deaths: at most 2 lost and 1 died per
# record at level 2, at most 5 lost and 2 died at level 3.
if [ "$MODE" = ci ]; then
	for L in $LEVELS; do
		for S in $SEEDS; do
			f="$CACHE/L$L-S$S-D$DAYS.json"
			set -- $(jq -r '
				([.days[].fires[]?]) as $ff
				| ([.days[] | select(.day==200) | .population][0] // -1) as $p
				| ([$ff[] | (.died // []) | length] | max // 0) as $dm
				| ([$ff[] | (.lost // []) | length] | max // 0) as $lm
				| ([$ff[] | select(.day < 20)] | length) as $early
				| "\($ff | length) \($p) \($dm) \($lm) \($early)"' "$f")
			printf 'L%s seed %s: fires %s, pop day 200 %s, most died %s, most lost %s, early %s\n' \
				"$L" "$S" "$1" "$2" "$3" "$4" "$5" | tee -a "$R"
			[ "$5" -eq 0 ] || die "level $L seed $S: $5 fire records began before day 20 (GOAL outcome 1)"
			case $L in
			0) [ "$1" -eq 0 ] || die "level 0: seed $S had $1 fires, want none (GOAL outcome 1)" ;;
			2)
				[ "$1" -ge 1 ] || die "level 2 seed $S: no fire in $DAYS days (GOAL outcome 1)"
				[ "$2" -ge 20 ] || die "level 2 seed $S: $2 people on day 200, want 20 (GOAL outcome 2)"
				[ "$3" -le 1 ] || die "level 2 seed $S: a fire killed $3 people, cap 1 (GOAL 'What a fire is')"
				[ "$4" -le 2 ] || die "level 2 seed $S: a fire lost $4 buildings, cap 2 (GOAL 'What a fire is')"
				;;
			3)
				[ "$1" -ge 1 ] || die "level 3 seed $S: no fire in $DAYS days (GOAL outcome 1)"
				[ "$3" -le 2 ] || die "level 3 seed $S: a fire killed $3 people, cap 2 (GOAL 'What a fire is')"
				[ "$4" -le 5 ] || die "level 3 seed $S: a fire lost $4 buildings, cap 5 (GOAL 'What a fire is')"
				;;
			esac
		done
	done
	ok "outcomes 1 and 2 on seeds $SEEDS: no fire at 0, none before day 20, a fire at 2 and 3 in every seed, 20 people at 2, losses and deaths inside the caps"
	exit 0
fi

# mode well (goal-9 M16, GOAL "The well"): the level 2 runs must stand wells.
# One line per seed: the day of the first fire, of the first who knew and of
# the first well, and the last day row's wells, oldest ruin and ruins. Then:
# no day row before the first fire record carries wells or knowers, no ruin
# stands older than 40 days at the end, and 15 of 20 villages have a well.
if [ "$MODE" = well ]; then
	nwell=0
	for S in $SEEDS; do
		f="$CACHE/L2-S$S-D$DAYS.json"
		set -- $(jq -r '
			([.days[].day] | max) as $last
			| ([.days[] | select(.day == $last)][0]) as $row
			| ([.days[].fires[]?.day] | min) as $ff
			| ([.days[] | select((.knowers // 0) > 0) | .day] | min) as $fk
			| ([.days[] | select((.wells // 0) > 0) | .day] | min) as $fw
			| ([.days[] | select((($ff == null) or (.day < $ff))
				and (((.wells // 0) > 0) or ((.knowers // 0) > 0)))] | length) as $early
			| "\($ff // -1) \($fk // -1) \($fw // -1) \($row.wells // 0) \($row.oldest_ruin // 0) \($row.ruins // 0) \($early)"' "$f")
		printf 'L2 seed %s: first fire day %s, first who knew day %s, first well day %s; last day: wells %s, oldest ruin %s days, ruins standing %s\n' \
			"$S" "$1" "$2" "$3" "$4" "$5" "$6" | tee -a "$R"
		[ "$7" -eq 0 ] || die "seed $S: $7 day rows before the first fire carry wells or knowers"
		[ "$5" -le 40 ] || die "seed $S: a ruin stands $5 days old at the end, cap 40"
		[ "$4" -ge 1 ] && nwell=$((nwell + 1))
	done
	[ "$nwell" -ge 15 ] || die "only $nwell of 20 villages stand a well on the last day, want 15 — the days above say which step is missing: no first-who-knew day means idea_chance is too low; a who-knew day with no well means wantsWell in lacks() or its 10 stone; a begun well never finished means the site is starved by others in openSites"
	ok "outcome 4: $nwell of 20 villages stand a well at level 2 on day 400, none before the first fire, no ruin over 40 days"
	exit 0
fi

# one line per village: its fires, day-200 population, deaths and biggest loss
for L in $LEVELS; do
	for S in $SEEDS; do
		f="$CACHE/L$L-S$S-D$DAYS.json"
		set -- $(jq -r '
			([.days[].fires[]?]) as $ff
			| ([.days[] | select(.day==200) | .population][0] // -1) as $p
			| ([$ff[] | (.died // []) | length] | add // 0) as $dd
			| ([$ff[] | (.lost // []) | length] | max // 0) as $ll
			| "\($ff | length) \($p) \($dd) \($ll)"' "$f")
		printf 'L%s seed %s: fires %s, pop day 200 %s, died %s, most lost %s\n' \
			"$L" "$S" "$1" "$2" "$3" "$4" | tee -a "$R"
	done
done

# outcome 1: as often as the level says, and never before day 20
FL=""
use_files() { FL=$(files "$1"); }
for L in 0 1 2 3; do
	use_files "$L"
	early=$(jq -s '[.[].days[].fires[]? | select(.day < 20)] | length' $FL)
	[ "$early" -eq 0 ] || die "level $L: $early fire records began before day 20 (GOAL outcome 1)"
	n=$(jq -s '[.[].days[].fires[]?] | length' $FL)
	case $L in
	0)
		[ "$n" -eq 0 ] || die "level 0: $n fires, want none (GOAL outcome 1)"
		;;
	1) band 1 "$n" 0.2 0.5 || die "level 1: $n fires, outside 0.2-0.5 a year (GOAL outcome 1)" ;;
	2) band 2 "$n" 0.7 1.3 || die "level 2: $n fires, outside 0.7-1.3 a year (GOAL outcome 1)" ;;
	3) band 3 "$n" 2 4 || die "level 3: $n fires, outside 2-4 a year (GOAL outcome 1)" ;;
	esac
done

# outcome 2: hard but fair — day-200 population at levels 2 and 3
pop_at_least() { # LEVEL THRESHOLD VILLAGES
	n=$(jq -s --argjson th "$2" \
		'[.[] | .days[] | select(.day==200) | .population | select(. >= $th)] | length' $FL)
	[ "$n" -ge "$3" ] || die "level $1: $n villages reach $2 people on day 200, want $3 (GOAL outcome 2)"
}
use_files 2; pop_at_least 2 20 18
use_files 3; pop_at_least 3 20 14

# deaths and losses: none at 1, at most one and under a fifth of records at 2,
# at most 1, 2, 5 lost per record at 1, 2, 3
loss_cap() { # LEVEL CAP
	m=$(jq -s '[.[].days[].fires[]? | (.lost // []) | length] | max // 0' $FL)
	[ "$m" -le "$2" ] || die "level $1: a fire lost $m buildings, cap $2 (GOAL 'What a fire is')"
}
use_files 1
d=$(jq -s '[.[].days[].fires[]? | (.died // []) | length] | add // 0' $FL)
[ "$d" -eq 0 ] || die "level 1: $d fire deaths, want none (GOAL 'What a fire is')"
loss_cap 1 1
use_files 2
set -- $(jq -s -r '[.[].days[].fires[]? | (.died // []) | length] | [max, (map(select(. > 0)) | length), length] | join(" ")' $FL)
[ "$1" -le 1 ] || die "level 2: a fire killed $1 people, cap 1 (GOAL 'What a fire is')"
[ $(( $2 * 5 )) -lt "$3" ] || die "level 2: $2 of $3 records carry a death, want fewer than one fifth"
loss_cap 2 2
use_files 3
loss_cap 3 5

# one line per level
for L in 0 1 2 3; do
	use_files "$L"
	n=$(jq -s '[.[].days[].fires[]?] | length' $FL)
	case $L in
	1) w="0.2-0.5" ;; 2) w="0.7-1.3" ;; 3) w="2-4" ;; *) w="0" ;;
	esac
	printf 'level %s: %d fires, %.3f a year (want %s)\n' "$L" "$n" \
		"$(awk -v t="$n" 'BEGIN { printf "%.3f", t / 200 }')" "$w" | tee -a "$R"
done

ok "outcome 1: fires come at the level's rate, never before day 20, none at 0"
ok "outcome 2: 18 villages reach 20 people at level 2, 14 reach 20 at level 3"
ok "deaths and losses stay inside the caps at every level"
exit 0
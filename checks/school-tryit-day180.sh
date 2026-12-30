#!/bin/sh
# checks/school-tryit-day180.sh — TRY-IT step 4, read from the guide
# itself: the ticks and the --save file come from the TRY-IT.md line
# with `run --seed 1 --ticks N` and --save, and both names from the
# two sentences in step 4. A wrong guide fails here, not just a
# wrong world. The save is played, served paused and read back:
# the named teacher teaches, the named pupil is a child at school
# who can write and is not too hungry. The step-2 leg runs the
# 28800-tick command with its own filter and requires every line it
# prints to appear, exactly, in TRY-IT.md.
set -u
cd "$(dirname "$0")/.." || exit 1
mkdir -p /tmp/opencode

SAVE_LINE=$(sed -n '/run --seed 1 --ticks.*--save/ { p; q; }' TRY-IT.md)
TICKS=$(printf '%s\n' "$SAVE_LINE" | sed -n 's/.*--ticks \([0-9][0-9]*\).*/\1/p')
SAVE_FILE=$(printf '%s\n' "$SAVE_LINE" | sed -n 's/.*--save \([^ ]*\).*/\1/p')
PUPIL=$(sed -n 's/.*The pupil to press is \*\*\([^*][^*]*\)\*\*.*/\1/p' TRY-IT.md | head -n 1)
TEACHER=$(sed -n 's/.*The teacher this morning is \*\*\([^*][^*]*\)\*\*.*/\1/p' TRY-IT.md | head -n 1)
[ -n "$TICKS" ] || { echo "FAIL: TRY-IT.md has no --ticks on its run --seed 1 --save line"; exit 1; }
[ -n "$SAVE_FILE" ] || { echo "FAIL: TRY-IT.md has no --save file on its run --seed 1 --ticks line"; exit 1; }
[ -n "$PUPIL" ] || { echo "FAIL: TRY-IT.md has no 'The pupil to press is **NAME**.' line"; exit 1; }
[ -n "$TEACHER" ] || { echo "FAIL: TRY-IT.md has no 'The teacher this morning is **NAME**.' line"; exit 1; }
echo "TRY-IT step 4: ticks=$TICKS save=$SAVE_FILE pupil=$PUPIL teacher=$TEACHER"

go build -o /tmp/opencode/oe-school-tryit ./cmd/openemergence || exit 1

# Step 2: every line the 28800-tick run prints under its filter must
# be in TRY-IT.md, exactly (grep -qF per line); no output fails too.
STEP2_OUT=/tmp/opencode/school-tryit-step2.txt
/tmp/opencode/oe-school-tryit run --seed 1 --ticks 28800 --llm stub 2>/dev/null \
	| grep -E 'thought of writing things down|learned to write|^(survivors|state):' \
	> "$STEP2_OUT" || { echo "FAIL: step-2 28800-tick run printed nothing under its filter"; exit 1; }
[ -s "$STEP2_OUT" ] || { echo "FAIL: step-2 28800-tick run printed nothing under its filter"; exit 1; }
while IFS= read -r line; do
	grep -qF -- "$line" TRY-IT.md \
		|| { echo "FAIL: step-2 line missing from TRY-IT.md: $line"; exit 1; }
done < "$STEP2_OUT"
echo "TRY-IT step 2: $(wc -l < "$STEP2_OUT" | tr -d ' ') lines all present in TRY-IT.md"

/tmp/opencode/oe-school-tryit run --seed 1 --ticks "$TICKS" --llm stub \
	--save "/tmp/opencode/school-tryit-$SAVE_FILE" >/tmp/opencode/school-tryit-run.log 2>&1 \
	|| { tail -n 20 /tmp/opencode/school-tryit-run.log; exit 1; }

cat > /tmp/opencode/school-tryit-assert.sh <<EOF
#!/bin/sh
set -u
curl -sf -X POST "\$OE_PROBE_URL/api/pause" >/dev/null || exit 1
curl -sf "\$OE_PROBE_URL/api/state" > /tmp/opencode/school-tryit-state.json || exit 1
jq -r '.tick' /tmp/opencode/school-tryit-state.json | grep -qx '$TICKS' \
	|| { echo "FAIL: served save is not tick $TICKS"; exit 1; }
real_teacher() {
	jq -r '[.villagers[] | select(.action == "teach") | .name]
		| if length == 0 then "nobody teaches" else .[0] end' /tmp/opencode/school-tryit-state.json
}
teacher_ok=\$(jq -r --arg n '$TEACHER' '
	[.villagers[] | select(.name == \$n)]
	| if length != 1 then "missing"
	  else (.[0] | if (.action == "teach" and .job == "teacher" and .can_write
		and (.focus.full | startswith("teacher: teaching at the school")))
		then "ok" else "bad" end) end' /tmp/opencode/school-tryit-state.json)
if [ "\$teacher_ok" != "ok" ]; then
	echo "FAIL: $TEACHER is not teaching at 10:00 (really teaching: \$(real_teacher))"
	exit 1
fi
pupil_ok=\$(jq -r --arg n '$PUPIL' '
	[.villagers[] | select(.name == \$n)]
	| if length != 1 then "missing"
	  else (.[0] | if (.is_child and .can_write and .focus.short == "school" and .hunger <= 90)
		then "ok" else "bad" end) end' /tmp/opencode/school-tryit-state.json)
if [ "\$pupil_ok" != "ok" ]; then
	echo "FAIL: $PUPIL is not a child at school who can write with hunger at most 90 (really teaching: \$(real_teacher))"
	exit 1
fi
EOF
bash tools/oe-probe /tmp/opencode/oe-school-tryit serve --load "/tmp/opencode/school-tryit-$SAVE_FILE" --port 8951 --llm stub -- /tmp/opencode/school-tryit-assert.sh || exit 1

echo "school-tryit-day180: PASS"

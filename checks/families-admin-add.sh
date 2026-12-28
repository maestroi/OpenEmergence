#!/bin/sh
# checks/families-admin-add.sh — fault 26: an admin-added villager
# begins a family of their own at once. On a paused day-10 seed-1
# village, "Add villager" must give the new villager a family name
# and grow the families list immediately, without waiting for a
# tick. The sim gate pins the same thing without a tick between
# the adds; the live leg below does it over HTTP on a paused
# server, exactly as the panel does.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestFamiliesAdminAddBeginsFamilyAtOnce$' -count=1 -v 2>&1 | grep -q '^--- PASS: TestFamiliesAdminAddBeginsFamilyAtOnce' || { echo "FAIL: TestFamiliesAdminAddBeginsFamilyAtOnce"; exit 1; }
TMP=$(mktemp -d); PORT=${PORT:-8964}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
"$TMP/oe" run --seed 1 --ticks 1440 --llm stub --save "$TMP/day10.json" >/dev/null 2>&1 || die "the day-10 village could not be played"
"$TMP/oe" serve --load "$TMP/day10.json" --port "$PORT" --llm stub >"$TMP/log" 2>&1 & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
curl -sf -X POST "$S/api/pause" >/dev/null || die "the server would not pause"
n0=$(curl -sf "$S/api/families" | jq '.families|length')
[ "$n0" -ge 1 ] || die "no families before the adds"
for k in 1 2; do
  out=$(curl -sf -X POST "$S/api/admin/villager" -d '{"action":"add"}') || die "Add villager $k refused"
  id=$(printf '%s' "$out" | jq -r '.id'); name=$(printf '%s' "$out" | jq -r '.name')
  [ -n "$id" ] && [ "$name" != "null" ] || die "Add villager $k answered no villager: $out"
  fam=$(curl -sf "$S/api/state" | jq -r --argjson id "$id" '.villagers[]|select(.id==$id)|.family_name // empty')
  fid=$(curl -sf "$S/api/state" | jq -r --argjson id "$id" '.villagers[]|select(.id==$id)|.family_id // empty')
  [ -n "$fam" ] && [ -n "$fid" ] || die "added villager $name has no family at once (paused, no tick)"
  n=$(curl -sf "$S/api/families" | jq '.families|length')
  [ "$n" -eq "$((n0+k))" ] || die "after adding $name the families list has $n families, want $((n0+k)) (paused, no tick)"
done
echo "PASS: an admin-added villager begins their own family at once, paused"

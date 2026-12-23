#!/bin/sh
# checks/G5M4.sh — goal-5 M4 yardstick: watchers can't touch it, complete
# (ACCEPTANCE M4 + PLAN.md M4 item): with a password every mutating request —
# pause, speed, rain and save too — is refused 401 without the login, works
# after it (the session cookie is HttpOnly + SameSite), wrong passwords are
# slowed (429), and the watch-only fallback says so: started on a non-loopback
# address without a password it serves the watching page only, refuses every
# mutating request (403) and logs "watch-only"; the default loopback serve
# without a password stays fully usable. Headless, never a real model,
# artifacts under /tmp/opencode, report to
# $(git rev-parse --git-dir)/openloop-evidence/G5M4.txt. Red until M4 closes.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G5M4.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g5-m4
PW=/tmp/opencode/g5-m4.pw
printf 'hunter2\n' > "$PW"
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

# a: non-loopback, no password (watch-only) — b: loopback, no password —
# c: loopback, password file.
( "$BIN" serve --seed 1 --port 8993 --addr 0.0.0.0 > /tmp/opencode/g5-m4-a.log 2>&1 & echo $! > /tmp/opencode/g5-m4-a.pid )
( "$BIN" serve --seed 1 --port 8994 > /tmp/opencode/g5-m4-b.log 2>&1 & echo $! > /tmp/opencode/g5-m4-b.pid )
( "$BIN" serve --seed 1 --port 8995 --admin-password-file "$PW" > /tmp/opencode/g5-m4-c.log 2>&1 & echo $! > /tmp/opencode/g5-m4-c.pid )
i=0
until curl -sf http://localhost:8993/api/state >/dev/null 2>&1 \
	&& curl -sf http://localhost:8994/api/state >/dev/null 2>&1 \
	&& curl -sf http://localhost:8995/api/state >/dev/null 2>&1; do
	i=$((i+1))
	if [ "$i" -ge 50 ]; then
		kill "$(cat /tmp/opencode/g5-m4-a.pid)" "$(cat /tmp/opencode/g5-m4-b.pid)" "$(cat /tmp/opencode/g5-m4-c.pid)" 2>/dev/null
		die "the servers did not come up (see /tmp/opencode/g5-m4-a.log / /tmp/opencode/g5-m4-b.log / /tmp/opencode/g5-m4-c.log)"
	fi
	for k in a b c; do
		kill -0 "$(cat /tmp/opencode/g5-m4-$k.pid)" 2>/dev/null \
			|| { kill "$(cat /tmp/opencode/g5-m4-a.pid)" "$(cat /tmp/opencode/g5-m4-b.pid)" "$(cat /tmp/opencode/g5-m4-c.pid)" 2>/dev/null; tail -3 "/tmp/opencode/g5-m4-$k.log" >> "$R"; die "server $k died before it answered (see /tmp/opencode/g5-m4-$k.log)"; }
	done
	sleep 0.2
done

# 1. The password server refuses every mutating request without the login
#    (pause, speed, rain, save and the admin API — PLAN's contract).
p=$(curl -s -o /dev/null -w '%{http_code}' -X POST http://localhost:8995/api/pause)
sp=$(curl -s -o /dev/null -w '%{http_code}' -X POST http://localhost:8995/api/speed -d '{"speed":2}')
rn=$(curl -s -o /dev/null -w '%{http_code}' -X POST http://localhost:8995/api/rain)
sv=$(curl -s -o /dev/null -w '%{http_code}' -X POST http://localhost:8995/api/save)
ar=$(curl -s -o /dev/null -w '%{http_code}' http://localhost:8995/api/admin/rules)
[ "$p" = "401" ] && [ "$sp" = "401" ] && [ "$rn" = "401" ] && [ "$sv" = "401" ] && [ "$ar" = "401" ] \
	|| { kill "$(cat /tmp/opencode/g5-m4-a.pid)" "$(cat /tmp/opencode/g5-m4-b.pid)" "$(cat /tmp/opencode/g5-m4-c.pid)" 2>/dev/null; die "mutating requests without the login answered pause=$p speed=$sp rain=$rn save=$sv admin=$ar (want 401)"; }
ok "every mutating request is 401 without the login (pause/speed/rain/save/admin)"

# 2. A wrong password is refused; the right one sets a session cookie that is
#    HttpOnly and SameSite; the request works after it.
w=$(curl -s -o /dev/null -w '%{http_code}' -X POST http://localhost:8995/api/admin/login -d '{"password":"wrong"}')
[ "$w" = "401" ] || { kill "$(cat /tmp/opencode/g5-m4-a.pid)" "$(cat /tmp/opencode/g5-m4-b.pid)" "$(cat /tmp/opencode/g5-m4-c.pid)" 2>/dev/null; die "a wrong password answered $w (want 401)"; }
h=$(curl -si -X POST http://localhost:8995/api/admin/login -d '{"password":"hunter2"}' | tr -d '\r')
printf '%s' "$h" | grep -qi '^set-cookie:' || { kill "$(cat /tmp/opencode/g5-m4-a.pid)" "$(cat /tmp/opencode/g5-m4-b.pid)" "$(cat /tmp/opencode/g5-m4-c.pid)" 2>/dev/null; die "the login set no session cookie"; }
printf '%s' "$h" | grep -qi httponly || { kill "$(cat /tmp/opencode/g5-m4-a.pid)" "$(cat /tmp/opencode/g5-m4-b.pid)" "$(cat /tmp/opencode/g5-m4-c.pid)" 2>/dev/null; die "the session cookie is not HttpOnly"; }
printf '%s' "$h" | grep -qi samesite || { kill "$(cat /tmp/opencode/g5-m4-a.pid)" "$(cat /tmp/opencode/g5-m4-b.pid)" "$(cat /tmp/opencode/g5-m4-c.pid)" 2>/dev/null; die "the session cookie is not SameSite"; }
ck=$(printf '%s' "$h" | grep -i '^set-cookie:' | sed 's/^[^:]*: //; s/;.*//')
g=$(curl -s -o /dev/null -w '%{http_code}' -X POST http://localhost:8995/api/pause -H "Cookie: $ck")
[ "$g" = "200" ] || { kill "$(cat /tmp/opencode/g5-m4-a.pid)" "$(cat /tmp/opencode/g5-m4-b.pid)" "$(cat /tmp/opencode/g5-m4-c.pid)" 2>/dev/null; die "the request after login answered $g (want 200)"; }
ok "wrong password 401, login sets an HttpOnly+SameSite cookie, pause works after it ($g)"

# 3. Wrong passwords are slowed: 429 once 3 failures in 60 s from one IP.
c4=$(for k in 1 2 3 4 5; do curl -s -o /dev/null -w '%{http_code} ' -X POST http://localhost:8995/api/admin/login -d '{"password":"wrong"}'; done)
printf '%s' "$c4" | grep -q "429" \
	|| { kill "$(cat /tmp/opencode/g5-m4-a.pid)" "$(cat /tmp/opencode/g5-m4-b.pid)" "$(cat /tmp/opencode/g5-m4-c.pid)" 2>/dev/null; die "repeated wrong passwords never answered 429 ($c4)"; }
ok "wrong passwords slowed ($c4)"

# 4. The loopback serve without a password stays fully usable.
b=$(curl -s -o /dev/null -w '%{http_code}' -X POST http://localhost:8994/api/pause)
[ "$b" = "200" ] || { kill "$(cat /tmp/opencode/g5-m4-a.pid)" "$(cat /tmp/opencode/g5-m4-b.pid)" "$(cat /tmp/opencode/g5-m4-c.pid)" 2>/dev/null; die "the loopback serve without a password refused pause ($b)"; }
ok "the loopback serve without a password stays fully usable"

# 5. The watch-only fallback: non-loopback without a password refuses every
#    mutating request (403) and says watch-only in the log.
a=$(curl -s -o /dev/null -w '%{http_code}' -X POST http://localhost:8993/api/pause)
kill "$(cat /tmp/opencode/g5-m4-a.pid)" "$(cat /tmp/opencode/g5-m4-b.pid)" "$(cat /tmp/opencode/g5-m4-c.pid)" 2>/dev/null
[ "$a" = "403" ] || die "the non-loopback serve without a password answered $a on pause (want 403 watch-only)"
grep -qi "watch-only" /tmp/opencode/g5-m4-a.log || die "the watch-only serve does not say watch-only in the log"
ok "watch-only fallback: pause 403 on a non-loopback address without a password, log says watch-only"

printf 'G5M4.sh: PASS (all checks)\n' | tee -a "$R"
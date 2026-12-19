# Serve probe

`tools/oe-probe` replaces the hand-rolled start-serve → sleep → curl → parse → kill job
that the serve-probe sessions ran by hand (curl 11 calls/3 sessions, sleep 8/5, python3
import 10/4 per the loop counts in DIRECTION.md).

- **verified**: item check passes verbatim — positive probe (assert log `^seed 1$`,
  `curl $OE_PROBE_URL/api/state | grep villagers`) exits 0; negative side is the
  bad-assertion probe (`seed 999` expected against a `seed 1` log) which exits 1 and is
  negated by `!` in the check. Report: `.git/openloop-evidence/oe-probe.txt`.
- **verified**: readiness is a real `/dev/tcp` connect poll (0.1s interval, 10s cap),
  no guessed sleeps; a dead BIN fails fast — `tools/oe-probe /bin/true -- ok.sh` →
  exit 1 with the child's log printed.
- **verified (our build)**: after SIGTERM the probe waits for the port to close, so the
  same port can be probed twice back-to-back (both runs exit 0); the assertion script
  runs under `sh` with `OE_PROBE_URL`/`OE_PROBE_LOG`/`OE_PROBE_PID` exported.
- **design note**: the port comes from BIN's own `--port P`/`--port=P` args (default
  8080, serve's default); the tool is a dev helper, not product code — verify.sh and CI
  do not run it (item checks and `[ux]` plays use it).
- **ruled out**: `openloop play` does not do this job (drives terminal UIs only), per
  DIRECTION.md's ruling that one tool item sits above M2b.

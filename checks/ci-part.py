#!/usr/bin/env python3
"""Run part K of N of every acceptance check, the earlier goals' included: python3 checks/ci-part.py K N

The list is checks/ci-list.json, which OpenLoop writes from CHECKS.md and the finished plans, with the seconds each
check took. For each check that passes, one line `OPENLOOP-CHECK ok <sha256 of its command>` goes to the log: OpenLoop
skips exactly those on its own machine and runs the rest there. A check with a `here` runs only there, for that reason."""
import hashlib, json, os, signal, subprocess, sys, tempfile, time

LIMIT = 2700  # seconds for one check
os.environ.setdefault("OPENEMERGENCE_PAGE", "classic")  # the checks of the 2D page open "/" (admin_session.go, pageFile)
VERIFY = " && ./verify.sh"  # checks that end in it go to one part, where it runs once for all of them
ALL_TESTS = " && go test ./... -count=1"  # right before it: verify.sh runs the same tests


def parts(checks, n):
    """Longest first, each to the part with the least work, so the parts end at about the same time."""
    load, out = [0] * n, [[] for _ in range(n)]
    whole = None
    for c in sorted(checks, key=lambda c: (-c["secs"], c["cmd"])):
        k = load.index(min(load))
        if c["cmd"].endswith(VERIFY):
            if whole is not None:
                out[whole].append(c)
                continue
            whole = k
        load[k] += c["secs"] + 2
        out[k].append(c)
    return out


def run(cmd):
    with tempfile.TemporaryFile() as log:  # not a pipe: a server a check left behind would keep that open
        p = subprocess.Popen(["sh", "-c", cmd], stdin=subprocess.DEVNULL, stdout=log, stderr=log, start_new_session=True)
        try:
            ok = p.wait(LIMIT) == 0
        except subprocess.TimeoutExpired:
            ok = False
            log.write(b"\nstopped after %d seconds\n" % LIMIT)
        try:  # nothing a check started outlives it, or it would hold a port the next one needs
            os.killpg(p.pid, signal.SIGKILL)
        except ProcessLookupError:
            pass
        p.wait()
        log.seek(0)
        return ok, log.read().decode(errors="replace")


verified = None


def check(cmd):
    """As run, but verify.sh at the end of a check runs once. Its own part of the check always runs."""
    global verified
    if not cmd.endswith(VERIFY):
        return run(cmd)
    ok, out = run(cmd[:-len(VERIFY)].removesuffix(ALL_TESTS))
    if not ok:
        return ok, out
    if os.environ.get("GITHUB_ACTIONS"):  # ci.yml runs the same tests on the same push, split over machines
        return True, out + "\nverify.sh: left to ci.yml\n"
    if not (verified and verified[0]):
        verified = run("./verify.sh")
    return verified[0], out + verified[1]


def main():
    k, n = int(sys.argv[1]), int(sys.argv[2])
    with open("checks/ci-list.json") as f:
        mine = parts([c for c in json.load(f) if not c.get("here")], n)[k - 1]
    tag = "v" + open("VERSION").read().strip()
    tagged = subprocess.run(["git", "rev-parse", "-q", "--verify", "refs/tags/" + tag], stdout=subprocess.DEVNULL).returncode == 0
    failed = []
    for c in mine:
        t = time.time()
        ok, out = check(c["cmd"])
        if not ok and not tagged:  # a check of the release passes only with its tag, which comes after the merge
            subprocess.run(["git", "tag", tag])
            ok, again = check(c["cmd"])
            out += "\nonce more with the tag " + tag + ":\n" + again
            subprocess.run(["git", "tag", "-d", tag], stdout=subprocess.DEVNULL)
        print("%s %4ds  %s" % ("pass" if ok else "FAIL", time.time() - t, c["name"]), flush=True)
        if ok:
            print("OPENLOOP-CHECK ok " + hashlib.sha256(c["cmd"].encode()).hexdigest(), flush=True)
        else:
            failed.append((c, out))
    for c, out in failed:
        print("\n==> FAIL %s\n    %s\n%s" % (c["name"], c["cmd"], out[-3000:].replace("OPENLOOP-CHECK", "(OPENLOOP-CHECK)")))  # only this script says so
    print("\npart %d of %d: %d checks, %d failed" % (k, n, len(mine), len(failed)))
    for c, _ in failed:
        print("FAIL " + c["name"])
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()

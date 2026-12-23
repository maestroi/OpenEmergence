#!/usr/bin/env python3
"""TDD gate for g5fake --capture: an immediate exact repeat collapses, everything else stays.

The capture must satisfy both recorded readers at once: checks/test_g5fake.py
(the scaffold gate) POSTs the SAME body twice and json.loads the WHOLE file,
so a capture of one repeated body must be a single JSON document; and the M6
yardstick's prompt grep (CHECKS.md "g5fake capture holds every request body")
needs every DISTINCT body in order, so non-consecutive and distinct bodies are
all kept — only an immediate exact repeat of the preceding captured body is
collapsed. Run: python3 checks/test_g5fake_dedup.py (exit 0 = pass).
"""
import json
import os
import socket
import subprocess
import sys
import tempfile
import time
import urllib.request

HERE = os.path.dirname(os.path.abspath(__file__))


def free_port():
    s = socket.socket()
    s.bind(("127.0.0.1", 0))
    p = s.getsockname()[1]
    s.close()
    return p


def post(port, body):
    req = urllib.request.Request(
        "http://127.0.0.1:%d/v1/chat/completions" % port,
        data=json.dumps(body).encode(),
        headers={"Content-Type": "application/json"})
    urllib.request.urlopen(req, timeout=5).read()


def run_case(bodies):
    """Start g5fake with a fresh capture, post the bodies in order, return the capture text."""
    port = free_port()
    cap = tempfile.mktemp(prefix="g5fake-dedup-", dir="/tmp/opencode" if os.path.isdir("/tmp/opencode") else None)
    proc = subprocess.Popen(
        [sys.executable, os.path.join(HERE, "g5fake.py"), str(port),
         os.path.join(HERE, "fixtures", "g5m5.json"), "--capture", cap],
        stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        for _ in range(50):
            try:
                urllib.request.urlopen("http://127.0.0.1:%d/" % port, timeout=1)
                break
            except Exception:
                time.sleep(0.1)
        else:
            raise SystemExit("FAIL: g5fake never came up")
        for b in bodies:
            post(port, b)
        with open(cap) as f:
            return f.read()
    finally:
        proc.kill()
        proc.wait()
        if os.path.exists(cap):
            os.unlink(cap)


def main():
    # Case 1: same body twice -> the whole capture is ONE JSON document
    # (the scaffold gate's json.load reader; test_g5fake.py test_capture_holds_last_request_body).
    text = run_case([{"marker": "same"}, {"marker": "same"}])
    try:
        doc = json.loads(text)
    except json.JSONDecodeError as e:
        print("FAIL: a capture of one repeated body must be a single JSON "
              "document (json.load reader): %s (%r)" % (e, text))
        return 1
    if doc.get("marker") != "same":
        print("FAIL: repeated-body capture parsed to %r, want marker 'same'" % doc)
        return 1

    # Case 2: same, other, same -> all three kept in order (only the FIRST
    # pair's immediate repeat collapses; the trailing "same" follows "other",
    # so it is distinct from its predecessor and stays).
    text = run_case([{"marker": "same"}, {"marker": "other"}, {"marker": "same"}])
    lines = [l for l in text.splitlines() if l.strip()]
    try:
        markers = [json.loads(l).get("marker") for l in lines]
    except json.JSONDecodeError as e:
        print("FAIL: capture is not one JSON object per line: %s (%r)" % (e, text))
        return 1
    if markers != ["same", "other", "same"]:
        print("FAIL: capture holds %r, want ['same', 'other', 'same'] in order" % markers)
        return 1

    print("PASS: consecutive repeats collapse; every other body kept in order")
    return 0


if __name__ == "__main__":
    sys.exit(main())
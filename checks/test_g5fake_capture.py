#!/usr/bin/env python3
"""TDD gate for g5fake --capture: every request body is captured, not just the last.

The M6 yardstick (checks/G5M6.sh leg 1) greps the capture for the prompt's
world words (hunger, energy, health, carry, distance, stock, days, actions).
A run asks many villagers and the last request need not be the one that
carries every word (an adjacent-bush villager's prompt omits the distance
line by M6a's design), so the capture must hold ALL request bodies, one
JSON object per line. Run: python3 checks/test_g5fake_capture.py (exit 0 = pass).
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


def main():
    port = free_port()
    cap = tempfile.mktemp(prefix="g5fake-capture-", dir="/tmp/opencode" if os.path.isdir("/tmp/opencode") else None)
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
            print("FAIL: g5fake never came up")
            return 1
        bodies = [{"marker": "first"}, {"marker": "second"}]
        for b in bodies:
            req = urllib.request.Request(
                "http://127.0.0.1:%d/v1/chat/completions" % port,
                data=json.dumps(b).encode(),
                headers={"Content-Type": "application/json"})
            urllib.request.urlopen(req, timeout=5).read()
        with open(cap) as f:
            lines = [l for l in f.read().splitlines() if l.strip()]
        got = [json.loads(l) for l in lines]
        markers = [g.get("marker") for g in got]
        if markers != ["first", "second"]:
            print("FAIL: capture holds %r, want both request bodies in order" % markers)
            return 1
        print("PASS: capture holds every request body, in order")
        return 0
    finally:
        proc.kill()
        proc.wait()
        if os.path.exists(cap):
            os.unlink(cap)


if __name__ == "__main__":
    sys.exit(main())

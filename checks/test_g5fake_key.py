#!/usr/bin/env python3
"""Unit gate for checks/g5fake.py's opt-in --require-key mode (goal-5 fix 2/2).

Runs the fake as a subprocess (an independent reader: plain HTTP clients,
no import of g5fake) and asserts the behaviour the keyed live proof relies
on: with --require-key KEY, a chat request whose Authorization header is
missing or not "Bearer KEY" gets 401 and the fake logs "oe-fake: auth
missing"; the right key gets the fixture reply and "oe-fake: auth ok"; a
refused request must not consume a fixture decision; and without the flag
every request is answered as before (the existing G5M gates send no
Authorization header and must stay green).

Run: python3 checks/test_g5fake_key.py
"""
import json
import os
import socket
import subprocess
import sys
import tempfile
import time
import unittest
import urllib.error
import urllib.request

HERE = os.path.dirname(os.path.abspath(__file__))
FAKE = os.path.join(HERE, "g5fake.py")
FX5 = os.path.join(HERE, "fixtures", "g5m5.json")

# The actions internal/sim ActionNames allow, in the order g5m5.json cycles.
G5M5_CYCLE = ["gather", "eat", "sleep", "talk", "idle"]
KEY = "s3cret"


def free_port():
    s = socket.socket()
    s.bind(("127.0.0.1", 0))
    port = s.getsockname()[1]
    s.close()
    return port


def start(port, logpath, extra=()):
    cmd = [sys.executable, FAKE, str(port), FX5] + list(extra)
    f = open(logpath, "wb")
    proc = subprocess.Popen(cmd, stdout=f, stderr=subprocess.STDOUT)
    deadline = time.time() + 10
    while time.time() < deadline:
        if proc.poll() is not None:
            f.close()
            with open(logpath) as g:
                log = g.read()
            raise AssertionError(
                "fake exited early rc=%s: %s" % (proc.returncode, log)
            )
        try:
            with urllib.request.urlopen("http://127.0.0.1:%d/" % port, timeout=1) as r:
                if r.status == 200:
                    return proc, f
        except Exception:
            time.sleep(0.1)
    proc.kill()
    f.close()
    raise AssertionError("fake never became ready on port %d" % port)


def chat(port, key=None):
    headers = {"Content-Type": "application/json"}
    if key is not None:
        headers["Authorization"] = "Bearer " + key
    req = urllib.request.Request(
        "http://127.0.0.1:%d/v1/chat/completions" % port,
        data=json.dumps({"model": "fake", "messages": [
            {"role": "user", "content": "probe"}]}).encode(),
        headers=headers,
    )
    try:
        with urllib.request.urlopen(req, timeout=5) as r:
            return r.status, json.loads(r.read())
    except urllib.error.HTTPError as e:
        return e.code, None


def logtext(path):
    with open(path) as f:
        return f.read()


class RequireKeyTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.mkdtemp(prefix="g5fake-key-")
        self.log = os.path.join(self.tmp, "fake.log")
        self.port = free_port()
        self.proc, self.f = start(self.port, self.log,
                                  ["--require-key", KEY])

    def tearDown(self):
        self.proc.kill()
        self.proc.wait(timeout=5)
        self.f.close()

    def test_missing_auth_gets_401_and_logs_missing(self):
        status, _ = chat(self.port)
        self.assertEqual(status, 401)
        self.assertIn("oe-fake: auth missing", logtext(self.log))

    def test_wrong_key_gets_401(self):
        status, _ = chat(self.port, key="wrong")
        self.assertEqual(status, 401)
        self.assertIn("oe-fake: auth missing", logtext(self.log))

    def test_right_key_gets_fixture_reply_and_logs_ok(self):
        # A refused request must not consume a fixture decision: after one
        # 401 the first answered request still carries cycle[0].
        chat(self.port)
        status, resp = chat(self.port, key=KEY)
        self.assertEqual(status, 200)
        decision = json.loads(resp["choices"][0]["message"]["content"])
        self.assertEqual(decision["action"], G5M5_CYCLE[0])
        self.assertIn("oe-fake: auth ok", logtext(self.log))


class DefaultModeTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.mkdtemp(prefix="g5fake-key-")
        self.log = os.path.join(self.tmp, "fake.log")
        self.port = free_port()
        self.proc, self.f = start(self.port, self.log)

    def tearDown(self):
        self.proc.kill()
        self.proc.wait(timeout=5)
        self.f.close()

    def test_without_the_flag_auth_is_not_required(self):
        # Regression: every existing G5M gate talks to the fake with no
        # Authorization header and must keep getting fixture replies.
        status, resp = chat(self.port)
        self.assertEqual(status, 200)
        decision = json.loads(resp["choices"][0]["message"]["content"])
        self.assertEqual(decision["action"], G5M5_CYCLE[0])
        self.assertNotIn("oe-fake: auth", logtext(self.log))


if __name__ == "__main__":
    unittest.main(verbosity=2)
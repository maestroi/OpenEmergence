#!/usr/bin/env python3
"""Unit gate for checks/g5fake.py — the goal-5 fake OpenAI-compatible model.

Runs the fake as a subprocess (an independent reader: plain HTTP clients,
no import of g5fake) and asserts the behaviour the goal-5 checks rely on:
readiness body at /, chat-completion replies cycling the fixture in order,
the reply content being the decision JSON internal/llm parses, and
--capture FILE holding the last request body. Fixtures are test data.

Run: python3 checks/test_g5fake.py
"""
import json
import os
import socket
import subprocess
import sys
import tempfile
import time
import unittest
import urllib.request

HERE = os.path.dirname(os.path.abspath(__file__))
FAKE = os.path.join(HERE, "g5fake.py")
FX5 = os.path.join(HERE, "fixtures", "g5m5.json")
FX6 = os.path.join(HERE, "fixtures", "g5m6.json")

# The actions internal/sim ActionNames allow, in the order g5m5.json cycles.
G5M5_CYCLE = ["gather", "eat", "sleep", "talk", "idle"]


def free_port():
    s = socket.socket()
    s.bind(("127.0.0.1", 0))
    port = s.getsockname()[1]
    s.close()
    return port


def start(port, fixture, capture=None):
    cmd = [sys.executable, FAKE, str(port), fixture]
    if capture:
        cmd += ["--capture", capture]
    proc = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    deadline = time.time() + 10
    while time.time() < deadline:
        if proc.poll() is not None:
            raise AssertionError(
                "fake exited early rc=%s: %s"
                % (proc.returncode, proc.stderr.read().decode())
            )
        try:
            with urllib.request.urlopen("http://127.0.0.1:%d/" % port, timeout=1) as r:
                if r.status == 200:
                    return proc
        except Exception:
            time.sleep(0.1)
    proc.kill()
    raise AssertionError("fake never became ready on port %d" % port)


def get_root(port):
    with urllib.request.urlopen("http://127.0.0.1:%d/" % port, timeout=5) as r:
        return r.status, r.read()


def post_chat(port, body):
    req = urllib.request.Request(
        "http://127.0.0.1:%d/v1/chat/completions" % port,
        data=json.dumps(body).encode(),
        headers={"Content-Type": "application/json"},
    )
    with urllib.request.urlopen(req, timeout=5) as r:
        return r.status, json.loads(r.read())


def chat(port):
    return post_chat(port, {"model": "fake", "messages": [
        {"role": "user", "content": "probe"}]})


class G5FakeTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.mkdtemp(prefix="g5fake-test-")
        self.cap = os.path.join(self.tmp, "cap.json")
        self.port = free_port()
        self.proc = start(self.port, FX5, self.cap)

    def tearDown(self):
        self.proc.kill()
        self.proc.wait(timeout=5)
        self.proc.stdout.close()
        self.proc.stderr.close()

    def test_readiness_body(self):
        status, body = get_root(self.port)
        self.assertEqual(status, 200)
        self.assertTrue(body.strip(), "GET / must serve a non-empty readiness body")

    def test_reply_is_openai_shape_with_fixture_decision(self):
        status, resp = chat(self.port)
        self.assertEqual(status, 200)
        content = resp["choices"][0]["message"]["content"]
        decision = json.loads(content)  # the shape internal/llm parses
        self.assertEqual(decision["action"], G5M5_CYCLE[0])

    def test_cycles_the_fixture_in_order_and_wraps(self):
        actions = []
        for _ in range(len(G5M5_CYCLE) + 1):
            _, resp = chat(self.port)
            actions.append(json.loads(resp["choices"][0]["message"]["content"])["action"])
        self.assertEqual(actions, G5M5_CYCLE + [G5M5_CYCLE[0]])

    def test_capture_holds_last_request_body(self):
        chat(self.port)
        chat(self.port)
        with open(self.cap) as f:
            captured = json.load(f)
        self.assertEqual(captured["model"], "fake")
        self.assertIn("probe", json.dumps(captured))

    def test_always_idle_fixture(self):
        port = free_port()
        proc = start(port, FX6)
        try:
            for _ in range(3):
                _, resp = chat(port)
                decision = json.loads(resp["choices"][0]["message"]["content"])
                self.assertEqual(decision["action"], "idle")
        finally:
            proc.kill()
            proc.wait(timeout=5)
            proc.stdout.close()
            proc.stderr.close()


if __name__ == "__main__":
    unittest.main(verbosity=2)
#!/usr/bin/env python3
"""g5fake — the fake OpenAI-compatible model server the goal-5 checks talk to.

Usage: python3 checks/g5fake.py PORT FIXTURE [--capture FILE] [--require-key KEY]

Serves the fixture named on the command line as chat-completion replies.
The fixture is a decision object ({"action","target","say","reason"}, the
shape internal/llm parses) or a list of them, consumed in order and cycled:
g5m5.json is a working brain cycling gather/eat/sleep/talk/idle, g5m6.json
the always-idle safety-net-off steer. GET / answers a readiness body for
port polling; POST /v1/chat/completions returns the next fixture decision
as choices[0].message.content. --capture FILE appends every request body,
one JSON object per line, collapsing only an immediate exact repeat of the
preceding captured body, for prompt inspections (a run asks many villagers
and the last request need not carry every prompt field. --require-key KEY
is opt-in (default off, so every existing gate is unchanged): a chat request
whose Authorization header is missing or not "Bearer KEY" gets 401 and the
fake logs "oe-fake: auth missing"; the right key gets the fixture reply and
"oe-fake: auth ok". Stdlib only; test data — never a real model, and the
fixtures are never goldens.
"""
import argparse
import json
import sys
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

READY_BODY = b"g5fake ready\n"


class Handler(BaseHTTPRequestHandler):
    server_version = "g5fake/1.0"

    def log_message(self, fmt, *args):
        sys.stderr.write("g5fake: " + (fmt % args) + "\n")

    def _send(self, status, body, ctype):
        self.send_response(status)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if self.path.split("?")[0] == "/":
            self._send(200, READY_BODY, "text/plain")
        else:
            self.send_error(404, "g5fake serves / and /v1/chat/completions only")

    def _auth_line(self, outcome):
        # Opt-in --require-key mode only: one line per chat request.
        sys.stdout.write("oe-fake: auth %s\n" % outcome)
        sys.stdout.flush()

    def do_POST(self):
        if self.path.split("?")[0] != "/v1/chat/completions":
            self.send_error(404, "g5fake serves / and /v1/chat/completions only")
            return
        length = int(self.headers.get("Content-Length") or 0)
        raw = self.rfile.read(length)
        if self.server.require_key:
            if self.headers.get("Authorization") == "Bearer " + self.server.require_key:
                self._auth_line("ok")
            else:
                self._auth_line("missing")
                self.send_error(401, "g5fake: missing or wrong Authorization header")
                return
        with self.server.state_lock:
            if self.server.capture_path:
                text = raw.decode("utf-8", "replace")
                if text != self.server.last_capture:
                    with open(self.server.capture_path, "a") as f:
                        f.write(text + "\n")
                    self.server.last_capture = text
            decision = self.server.decisions[self.server.counter % len(self.server.decisions)]
            self.server.counter += 1
        content = json.dumps(decision)
        reply = {
            "id": "chatcmpl-g5fake-%d" % self.server.counter,
            "object": "chat.completion",
            "model": "g5fake",
            "choices": [{
                "index": 0,
                "message": {"role": "assistant", "content": content},
                "finish_reason": "stop",
            }],
            "usage": {"prompt_tokens": 0, "completion_tokens": 0, "total_tokens": 0},
        }
        self._send(200, json.dumps(reply).encode(), "application/json")


def load_fixture(path):
    with open(path) as f:
        fx = json.load(f)
    decisions = fx if isinstance(fx, list) else [fx]
    for d in decisions:
        if not isinstance(d, dict) or not isinstance(d.get("action"), str):
            raise SystemExit("g5fake: %s: every decision needs a string \"action\"" % path)
    return decisions


def main():
    ap = argparse.ArgumentParser(description="fake OpenAI-compatible model server")
    ap.add_argument("port", type=int)
    ap.add_argument("fixture")
    ap.add_argument("--capture", metavar="FILE", help="write the last request body here")
    ap.add_argument("--require-key", metavar="KEY", default=None,
                    help="opt-in: refuse chat requests without Authorization: Bearer KEY")
    args = ap.parse_args()

    decisions = load_fixture(args.fixture)
    if args.capture:
        # Start from a clean capture so a stale file can never fake a pass.
        open(args.capture, "w").close()
    srv = ThreadingHTTPServer(("127.0.0.1", args.port), Handler)
    srv.decisions = decisions
    srv.counter = 0
    srv.capture_path = args.capture
    srv.last_capture = None
    srv.require_key = args.require_key
    srv.state_lock = threading.Lock()
    sys.stderr.write("g5fake: listening on 127.0.0.1:%d with %d fixture decision(s) from %s\n"
                     % (args.port, len(decisions), args.fixture))
    sys.stderr.flush()
    try:
        srv.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        srv.server_close()


if __name__ == "__main__":
    main()
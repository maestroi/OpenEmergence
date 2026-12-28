#!/bin/sh
# checks/families-feed-died-out.sh — fault 23: in the browser feed
# a died-out line read "The Talons have died out Rosa was the last."
# with no colon, although /api/state and the run log keep the colon
# and death lines in the browser keep theirs. Runs
# TestChatLineDiedOutKeepsColon through tools/oe-mapshot on the
# real web/app.js.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./cmd/openemergence -run '^TestChatLineDiedOutKeepsColon$' -count=1 -v

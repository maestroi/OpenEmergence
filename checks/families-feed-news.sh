#!/bin/sh
# checks/families-feed-news.sh — fault 22: the died-out and
# biggest-family lines are in the All feed and in /api/state, but
# not in the News tab. They are village-wide news, like deaths and
# finished buildings. Runs TestChatFilterFamilyNews through
# tools/oe-mapshot on the real web/app.js.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./cmd/openemergence -run '^TestChatFilterFamilyNews$' -count=1 -v

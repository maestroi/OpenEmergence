#!/bin/sh
# checks/container.sh [IMAGE] — builds the image and runs it the way
# deploy/stack.yml does (its command, a new named volume, the password as a
# read-only file): it must save, and a replaced container must go on with the
# same village. Needs a Docker daemon, so CI runs it, not the dev box.
set -eu
cd "$(dirname "$0")/.."
img=${1:-openemergence:check}
name=oe-check-$$
tmp=$(mktemp -d)
trap 'docker rm -f $name >/dev/null 2>&1 || true; docker volume rm $name >/dev/null 2>&1 || true; rm -rf "$tmp"' EXIT
die() { echo "FAIL: $1" >&2; docker logs $name 2>&1 | tail -5 >&2; exit 1; }

docker build -q -t "$img" . >/dev/null
printf 'only-for-this-check' >"$tmp/pw"
chmod 755 "$tmp" && chmod 644 "$tmp/pw"
# the stack's own arguments, one per line; the fake model address is never needed for a save
OE_IMAGE_TAG="$(cat VERSION)" docker stack config -c deploy/stack.yml | awk '
	/^    command:/ { on = 1; next }
	on && /^ +- / { sub(/^ +- /, ""); print; next }
	on { exit }' >"$tmp/args"
grep -qx -- --resume "$tmp/args" || die "deploy/stack.yml does not pass --resume"

start() {
	docker rm -f $name >/dev/null 2>&1 || true
	# shellcheck disable=SC2046 # no argument holds a space
	docker run -d --name $name -v $name:/data -v "$tmp/pw:/run/secrets/oe_admin_password:ro" \
		"$img" $(cat "$tmp/args") --day 2s >/dev/null
}
seed() { docker logs $name 2>&1 | sed -n 's/^seed //p' | head -1; }
saves() { docker exec $name sh -c 'ls /data/autosave 2>/dev/null | wc -l'; }

start
i=0
until [ "$(saves)" -gt 0 ]; do
	i=$((i + 1))
	[ "$i" -lt 60 ] || die "no autosave on the volume after 60 s"
	[ "$(docker inspect -f '{{.State.Running}}' $name)" = true ] || die "the container stopped"
	sleep 1
done
first=$(seed)
[ -n "$first" ] || die "no seed in the log"
docker logs $name 2>&1 | grep -q 'permission denied' && die "the volume is not writable"
start
sleep 3
[ "$(seed)" = "$first" ] || die "a replaced container started a new village (seed $first -> $(seed))"
echo "PASS: $img saves to its volume and continues village $first"

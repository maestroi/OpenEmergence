# GOAL.md "Done means": a Dockerfile that builds and runs `openemergence serve`.
# Two stages: build the static binary (stdlib-only, CGO off; the web page is
# embedded via assets.go, so the runtime stage carries nothing but the binary),
# then run `serve` on a slim base.
FROM golang:1.22-alpine AS build
WORKDIR /src
# go.mod + the root package's embed sources (VERSION, version.go, assets.go)
# + the embedded web/ tree + the packages cmd imports.
COPY go.mod VERSION version.go assets.go ./
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
RUN CGO_ENABLED=0 go build -trimpath -o /openemergence ./cmd/openemergence

FROM alpine:3.20
COPY --from=build /openemergence /usr/local/bin/openemergence
# GOAL outcome 5: run as a user other than root (M7a). A system account, no
# home, no shell — the binary needs nothing else; /healthz and the page bind
# above 1024 so no capability is needed either.
# /data is theirs too: a new named volume takes over this folder's owner, and
# without it every autosave failed with "permission denied" (0.5.0).
RUN addgroup -S oe && adduser -S oe -G oe && mkdir /data && chown oe:oe /data
USER oe
EXPOSE 8080
# `docker run --rm -p 8080:8080 openemergence` runs `openemergence serve`;
# pass flags after the image name: `... openemergence serve --seed 1`.
# serve binds 127.0.0.1 by default (goal-5 M4b), so the container sets
# OPENEMERGENCE_ADDR=0.0.0.0 to stay reachable through the published port
# (CMD stays exactly ["serve"], pinned by checks/M8.sh). Without a password
# that makes it watch-only (GOAL: an address other machines can reach serves
# the page only); set the password secret as in deploy/stack.yml to allow
# admin logins.
ENV OPENEMERGENCE_ADDR=0.0.0.0
ENTRYPOINT ["openemergence"]
CMD ["serve"]

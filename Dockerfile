# Orbital Colony, hosted. The game compiles and runs each player's Go code, so
# the image keeps the full Go toolchain; player programs run as the
# unprivileged "player" user (see cmd/orbital/aa_sandbox_linux.go).
FROM golang:1.27-bookworm

ENV GOROOT=/usr/local/go \
    GOTOOLCHAIN=local \
    GOFLAGS=-mod=mod \
    GOPROXY=off \
    GOCACHE=/var/cache/orbital-go \
    GOPATH=/go

RUN apt-get update && apt-get install -y --no-install-recommends iptables && rm -rf /var/lib/apt/lists/* \
 && update-alternatives --set iptables /usr/sbin/iptables-legacy \
 && update-alternatives --set ip6tables /usr/sbin/ip6tables-legacy \
 && groupadd --gid 10001 player \
 && useradd --uid 10001 --gid 10001 --no-create-home --shell /usr/sbin/nologin player \
 && mkdir -p /var/cache/orbital-go /data \
 && chown player:player /var/cache/orbital-go

WORKDIR /app
COPY go.mod go.sum ./
COPY colony/go.mod colony/go.sum* colony/
COPY labdeps/ labdeps/
RUN GOPROXY=https://proxy.golang.org,direct go mod download \
 && cd colony && GOPROXY=https://proxy.golang.org,direct go mod download \
 && cd ../labdeps && GOPROXY=https://proxy.golang.org,direct go mod download all

COPY . .
# the server builds with its own cache; the player's cache stays the player's
RUN GOCACHE=/tmp/server-cache go build -trimpath -o /usr/local/bin/orbital ./cmd/orbital \
 && rm -rf /tmp/server-cache \
 && chmod -R a+rX /app /go/pkg/mod \
 && su player -s /bin/sh -c 'cd /app/colony && go build ./...' \
 && rm -rf /app/saves /app/workspace /app/backups

EXPOSE 8080
# The server runs as root only to start player programs as "player"; saves
# live on the mounted volume at /data.
COPY deploy-entry.sh /usr/local/bin/orbital-entry
ENTRYPOINT ["orbital-entry"]
CMD ["-addr", "0.0.0.0:8080", "-colony", "/app/colony", "-saves", "/data/saves", "-workspace", "/tmp/orbital-workspace"]

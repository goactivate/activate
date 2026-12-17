# Multi-stage build producing a single static binary on an empty base image.
#
# The COPY --from=ui in the api stage must come BEFORE go build. //go:embed
# resolves at compile time, so getting that order wrong produces an image that
# builds cleanly and serves the API with no web interface.
#
# Base images are pinned by digest, not tag. A tag is a moving pointer, so
# a tag alone makes builds unreproducible and leaves nothing to audit if an
# upstream image is ever compromised. The tag is kept beside the digest so it is
# readable, and .github/dependabot.yml raises PRs to refresh it.

# ---- build the web interface ----------------------------------------------
# The Node line follows frontend/.nvmrc.
FROM node:26-alpine@sha256:df75aada7d777a1df91caffb68473c444bd6c9704280d878e6d66b4f638a58d3 AS ui

WORKDIR /src/frontend

# Manifests first, so the dependency layer caches independently of source
# changes: editing a .vue file should not trigger a reinstall.
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci

COPY frontend/ ./
# Vite writes to ../build/spa, so this builds into /src/build/spa.
RUN npm run build

# ---- build the Go binary ---------------------------------------------------
FROM golang:1.27.5-alpine@sha256:5f45016684b61f62471a0fb44e9f5db16a4583df2cd2897c8e601123415c124d AS api

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# The handoff. Must precede go build.
COPY --from=ui /src/build/spa ./build/spa

ARG VERSION=dev
# CGO_ENABLED=0 produces a fully static binary, which is what makes the empty
# runtime stage possible.
RUN CGO_ENABLED=0 GOOS=linux go build \
      -trimpath \
      -ldflags "-s -w -X main.Version=${VERSION}" \
      -o /out/activate .

# ---- assemble the runtime filesystem --------------------------------------
#
# Everything the binary needs from a base image, and nothing else: CA
# certificates, a passwd entry, a writable /tmp, and a data directory.
FROM golang:1.27.5-alpine@sha256:5f45016684b61f62471a0fb44e9f5db16a4583df2cd2897c8e601123415c124d AS rootfs

RUN apk add --no-cache ca-certificates

RUN set -eux; \
    mkdir -p /rootfs/etc/ssl/certs; \
    cp /etc/ssl/certs/ca-certificates.crt /rootfs/etc/ssl/certs/; \
    # 65532 is the conventional "nonroot" id, matching distroless, so volume
    # permissions set up for a distroless image keep working.
    echo 'nonroot:x:65532:65532:nonroot:/home/nonroot:/sbin/nologin' > /rootfs/etc/passwd; \
    echo 'nonroot:x:65532:' > /rootfs/etc/group; \
    # os.TempDir() returns /tmp unconditionally, and SQLite writes temp files
    # there. Without it both fail at runtime rather than at start.
    mkdir -m 1777 /rootfs/tmp; \
    mkdir -p /rootfs/data /rootfs/home/nonroot; \
    chown 65532:65532 /rootfs/data; \
    chown -R 65532:65532 /rootfs/home/nonroot

# ---- runtime ---------------------------------------------------------------
FROM scratch

ARG VERSION=dev
LABEL org.opencontainers.image.title="Activate" \
      org.opencontainers.image.description="a KMS activation server for Windows and Office volume licences, with its web interface built in" \
      org.opencontainers.image.source="https://github.com/goactivate/activate" \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.version="${VERSION}"

COPY --from=rootfs /rootfs/ /
COPY --from=api /out/activate /activate

# Numeric rather than a name, so Kubernetes' runAsNonRoot admission check can
# verify the image runs unprivileged without resolving /etc/passwd.
USER 65532:65532

WORKDIR /data
VOLUME ["/data"]

# Windows and Office ask for activation on 1688; people use the web interface
# on 8080.
EXPOSE 1688 8080

# The binary checks itself, because there is nothing else in here to do it
# with. Kubernetes should use an httpGet probe instead.
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
    CMD ["/activate", "healthcheck"]

# Defaults chosen so `docker run goactivate/activate` works with no arguments:
# production logging, and DB_NAME on the writable /data volume.
ENV APP_ENV=production \
    LOG_FORMAT=json \
    HOME=/home/nonroot

ENV DB_NAME=/data/activate.db


ENTRYPOINT ["/activate"]

# The backend links FAISS through bleve's vector search, so the image is
# glibc-based end to end: blevesearch's FAISS fork, go-faiss and bleve are all
# built and tested against glibc, and musl's 128 KiB default thread stacks are a
# poor fit for FAISS's OpenMP worker threads. Debian also gives us multiarch,
# which is what lets one machine build the other architecture's image without
# emulating it.
#
# CI does not need that: it builds each architecture on a runner of that
# architecture and merges the two into one manifest, so every stage there is
# native. Multiarch is what keeps a local `--platform linux/amd64,linux/arm64`
# build honest, and every stage below has to work both ways.

# Cross-compiled rather than emulated when host and target differ, so this stage
# never runs under QEMU. The pinned commit lives in the script; this layer is
# rebuilt only when the script changes.
FROM --platform=$BUILDPLATFORM golang:1.27-trixie AS faiss-build

ARG TARGETARCH

RUN --mount=type=cache,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,target=/var/lib/apt,sharing=locked \
    rm -f /etc/apt/apt.conf.d/docker-clean \
    && echo 'Binary::apt::APT::Keep-Downloaded-Packages "true";' > /etc/apt/apt.conf.d/keep-cache \
    && if [ "$TARGETARCH" != "$(dpkg --print-architecture)" ]; then dpkg --add-architecture "$TARGETARCH"; fi \
    && apt-get update \
    && apt-get install -y --no-install-recommends git cmake ninja-build g++ libopenblas-dev \
    && if [ "$TARGETARCH" = arm64 ] && [ "$TARGETARCH" != "$(dpkg --print-architecture)" ]; then \
         apt-get install -y --no-install-recommends g++-aarch64-linux-gnu libopenblas-dev:arm64; \
       fi

COPY scripts/faiss-build.sh /usr/local/bin/faiss-build.sh
RUN /usr/local/bin/faiss-build.sh --prefix /opt/faiss --target-arch "$TARGETARCH"

# Just the artifacts, so `docker buildx build --target faiss
# --output type=local,dest=./.faiss .` gives a developer lib/ and include/
# rather than a builder's whole root filesystem. See docs/development.md.
FROM scratch AS faiss
COPY --from=faiss-build /opt/faiss/ /

# PDFium, which all PDF work runs through, is a prebuilt library: a download
# for the target architecture, so this stage runs natively whatever the target.
# scripts/pdfium-fetch.sh owns the pinned release and its checksums.
FROM --platform=$BUILDPLATFORM golang:1.27-trixie AS pdfium

ARG TARGETARCH

COPY scripts/pdfium-fetch.sh /usr/local/bin/pdfium-fetch.sh
RUN /usr/local/bin/pdfium-fetch.sh --prefix /opt/pdfium --target-arch "$TARGETARCH"

FROM --platform=$BUILDPLATFORM golang:1.27-trixie AS backend-builder

ARG TARGETOS
ARG TARGETARCH

# Linking against libfaiss.so drags in the libraries it was itself linked
# against -- OpenBLAS and libgomp -- so they have to be here even for a native
# build. For a cross build they have to be here twice: multiarch installs the
# target's copies alongside the host's, next to the target's compiler.
RUN --mount=type=cache,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,target=/var/lib/apt,sharing=locked \
    rm -f /etc/apt/apt.conf.d/docker-clean \
    && echo 'Binary::apt::APT::Keep-Downloaded-Packages "true";' > /etc/apt/apt.conf.d/keep-cache \
    && if [ "$TARGETARCH" = arm64 ] && [ "$TARGETARCH" != "$(dpkg --print-architecture)" ]; then \
         dpkg --add-architecture arm64; \
       fi \
    && apt-get update \
    && apt-get install -y --no-install-recommends libopenblas0-pthread libgomp1 \
    && if [ "$TARGETARCH" = arm64 ] && [ "$TARGETARCH" != "$(dpkg --print-architecture)" ]; then \
         apt-get install -y --no-install-recommends \
           gcc-aarch64-linux-gnu libc6-dev-arm64-cross \
           libopenblas0-pthread:arm64 libgomp1:arm64; \
       fi

COPY --from=faiss / /opt/faiss/
COPY --from=pdfium /opt/pdfium/ /opt/pdfium/

WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download
COPY backend/ .

# -tags vectors is not optional: without it bleve compiles out SearchRequest.KNN
# and the backend does not build at all (see internal/fulltext/vectors_required.go).
#
# The compiler is chosen by whether this is a cross build, not by the target
# architecture: the aarch64 toolchain is only installed above when host != target,
# so on a native arm64 builder -- which is how CI builds the arm64 image -- naming
# it here would point CC at a binary that is not in the image. The library search
# path is per-architecture either way, and /usr/lib/aarch64-linux-gnu is where the
# arm64 OpenBLAS lives both natively and under multiarch. Only arm64-on-amd64 is
# wired up, so the other cross direction has to fail here rather than fall through
# to a compiler that would emit an object for the wrong architecture.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build,sharing=locked \
    set -eu; \
    case "$TARGETARCH" in \
      amd64 | arm64) ;; \
      *) echo "unsupported TARGETARCH: $TARGETARCH" >&2; exit 1 ;; \
    esac; \
    if [ "$TARGETARCH" = "$(dpkg --print-architecture)" ]; then \
      CC=gcc; EXTRA_LDFLAGS=; \
    elif [ "$TARGETARCH" = arm64 ]; then \
      CC=aarch64-linux-gnu-gcc; EXTRA_LDFLAGS=-L/usr/lib/aarch64-linux-gnu; \
    else \
      echo "no cross toolchain for $TARGETARCH on $(dpkg --print-architecture)" >&2; exit 1; \
    fi; \
    CGO_ENABLED=1 \
    CC="$CC" \
    GOOS="$TARGETOS" \
    GOARCH="$TARGETARCH" \
    CGO_CFLAGS="-I/opt/faiss/include" \
    CGO_LDFLAGS="-L/opt/faiss/lib -Wl,-rpath-link,/opt/faiss/lib $EXTRA_LDFLAGS" \
    PKG_CONFIG_PATH=/opt/pdfium/lib/pkgconfig \
    go build -tags vectors -o lemmary .

# The bundle is static JavaScript, HTML and CSS: identical whatever it is built
# for. So this stage builds for the host and both target images copy the same
# result, which in a local two-platform build is the difference between building
# the frontend once and building it twice with one of them emulated.
FROM --platform=$BUILDPLATFORM node:26-alpine AS frontend-builder

RUN npm install -g pnpm

WORKDIR /app/frontend
# pnpm-workspace.yaml carries the allowBuilds list, without which the install
# refuses to run esbuild's postinstall and VitePress cannot build.
COPY frontend/package.json frontend/pnpm-lock.yaml frontend/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY frontend/ .
COPY docs/ /app/docs/

RUN pnpm run build

FROM debian:trixie-slim
LABEL org.opencontainers.image.title="Lemmary" \
      org.opencontainers.image.description="Source-available document storage with OCR and AI metadata extraction" \
      org.opencontainers.image.source="https://github.com/buldezir/lemmary" \
      org.opencontainers.image.licenses="PolyForm-Noncommercial-1.0.0"
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
         libopenblas0-pthread libgomp1 wget ca-certificates \
    && rm -rf /var/lib/apt/lists/*
# FAISS is only ever loaded by the binary next to it, so the two libraries go to
# /usr/local/lib and ldconfig makes them findable without an rpath. faiss.ref
# rides along so a running image can be asked which FAISS it has -- which is how
# you tell two same-tag images of different architectures apart.
COPY --from=faiss /lib/libfaiss.so /lib/libfaiss_c.so /lib/faiss.ref /usr/local/lib/
# PDFium the same way; pdfium.ref names the release, and PDFium's licenses ship
# with the library as its Apache-2.0 terms require.
COPY --from=pdfium /opt/pdfium/lib/libpdfium.so /opt/pdfium/lib/pdfium.ref /usr/local/lib/
COPY --from=pdfium /opt/pdfium/share/doc/pdfium/ /usr/share/doc/pdfium/
RUN ldconfig
WORKDIR /app
# The app runs as this user, not root — the entrypoint drops privileges after
# adopting any pre-existing volume. pb_data is created here so a fresh named
# volume inherits its ownership instead of being initialised root-owned.
# local_ai stays empty: the built-in Lemmary Engine provider downloads its binaries
# and models into it on demand (LOCAL_AI_DIR), outside pb_data.
RUN groupadd --system --gid 1000 app \
    && useradd --system --uid 1000 --gid 1000 --no-create-home app \
    && mkdir -p /app/pb_data /app/local_ai && chown app:app /app/pb_data /app/local_ai
COPY --from=backend-builder /app/backend/lemmary /app/lemmary
COPY --from=frontend-builder /app/public /app/public
COPY scripts/docker-entrypoint.sh /app/docker-entrypoint.sh
RUN chmod +x /app/docker-entrypoint.sh

# OpenBLAS and OpenMP each start a thread per core by default, inside a process
# that is already serving requests concurrently. One thread apiece keeps a
# vector search from stalling the rest of the server on a small machine.
ENV OPENBLAS_NUM_THREADS=1 \
    OMP_NUM_THREADS=1

# FAISS allocates through glibc, whose dynamic mmap threshold climbs to the
# largest buffer freed so far, after which those buffers come from the arenas
# and freeing them never reaches the OS. A fixed threshold keeps large buffers
# on mmap, and two arenas stop per-thread arenas each holding their own hoard.
# Setting GLIBC_TUNABLES on the container replaces this whole string, so carry
# these two over when adding a tunable of your own.
ENV GLIBC_TUNABLES=glibc.malloc.arena_max=2:glibc.malloc.mmap_threshold=131072
ENV PORT=80
EXPOSE ${PORT}
# start-period is generous because first boot is the slow one: migrations, and
# rebuilding the search index over an archive that may already be large. A build
# that has more to do before it can serve (restoring or unpacking a data
# directory in a pre-boot step) needs the room too, and a start-period only
# delays when Docker starts reporting unhealthy — it costs a fast boot nothing.
HEALTHCHECK --interval=30s --timeout=3s --start-period=120s --retries=3 \
    CMD wget -q --spider "http://127.0.0.1:${PORT}/api/health" || exit 1
# Last, so a new commit changes only the config and no layer is rebuilt. CI
# passes the ref and commit; internal/updatecheck reads them, and an image built
# without them never checks for updates.
ARG LEMMARY_VERSION= LEMMARY_REVISION=
ENV LEMMARY_VERSION=$LEMMARY_VERSION \
    LEMMARY_REVISION=$LEMMARY_REVISION
ENTRYPOINT ["/app/docker-entrypoint.sh"]

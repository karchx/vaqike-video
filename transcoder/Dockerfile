# --- Stage 1: Builder ---
FROM debian:bookworm-slim AS builder

ARG BAZELISK_VERSION=v1.25.0
ARG TARGETARCH

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    curl \
    g++ \
    pkg-config \
    libavformat-dev \
    libavcodec-dev \
    libswscale-dev \
    libswresample-dev \
    libavutil-dev \
    libx264-dev \
    libwebp-dev \
    && curl -fsSL "https://github.com/bazelbuild/bazelisk/releases/download/${BAZELISK_VERSION}/bazelisk-linux-${TARGETARCH}" \
       -o /usr/local/bin/bazel \
    && chmod +x /usr/local/bin/bazel \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /workspace

COPY . .

RUN bazel build -c opt //src:vaqike \
    && install -m 0755 bazel-bin/src/vaqike /usr/local/bin/vaqike

# --- STAGE 2: Runtime
FROM debian:bookworm-slim AS runtime

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    libavformat59 \
    libavcodec59 \
    libswscale6 \
    libswresample4 \
    libavutil57 \
    libx264-164 \
    libwebp7 \
    libwebpdemux2 \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --gid 10001 cetacean \
    && useradd --uid 10001 --gid cetacean --no-create-home --shell /usr/sbin/nologin bea \
    && mkdir -p /out \
    && chown bea:cetacean /out

COPY --from=builder /usr/local/bin/vaqike /usr/local/bin/vaqike

USER 10001:10001

WORKDIR /out

ENTRYPOINT ["/usr/local/bin/vaqike"]


# syntax=docker/dockerfile:1
# hadolint global ignore=DL3008
FROM golang:1.27-trixie AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download
COPY . .
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags "-w -s -X main.Version=$VERSION" -o /app/bin/sigismundo ./cmd/sigismundo

FROM golang:1.27-trixie AS dxvk
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
# renovate: datasource=github-releases depName=doitsujin/dxvk
ARG DXVK_VERSION=3.2.1
RUN mkdir /dxvk && curl -fsSL https://github.com/doitsujin/dxvk/releases/download/v$DXVK_VERSION/dxvk-$DXVK_VERSION.tar.gz \
    | tar -xz -C /dxvk --strip-components=2 dxvk-$DXVK_VERSION/x64/d3d11.dll dxvk-$DXVK_VERSION/x64/dxgi.dll

FROM debian:13-slim
# The base image's docker-clean hook deletes downloaded .debs, which would leave the apt cache mount empty.
RUN --mount=type=cache,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,target=/var/lib/apt,sharing=locked \
    rm -f /etc/apt/apt.conf.d/docker-clean \
    && echo 'Binary::apt::APT::Keep-Downloaded-Packages "true";' > /etc/apt/apt.conf.d/keep-cache \
    && dpkg --add-architecture i386 \
    && apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    ffmpeg \
    fonts-liberation \
    intel-media-va-driver \
    libmfx-gen1.2 \
    libgl1-mesa-dri \
    libglx-mesa0 \
    libvulkan1 \
    mesa-va-drivers \
    mesa-vulkan-drivers \
    pulseaudio \
    wine \
    wine32:i386 \
    wine64 \
    xvfb
# Xvfb running as non-root can't create its socket dir itself.
RUN useradd -u 1000 -m -d /app sigismundo && mkdir /data /games && chown sigismundo /data \
    && mkdir -m 1777 /tmp/.X11-unix

COPY --link --from=dxvk /dxvk /opt/dxvk
COPY --link --from=builder /app/bin/sigismundo /usr/local/bin/sigismundo

ENV GO_ENV=production \
    DATA_DIR=/data \
    GAMES_DIR=/games \
    WINEPREFIX=/data/wine \
    AUDIO_MODE=spawn \
    SERVER_ADDRESS=0.0.0.0:8080
USER 1000
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["sigismundo"]

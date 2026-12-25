# syntax=docker/dockerfile:1
# Tests Gantry on Linux and builds the deb and rpm packages:
#   wails3 task package:linux
FROM golang:1.27-trixie AS toolchain
RUN apt-get update && apt-get install -y --no-install-recommends \
      nodejs npm gcc libc6-dev pkg-config libgtk-4-dev libwebkitgtk-6.0-dev tcpdump procps \
    && rm -rf /var/lib/apt/lists/*
RUN go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0

FROM toolchain AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY frontend/package.json frontend/package-lock.json ./frontend/
RUN cd frontend && npm ci --no-audit --no-fund
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go test ./internal/... && wails3 task linux:package

FROM scratch AS packages
COPY --from=build /src/bin/*.deb /src/bin/*.rpm /

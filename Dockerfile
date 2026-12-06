# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.27-trixie AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=1.1.1
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" \
    -o /out/muos-observer ./cmd/muos-observer

FROM gcr.io/distroless/static-debian13:nonroot
LABEL org.opencontainers.image.source="https://github.com/websanya/muos-observer" \
      org.opencontainers.image.licenses="MIT"
COPY --from=builder /out/muos-observer /usr/local/bin/muos-observer
ENTRYPOINT ["/usr/local/bin/muos-observer"]
CMD ["run", "-config", "/etc/muos-observer/config.yaml"]

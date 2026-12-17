# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.27-trixie@sha256:0265811751813d84b20ece57dc7af6c2f9832595c5e8dc3d138f05aca9f9bf28 AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=1.3.2
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" \
    -o /out/muos-observer ./cmd/muos-observer

RUN install -d -m 0750 /out/state

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
LABEL org.opencontainers.image.source="https://github.com/websanya/muos-observer" \
      org.opencontainers.image.licenses="MIT"
ENV MUOS_OBSERVER_LISTEN=0.0.0.0:9477
COPY --from=builder /out/muos-observer /usr/local/bin/muos-observer
COPY --from=builder --chown=65532:65532 /out/state /var/lib/muos-observer
USER 65532:65532
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD ["/usr/local/bin/muos-observer", "healthcheck"]
ENTRYPOINT ["/usr/local/bin/muos-observer"]
CMD ["run", "-config", "/etc/muos-observer/config.yaml"]

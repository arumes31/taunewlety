# Build stage
FROM golang:1.27.5-alpine3.24@sha256:73ccbb50bd7aee45389a12248d61e76f144a841429551fd6208201b535b09868 AS builder

WORKDIR /app

# Copy go.mod and go.sum
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the app with version injection
ARG VERSION=v0.1-dev
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-X 'taunewlety/internal/app/taunewlety.Version=${VERSION}'" -o main ./cmd/taunewlety/main.go


# Final stage
FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e

WORKDIR /app

RUN apk upgrade --no-cache && apk add --no-cache wget 'libcrypto3>=3.5.10-r0' 'libssl3>=3.5.10-r0' \
    'busybox>=1.38.0-r13' 'busybox-binsh>=1.38.0-r13' 'ssl_client>=1.38.0-r13' \
  && adduser -D -H -u 10001 app \
  && mkdir -p /data && chown app:app /data

COPY --from=builder /app/main .
COPY --from=builder /app/web ./web

# For production deployments, use DB_TYPE=postgres instead of SQLite.
# An existing SQLite volume created by an older (root) image must be
# chowned to UID 10001 once.
VOLUME /data

# Run unprivileged.
USER 10001

# Probe over HTTPS when the server is configured for direct TLS, otherwise
# plain HTTP. Certificate validation is skipped because the probe targets
# localhost, where the certificate's hostname will not match.
# This is a GET, not --spider: --spider issues a HEAD, and the router only
# answers GET on /health, so a spider probe always reports 404.
HEALTHCHECK --interval=30s --timeout=3s \
  CMD sh -c 'if [ -n "$TLS_CERT" ] && [ -n "$TLS_KEY" ]; then \
        wget --no-verbose --tries=1 --no-check-certificate -O /dev/null "https://localhost:${PORT:-8080}/health"; \
      else \
        wget --no-verbose --tries=1 -O /dev/null "http://localhost:${PORT:-8080}/health"; \
      fi' || exit 1

EXPOSE 8080

CMD ["./main"]

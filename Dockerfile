# syntax=docker/dockerfile:1

# ==============================================================================
# Stage 1: Dependencies
# ==============================================================================
FROM golang:1.27.5-alpine AS deps

WORKDIR /src

# Copy dependency manifests first to maximize layer caching
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# ==============================================================================
# Stage 2: Builder
# ==============================================================================
FROM deps AS builder

ARG TARGETOS=linux
ARG TARGETARCH=amd64

# Copy application source
COPY cmd/ ./cmd/
COPY internal/ ./internal/

# Build a statically linked, stripped binary
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# ==============================================================================
# Stage 3: Runtime
# ==============================================================================
FROM alpine:3.21 AS runtime

ARG PORT=8080

# Install only runtime essentials (TLS certs & timezone data) and create non-root user
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S appgroup \
    && adduser -S -G appgroup -H -D appuser

WORKDIR /app

# Copy compiled binary with non-root ownership in one step
COPY --from=builder --chown=appuser:appgroup /out/server /app/server

ENV GIN_MODE=release \
    PORT=${PORT}

EXPOSE ${PORT}

USER appuser:appgroup

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -q -O /dev/null "http://127.0.0.1:${PORT}/health" || exit 1

ENTRYPOINT ["/app/server"]

# ── Stage 1: Build ─────────────────────────────────────────────────────────────
FROM golang:1.26-alpine AS builder

WORKDIR /build

# Download modules first — this layer is cached until go.mod or go.sum changes.
COPY go.mod go.sum ./
RUN go mod download

# Copy the full source tree and compile.
# CGO_ENABLED=0 produces a statically-linked binary that runs on Alpine.
# -ldflags="-s -w" strips debug info, reducing the binary size by ~30%.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o server ./cmd/server

# ── Stage 2: Runtime ───────────────────────────────────────────────────────────
FROM alpine:3.20

# ca-certificates: required for TLS handshakes when fetching HTTPS RSS feeds.
# tzdata: required for timezone-aware date parsing in the XML parser.
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /build/server ./server
# Migrations are read from disk at startup by RunMigrations.
COPY migrations/ ./migrations/

EXPOSE 8080

ENTRYPOINT ["./server"]

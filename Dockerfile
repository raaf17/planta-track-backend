FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install build deps (PostGIS client headers tidak diperlukan — driver pure Go)
RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o bin/planta-track-backend ./cmd/web/main.go

# ── Runtime image ─────────────────────────────────────────────
FROM alpine:3.19

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata curl
ENV TZ=Asia/Jakarta

COPY --from=builder /app/bin/planta-track-backend .
COPY --from=builder /app/config.json .

EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

CMD ["./planta-track-backend"]
# ── 1-bosqich: build ────────────────────────────────────────
# --platform=$BUILDPLATFORM: build mashinasining native arxitekturasida compile qiladi
# TARGETOS/TARGETARCH: Docker --platform flagidan avtomatik olinadi
FROM --platform=$BUILDPLATFORM golang:1.23-alpine AS builder

WORKDIR /app

# Dependency'larni oldin nusxalash (Docker layer cache uchun)
COPY go.mod go.sum ./
RUN go mod download

# Manba kodini nusxalash va binary build qilish
COPY . .
ARG TARGETOS=linux
ARG TARGETARCH=amd64
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -ldflags="-w -s" -o /bot ./cmd/bot

# ── 2-bosqich: minimal runtime ───────────────────────────────
FROM alpine:3.19

# SSL sertifikatlari (HTTPS so'rovlari uchun)
RUN apk --no-cache add ca-certificates

# Ishchi papka: bot_config.json va bot_storage.json shu yerda saqlanadi
# PersistentVolume shu papkaga mount qilinadi
WORKDIR /data

COPY --from=builder /bot /bot

# Non-root user
RUN addgroup -S bot && adduser -S bot -G bot && \
    chown bot:bot /data
USER bot

ENTRYPOINT ["/bot"]


# ============================================================
# Backend Go — multi-stage build, image kecil & aman.
# Build:  docker build -t perpustakaan-backend ./backend
# ============================================================

# ---- Stage 1: build ----
FROM golang:1.25-alpine AS builder
WORKDIR /src

# Cache layer dependensi (hanya go.mod/go.sum yang berubah memicu re-download)
COPY go.mod go.sum ./
RUN go mod download

# Build binary (tanpa CGO — pgx murni Go; strip simbol untuk ukuran kecil)
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/perpustakaan ./cmd/perpustakaan

# ---- Stage 2: runtime ----
FROM alpine:3.20
# ca-certificates diperlukan untuk koneksi TLS (mis. Neon dengan sslmode=require)
RUN apk add --no-cache ca-certificates && \
    adduser -D -H -u 10001 appuser

COPY --from=builder /out/perpustakaan /usr/local/bin/perpustakaan

USER appuser
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["perpustakaan"]

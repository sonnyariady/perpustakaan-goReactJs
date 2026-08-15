#!/usr/bin/env bash
# ============================================================
# check-vercel-function.sh — compile-check fungsi serverless Vercel.
#
# Fungsi Vercel Go berada di api/[...all].go (nama catch-all resmi Vercel).
# `go build ./...` tidak bisa membangun file bernama [...all].go karena
# kurung siku dianggap glob oleh tooling Go lokal — jadi dikompilasi lewat
# salinan dengan nama aman (main.go) di direktori sementara .chk-vercel.
#
# Vercel sendiri membangun file ini dengan benar (penanganan khusus catch-all).
# Skrip ini hanya untuk validasi LOKAL / CI sebelum push.
# ============================================================
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

CHK="$ROOT/.chk-vercel"
rm -rf "$CHK"
mkdir -p "$CHK"
trap 'rm -rf "$CHK"' EXIT

cp "api/[...all].go" "$CHK/main.go"
cp go.mod go.sum "$CHK/"
# replace relatif: di .chk-vercel path backend-nya ../backend
sed -i 's|replace peminjaman-buku => ./backend|replace peminjaman-buku => ../backend|' "$CHK/go.mod"

(cd "$CHK" && go build -o chk .)

echo "OK: fungsi serverless Vercel (api/[...all].go) terkompilasi"

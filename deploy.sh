#!/usr/bin/env bash
# ============================================================
# deploy.sh — validasi lokal, lalu commit & push sekali jalan.
#
# Pemakaian:
#   ./deploy.sh "Pesan commit"   # validasi → commit → push
#   ./deploy.sh --dry-run        # HANYA validasi, tanpa commit/push
#
# Alur:
#   1. Backend : go vet + go test ./... (test PostgreSQL di-skip bila DB
#      tidak tersedia — tidak mengganggu).
#   2. Frontend: npm ci (bila node_modules belum ada) + npm run build.
#   3. Jika semua lulus → git add -A, commit, lalu push ke origin.
#
# Catatan: script ini meng-commit SEMUA perubahan yang ada (git add -A).
# Jalankan dari root repo. Membutuhkan bash (Git Bash/WSL/macOS/Linux).
# ============================================================
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

# ---------- Argumen ----------
DRY_RUN=0
if [ "${1:-}" = "--dry-run" ]; then
  DRY_RUN=1
  MESSAGE="${2:-}"
else
  MESSAGE="${1:-}"
fi

if [ "$DRY_RUN" -eq 0 ] && [ -z "$MESSAGE" ]; then
  echo "Gunakan: ./deploy.sh \"Pesan commit\"" >&2
  echo "         ./deploy.sh --dry-run   (validasi saja)" >&2
  exit 1
fi

# ---------- 1/4 Validasi backend ----------
echo "==> [1/4] Validasi backend: go vet + go test ./..."
( cd backend && go vet ./... && go test ./... )

# ---------- 1b/4 Compile-check fungsi serverless Vercel ----------
echo "==> [1b/4] Compile-check fungsi serverless Vercel (api/[...all].go)"
bash scripts/check-vercel-function.sh

# ---------- 2/4 Validasi frontend ----------
echo "==> [2/4] Validasi frontend: npm run build"
( cd frontend && { [ -d node_modules ] || npm ci; } && npm run build )

echo "==> Validasi selesai — semua lulus ✓"

# ---------- Dry-run: berhenti di sini ----------
if [ "$DRY_RUN" -eq 1 ]; then
  echo "(dry-run) Tidak commit/push. Perubahan yang akan ikut:"
  git status --short
  exit 0
fi

# ---------- 3/4 Commit & push ----------
echo "==> [3/4] Commit & push ..."
git add -A
if git diff --cached --quiet; then
  echo "Tidak ada perubahan untuk di-commit."
  exit 0
fi

git commit -m "$MESSAGE"

BRANCH="$(git rev-parse --abbrev-ref HEAD)"
if git remote get-url origin >/dev/null 2>&1; then
  if git push origin "$BRANCH" 2>/dev/null; then
    echo "✓ Push ke origin/$BRANCH berhasil"
  else
    git push -u origin "$BRANCH"
    echo "✓ Push ke origin/$BRANCH berhasil (upstream di-set)"
  fi
else
  echo "⚠ Tidak ada remote 'origin' — commit sudah dibuat, push dilewati."
  echo "  Tambahkan remote dulu:  git remote add origin <url-repo-github>"
fi

echo "Selesai. 🎉"

# ============================================================
# Frontend React — build Vite lalu disajikan oleh nginx.
# Build:  docker build -t perpustakaan-frontend ./frontend
#
# Cara menghubungkan API:
#   - Default: nginx memproksi /api ke service "backend:8080"
#     (docker-compose), same-origin tanpa CORS.
#   - Standalone: build dengan --build-arg VITE_API_URL=https://...
#     lalu frontend memanggil backend langsung.
# ============================================================

# ---- Stage 1: build ----
FROM node:24-alpine AS builder
WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY . .
ARG VITE_API_URL=""
ENV VITE_API_URL=$VITE_API_URL
RUN npm run build

# ---- Stage 2: runtime ----
FROM nginx:alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/dist /usr/share/nginx/html
EXPOSE 80

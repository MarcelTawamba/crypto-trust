# Stage 1: Build React/Vite frontend bundle
FROM node:22-alpine AS web-builder
WORKDIR /src/apps/web
COPY apps/web/package.json apps/web/package-lock.json ./
RUN npm ci
COPY apps/web/ ./
RUN npm run build

# Stage 2: Build static Go API binary
FROM golang:1.23-alpine AS api-builder
WORKDIR /src/apps/api
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download
COPY apps/api/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# Stage 3: Minimal distroless runtime (single-service Cloud Run demo)
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=api-builder /out/api /api
COPY --from=web-builder /src/apps/web/dist /web

ENV PORT=8080 \
    SANDBOX_MODE=true \
    STATIC_DIR=/web \
    BILLING_ENABLED=false \
    CHECKIN_SWEEP_INTERVAL=1h

EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]

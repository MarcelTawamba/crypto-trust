# API-only distroless image for split frontend/backend deployments
FROM golang:1.23-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/api /api
ENV PORT=8080 \
    BILLING_ENABLED=false
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]

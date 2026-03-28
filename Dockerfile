FROM golang:1.26-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY src ./src

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/hosted-app-dashboard ./src

# Distroless image includes CA certificates for HTTPS to Coolify.
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app

COPY --from=builder /out/hosted-app-dashboard /app/hosted-app-dashboard
COPY assets ./assets

ENV SERVER_PORT=:6950

EXPOSE 6950

USER nonroot:nonroot

ENTRYPOINT ["/app/hosted-app-dashboard"]

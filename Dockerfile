# --- build stage ---
FROM golang:1.24 AS build
WORKDIR /src

# Cache modules first.
COPY go.mod go.sum ./
RUN go mod download

# Build a static binary (no CGO) so it runs on distroless.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/api ./cmd/api

# --- runtime stage ---
# distroless/static ships CA certificates, needed for TLS to a managed MySQL.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api

# Render (and most PaaS) inject PORT; the app reads it and binds 0.0.0.0:$PORT.
EXPOSE 8080
ENTRYPOINT ["/api"]

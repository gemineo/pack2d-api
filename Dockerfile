FROM golang:1.26-alpine AS builder

WORKDIR /build

# Copy go mod files first for better layer caching
COPY go.mod go.sum ./
# Copy the local pack2d dependency
COPY ../pack2d /pack2d

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w -X main.version=$(git describe --tags --always --dirty 2>/dev/null || echo dev)" \
    -o pack2d-api \
    ./cmd/pack2d-api

FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /build/pack2d-api /pack2d-api

EXPOSE 8080

ENTRYPOINT ["/pack2d-api"]

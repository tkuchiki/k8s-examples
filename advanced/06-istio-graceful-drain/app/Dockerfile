# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Download grpc_health_probe for Kubernetes readiness probes
RUN wget -qO/bin/grpc_health_probe https://github.com/grpc-ecosystem/grpc-health-probe/releases/download/v0.4.24/grpc_health_probe-linux-amd64 && \
    chmod +x /bin/grpc_health_probe

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o /usr/local/bin/grpc-server ./cmd/server
RUN go build -o /usr/local/bin/grpc-client ./cmd/client

# Use a minimal alpine image for the final stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates curl

COPY --from=builder /bin/grpc_health_probe /bin/grpc_health_probe
COPY --from=builder /usr/local/bin/grpc-server /usr/local/bin/grpc-server
COPY --from=builder /usr/local/bin/grpc-client /usr/local/bin/grpc-client

CMD ["/usr/local/bin/grpc-server"]

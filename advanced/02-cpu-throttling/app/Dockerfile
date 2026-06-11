FROM golang:1.25-alpine as builder

WORKDIR /app

# Install dependencies first for caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o cpu-throttling-demo main.go

FROM alpine:3.19

# CA certificates for outgoing requests
RUN apk --no-cache add ca-certificates

COPY --from=builder /app/cpu-throttling-demo /usr/local/bin/

EXPOSE 8080

CMD ["cpu-throttling-demo"]

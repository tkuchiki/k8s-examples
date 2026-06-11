FROM golang:1.25-alpine AS builder

# Install protoc
RUN apk add --no-cache protobuf-dev protoc

WORKDIR /build

# Copy go mod and sum files
COPY go.mod go.sum ./
RUN go mod download

# Install protoc plugins
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Copy source
COPY . .

# Generate proto
RUN export PATH=$PATH:$(go env GOPATH)/bin && \
    protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/echo.proto

# Build binaries
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/grpc-server ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/grpc-client ./cmd/client

FROM alpine:3.19
RUN apk add --no-cache ca-certificates

COPY --from=builder /bin/grpc-server /usr/local/bin/grpc-server
COPY --from=builder /bin/grpc-client /usr/local/bin/grpc-client

CMD ["/usr/local/bin/grpc-server"]

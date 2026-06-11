FROM golang:1.25-alpine AS builder

RUN apk add --no-cache protobuf-dev protoc

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

COPY . .

RUN export PATH=$PATH:$(go env GOPATH)/bin && \
    protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/echo.proto

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/grpc-server ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/grpc-client ./cmd/client

FROM alpine:3.19
RUN apk add --no-cache ca-certificates

COPY --from=builder /bin/grpc-server /usr/local/bin/grpc-server
COPY --from=builder /bin/grpc-client /usr/local/bin/grpc-client

CMD ["/usr/local/bin/grpc-server"]

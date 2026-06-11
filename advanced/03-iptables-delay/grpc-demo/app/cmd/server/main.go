package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	pb "github.com/tkuchiki/k8s-examples/advanced/03-iptables-delay/grpc-demo/app/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

type echoServer struct {
	pb.UnimplementedEchoServiceServer
	hostname string
}

func (s *echoServer) Ping(ctx context.Context, req *pb.PingRequest) (*pb.PingResponse, error) {
	return &pb.PingResponse{
		ServerHostname: s.hostname,
		Message:        "Pong: " + req.GetMessage(),
	}, nil
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "50051"
	}

	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		log.Fatalf("failed to listen on port %s: %v", port, err)
	}

	s := grpc.NewServer()

	// Register Echo Service
	pb.RegisterEchoServiceServer(s, &echoServer{hostname: hostname})

	// Register Health Service
	healthcheck := health.NewServer()
	grpc_health_v1.RegisterHealthServer(s, healthcheck)

	log.Printf("Starting gRPC server on port %s (hostname: %s)...", port, hostname)

	go func() {
		if err := s.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down gRPC server...")
	healthcheck.SetServingStatus("", grpc_health_v1.HealthCheckResponse_NOT_SERVING)
	s.GracefulStop()
}

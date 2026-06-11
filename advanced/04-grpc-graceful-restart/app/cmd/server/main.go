package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	pb "github.com/tkuchiki/k8s-examples/advanced/04-grpc-graceful-restart/app/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

type echoServer struct {
	pb.UnimplementedEchoServiceServer
	hostname string
}

func (s *echoServer) Ping(ctx context.Context, req *pb.PingRequest) (*pb.PingResponse, error) {
	// Simulate some work
	time.Sleep(100 * time.Millisecond)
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

	// Read Good/Bad configuration
	enableGracefulShutdown := strings.ToLower(os.Getenv("ENABLE_GRACEFUL_SHUTDOWN")) == "true"

	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		log.Fatalf("failed to listen on port %s: %v", port, err)
	}

	s := grpc.NewServer()

	pb.RegisterEchoServiceServer(s, &echoServer{hostname: hostname})

	healthcheck := health.NewServer()
	grpc_health_v1.RegisterHealthServer(s, healthcheck)

	log.Printf("Starting gRPC server on port %s (hostname: %s), GracefulShutdown: %v", port, hostname, enableGracefulShutdown)

	go func() {
		if err := s.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Printf("Received signal: %v", sig)

	// Mark health as not serving so readiness probes fail immediately
	healthcheck.SetServingStatus("", grpc_health_v1.HealthCheckResponse_NOT_SERVING)

	if enableGracefulShutdown {
		log.Println("Shutting down gRPC server GRACEFULLY (sending GOAWAY and waiting for active RPCs to finish)...")
		s.GracefulStop()
		log.Println("Graceful shutdown complete.")
	} else {
		log.Println("Shutting down gRPC server ABRUPTLY (Active RPCs and connections will be forcefully killed)...")
		s.Stop()
		os.Exit(0)
	}
}

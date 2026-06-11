package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	pb "github.com/tkuchiki/k8s-examples/advanced/06-istio-graceful-drain/app/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

type server struct {
	pb.UnimplementedEchoServiceServer
	hostname string
}

func (s *server) Ping(ctx context.Context, in *pb.PingRequest) (*pb.PingResponse, error) {
	return &pb.PingResponse{
		Message:        "Echo: " + in.GetMessage(),
		ServerHostname: s.hostname,
	}, nil
}

func main() {
	hostname, _ := os.Hostname()
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterEchoServiceServer(s, &server{hostname: hostname})

	// Register Standard Health check server for Kubernetes Probes
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(s, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	healthServer.SetServingStatus("echo.EchoService", grpc_health_v1.HealthCheckResponse_SERVING)

	go func() {
		log.Printf("server listening at %v", lis.Addr())
		if err := s.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()

	// Graceful shutdown handling
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down gRPC server gracefully...")

	// Wait momentarily to allow Envoy GOAWAY to propagate
	time.Sleep(1 * time.Second)

	s.GracefulStop()
	log.Println("Server stopped")
}

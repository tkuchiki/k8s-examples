package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	pb "github.com/tkuchiki/k8s-examples/advanced/05-grpc-proactive-drain/app/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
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
	grpcPort := os.Getenv("PORT")
	if grpcPort == "" {
		grpcPort = "50051"
	}
	httpPort := "8080" // Port for the draining endpoint

	hostname, _ := os.Hostname()

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
	if err != nil {
		log.Fatalf("failed to listen on port %s: %v", grpcPort, err)
	}

	s := grpc.NewServer()
	pb.RegisterEchoServiceServer(s, &echoServer{hostname: hostname})

	// Register Health Check Service
	healthcheck := health.NewServer()
	// Set the default status to SERVING for our service and the entire "system"
	healthcheck.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	healthcheck.SetServingStatus("echo.EchoService", grpc_health_v1.HealthCheckResponse_SERVING)
	grpc_health_v1.RegisterHealthServer(s, healthcheck)

	reflection.Register(s)

	// Start Health Check Drain HTTP Server
	go func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/drain", func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
				return
			}
			log.Println("⚠️ Received HTTP /drain request. Setting health status to NOT_SERVING...")
			// Proactively tell all connected gRPC clients that we are going down
			healthcheck.SetServingStatus("", grpc_health_v1.HealthCheckResponse_NOT_SERVING)
			healthcheck.SetServingStatus("echo.EchoService", grpc_health_v1.HealthCheckResponse_NOT_SERVING)

			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Draining initiated. Health is now NOT_SERVING."))
		})

		log.Printf("Starting HTTP control server on port %s (/drain endpoint)", httpPort)
		if err := http.ListenAndServe(":"+httpPort, mux); err != nil {
			log.Fatalf("failed to start HTTP server: %v", err)
		}
	}()

	log.Printf("Starting gRPC server on port %s (hostname: %s)", grpcPort, hostname)
	go func() {
		if err := s.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()

	// Wait for interrupt signal for complete shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Printf("Received signal: %v. Initiating GracefulStop...", sig)

	s.GracefulStop()
	log.Println("Server gracefully stopped.")
}

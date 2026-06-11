package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	pb "github.com/tkuchiki/k8s-examples/advanced/06-istio-graceful-drain/app/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	target := os.Getenv("TARGET_ADDR")
	if target == "" {
		log.Fatal("TARGET_ADDR environment variable is required")
	}

	log.Printf("[Istio Drain Client] Starting against target: %s", target)

	// Build Minimal Dial options. NO ServiceConfig, no round_robin, no retries in Go.
	// Istio's Envoy proxy will handle the underlying connection multiplexing and retries.
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	conn, err := grpc.NewClient(target, opts...)
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewEchoServiceClient(conn)

	ticker := time.NewTicker(200 * time.Millisecond) // Ping 5 times a second
	defer ticker.Stop()

	seq := 0
	for range ticker.C {
		seq++
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		req := &pb.PingRequest{Message: fmt.Sprintf("msg-%d", seq)}

		res, err := client.Ping(ctx, req)
		if err != nil {
			log.Printf("❌ [ERROR] Seq: %d, Error: %v", seq, err)
		} else {
			log.Printf("✅ [OK] Seq: %d, Target: %-25s", seq, res.GetServerHostname())
		}
		cancel()
	}
}

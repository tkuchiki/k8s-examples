package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	pb "github.com/tkuchiki/k8s-examples/advanced/04-grpc-graceful-restart/app/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	target := os.Getenv("TARGET_ADDR")
	if target == "" {
		log.Fatal("TARGET_ADDR environment variable is required")
	}

	clientName := os.Getenv("CLIENT_NAME")
	if clientName == "" {
		clientName = "unknown-client"
	}

	// Read Good/Bad configuration
	enableRetryPolicy := strings.ToLower(os.Getenv("ENABLE_RETRY_POLICY")) == "true"

	log.Printf("[%s] Starting gRPC client testing against target: %s, RetryPolicy: %v", clientName, target, enableRetryPolicy)

	// Build dial options
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	if enableRetryPolicy {
		// This ServiceConfig enables Automatic Retries.
		// It catches UNAVAILABLE (often caused by GOAWAY race conditions or transient drops)
		// and transparently retries the RPC up to 5 times using exponential backoff.
		retryPolicy := `{
			"methodConfig": [{
				"name": [{"service": "echo.EchoService", "method": "Ping"}],
				"retryPolicy": {
					"MaxAttempts": 5,
					"InitialBackoff": "0.1s",
					"MaxBackoff": "1s",
					"BackoffMultiplier": 2.0,
					"RetryableStatusCodes": ["UNAVAILABLE"]
				}
			}]
		}`
		opts = append(opts, grpc.WithDefaultServiceConfig(retryPolicy))
	} else {
		// Basic configuration without explicit retries
		// Though we still use round_robin to balance across headless service IPs
		opts = append(opts, grpc.WithDefaultServiceConfig(`{"loadBalancingConfig": [{"round_robin":{}}]}`))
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
		// Send RPC
		// For the sake of the demo, we allow a long timeout so retries have time to work.
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		req := &pb.PingRequest{Message: fmt.Sprintf("msg-%d", seq)}

		res, err := client.Ping(ctx, req)
		if err != nil {
			log.Printf("❌ [%s] [ERROR] Seq: %d, Error: %v", clientName, seq, err)
		} else {
			// To keep logs clean, we only print every 10th OK ping, but we ALWAYS print errors.
			if seq%10 == 0 {
				log.Printf("✅ [%s] [OK] Seq: %d, Responded by: %s", clientName, seq, res.GetServerHostname())
			}
		}
		cancel()
	}
}

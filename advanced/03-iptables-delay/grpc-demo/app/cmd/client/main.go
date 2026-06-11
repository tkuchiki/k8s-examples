package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	pb "github.com/tkuchiki/k8s-examples/advanced/03-iptables-delay/grpc-demo/app/proto"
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

	log.Printf("Starting gRPC client testing against target: %s", target)

	// Since we are validating DNS and routing, we resolve address dynamically using gRPC's dns resolver for Headless Services.
	// For Headless, we should use 'dns:///' prefix if required, but standard dialing usually suffices if it resolves to multiple A records.
	// We use the new connection on every loop iteration to avoid connection pooling hiding the routing layer issue,
	// though in gRPC typically you keep one connection. For this testing, recreating or using a single pooled connection
	// can show different behaviors. Let's maintain a single connection but use round_robin to force new picks.

	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultServiceConfig(`{"loadBalancingConfig": [{"round_robin":{}}]}`),
	)
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewEchoServiceClient(conn)

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	seq := 0
	for range ticker.C {
		seq++
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		req := &pb.PingRequest{Message: fmt.Sprintf("msg-%d", seq)}

		res, err := client.Ping(ctx, req)
		if err != nil {
			log.Printf("[ERROR] Target: %s, Seq: %d, Error: %v", target, seq, err)
		} else {
			log.Printf("[OK] Target: %s, Seq: %d, Responded by: %s", target, seq, res.GetServerHostname())
		}
		cancel()
	}
}

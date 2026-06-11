package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	pb "github.com/tkuchiki/k8s-examples/advanced/05-grpc-proactive-drain/app/proto"
	"google.golang.org/grpc"
	_ "google.golang.org/grpc/balancer/roundrobin"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/grpclog"
	_ "google.golang.org/grpc/health"
)

// customLogger intercepts gRPC's internal logs to alert the user
// when the client load balancer sees a NOT_SERVING state change.
type customLogger struct {
	grpclog.LoggerV2
}

func (l *customLogger) Info(args ...interface{}) {
	msg := fmt.Sprint(args...)
	// Always print the original log for debugging
	log.Print(msg)

	// Look for the specific message from the health check watcher
	if strings.Contains(msg, "NOT_SERVING") || strings.Contains(msg, "health check failure") {
		log.Printf("\n======================================================\n⚠️  [ALERT] Server reported NOT_SERVING! \nClient LB is proactively removing it from the routing pool!\n======================================================\n\n")
	}
}

func (l *customLogger) Infoln(args ...interface{}) {
	l.Info(args...)
}

func (l *customLogger) Infof(format string, args ...interface{}) {
	l.Info(fmt.Sprintf(format, args...))
}

func (l *customLogger) V(level int) bool {
	return level <= 2
}

func main() {
	target := os.Getenv("TARGET_ADDR")
	if target == "" {
		log.Fatal("TARGET_ADDR environment variable is required")
	}

	// Set up our custom logger to intercept gRPC's internal events
	// You must also set GRPC_GO_LOG_SEVERITY_LEVEL=info for gRPC to emit these logs.
	os.Setenv("GRPC_GO_LOG_SEVERITY_LEVEL", "info")
	os.Setenv("GRPC_GO_LOG_VERBOSITY_LEVEL", "2") // Gives us detailed health check logs
	grpclog.SetLoggerV2(&customLogger{LoggerV2: grpclog.NewLoggerV2(os.Stdout, os.Stdout, os.Stderr)})

	log.Printf("[Proactive Drain Client] Starting against target: %s", target)

	// Build dial options with Health Check active
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	// ServiceConfig to enable health checking and retries.
	// When this is active, the gRPC client will automatically call the Watch RPC
	// for every resolved backend address to monitor its health synchronously.
	// We also configure a retry policy, so if a subchannel fails due to NOT_SERVING
	// or "connection refused", the RPC is seamlessly retried on another available server.
	serviceConfig := `{
		"loadBalancingConfig": [{"round_robin":{}}],
		"healthCheckConfig": {
			"serviceName": "echo.EchoService" 
		},
		"methodConfig": [{
			"name": [{"service": ""}],
			"waitForReady": true,
			"retryPolicy": {
				"maxAttempts": 3,
				"initialBackoff": "0.1s",
				"maxBackoff": "1s",
				"backoffMultiplier": 2,
				"retryableStatusCodes": ["UNAVAILABLE"]
			}
		}]
	}`
	opts = append(opts, grpc.WithDefaultServiceConfig(serviceConfig))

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
			// Print every ping to see the load balancing shift immediately away from the draining pod
			log.Printf("✅ [OK] Seq: %d, Target: %-25s", seq, res.GetServerHostname())
		}
		cancel()
	}
}

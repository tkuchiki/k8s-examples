# 06. Istio Graceful Drain (Zero Downtime)

This scenario demonstrates how an application running inside an **Istio Service Mesh** achieves zero-downtime routing during a rolling restart, **without requiring application-level proactive draining** (like the gRPC `NOT_SERVING` logic in Scenario 05).

## The Mesh Advantage

In typical Kubernetes deployments, updating `iptables` rules during a Pod shutdown introduces a synchronization delay, causing subsequent requests to fail (`Connection Refused`) if the application prematurely exits or if the load balancer isn't instantly notified.

By injecting an Istio `Envoy` sidecar proxy alongside both the client and the server:
- All traffic is routed through the proxies.
- When the server is gracefully shutting down, its `Envoy` sidecar intercepts the `SIGTERM` and immediately broadcasts an HTTP/2 `GOAWAY` frame to the client's Envoy.
- The client `Envoy` intelligently and instantly stops sending new requests to the dying pod, transparently routing them to another available replica instead.
- If a transient failure occurs mid-flight, the proxy automatically handles the retry.

## Execution

Ensure you have a Kind cluster running and `istioctl` installed.

```bash
# Apply Istio sidecar injection
make setup-istio

# Build the simplified application
make build-istio-drain

# Deploy to Kubernetes
make deploy-istio-drain
```

## Verification

1. Watch the client logs:
   ```bash
   kubectl logs -f -l app=grpc-client-istio -c client
   ```
2. Trigger a rolling restart:
   ```bash
   kubectl rollout restart deployment grpc-server-istio
   ```
3. You will observe seamless `PING` success logs with no application-level connection errors, proving Istio's powerful native failover.

### Visualizing Envoy's Internal Routing (Access Logs)

To prove that Envoy is handling the failover under the hood, we can inspect the `istio-proxy` access logs of the client during a rolling restart.

In `envoy-access-logs.txt`, we observe the following behavior:

**1. Normal Round-Robin Load Balancing**
Even without any client-side LB configuration (`ServiceConfig`), Envoy automatically distributes the requests among the available backend Pod IPs (e.g., `10.244.1.73`, `10.244.2.66`, `10.244.1.74`):
```text
[02:19:35.364] "POST /Ping" 200 ... "10.244.1.73:50051"
[02:19:35.564] "POST /Ping" 200 ... "10.244.2.66:50051"
[02:19:35.764] "POST /Ping" 200 ... "10.244.1.73:50051"
[02:19:35.964] "POST /Ping" 200 ... "10.244.1.74:50051"
```

**2. Transparent Failover During Rollout**
When a rolling restart (`kubectl rollout restart`) is triggered, the terminating server's Envoy sends an HTTP/2 `GOAWAY` frame to the client's Envoy. The client proxy instantly removes the dying Pod's IP from its routing table and begins forwarding traffic to the newly created Pod (`10.244.1.76`) without dropping any active application requests:
```text
[02:19:45.962] "POST /Ping" 200 ... "10.244.2.66:50051" (Old Pod)
[02:19:46.163] "POST /Ping" 200 ... "10.244.1.76:50051" (★ New Pod dynamically added)
[02:19:46.364] "POST /Ping" 200 ... "10.244.2.66:50051" (Old Pod)
[02:19:47.364] "POST /Ping" 200 ... "10.244.1.76:50051" (New Pod)
```

This confirms that the application doesn't need to monitor or actively change its own gRPC Health status; the Service Mesh seamlessly absorbs the infrastructure churn, resulting in pure Zero-Downtime behavior from the application's perspective.

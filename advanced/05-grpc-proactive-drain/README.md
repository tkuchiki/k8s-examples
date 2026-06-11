# Advanced Scenario 05: gRPC Proactive Drain (Zero Downtime)

This scenario demonstrates how to achieve true **Zero-Downtime** rolling restarts for gRPC applications in Kubernetes without relying on a Service Mesh (like Istio or Envoy). 

It solves the common problem where gRPC clients connected via HTTP/2 multiplexing experience `Connection Refused` or `Unavailable` errors when Kubernetes shuts down a backend Pod.

## Architecture & Concepts

### 1. Client-Side Load Balancing (`dns:///` & `round_robin`)
The gRPC client uses a Headless Service to discover all backend Pod IPs. The `round_robin` policy is configured via `ServiceConfig` to establish concurrent connections (subchannels) to every Pod and distribute load evenly.

### 2. Proactive Drain Protocol (`grpc.health.v1`)
Instead of waiting for Kubernetes to forcefully terminate the TCP connection, the server anticipates its shutdown.
- When `preStop` executes, the server sets its internal `grpc_health_v1` status to `NOT_SERVING` via an HTTP `/drain` endpoint.
- Existing connected clients instantly receive this state change via their background health-check Watch stream.
- The client's Load Balancer proactively removes the shutting-down Pod from the routing pool *before* the Pod is actually killed.

### 3. Graceful Sleep & Retry Policies
- The server sleeps for 10 seconds post-drain to allow existing inflight requests to finish processing.
- The client is configured with a `retryPolicy` specifically for `UNAVAILABLE` errors. This masks the microsecond window between a connection dropping and the load balancer selecting a new route.
- A `grpc_health_probe` Readiness Probe with an `initialDelaySeconds` ensures that new Pods are fully operational before being advertised to clients.

## How to Run the Verification

1. Build and deploy the components from the root of this repository:
   ```bash
   make build-grpc-drain && make deploy-grpc-drain
   ```

2. Wait for the deploy to complete, then tail the logs of the client to see continuous, successful pings:
   ```bash
   kubectl logs -f -l app=grpc-client-drain
   ```

3. In a separate terminal, trigger a rolling restart of the server deployment:
   ```bash
   kubectl rollout restart deployment grpc-server-drain
   ```

4. **Observe the Client Logs**: You will see the targeted Pods rotate as new replicas cycle in, and old replicas gracefully cycle out. There will be exactly **0** `[ERROR]` or `Unavailable` logs, achieving a 100% flawless zero-downtime deployment.

## Files of Interest
- `app/cmd/client/main.go`: Note the `ServiceConfig` containing `healthCheckConfig` and `retryPolicy`.
- `app/cmd/server/main.go`: Note the HTTP-based `/drain` endpoint modifying the gRPC Health status.
- `manifests/server.yaml`: Note the `preStop` hook invoking early shutdown notification and the robust `exec` Readiness Probe.

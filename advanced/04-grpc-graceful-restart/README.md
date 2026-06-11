# gRPC Graceful Restart (Zero Downtime) Scenario

This directory contains a Go-based gRPC client and server application designed to demonstrate the best practices for achieving Zero Downtime (no dropped requests) during a Kubernetes Rolling Restart of the server layer.

## Objective

When a Kubernetes Pod receives a `SIGTERM` signal (e.g., during a rollout), simply stopping the server process is insufficient. It leads to dropped in-flight requests and connections to terminated pods because `kube-proxy` (iptables) updates take time.

This scenario validates the impact of **Graceful Shutdown** and **Client-Side Retries** by comparing 3 different configuration patterns:

1. **Fragile to Fragile (Bad Server × Bad Client)**
   - **Server:** Stops abruptly on SIGTERM. No Pod `preStop` hook.
   - **Client:** No internal retries.
   - **Result:** High error rate during rollouts due to iptables delays and dropped active connections.
2. **Robust to Fragile (Good Server × Bad Client)**
   - **Server:** Implements `preStop` (sleeps 10s to allow proxy updates) and handles SIGTERM by emitting an HTTP/2 `GOAWAY` frame. 
   - **Client:** No internal retries.
   - **Result:** Connection drops are significantly mitigated. However, due to race conditions (the client sending a request in the few milliseconds the `GOAWAY` frame takes to travel), a handful of transient errors (`[ERROR] ... Unavailable`) will still occasionally occur.
3. **Robust to Robust (Good Server × Good Client) - The Golden Standard**
   - **Server:** Implements `preStop` and `GOAWAY`.
   - **Client:** Implements a gRPC `ServiceConfig` that automatically catches `UNAVAILABLE` errors and retries the request using Exponential Backoff.
   - **Result:** **Zero Errors**. All rollout turbulence is handled transparently inside the gRPC library. The application logic sees seamless availability.

## Usage

1. **Build and load the Docker image:**
   ```bash
   make build-grpc-graceful
   ```

2. **Deploy the manifests:**
   ```bash
   make deploy-grpc-graceful
   ```
   *This deploys two server sets (`grpc-server-bad`, `grpc-server-good`) and three clients targeting them.*

## Verification

1. **Open three separate terminal windows to monitor the logs contextually:**

   **Terminal 1 (Fragile Server / Fragile Client)**
   ```bash
   kubectl logs -f -l app=grpc-client-fragile-to-fragile
   ```

   **Terminal 2 (Robust Server / Fragile Client)**
   ```bash
   kubectl logs -f -l app=grpc-client-robust-to-fragile
   ```

   **Terminal 3 (Robust Server / Robust Client)**
   ```bash
   kubectl logs -f -l app=grpc-client-robust-to-robust
   ```

2. **Execute a Rolling Restart on both server deployments:**
   ```bash
   kubectl rollout restart deployment grpc-server-bad grpc-server-good
   ```

3. **Observe the Logs:**
   Watch the client logs carefully.
   - Terminal 1 will show a barrage of `[ERROR]` messages.
   - Terminal 2 will show mostly `[OK]`, but occasionally you'll see a few `[ERROR]` messages representing the `GOAWAY` race condition limit.
   - Terminal 3 will show a continuous, uninterrupted stream of `[OK]` logs.

## Cleanup

```bash
kubectl delete -f advanced/04-grpc-graceful-restart/manifests/
```

# gRPC Communication Drop Test during iptables Delay

This directory contains a Go-based gRPC client and server application designed to verify the impact of `iptables` sync delays on traffic routing.

## Objective

When an `iptables` synchronization delay occurs in a large-scale cluster, the routing rules on the Node's `iptables` point to old Pod IPs even after those Pods have been terminated on the API Server.

This scenario demonstrates the difference in behavior between:
1. **ClusterIP Service**: The client connects to a single VIP. The Node's `iptables` handles the NAT to endpoints. If `iptables` is delayed, the traffic is routed to the dead Pod, causing `Connection Refused` or `Unavailable` errors.
2. **Headless Service**: The client connects to `dns:///service-name`, bypassing `iptables` NAT. The gRPC client's internal resolver fetches all A records directly from CoreDNS (which updates very quickly) and maintains its own connections. This mechanism usually avoids the `iptables` delay trap.

## Usage

1. **Deploy the iptables delay wrapper (Approach A is recommended to see hard OS-level drops):**
   ```bash
   make deploy-iptables-wrapper
   ```
   *(Wait a few seconds for it to apply)*

2. **Build and load the gRPC Demo image:**
   ```bash
   make build-grpc-demo
   ```

3. **Deploy the gRPC Server and Clients:**
   ```bash
   make deploy-grpc-demo
   ```

## Verification

1. Open two terminals to monitor the logs.
   
   **Terminal 1 (ClusterIP Client):**
   ```bash
   kubectl logs -f -l app=grpc-client-clusterip
   ```

   **Terminal 2 (Headless Client):**
   ```bash
   kubectl logs -f -l app=grpc-client-headless
   ```

2. Scale down the gRPC server:
   ```bash
   kubectl scale deployment grpc-server --replicas=1
   ```

3. **Observer the Logs:**
   You should see that the **ClusterIP Client** outputs `[ERROR]` logs (e.g., `connection error: desc = "transport: Error while dialing: dial tcp ...: connect: connection refused"`) for several seconds because the `iptables` update is being artifically delayed by our wrapper.
   Meanwhile, the **Headless Client** will experience far fewer or zero errors, as it relies on CoreDNS's fast updates and its own client-side load balancing, completely bypassing the delayed `iptables` rules.

## Cleanup

```bash
kubectl delete -f advanced/03-iptables-delay/grpc-demo/manifests/
make delete-iptables-wrapper # Or kubectl delete -f advanced/03-iptables-delay/approach-a-wrapper/daemonset.yaml
```

# Approach C: kube-proxy Config Override

This approach simulates communication delays or temporary connection drops that occur during iptables update delays on large-scale clusters, not by slowing down the execution of the command itself, but by extending the interval at which `kube-proxy` synchronizes the Endpoints to `iptables`.

This is the safest method as it relies purely on native Kubernetes configurations without hacking the underlying Node OS.

## How it works

The standard `kube-proxy` ConfigMap in the `kube-system` namespace is overridden.
Specifically, under the `iptables` section:
- `minSyncPeriod: 30s` (Default is typically 1s or 0s)
- `syncPeriod: 60s` (Default is typically 30s)

This means that even if a new Pod is created to handle traffic for a Service, `kube-proxy` will not update `iptables` with that new IP route until at least 30 seconds have passed since the last sync. During this window, traffic may be dropped or routed to terminating pods.

## Usage

1. Apply the overridden ConfigMap:
   ```bash
   kubectl apply -f kube-proxy-configmap.yaml
   ```

2. Restart the `kube-proxy` DaemonSet for the changes to take effect:
   ```bash
   kubectl rollout restart daemonset kube-proxy -n kube-system
   ```

3. Test it:
   - Start a deployment and a service.
   - Scale up or scale down the deployment.
   - You will notice that doing a `curl` against the Service IP will route to old Pods (causing connection refused if they are deleted) or won't route to new Pods for up to 30 seconds.

## Cleanup

To restore the default behavior, you need the original `kube-proxy` ConfigMap. When using `kind`, you can just recreate the cluster, or manually patch the ConfigMap back to typical values (`minSyncPeriod: 0s`, `syncPeriod: 30s`) and restart `kube-proxy`.

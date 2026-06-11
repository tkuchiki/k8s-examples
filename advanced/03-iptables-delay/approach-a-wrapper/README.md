# Approach A: Wrapper (iptables-restore)

This approach simulates a slow `iptables` synchronization by physically replacing the `/usr/sbin/iptables-restore` binary on the Kubernetes Node (the `kind` Docker container) with a wrapper script that includes a `sleep`.

This allows you to accurately reproduce the "time-consuming OS-level execution" state, regardless of the actual number of rules or CPU usage.

## How it works

A DaemonSet runs a privileged container with `hostPath` access to the node's `/usr/sbin`. It renames the original `iptables-restore` to `iptables-restore.orig`, create a wrapper script that sleeps for `DELAY_SECONDS` (default: 5), and points `iptables-restore` to that wrapper.
When the DaemonSet pod is deleted, it catches the termination signal and restores the original binary.

## Usage

Deploy the wrapper DaemonSet:

```bash
kubectl apply -f daemonset.yaml
```

Wait for the Pod to be ready. Once ready, `kube-proxy` running on that node will now take an additional 5 seconds every time it attempts to sync rules using `iptables-restore`.

You can observe the delay by looking at kube-proxy logs or measuring the time it takes for a new Service endpoint to actually become routable (e.g., curling a Service clusterIP repeatedly after creating it).

```bash
kubectl logs -n kube-system -l k8s-app=kube-proxy --tail=100 -f
```

### Metrics Visualization

If you have the `infra` stack running, a Grafana Dashboard is provided to visualize this delay:

1. Deploy the dashboard ConfigMap:
   ```bash
   kubectl apply -f dashboard.yaml
   ```
2. Access Grafana (`kubectl port-forward svc/grafana 3000:3000`)
3. Open the **iptables Sync Delay** dashboard.
4. You will see the "Average Sync Duration" graph spike from ~0.01s to exactly ~5.0s, clearly demonstrating the artificial OS-level delay.

## Cleanup

```bash
kubectl delete -f daemonset.yaml
kubectl delete -f dashboard.yaml
```
Deleting the DaemonSet triggers the cleanup script which uninstalls the wrapper and restores the original binary on the node.

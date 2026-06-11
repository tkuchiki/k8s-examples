# CPU Throttling Reproduction Scenario

In this scenario, we intentionally cause CPU Throttling by setting an extremely strict CPU Limit (e.g., `20m` = 0.02 CPU) on a Go application handling requests on Kubernetes.

We visualize this from three different perspectives—"Metrics," "Trace," and "Logs"—and learn how to identify the true nature of the difficult-to-investigate issue known simply as "it's just slow."

## Prerequisites

1. **Deploy the Observability Infrastructure**
   This scenario assumes that the `infra` (Prometheus, Grafana, Jaeger, OTel Collector) is already running.
   ```bash
   make deploy-infra
   ```

2. **Build the Demo App and Load it into the Cluster**
   Build the Docker image of the Go app for the CPU load test, and load it into the kind cluster.
   ```bash
   make build-throttling-app
   ```

## Scenario Deployment

```bash
make deploy-advanced SCENARIO=02-cpu-throttling
```
This creates the following resources:
- `cpu-throttling-demo`: A Go application that provides an intensive computational task (`/work`). It has an extremely strict CPU Limit and OpenTelemetry instrumentation.
- `load-generator`: A Pod that continuously applies a constant load to the above application at 5-second intervals.

## How to Visualize and Validate

### 1. View Logs (Discrepancy with wall-clock time)
Check the application logs.
```bash
kubectl logs -f -l app=cpu-throttling-demo
```
**Observation Point:**
You will see that the internal "Wall-clock elapsed time" is unnaturally prolonged relative to the actual amount of processing workload.

### 2. View Metrics (Confirm Throttling Occurrences)
Check metrics collected by cAdvisor via Prometheus. Access Grafana using the following:
```bash
kubectl port-forward svc/grafana 3000:3000
```
- Open `http://localhost:3000` in your browser (ID/Pass: admin/admin, you will be prompted to change the password on the first login).
- Open Explore (compass icon) and select Prometheus.
- Enter and run the following query:
  `rate(container_cpu_cfs_throttled_seconds_total{container="demo"}[1m])`
**Observation Point:**
You can see in the graph that the "Throttling time" during which the container is forced to wait for execution continues to amplify.

### 3. View Trace (Prolongation of processing intervals)
Check the Trace data recorded by OpenTelemetry in Jaeger.
```bash
kubectl port-forward svc/jaeger 16686:16686
```
- Open `http://localhost:16686` in your browser.
- Select `cpu-throttling-demo` for Service and click Find Traces.
**Observation Point:**
The length of each `segment-x` span, which should normally finish in a few milliseconds, is unnaturally extended. You can visually understand that this is an infrastructure-related problem causing overall delay, despite there being no inefficiency in the application code.

## Cleanup

```bash
kubectl delete -f advanced/02-cpu-throttling/
```

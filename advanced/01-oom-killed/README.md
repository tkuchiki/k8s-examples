# OOMKilled Reproduction Scenario

In this scenario, we reproduce the state where a container attempts to consume memory exceeding its configured memory limit (`limits.memory`), leading to its forced termination (`OOMKilled`) by the Linux kernel's OOM (Out Of Memory) Killer.

## Scenario Objectives
- Observe what an `OOMKilled` Pod looks like.
- Understand the difference between limits (`limits.memory`) and requests (`requests.memory`).
- Check the output of investigation commands (like `kubectl describe`) when an issue occurs.

## Reproduction Steps

1. Navigate to the directory or deploy from the Makefile.
   ```bash
   # From the repository root
   make deploy-advanced SCENARIO=01-oom-killed
   ```

2. Monitor the state of the Pod. You can observe the `STATUS` turning to `OOMKilled`, followed by repeated `CrashLoopBackOff`s.
   ```bash
   kubectl get pods -w -l app=oom-killed-demo
   ```

## Investigation Methods

This is the approach to investigate why the Pod keeps restarting.

**1. Check events and detailed status:**
```bash
kubectl describe pod oom-killed-pod
```
Look for `State: Terminated` and `Reason: OOMKilled` in the output. Also, related information may appear in the `Events` section at the bottom.

**2. Check resource definitions:**
Check how much memory restriction the Pod is subjected to.
```bash
kubectl get pod oom-killed-pod -o yaml | grep -A 5 resources
```

## Cleanup

```bash
kubectl delete -f pod.yaml
```

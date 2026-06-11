# Kubernetes Examples

A repository for building a validation and investigation environment for Kubernetes.
Currently uses `kind` (Kubernetes IN Docker) for local testing to verify behaviors across different versions and reproduce complex issues.

## Directory Structure

- `clusters/`: Cluster setup configurations (e.g., `kind-config.yaml`)
- `scripts/`: Helper scripts called from Makefile
- `basic/`: Examples of basic Kubernetes resources (Deployment, Service, DaemonSet, etc.)
- `advanced/`: Scenarios for reproducing and validating difficult-to-investigate issues (OOM, DNS delays, CPU throttling, etc.)

## Prerequisites

The following tools must be installed:

- `Docker`
- `kind`
- `kubectl`
- `make`

## Usage

It is recommended to perform all operations via the `Makefile`.

### Building and Deleting the Cluster

Create a kind cluster with the default version (v1.35.0):

```bash
make create-cluster
```

Create a cluster with a specific version (e.g., v1.30.0):

```bash
make create-cluster K8S_VERSION=v1.30.0
```

Delete the cluster:

```bash
make delete-cluster
```

### Running Validations and Tests

Deploy basic resources:

```bash
make deploy-basic
```

Deploy a complex scenario (advanced):

```bash
make deploy-advanced SCENARIO=01-oom-killed
```

Check cluster information:

```bash
make info
```
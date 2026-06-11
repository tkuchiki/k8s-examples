# Default Kubernetes version
K8S_VERSION ?= v1.35.0
CLUSTER_NAME ?= k8s-sandbox

.PHONY: create-cluster delete-cluster deploy-basic deploy-infra build-throttling-app deploy-advanced deploy-iptables-wrapper deploy-iptables-config build-grpc-demo deploy-grpc-demo build-grpc-graceful deploy-grpc-graceful build-grpc-drain deploy-grpc-drain info

# Create a kind cluster
create-cluster:
	@echo "Creating kind cluster..."
	@echo "Requested K8s Version: $(K8S_VERSION)"
	kind create cluster --name $(CLUSTER_NAME) --image kindest/node:$(K8S_VERSION) --config clusters/kind/kind-config.yaml

# Delete the kind cluster
delete-cluster:
	@echo "Deleting kind cluster..."
	kind delete cluster --name $(CLUSTER_NAME)

# Deploy basic resources (example)
deploy-basic:
	kubectl apply -f basic/deployment/
	kubectl apply -f basic/service/
	kubectl apply -f basic/daemonset/


# Deploy observability infrastructure
deploy-infra:
	kubectl apply -f infra/prometheus/
	kubectl apply -f infra/grafana/
	kubectl apply -f infra/jaeger/
	kubectl apply -f infra/opentelemetry/

# Build and load local images
build-throttling-app:
	@echo "Building cpu-throttling-demo image..."
	docker build -t k8s-examples/cpu-throttling-demo:latest advanced/02-cpu-throttling/app/
	@echo "Loading image into kind cluster $(CLUSTER_NAME)..."
	kind load docker-image k8s-examples/cpu-throttling-demo:latest --name $(CLUSTER_NAME)

# Deploy a specific advanced scenario
# Usage: make deploy-advanced SCENARIO=01-oom-killed
deploy-advanced:
	@if [ -z "$(SCENARIO)" ]; then echo "Error: SCENARIO is required. (e.g., make deploy-advanced SCENARIO=01-oom-killed)"; exit 1; fi
	kubectl apply -f advanced/$(SCENARIO)/

# Deploy iptables delay scenarios
# Usage: make deploy-iptables-wrapper OR make deploy-iptables-config
deploy-iptables-wrapper:
	kubectl apply -f advanced/03-iptables-delay/approach-a-wrapper/daemonset.yaml
	kubectl apply -f advanced/03-iptables-delay/approach-a-wrapper/dashboard.yaml

deploy-iptables-config:
	kubectl apply -f advanced/03-iptables-delay/approach-c-config/kube-proxy-configmap.yaml
	kubectl rollout restart daemonset kube-proxy -n kube-system

# Build and load the gRPC demo app (for iptables delay test)
build-grpc-demo:
	docker build -t $(CLUSTER_NAME)-grpc-demo:latest advanced/03-iptables-delay/grpc-demo/app/
	kind load docker-image $(CLUSTER_NAME)-grpc-demo:latest --name $(CLUSTER_NAME)

deploy-grpc-demo:
	kubectl apply -f advanced/03-iptables-delay/grpc-demo/manifests/

# Build and load the gRPC Graceful Restart demo app
build-grpc-graceful:
	docker build -t $(CLUSTER_NAME)-grpc-graceful:latest advanced/04-grpc-graceful-restart/app/
	kind load docker-image $(CLUSTER_NAME)-grpc-graceful:latest --name $(CLUSTER_NAME)

deploy-grpc-graceful:
	kubectl apply -f advanced/04-grpc-graceful-restart/manifests/

# Build and load the gRPC Proactive Drain demo app
build-grpc-drain:
	docker build -t $(CLUSTER_NAME)-grpc-drain:latest advanced/05-grpc-proactive-drain/app/
	kind load docker-image $(CLUSTER_NAME)-grpc-drain:latest --name $(CLUSTER_NAME)

deploy-grpc-drain:
	kubectl apply -f advanced/05-grpc-proactive-drain/manifests/server.yaml
	kubectl apply -f advanced/05-grpc-proactive-drain/manifests/client.yaml

clean-grpc-drain:
	kubectl delete -f advanced/05-grpc-proactive-drain/manifests/server.yaml --ignore-not-found
	kubectl delete -f advanced/05-grpc-proactive-drain/manifests/client.yaml --ignore-not-found

# Check cluster info
info:
	kubectl cluster-info
	kubectl get nodes -o wide

# ==========================================
# 06. Istio Graceful Drain
# ==========================================
setup-istio:
	istioctl install --set profile=default -y
	kubectl label namespace default istio-injection=enabled --overwrite

build-istio-drain:
	docker build -t k8s-sandbox-istio-drain:latest advanced/06-istio-graceful-drain/app
	kind load docker-image k8s-sandbox-istio-drain:latest --name $(CLUSTER_NAME)

deploy-istio-drain:
	kubectl apply -f advanced/06-istio-graceful-drain/manifests/server.yaml
	kubectl apply -f advanced/06-istio-graceful-drain/manifests/service.yaml
	kubectl apply -f advanced/06-istio-graceful-drain/manifests/client.yaml

clean-istio-drain:
	kubectl delete -f advanced/06-istio-graceful-drain/manifests/client.yaml --ignore-not-found
	kubectl delete -f advanced/06-istio-graceful-drain/manifests/service.yaml --ignore-not-found
	kubectl delete -f advanced/06-istio-graceful-drain/manifests/server.yaml --ignore-not-found

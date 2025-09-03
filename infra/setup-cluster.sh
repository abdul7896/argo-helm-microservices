#!/bin/bash
# setup-cluster.sh

# Check if kind is installed
if ! command -v kind &> /dev/null
then
    echo "kind could not be found, please install it first"
    echo "See: https://kind.sigs.k8s.io/docs/user/quick-start/#installation"
    exit 1
fi

# Check if kubectl is installed
if ! command -v kubectl &> /dev/null
then
    echo "kubectl could not be found, please install it first"
    echo "See: https://kubernetes.io/docs/tasks/tools/"
    exit 1
fi

# Create the cluster
echo "Creating Kubernetes cluster with kind..."
kind create cluster --config=infra/kind-config.yaml

# Wait for cluster to be ready
echo "Waiting for cluster to be ready..."
kubectl wait --for=condition=ready node --all --timeout=120s

echo "Cluster setup complete!"
echo "You can now interact with your cluster using kubectl"
#!/bin/bash
# monitoring/deploy-monitoring.sh

# Check if kubectl is installed
if ! command -v kubectl &> /dev/null
then
    echo "kubectl could not be found, please install it first"
    exit 1
fi

# Deploy monitoring stack
echo "Deploying monitoring stack..."
kubectl apply -k monitoring/

# Wait for monitoring pods to be ready
echo "Waiting for monitoring pods to be ready..."
kubectl wait --for=condition=ready pod --all -n monitoring --timeout=120s

echo "Monitoring stack deployment complete!"
echo "Prometheus is available at http://localhost:9090"
echo "Grafana is available at http://localhost:3000"
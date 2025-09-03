#!/bin/bash
# deploy-with-helm.sh

# Check if kind cluster exists
echo "Checking for existing kind cluster..."
if ! kind get clusters | grep -q "gitops-platform"; then
    echo "Creating kind cluster..."
    kind create cluster --config=infra/kind-config.yaml
else
    echo "Using existing kind cluster: gitops-platform"
fi

# Wait for cluster to be ready
echo "Waiting for cluster to be ready..."
kubectl wait --for=condition=ready node --all --timeout=120s

# Create namespaces
echo "Creating namespaces..."
kubectl create namespace staging --dry-run=client -o yaml | kubectl apply -f -
kubectl create namespace production --dry-run=client -o yaml | kubectl apply -f -

# Deploy staging application
echo "Deploying staging application..."
helm upgrade --install nginx-staging ./helm-charts/nginx-app \
  --namespace staging \
  --values ./helm-charts/nginx-app/values-staging.yaml

# Deploy production application
echo "Deploying production application..."
helm upgrade --install nginx-prod ./helm-charts/nginx-app \
  --namespace production \
  --values ./helm-charts/nginx-app/values-prod.yaml

# Wait for deployments to be ready
echo "Waiting for deployments to be ready..."
kubectl wait --for=condition=ready pod --all -n staging --timeout=120s
kubectl wait --for=condition=ready pod --all -n production --timeout=120s

echo "Deployment complete!"
echo ""
echo "Access the applications:"
echo "Staging: kubectl port-forward svc/nginx-staging 8081:80 -n staging"
echo "Production: kubectl port-forward svc/nginx-prod 8082:80 -n production"
#!/bin/bash
# argocd/installation/install-argocd.sh

# Check if kubectl is installed
if ! command -v kubectl &> /dev/null
then
    echo "kubectl could not be found, please install it first"
    exit 1
fi

# Create argocd namespace
echo "Creating argocd namespace..."
kubectl create namespace argocd

# Install ArgoCD
echo "Installing ArgoCD..."
kubectl apply -n argocd -f argocd/installation/install.yaml

# Wait for ArgoCD to be ready
echo "Waiting for ArgoCD to be ready..."
kubectl wait --for=condition=ready pod --all -n argocd --timeout=120s

# Install ArgoCD CLI (Linux)
echo "Installing ArgoCD CLI..."
curl -sSL -o /tmp/argocd-linux-amd64 https://github.com/argoproj/argo-cd/releases/latest/download/argocd-linux-amd64
sudo install -m 555 /tmp/argocd-linux-amd64 /usr/local/bin/argocd
rm /tmp/argocd-linux-amd64

echo "ArgoCD installation complete!"
echo "You can now access ArgoCD server"
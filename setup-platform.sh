#!/bin/bash
# setup-platform.sh

echo "Setting up GitOps-based Multi-Environment Kubernetes Platform"

# Setup Kubernetes cluster
echo "1. Setting up Kubernetes cluster..."
./infra/setup-cluster.sh

# Setup LocalStack
echo "2. Setting up LocalStack..."
./infra/localstack/init-localstack.sh

# Install ArgoCD
echo "3. Installing ArgoCD..."
./argocd/installation/install-argocd.sh

# Deploy monitoring stack
echo "4. Deploying monitoring stack..."
./monitoring/deploy-monitoring.sh

# Apply ArgoCD applications
echo "5. Applying ArgoCD applications..."
kubectl apply -f argocd/applications/

echo "Platform setup complete!"
echo ""
echo "Access points:"
echo "- Kubernetes dashboard: kubectl proxy"
echo "- ArgoCD UI: kubectl port-forward svc/argocd-server -n argocd 8080:443"
echo "- Prometheus: kubectl port-forward svc/prometheus -n monitoring 9090:9090"
echo "- Grafana: kubectl port-forward svc/grafana -n monitoring 3000:3000"
echo ""
echo "Next steps:"
echo "1. Configure your GitHub repository with these files"
echo "2. Set up GitHub Actions secrets for AWS credentials"
echo "3. Update the ArgoCD application manifests with your repository URL"
echo "4. Push your application code to trigger the CI/CD pipeline"
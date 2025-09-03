# Platform Usage Guide

This document explains how to use the GitOps-based multi-environment Kubernetes platform.

## Prerequisites

Before you begin, ensure you have the following tools installed:
- Docker
- kind (Kubernetes in Docker)
- kubectl
- AWS CLI
- Terraform

## Initial Setup

1. Run the main setup script:
   ```bash
   ./setup-platform.sh
   ```

   This script will:
   - Create a Kubernetes cluster using kind
   - Start LocalStack for local AWS services
   - Install ArgoCD
   - Deploy the monitoring stack (Prometheus & Grafana)

## Platform Components

### 1. Kubernetes Cluster

The platform uses kind to create a local Kubernetes cluster with:
- 1 control plane node
- 1 worker node

### 2. LocalStack (Local AWS)

LocalStack provides local versions of AWS services:
- S3
- DynamoDB
- SQS
- SNS
- Lambda

### 3. ArgoCD

ArgoCD is used for GitOps-based continuous delivery:
- Automatically syncs Kubernetes manifests from Git
- Provides a web UI for monitoring applications
- Enforces declarative application definitions

### 4. Monitoring

The platform includes:
- Prometheus for metrics collection
- Grafana for visualization

## Deploying Applications

### 1. Configure GitHub Repository

1. Create a new GitHub repository
2. Push the contents of this project to your repository
3. Update the ArgoCD application manifests in `argocd/applications/` with your repository URL

### 2. Set GitHub Actions Secrets

Configure the following secrets in your GitHub repository:
- `AWS_ACCESS_KEY_ID`: Your AWS access key (use "test" for LocalStack)
- `AWS_SECRET_ACCESS_KEY`: Your AWS secret key (use "test" for LocalStack)

### 3. Trigger Deployment

Push changes to your repository to trigger the CI/CD pipeline:
- Changes to `infra/terraform/` will trigger Terraform workflows
- Changes to `apps/` or `k8s/` will trigger application deployment workflows

## Accessing Platform Components

After setup, you can access the platform components using port forwarding:

### ArgoCD UI
```bash
kubectl port-forward svc/argocd-server -n argocd 8080:443
```
Open https://localhost:8080 in your browser (accept the self-signed certificate)

### Prometheus
```bash
kubectl port-forward svc/prometheus -n monitoring 9090:9090
```
Open http://localhost:9090 in your browser

### Grafana
```bash
kubectl port-forward svc/grafana -n monitoring 3000:3000
```
Open http://localhost:3000 in your browser
- Username: admin
- Password: admin

## Multi-Environment Strategy

The platform supports multiple environments:
- **Staging**: Pre-production environment for testing
- **Production**: Live environment serving real users

Each environment has its own configuration in the `k8s/` directory:
- `k8s/base/`: Common configuration for all environments
- `k8s/staging/`: Staging-specific overrides
- `k8s/production/`: Production-specific overrides

## Terraform Infrastructure

The platform uses Terraform to provision AWS resources:
- Staging environment configuration in `infra/terraform/staging/`
- Production environment configuration in `infra/terraform/production/`
- Shared modules in `infra/terraform/modules/`

## Troubleshooting

### Common Issues

1. **Port already in use**: If you see errors about ports being in use, check if you have existing kind clusters:
   ```bash
   kind get clusters
   kind delete cluster --name <cluster-name>
   ```

2. **Permission denied**: If you encounter permission issues, ensure your user has access to Docker:
   ```bash
   sudo usermod -aG docker $USER
   ```
   Then log out and log back in.

3. **LocalStack not starting**: Ensure Docker is running:
   ```bash
   systemctl start docker
   ```
# GitOps-based Multi-Environment Kubernetes Platform

This project implements a GitOps-based multi-environment Kubernetes platform using ArgoCD, GitHub Actions, and Terraform with local AWS simulation. It has been updated to use Helm for Kubernetes deployments instead of Kustomize.

## Platform Architecture

```
┌─────────────────┐    ┌──────────────────┐    ┌──────────────────┐
│   GitHub Repo   │    │ GitHub Actions   │    │  Local AWS       │
│                 │    │ CI/CD Pipeline   │    │  (LocalStack)    │
│ • App manifests │    │                  │    │                  │
│ • Infra configs │◄──►│ • Build & Test   │◄──►│ • S3, DynamoDB   │
│ • Terraform     │    │ • Deploy to K8s  │    │ • SQS, SNS, etc  │
└─────────────────┘    └──────────────────┘    └──────────────────┘
                                │
                                ▼
┌─────────────────┐    ┌──────────────────┐    ┌──────────────────┐
│   Kubernetes    │    │     ArgoCD       │    │   Monitoring     │
│                 │    │                  │    │                  │
│ • Staging Env   │◄──►│ • GitOps Sync    │◄──►│ • Prometheus     │
│ • Prod Env      │    │ • App Delivery   │    │ • Grafana        │
│ • Apps          │    │ • Config Mgmt    │    │ • Alerts         │
└─────────────────┘    └──────────────────┘    └──────────────────┘
```

## Components

1. **Kubernetes Cluster**: Using kind for local development
2. **ArgoCD**: GitOps operator for continuous delivery
3. **GitHub Actions**: CI/CD pipeline automation
4. **Terraform**: Infrastructure as Code for provisioning
5. **LocalStack**: Local AWS services simulation
6. **Prometheus & Grafana**: Monitoring and observability
7. **Helm**: Package manager for Kubernetes applications

## Environments

- **Development**: Local development environment
- **Staging**: Pre-production environment for testing
- **Production**: Live environment serving real users

## Directory Structure

```
├── README.md
├── Makefile
├── setup-platform.sh
├── deploy-with-helm.sh
├── test-deployment.sh
├── docs/
│   ├── usage-guide.md
│   └── troubleshooting.md
├── infra/
│   ├── kind-config.yaml
│   ├── setup-cluster.sh
│   ├── terraform/
│   │   ├── main.tf
│   │   ├── variables.tf
│   │   ├── modules/
│   │   │   └── aws-resources/
│   │   ├── staging/
│   │   └── production/
│   └── localstack/
│       ├── docker-compose.yml
│       └── init-localstack.sh
├── helm-charts/
│   └── nginx-app/
│       ├── Chart.yaml
│       ├── values.yaml
│       ├── values-staging.yaml
│       ├── values-prod.yaml
│       └── templates/
├── apps/
│   ├── app1/
│   └── app2/
├── argocd/
│   ├── installation/
│   │   ├── namespace.yaml
│   │   ├── install.yaml
│   │   └── install-argocd.sh
│   └── applications/
├── monitoring/
│   ├── namespace.yaml
│   ├── kustomization.yaml
│   ├── prometheus/
│   └── grafana/
└── .github/
    └── workflows/
```

## Quick Start

1. Install prerequisites:
   - Docker
   - kind (Kubernetes in Docker)
   - kubectl
   - AWS CLI
   - Terraform
   - Helm

2. Set up the entire platform:
   ```bash
   ./setup-platform.sh
   ```

3. Deploy applications using Helm:
   ```bash
   ./deploy-with-helm.sh
   ```

4. Test the deployment:
   ```bash
   ./test-deployment.sh
   ```

5. Access platform components:
   - Applications:
     - Staging: `kubectl port-forward svc/nginx-staging 8081:80 -n staging`
     - Production: `kubectl port-forward svc/nginx-prod 8082:80 -n production`
   - ArgoCD UI: `kubectl port-forward svc/argocd-server -n argocd 8080:443`
   - Prometheus: `kubectl port-forward svc/prometheus -n monitoring 9090:9090`
   - Grafana: `kubectl port-forward svc/grafana -n monitoring 3000:3000`

## Documentation

- [Usage Guide](docs/usage-guide.md): Detailed instructions for using the platform
- [Troubleshooting Guide](docs/troubleshooting.md): Solutions to common issues
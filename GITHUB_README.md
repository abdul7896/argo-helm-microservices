# Argo Helm Microservices Platform

This project implements an enterprise-scale microservices platform using:

- **Kubernetes** for container orchestration
- **Helm** for application deployment
- **ArgoCD** for GitOps continuous delivery
- **Prometheus & Grafana** for monitoring and observability

## Platform Components

### Microservices (Templates)
- User Service (authentication, user management)
- Product Service (catalog, search)
- Cart Service (shopping cart)
- Order Service (order processing)
- Payment Service (payment processing)
- Inventory Service (stock management)

### Infrastructure
- Multi-environment deployment (staging, production)
- Helm charts for standardized deployments
- ArgoCD for GitOps workflow
- Monitoring stack with Prometheus and Grafana

## Directory Structure

```
├── apps/                    # Microservice applications
├── helm-charts/             # Helm charts for deployment
├── infra/                   # Infrastructure as Code
├── monitoring/              # Monitoring configuration
├── .github/                 # GitHub Actions workflows
└── docs/                    # Documentation
```

## Quick Start

1. Install prerequisites:
   - Docker Desktop with Kubernetes
   - kubectl
   - Helm
   - ArgoCD CLI

2. Deploy applications using Helm:
   ```bash
   ./deploy-with-helm.sh
   ```

3. Access platform components:
   - ArgoCD UI: `kubectl port-forward svc/argocd-server -n argocd 8080:443`
   - Prometheus: `kubectl port-forward svc/prometheus -n monitoring 9090:9090`
   - Grafana: `kubectl port-forward svc/grafana -n monitoring 3000:3000`
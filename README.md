# Argo Helm Microservices Platform

This repository contains an enterprise-scale microservices platform built with:

- **Kubernetes** for container orchestration
- **Helm** for application deployment
- **ArgoCD** for GitOps continuous delivery
- **Prometheus & Grafana** for monitoring and observability

## Project Status

⚠️ **Important Note**: This repository contains the **infrastructure code and templates** for a microservices platform. The actual microservices applications are not yet built or deployed.

What's included:
- Helm charts for deploying applications
- Kubernetes manifests for infrastructure
- ArgoCD configuration for GitOps
- Monitoring stack (Prometheus, Grafana)
- Template code for microservices (Go applications)

What's missing:
- Built and running microservices applications
- Actual application deployment (only templates exist)

## Platform Components

### Microservices Templates
1. **User Service** - Authentication and user management
2. **Product Service** - Product catalog and search
3. **Cart Service** - Shopping cart functionality
4. **Order Service** - Order processing
5. **Payment Service** - Payment processing
6. **Inventory Service** - Stock management

### Infrastructure
- Multi-environment deployment (staging, production)
- Helm charts for standardized deployments
- ArgoCD for GitOps workflow
- Monitoring stack with Prometheus and Grafana

## Directory Structure

```
├── apps/                    # Microservice application templates
├── helm-charts/             # Helm charts for deployment
├── infra/                   # Infrastructure as Code
├── monitoring/              # Monitoring configuration
├── .github/                 # GitHub Actions workflows
└── docs/                    # Documentation
```

## Next Steps

To actually deploy and run the microservices platform:

1. Build the microservices applications from the templates in `apps/`
2. Create Docker images for each service
3. Deploy to Kubernetes using the Helm charts in `helm-charts/`
4. Configure ArgoCD for GitOps deployment
5. Set up monitoring with Prometheus and Grafana

## Quick Start (Infrastructure Only)

1. Install prerequisites:
   - Docker Desktop with Kubernetes
   - kubectl
   - Helm
   - ArgoCD CLI

2. Deploy infrastructure using Helm:
   ```bash
   ./deploy-with-helm.sh
   ```

3. Access platform components:
   - ArgoCD UI: `kubectl port-forward svc/argocd-server -n argocd 8080:443`
   - Prometheus: `kubectl port-forward svc/prometheus -n monitoring 9090:9090`
   - Grafana: `kubectl port-forward svc/grafana -n monitoring 3000:3000`

## Contributing

This project is a work in progress. Contributions to build out the actual microservices applications are welcome!
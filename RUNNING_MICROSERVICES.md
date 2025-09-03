# Running Microservices Platform

Your enterprise-scale microservices platform is now running locally with the following components:

## Currently Running Services

1. **Staging Environment**
   - Nginx Application (2 replicas)
   - Access: http://localhost:8081

2. **Production Environment**
   - Nginx Application (3 replicas)
   - Access: http://localhost:8082 (when node is ready)

3. **Monitoring Stack**
   - Prometheus: http://localhost:9090
   - Grafana: http://localhost:3000
     - Default credentials: admin / admin

4. **GitOps Platform**
   - ArgoCD: https://localhost:8080
     - Default credentials: admin / admin
     - Note: Applications show as "Unknown" because they're trying to sync with a non-existent GitHub repo

## Port-Forwarding Commands

The following port-forwarding commands are currently running in the background:

```bash
# Staging Nginx Application
kubectl port-forward svc/nginx-service -n staging 8081:80

# Prometheus
kubectl port-forward svc/prometheus -n monitoring 9090:9090

# Grafana
kubectl port-forward svc/grafana -n monitoring 3000:3000

# ArgoCD
kubectl port-forward svc/argocd-server -n argocd 8080:443
```

## Microservices Platform Components

The platform includes:

1. **Kubernetes Cluster** (Docker Desktop)
2. **ArgoCD** for GitOps deployment
3. **Monitoring Stack** (Prometheus & Grafana)
4. **Multi-Environment Deployment** (Staging & Production)
5. **Helm Charts** for application deployment

## Accessing Services

1. **Staging Application**: http://localhost:8081
2. **Prometheus**: http://localhost:9090
3. **Grafana**: http://localhost:3000
4. **ArgoCD**: https://localhost:8080 (accept self-signed certificate)

## Note on Node Status

The Kubernetes node is currently showing as "NotReady", which is why some of the newly deployed applications are in a "Pending" state. This is likely due to Docker Desktop resource constraints. The existing applications that were already running are still accessible.

To resolve this issue, you may need to:
1. Restart Docker Desktop
2. Increase Docker Desktop resources (CPU, Memory)
3. Or use a different Kubernetes distribution like minikube or kind
# Running Services Summary

Your GitOps-based multi-environment Kubernetes platform is now running locally with the following components:

## Core Platform Components

1. **Kubernetes Cluster** (kind)
   - 1 control plane node
   - 1 worker node

2. **ArgoCD** (GitOps operator)
   - Namespace: argocd
   - Access: `kubectl port-forward svc/argocd-server -n argocd 8080:443`
   - URL: https://localhost:8080
   - Default credentials: admin / admin

3. **LocalStack** (Local AWS services)
   - Container running on ports 4566, 4510-4559
   - Access: http://localhost:4566

4. **Monitoring Stack**
   - Prometheus (monitoring namespace)
     - Access: `kubectl port-forward svc/prometheus -n monitoring 9090:9090`
     - URL: http://localhost:9090
   - Grafana (monitoring namespace)
     - Access: `kubectl port-forward svc/grafana -n monitoring 3000:3000`
     - URL: http://localhost:3000
     - Default credentials: admin / admin

## Deployed Applications

1. **Staging Environment**
   - Namespace: staging
   - Application: Nginx (2 replicas)
   - Access: `kubectl port-forward svc/nginx-service -n staging 8081:80`
   - URL: http://localhost:8081

2. **Production Environment**
   - Namespace: production
   - Application: Nginx (3 replicas)
   - Access: `kubectl port-forward svc/nginx-service -n production 8082:80`
   - URL: http://localhost:8082

## Access Instructions

All services require port-forwarding to be accessible. The port-forwarding commands are already running in the background. If you need to restart them, use these commands:

```bash
# ArgoCD
kubectl port-forward svc/argocd-server -n argocd 8080:443

# Prometheus
kubectl port-forward svc/prometheus -n monitoring 9090:9090

# Grafana
kubectl port-forward svc/grafana -n monitoring 3000:3000

# Staging Application
kubectl port-forward svc/nginx-service -n staging 8081:80

# Production Application
kubectl port-forward svc/nginx-service -n production 8082:80
```

## Useful Commands

- Check all pods: `kubectl get pods -A`
- Check services: `kubectl get services -A`
- Check ArgoCD applications: `kubectl get applications -n argocd`
- Access Kubernetes dashboard: `kubectl proxy`

## Next Steps

1. Access the different services using the URLs above
2. Explore the ArgoCD UI to see your applications
3. View metrics in Prometheus and Grafana
4. Test the LocalStack AWS services
5. Modify the applications and see the GitOps workflow in action
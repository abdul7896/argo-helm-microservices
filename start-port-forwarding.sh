#!/bin/bash
# start-port-forwarding.sh

echo "Starting port-forwarding for all services..."

# Staging Nginx Application
echo "Starting port-forward for staging nginx on port 8081..."
kubectl port-forward svc/nginx-service -n staging 8081:80 > /dev/null 2>&1 &
sleep 2

# Prometheus
echo "Starting port-forward for Prometheus on port 9090..."
kubectl port-forward svc/prometheus -n monitoring 9090:9090 > /dev/null 2>&1 &
sleep 2

# Grafana
echo "Starting port-forward for Grafana on port 3000..."
kubectl port-forward svc/grafana -n monitoring 3000:3000 > /dev/null 2>&1 &
sleep 2

# ArgoCD
echo "Starting port-forward for ArgoCD on port 8080..."
kubectl port-forward svc/argocd-server -n argocd 8080:443 > /dev/null 2>&1 &
sleep 2

echo "All port-forwarding started!"
echo ""
echo "Access the services at:"
echo "- Staging Nginx: http://localhost:8081"
echo "- Prometheus: http://localhost:9090"
echo "- Grafana: http://localhost:3000"
echo "- ArgoCD: https://localhost:8080"
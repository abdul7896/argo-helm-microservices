#!/bin/bash
# test-deployment.sh

echo "Testing staging deployment..."
kubectl get pods -n staging

echo ""
echo "Testing production deployment..."
kubectl get pods -n production

echo ""
echo "Testing services..."
kubectl get svc -n staging
kubectl get svc -n production

echo ""
echo "To access the applications, run:"
echo "Staging: kubectl port-forward svc/nginx-staging 8081:80 -n staging"
echo "Production: kubectl port-forward svc/nginx-prod 8082:80 -n production"
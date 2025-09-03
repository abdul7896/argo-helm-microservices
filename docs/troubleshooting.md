# Troubleshooting Guide

This document provides solutions to common issues you might encounter when using the GitOps-based multi-environment Kubernetes platform.

## General Issues

### Command not found

If you see errors like `kind: command not found` or `kubectl: command not found`:
1. Ensure the tools are installed:
   - For kind: https://kind.sigs.k8s.io/docs/user/quick-start/#installation
   - For kubectl: https://kubernetes.io/docs/tasks/tools/
2. Ensure they are in your PATH

### Permission denied

If you encounter permission issues:
1. Add your user to the docker group:
   ```bash
   sudo usermod -aG docker $USER
   ```
2. Log out and log back in for the changes to take effect

## Kubernetes Issues

### Cluster creation fails

If `kind create cluster` fails:
1. Check if Docker is running:
   ```bash
   systemctl status docker
   ```
2. Check if ports are already in use:
   ```bash
   lsof -i :80,443,30080,30443
   ```
3. Delete existing clusters if needed:
   ```bash
   kind get clusters
   kind delete cluster --name <cluster-name>
   ```

### Pods stuck in Pending state

If pods are stuck in Pending state:
1. Check resource availability:
   ```bash
   kubectl describe nodes
   ```
2. Check for taints that might prevent scheduling:
   ```bash
   kubectl describe node <node-name>
   ```

### Services not accessible

If services are not accessible:
1. Check if the service is running:
   ```bash
   kubectl get services
   ```
2. Check if the pods are ready:
   ```bash
   kubectl get pods
   ```
3. Check service endpoints:
   ```bash
   kubectl get endpoints <service-name>
   ```

## LocalStack Issues

### LocalStack not starting

If LocalStack fails to start:
1. Check if Docker is running:
   ```bash
   systemctl status docker
   ```
2. Check if ports are already in use:
   ```bash
   lsof -i :4566
   ```
3. Remove existing LocalStack container:
   ```bash
   docker rm -f localstack
   ```

### AWS services not responding

If AWS services are not responding:
1. Check if LocalStack is running:
   ```bash
   docker ps | grep localstack
   ```
2. Check LocalStack logs:
   ```bash
   docker logs localstack
   ```
3. Verify AWS CLI configuration:
   ```bash
   aws configure list
   ```

## ArgoCD Issues

### ArgoCD server not accessible

If you can't access the ArgoCD UI:
1. Check if ArgoCD pods are running:
   ```bash
   kubectl get pods -n argocd
   ```
2. Check if the service is running:
   ```bash
   kubectl get svc -n argocd
   ```
3. Verify port forwarding:
   ```bash
   kubectl port-forward svc/argocd-server -n argocd 8080:443
   ```

### Applications out of sync

If ArgoCD applications show as "OutOfSync":
1. Check the application status:
   ```bash
   kubectl get applications -n argocd
   ```
2. Check for errors:
   ```bash
   kubectl describe application <app-name> -n argocd
   ```
3. Manually sync if needed:
   ```bash
   argocd app sync <app-name>
   ```

## Terraform Issues

### Terraform init fails

If `terraform init` fails:
1. Check network connectivity
2. Verify Terraform version compatibility
3. Check if required providers are accessible

### Terraform plan/apply fails

If `terraform plan` or `terraform apply` fails:
1. Check error messages for specific resource issues
2. Verify AWS credentials are correctly configured
3. Ensure LocalStack is running and accessible

## Monitoring Issues

### Prometheus not collecting metrics

If Prometheus is not collecting metrics:
1. Check Prometheus targets:
   ```bash
   kubectl port-forward svc/prometheus -n monitoring 9090:9090
   ```
   Then visit http://localhost:9090/targets

2. Check if the Prometheus configuration is correct:
   ```bash
   kubectl get configmap prometheus-config -n monitoring -o yaml
   ```

### Grafana dashboards not loading

If Grafana dashboards are not loading:
1. Check if Grafana is running:
   ```bash
   kubectl get pods -n monitoring
   ```
2. Check Grafana logs:
   ```bash
   kubectl logs -n monitoring <grafana-pod-name>
   ```
3. Verify service connectivity:
   ```bash
   kubectl port-forward svc/grafana -n monitoring 3000:3000
   ```

## GitHub Actions Issues

### Workflows not triggering

If GitHub Actions workflows are not triggering:
1. Verify the workflow files are in the correct location (`.github/workflows/`)
2. Check branch and path filters in the workflow files
3. Verify the repository has the necessary permissions

### Workflow failures

If workflows are failing:
1. Check the workflow logs in the GitHub Actions tab
2. Verify secrets are correctly configured
3. Check if the required tools are available in the runner environment
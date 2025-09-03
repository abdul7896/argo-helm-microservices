# Makefile
.PHONY: help cluster localstack argocd monitoring clean

help:
	@echo "GitOps Platform Management"
	@echo ""
	@echo "Usage:"
	@echo "  make cluster     - Set up Kubernetes cluster"
	@echo "  make localstack  - Start LocalStack"
	@echo "  make argocd      - Install ArgoCD"
	@echo "  make monitoring  - Deploy monitoring stack"
	@echo "  make clean       - Clean up resources"
	@echo "  make help        - Show this help message"

cluster:
	./infra/setup-cluster.sh

localstack:
	./infra/localstack/init-localstack.sh

argocd:
	./argocd/installation/install-argocd.sh

monitoring:
	./monitoring/deploy-monitoring.sh

clean:
	kind delete cluster --name gitops-platform || true
	docker-compose -f infra/localstack/docker-compose.yml down -v || true
	kubectl delete namespace argocd monitoring || true
# CI/CD Pipelines

This directory contains the GitHub Actions workflows for continuous integration and deployment of the e-commerce platform.

## Workflows

1. **Build and Test**: Build and test each microservice on every push
2. **Deploy to Staging**: Deploy to staging environment on pull request merge
3. **Deploy to Production**: Deploy to production environment on release creation

## Features

- Automated testing for each microservice
- Docker image building and pushing to container registry
- Kubernetes deployment using Helm charts
- Environment-specific configurations
- Rollback capabilities
#!/bin/bash
# start-dev-env.sh

echo "Starting development environment..."

# Start databases and supporting services
echo "Starting databases and supporting services..."
docker-compose -f infra/docker-compose.dev.yml up -d

# Wait for services to be ready
echo "Waiting for services to be ready..."
sleep 30

# Build and start microservices
echo "Building and starting microservices..."

# Build user service
echo "Building user service..."
cd apps/user-service
go build -o user-service .
cd ../..

# Build product service
echo "Building product service..."
cd apps/product-service
go build -o product-service .
cd ../..

# Build cart service
echo "Building cart service..."
cd apps/cart-service
go build -o cart-service .
cd ../..

echo "Development environment started!"
echo ""
echo "Services available at:"
echo "- User Service: http://localhost:8080"
echo "- Product Service: http://localhost:8081"
echo "- Cart Service: http://localhost:8082"
echo ""
echo "Supporting services:"
echo "- PostgreSQL (User): localhost:5432"
echo "- PostgreSQL (Product): localhost:5433"
echo "- Redis (Cart): localhost:6379"
echo "- Elasticsearch: localhost:9200"
echo "- Kibana: http://localhost:5601"
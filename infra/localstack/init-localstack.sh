#!/bin/bash
# init-localstack.sh

# Check if docker is installed
if ! command -v docker &> /dev/null
then
    echo "docker could not be found, please install it first"
    exit 1
fi

# Check if AWS CLI is installed
if ! command -v aws &> /dev/null
then
    echo "aws cli could not be found, please install it first"
    exit 1
fi

# Start LocalStack
echo "Starting LocalStack..."
docker-compose -f infra/localstack/docker-compose.yml up -d

# Wait for LocalStack to be ready
echo "Waiting for LocalStack to be ready..."
until curl -s http://localhost:4566/health | grep -q '"services":'; do
    sleep 2
done

# Configure AWS CLI for LocalStack
echo "Configuring AWS CLI for LocalStack..."
aws configure set aws_access_key_id test
aws configure set aws_secret_access_key test
aws configure set region us-east-1
aws configure set output json

# Create S3 bucket for our application
echo "Creating S3 bucket..."
aws --endpoint-url=http://localhost:4566 s3 mb s3://gitops-app-bucket

# Create DynamoDB table for our application
echo "Creating DynamoDB table..."
aws --endpoint-url=http://localhost:4566 dynamodb create-table \
    --table-name GitOpsAppTable \
    --attribute-definitions \
        AttributeName=id,AttributeType=S \
    --key-schema \
        AttributeName=id,KeyType=HASH \
    --billing-mode PAY_PER_REQUEST

echo "LocalStack initialization complete!"
echo "You can now use AWS services locally at http://localhost:4566"
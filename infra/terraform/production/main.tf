# infra/terraform/production/main.tf
module "aws_resources" {
  source      = "../modules/aws-resources"
  app_name    = "gitops-app"
  environment = "production"
}

output "production_s3_bucket" {
  value = module.aws_resources.s3_bucket_name
}

output "production_dynamodb_table" {
  value = module.aws_resources.dynamodb_table_name
}
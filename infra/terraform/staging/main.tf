# infra/terraform/staging/main.tf
module "aws_resources" {
  source      = "../modules/aws-resources"
  app_name    = "gitops-app"
  environment = "staging"
}

output "staging_s3_bucket" {
  value = module.aws_resources.s3_bucket_name
}

output "staging_dynamodb_table" {
  value = module.aws_resources.dynamodb_table_name
}
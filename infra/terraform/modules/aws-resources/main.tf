# infra/terraform/modules/aws-resources/main.tf
resource "aws_s3_bucket" "app_bucket" {
  bucket = "${var.app_name}-${var.environment}-bucket"
}

resource "aws_dynamodb_table" "app_table" {
  name         = "${var.app_name}-${var.environment}-table"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "id"

  attribute {
    name = "id"
    type = "S"
  }
}
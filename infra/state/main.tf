# The bucket that stores the state of ../ (infra). It is a separate
# configuration because Terraform cannot keep a state in a bucket that the same
# state creates. Its own state stays local: if lost, import the bucket again.

terraform {
  required_version = ">= 1.11"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }
}

variable "account_id" {
  description = "The only AWS account this may be applied to."
  type        = string
}

variable "profile" {
  description = "Local AWS CLI profile. Uses the default credentials when omitted."
  type        = string
  default     = null
}

variable "bucket_prefix" {
  description = "Opaque start of the bucket name, ending in a dash."
  type        = string
}

provider "aws" {
  profile             = var.profile
  region              = "us-east-1"
  allowed_account_ids = [var.account_id] # never touch another account
}

resource "aws_s3_bucket" "state" {
  # AWS adds a unique suffix. Objects are encrypted by default.
  bucket_prefix = var.bucket_prefix

  lifecycle {
    prevent_destroy = true
  }
}

resource "aws_s3_bucket_public_access_block" "state" {
  bucket                  = aws_s3_bucket.state.id
  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_s3_bucket_versioning" "state" {
  bucket = aws_s3_bucket.state.id

  versioning_configuration {
    status = "Enabled"
  }
}

resource "aws_s3_bucket_lifecycle_configuration" "state" {
  bucket = aws_s3_bucket.state.id

  rule {
    id     = "expire-old-versions"
    status = "Enabled"
    filter {}

    # Always keep the 20 previous states, however old they are.
    noncurrent_version_expiration {
      noncurrent_days           = 90
      newer_noncurrent_versions = 20
    }
  }

  depends_on = [aws_s3_bucket_versioning.state]
}

output "bucket" {
  description = "Name of the state bucket."
  value       = aws_s3_bucket.state.id
}

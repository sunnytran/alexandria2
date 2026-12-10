variable "environment" {
  description = "The target environment name."
  type        = string
  default     = "aws"
}

variable "aws_region" {
  description = "The AWS deployment region."
  type        = string
}

variable "aws_account_id" {
  description = "The expected 12-digit AWS account ID."
  type        = string

  validation {
    condition     = can(regex("^[0-9]{12}$", var.aws_account_id))
    error_message = "aws_account_id must contain exactly 12 digits."
  }
}

variable "boards_read_capacity" {
  description = "The provisioned read capacity units for the Boards DynamoDB table."
  type        = number
  default     = 1
}

variable "boards_write_capacity" {
  description = "The provisioned write capacity units for the Boards DynamoDB table."
  type        = number
  default     = 1
}

variable "boards_lambda_package_path" {
  description = "The path to the Boards Lambda deployment package."
  type        = string
  default     = null
  nullable    = true
}

variable "boards_lambda_package_hash" {
  description = "The base64-encoded SHA-256 hash of the Boards Lambda deployment package."
  type        = string
  default     = null
  nullable    = true
}

variable "boards_lambda_execution_role_arn" {
  description = "The execution role ARN for the Boards Lambda function."
  type        = string
  default     = null
  nullable    = true
}

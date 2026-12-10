variable "read_capacity" {
  description = "The provisioned read capacity units for the Boards DynamoDB table."
  type        = number
  default     = 1
}

variable "write_capacity" {
  description = "The provisioned write capacity units for the Boards DynamoDB table."
  type        = number
  default     = 1
}

variable "lambda_package_path" {
  description = "The path to the Boards Lambda deployment package."
  type        = string
  default     = null
  nullable    = true
}

variable "lambda_package_hash" {
  description = "The base64-encoded SHA-256 hash of the Boards Lambda deployment package."
  type        = string
  default     = null
  nullable    = true
}

variable "lambda_execution_role_arn" {
  description = "The execution role ARN for the Boards Lambda function."
  type        = string
  default     = null
  nullable    = true
}

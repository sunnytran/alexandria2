variable "environment" {
  description = "The target environment name."
  type        = string
  default     = "local"
}

variable "aws_region" {
  description = "The AWS region emulated by LocalStack."
  type        = string
}

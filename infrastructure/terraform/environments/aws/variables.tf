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

output "account_id" {
  type        = string
  description = "The account ID returned by LocalStack."
  value       = module.alexandria.account_id
}

output "boards_table_name" {
  type        = string
  description = "The name of the Boards DynamoDB table."
  value       = module.boards.table_name
}

output "boards_table_arn" {
  type        = string
  description = "The ARN of the Boards DynamoDB table."
  value       = module.boards.table_arn
}

output "boards_lambda_name" {
  type        = string
  description = "The name of the Boards Lambda function, when provisioned."
  value       = module.boards.lambda_name
}

output "boards_lambda_arn" {
  type        = string
  description = "The ARN of the Boards Lambda function, when provisioned."
  value       = module.boards.lambda_arn
}

output "table_name" {
  type        = string
  description = "The name of the Boards DynamoDB table."
  value       = aws_dynamodb_table.boards.name
}

output "table_arn" {
  type        = string
  description = "The ARN of the Boards DynamoDB table."
  value       = aws_dynamodb_table.boards.arn
}

output "lambda_name" {
  type        = string
  description = "The name of the Boards Lambda function, when provisioned."
  value       = try(aws_lambda_function.boards[0].function_name, null)
}

output "lambda_arn" {
  type        = string
  description = "The ARN of the Boards Lambda function, when provisioned."
  value       = try(aws_lambda_function.boards[0].arn, null)
}

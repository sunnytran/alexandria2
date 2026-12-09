output "account_id" {
  description = "The AWS account ID returned by the configured provider."
  value       = data.aws_caller_identity.current.account_id
}

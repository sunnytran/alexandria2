# Boards Terraform module

This module owns the Terraform resources for the Boards service. It is called
by each environment root so LocalStack and AWS use the same resource
definitions while retaining separate state.

The module owns the Boards DynamoDB table and the optional Boards Lambda. Future
Boards infrastructure such as IAM, CloudWatch, and API Gateway belongs here
when introduced by its corresponding plan.

Keep unrelated service resources in their own modules under
`infrastructure/terraform/modules/`.

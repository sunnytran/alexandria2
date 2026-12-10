resource "aws_dynamodb_table" "boards" {
  name           = "Boards"
  billing_mode   = "PROVISIONED"
  hash_key       = "board_id"
  read_capacity  = var.read_capacity
  write_capacity = var.write_capacity

  attribute {
    name = "board_id"
    type = "S"
  }
}

resource "aws_lambda_function" "boards" {
  count = var.lambda_package_path != null && var.lambda_execution_role_arn != null ? 1 : 0

  function_name    = "boards-api"
  filename         = var.lambda_package_path
  source_code_hash = var.lambda_package_hash
  role             = var.lambda_execution_role_arn
  runtime          = "provided.al2023"
  handler          = "bootstrap"
  architectures    = ["x86_64"]
  memory_size      = 128
  timeout          = 10

  environment {
    variables = {
      BOARDS_TABLE_NAME = aws_dynamodb_table.boards.name
    }
  }
}

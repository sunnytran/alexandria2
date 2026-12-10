module "alexandria" {
  source = "../../modules/alexandria"

  environment = var.environment
  aws_region  = var.aws_region
}

module "boards" {
  source = "../../modules/boards"

  read_capacity             = var.boards_read_capacity
  write_capacity            = var.boards_write_capacity
  lambda_package_path       = var.boards_lambda_package_path
  lambda_package_hash       = var.boards_lambda_package_hash
  lambda_execution_role_arn = var.boards_lambda_execution_role_arn
}

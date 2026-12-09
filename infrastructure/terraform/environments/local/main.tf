module "alexandria" {
  source = "../../modules/alexandria"

  environment = var.environment
  aws_region  = var.aws_region
}

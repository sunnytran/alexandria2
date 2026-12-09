# Terraform contribution guide

## Scope

- Terraform is the source of truth for deployable AWS infrastructure.
- Keep environment-specific values in variables, tfvars, or workspace configuration; do not duplicate resource definitions per environment.

## Code conventions

- Run `terraform fmt -recursive` on changed Terraform files.
- Use clear, stable names based on resource purpose. Prefer reusable modules for repeated patterns, with narrow, documented inputs and outputs.
- Pin Terraform and provider versions. Review provider upgrades deliberately and commit lock-file changes when applicable.
- Declare variables and outputs with descriptions and accurate types. Mark sensitive values as `sensitive = true`.
- Use data sources for existing resources instead of importing unmanaged copies into configuration.
- Tag supported resources consistently with service, environment, ownership, and cost metadata.
- Keep secrets out of `.tf` files, tfvars committed to the repository, plans, and outputs. Use the approved secret store or CI/CD secret injection.
- Avoid `count` for resources with stable identities when `for_each` gives clearer addressing.
- Make dependencies explicit only when Terraform cannot infer them. Avoid provisioners unless there is no provider-native alternative.
- Treat state as sensitive and shared. Never hand-edit state or commit local state, plans, or crash logs.

## Verification

- Run `terraform fmt -check -recursive` and `terraform validate` from the appropriate root/module.
- Review `terraform plan` for unintended replacements, deletions, IAM broadening, public exposure, and data loss.
- Use `terraform plan` with the same backend, variables, and provider versions as CI before applying.
- Apply only through the approved workflow; do not run ad-hoc production applies.

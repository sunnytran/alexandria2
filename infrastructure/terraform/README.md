# Alexandria infrastructure

This directory contains the Terraform configuration for Alexandria. The
environment roots call service-scoped modules so local development and AWS
deployment keep resource definitions aligned while using independent state.

## Conventions

- Use lowercase `snake_case` for Terraform identifiers.
- Describe every variable and output and give variables an explicit type.
- Run `terraform fmt -recursive infrastructure` after Terraform changes.
- Keep environment-specific settings in the environment roots, not in shared
  resource definitions.
- Give each service or independently owned infrastructure concern its own
  module under `modules/<service>/`. Keep shared account, provider, or tagging
  foundations in a separate shared module; do not put unrelated service
  resources into one central module.
- Call each service module from both environment roots so LocalStack and AWS
  use the same service definitions.
- Keep state, plans, `.terraform/` directories, crash logs, and real `.tfvars`
  files out of version control.
- Add resources only in the slice that introduces them; do not create
  speculative service files or modules.

Follow the official [Terraform Style Guide](https://developer.hashicorp.com/terraform/language/style)
and [Standard Module Structure](https://developer.hashicorp.com/terraform/language/modules/develop/structure).

## Structure

```text
infrastructure/
├── localstack/
└── terraform/
    ├── environments/
    │   ├── aws/
    │   └── local/
    └── modules/
        ├── alexandria/  # shared foundation
        └── boards/      # Boards service resources
```

The environment roots are intentionally separate Terraform working
directories. Each has its own local backend state file and lock file. Never
copy state between them.

## Prerequisites

- Terraform >= 1.5 and < 2.0
- LocalStack on `http://localhost:4566` for local connectivity checks
- AWS CLI and credentials configured for AWS checks

## Select an environment

Initialize and validate the local root:

```sh
terraform -chdir=infrastructure/terraform/environments/local init
terraform -chdir=infrastructure/terraform/environments/local validate
```

Initialize and validate the AWS root:

```sh
terraform -chdir=infrastructure/terraform/environments/aws init
terraform -chdir=infrastructure/terraform/environments/aws validate
```

The local root uses dummy credentials and explicit LocalStack endpoints. The
AWS root uses standard AWS endpoints and externally supplied credentials; do
not set LocalStack endpoint or credential overrides when running AWS commands.

## Plan and apply

The `alexandria` module contains shared foundation resources. Service modules
such as `boards` own their service resources and are called by both roots.
LocalStack must be running before the local plan:

```sh
terraform -chdir=infrastructure/terraform/environments/local plan \
  -var="aws_region=us-east-1"
```

For AWS, authenticate to the intended account first, then provide the region
and the expected 12-digit account ID:

```sh
aws sts get-caller-identity
terraform -chdir=infrastructure/terraform/environments/aws plan \
  -var="aws_region=$AWS_REGION" \
  -var="aws_account_id=$AWS_ACCOUNT_ID"
```

Do not run an AWS apply for this foundation slice. Future resource slices must
enable AWS-only resources explicitly and should document their apply workflow
before provisioning.

## Account verification

Both roots expose the read-only `account_id` output from
`aws_caller_identity.current`. LocalStack normally reports account
`000000000000`. The AWS provider restricts the AWS root to the supplied
`aws_account_id` and rejects a connection to a different account.

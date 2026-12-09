# Alexandria infrastructure

This directory contains the shared Terraform foundation for Alexandria. The same
`modules/alexandria` module is used by both environment roots so local
development and AWS deployment keep resource definitions aligned while using
independent state.

## Conventions

- Use lowercase `snake_case` for Terraform identifiers.
- Describe every variable and output and give variables an explicit type.
- Run `terraform fmt -recursive infrastructure` after Terraform changes.
- Keep environment-specific settings in the environment roots, not in shared
  resource definitions.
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
        └── alexandria/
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

The shared module currently contains only the account identity data source, so
plans should propose no resource changes. LocalStack must be running before
the local plan:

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

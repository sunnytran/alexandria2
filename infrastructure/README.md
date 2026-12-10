# Alexandria infrastructure

Alexandria keeps local AWS emulation separate from Terraform resource
definitions. LocalStack is disposable; Terraform remains the source of truth
for resources in both local and AWS environments.

## Prerequisites

- Docker Engine with Docker Compose v2
- Terraform >= 1.5 and < 2.0
- AWS CLI and curl
- A LocalStack Hobby plan token for local development

Export the token in your shell without committing it:

```sh
export LOCALSTACK_AUTH_TOKEN='your-token'
```

## Start and verify LocalStack

The Compose project uses the pinned `localstack/localstack:2026.11.0` image,
binds only `127.0.0.1:4566`, and discards emulator state when recreated.

```sh
docker compose -f infrastructure/localstack/compose.yaml config --quiet
docker compose -f infrastructure/localstack/compose.yaml pull
docker compose -f infrastructure/localstack/compose.yaml up -d --wait
curl --fail --silent --show-error http://localhost:4566/_localstack/health
docker compose -f infrastructure/localstack/compose.yaml ps
```

Check AWS API connectivity using mock credentials and the explicit local
endpoint:

```sh
AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_SESSION_TOKEN= \
  aws --endpoint-url http://localhost:4566 --region us-east-1 \
  sts get-caller-identity
```

The expected account is `000000000000`. Local CLI commands must use the local
endpoint and mock credentials; never use real AWS credentials for this setup.

## Local Terraform

Keep emulator settings in `localstack/compose.yaml`, local provider routing in
`terraform/environments/local/providers.tf`, and service resource definitions
in their own modules under `terraform/modules/<service>/`. Shared account or
provider foundations belong in a separate shared module. Future Terraform
services must add explicit local provider endpoints before provisioning and
must be called from both environment roots when they target LocalStack and AWS.

```sh
terraform -chdir=infrastructure/terraform/environments/local init
terraform -chdir=infrastructure/terraform/environments/local validate
terraform -chdir=infrastructure/terraform/environments/local plan \
  -var="aws_region=us-east-1"
```

The local plan should contain only resources from the service modules explicitly
called by the environment root. Do not run the AWS environment or apply
changes unless the active infrastructure slice explicitly requires it.

To verify recreation, run `docker compose ... down` followed by the start and
verification commands above. Because `PERSISTENCE=0`, resources must be
reprovisioned after recreation. Do not delete Terraform state or unrelated
Docker containers to resolve a local failure.

## Conventions and references

- Keep emulator configuration in the existing Compose file; do not add
  service-specific Compose files or startup resource hooks.
- Pin image upgrades and rerun local validation.
- Verify unsupported or imperfectly emulated behavior against AWS in the
  feature slice that introduces it.
- Never commit tokens, emulator data, logs, Terraform state, or plans.

References:

- [LocalStack Docker Compose installation](https://docs.localstack.cloud/aws/getting-started/installation/#docker-compose)
- [LocalStack configuration reference](https://docs.localstack.cloud/aws/customization/configuration-options/)
- [LocalStack service coverage](https://docs.localstack.cloud/aws/licensing/)
- [Docker Compose file reference](https://docs.docker.com/reference/compose-file/)

Terraform-specific guidance is in [`terraform/README.md`](terraform/README.md).

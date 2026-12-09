# LocalStack contribution guide

## Scope

- LocalStack provides a local AWS-compatible environment for development and integration tests.
- Keep local emulation configuration predictable and aligned with the Terraform resources the application actually uses.

## Code conventions

- Pin the LocalStack image/version in project configuration; avoid relying on `latest`.
- Declare required services and startup configuration explicitly. Keep bootstrap scripts idempotent so reruns converge safely.
- Use isolated, project-scoped resource names and namespaces to prevent collisions between developers and test runs.
- Keep local-only credentials and endpoints in environment configuration. Use dummy credentials for emulation and never copy real credentials into LocalStack files.
- Prefer AWS SDK configuration through endpoint overrides and explicit regions over application-wide LocalStack conditionals.
- Keep seed data small, deterministic, and safe to recreate. Do not use production data in local fixtures.
- Match production resource shapes, permissions, and event contracts as closely as LocalStack supports; document known emulation gaps.
- Make container networking and service dependencies explicit. Health checks should gate dependent startup where needed.
- Do not commit generated LocalStack state, logs, temporary volumes, or secrets.

## Verification

- Start LocalStack using the repository's documented command and verify health before running integration tests.
- Exercise bootstrap scripts more than once to confirm idempotency.
- Test both successful and failure paths for AWS integrations, including missing resources and permission errors.
- When local behavior differs from AWS, record the limitation and keep a cloud-backed integration check where practical.

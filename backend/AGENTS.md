# Backend contribution guide

This directory contains one Go module with independently deployable Lambda
entry points. Follow the official [Go coding conventions](https://go.dev/wiki/CodeReviewComments),
[Effective Go](https://go.dev/doc/effective_go), and [Go testing conventions](https://go.dev/wiki/TestComments).

## Stack

- Go services and AWS Lambda handlers.
- Keep Lambda handlers thin: translate the event at the edge, call application logic, and map the result back to the event response.

## Model boundaries

- Keep domain and application models free of persistence and transport serialization tags.
- Define separate persistence structs for DynamoDB with `dynamodbav` tags and separate API response/request structs with `json` tags.
- Map between layers explicitly, even when the fields currently match. This prevents a future DynamoDB or API schema change from silently changing another layer.
- Do not pass AWS SDK types or API Gateway event types through the domain model or application interfaces unless the boundary explicitly requires them.

## Code conventions

- Follow standard Go project layout and idiomatic Go. Keep packages cohesive and avoid circular dependencies.
- Run `gofmt` on every changed Go file. Use `goimports` when available.
- Return errors; do not panic for expected failures. Wrap errors with context using `%w` and handle them at the appropriate boundary.
- Pass `context.Context` as the first parameter for request-scoped operations. Respect cancellation and deadlines.
- Keep business logic independent of AWS event types and SDK clients where practical; inject interfaces for external dependencies.
- Validate untrusted input at the handler boundary. Return stable, client-safe errors and log internal diagnostic context separately.
- Use structured logs with request or correlation identifiers. Never log secrets, credentials, authorization headers, or sensitive payloads.
- Prefer explicit structs over untyped maps. Keep JSON tags and serialization behavior covered by tests.
- Make initialization and reusable clients happen outside the handler when safe so Lambda warm invocations can reuse them.
- Avoid global mutable state. If a package-level client is required, initialize it once and make its lifecycle clear.
- Keep Lambda entry points limited to dependency initialization.
- Separate event handling, business logic, and persistence.
- Keep business logic independent of AWS event types.
- Pass dependencies explicitly through constructors.
- Define small interfaces where dependency substitution is required.
- Extract shared functionality only when multiple consumers need it.
- Avoid generic `utils`, `helpers`, and `common` packages.
- Keep tests alongside their corresponding implementation.
- Maintain dedicated unit and integration test suites for each Lambda.
- Implement new functionality using a test-driven development approach and extend existing tests when behavior changes.
- Reuse shared AWS configuration and testing infrastructure.
- Never hardcode AWS endpoints, credentials, or resource names.
- Run formatting, static analysis, and tests before completing each iteration.

Do not introduce frameworks or unnecessary architectural abstractions.

## Lambda conventions

- Keep handlers idempotent where retries are possible.
- Set timeouts, retries, and resource limits deliberately; do not rely on SDK defaults for critical integrations.
- Propagate AWS request IDs and meaningful domain error codes in responses without leaking implementation details.
- Keep infrastructure-specific wiring separate from application services.

## Verification

- Run `gofmt` and `go vet ./...` for changed Go code.
- Run `go test ./...`; add table-driven tests for validation, error paths, and handler behavior.
- Test Lambda handlers with representative event fixtures, including malformed input and retry-sensitive cases.

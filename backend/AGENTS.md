# Backend contribution guide

## Stack

- Go services and AWS Lambda handlers.
- Keep Lambda handlers thin: translate the event at the edge, call application logic, and map the result back to the event response.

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

## Lambda conventions

- Keep handlers idempotent where retries are possible.
- Set timeouts, retries, and resource limits deliberately; do not rely on SDK defaults for critical integrations.
- Propagate AWS request IDs and meaningful domain error codes in responses without leaking implementation details.
- Keep infrastructure-specific wiring separate from application services.

## Verification

- Run `gofmt` and `go vet ./...` for changed Go code.
- Run `go test ./...`; add table-driven tests for validation, error paths, and handler behavior.
- Test Lambda handlers with representative event fixtures, including malformed input and retry-sensitive cases.

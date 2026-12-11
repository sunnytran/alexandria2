# Alexandria backend

The backend is a single Go module with independently deployable Lambda entry
points. Each Lambda keeps event translation at the edge and places reusable
application behavior in its corresponding `internal` package.

## Layout

```text
backend/
├── cmd/boards/                  # Boards Lambda executable
├── internal/awsconfig/          # Service-specific AWS SDK configuration
├── internal/boards/             # Boards handler scaffold
└── internal/testutil/           # Shared integration-test setup
```

Future Lambdas should add a directory under `cmd/` and a matching package under
`internal/`, with unit and integration tests next to the implementation.

## Layered models

Keep the application model independent of serialization. Use separate structs
for the DynamoDB record and the API response, with `dynamodbav` tags only on
the persistence type and `json` tags only on the transport type. Convert
explicitly between these types even when their fields currently match.

## DynamoDB configuration

The application defaults to LocalStack so a missing environment variable cannot
silently cause an AWS request. Select the service mode independently with
`DYNAMODB_MODE=local` or the explicit `DYNAMODB_MODE=aws`.

LocalStack example:

```sh
export DYNAMODB_MODE=local
export DYNAMODB_ENDPOINT=http://localhost:4566
export DYNAMODB_REGION=us-east-1
export DYNAMODB_ACCESS_KEY_ID=test
export DYNAMODB_SECRET_ACCESS_KEY=test
```

AWS example (explicit opt-in):

```sh
export DYNAMODB_MODE=aws
export DYNAMODB_REGION=us-east-1
unset DYNAMODB_ENDPOINT
```

AWS mode uses the standard AWS SDK credential and endpoint resolution. Resource
names are intentionally supplied by the application feature that needs them;
this foundation does not hardcode table names.

## Seed Boards

After provisioning the local Terraform environment, run the repeatable Boards
seed command:

```sh
export BOARDS_TABLE_NAME=Boards
go run ./cmd/seed-boards
```

Run the command again to confirm existing identical records are accepted. The
command never overwrites a conflicting record and exits nonzero on failure.

## Validation

From `backend/`, run:

```sh
go mod tidy
go fmt ./...
go vet ./...
go build ./...
go test ./...
```

Unit tests do not require AWS or LocalStack. Integration tests are separated by
the `integration` build tag and require an explicit opt-in:

```sh
RUN_INTEGRATION_TESTS=1 go test -tags=integration -count=1 ./...
```

To permit integration tests against real AWS, also set
`ALLOW_AWS_INTEGRATION=1`; otherwise AWS-mode integration tests are skipped.
Individual Lambda suites can be run with their package path, for example
`go test ./internal/boards/...` once Boards behavior is introduced.

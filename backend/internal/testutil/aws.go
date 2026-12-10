package testutil

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/sunnytran/alexandria2/backend/internal/awsconfig"
)

// NewDynamoDBIntegrationClient uses the same application configuration as the
// Lambda. AWS integration tests require an explicit opt-in.
func NewDynamoDBIntegrationClient(ctx context.Context) (*dynamodb.Client, error) {
	if os.Getenv("RUN_INTEGRATION_TESTS") != "1" {
		return nil, fmt.Errorf("set RUN_INTEGRATION_TESTS=1 to run integration tests")
	}
	settings, err := awsconfig.LoadDynamoDBConfig()
	if err != nil {
		return nil, err
	}
	if settings.Mode == "aws" && os.Getenv("ALLOW_AWS_INTEGRATION") != "1" {
		return nil, fmt.Errorf("set ALLOW_AWS_INTEGRATION=1 to allow AWS integration tests")
	}
	return awsconfig.NewDynamoDBClient(ctx, settings)
}

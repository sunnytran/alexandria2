package awsconfig

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

const (
	modeLocal = "local"
	modeAWS   = "aws"
)

// DynamoDBConfig contains only DynamoDB-specific settings. Keeping service
// settings separate allows other AWS clients to migrate independently later.
type DynamoDBConfig struct {
	Mode          string
	Region        string
	Endpoint      string
	AccessKeyID   string
	SecretKey     string
	SessionToken  string
}

// LoadDynamoDBConfig reads configuration without contacting AWS or LocalStack.
// Local mode is the safe default; AWS mode must be explicitly selected.
func LoadDynamoDBConfig() (DynamoDBConfig, error) {
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("DYNAMODB_MODE")))
	if mode == "" {
		mode = modeLocal
	}
	if mode != modeLocal && mode != modeAWS {
		return DynamoDBConfig{}, fmt.Errorf("DYNAMODB_MODE must be %q or %q", modeLocal, modeAWS)
	}

	region := os.Getenv("DYNAMODB_REGION")
	if region == "" {
		region = os.Getenv("AWS_REGION")
	}
	if region == "" {
		region = "us-east-1"
	}

	config := DynamoDBConfig{
		Mode:         mode,
		Region:       region,
		Endpoint:     os.Getenv("DYNAMODB_ENDPOINT"),
		AccessKeyID:  os.Getenv("DYNAMODB_ACCESS_KEY_ID"),
		SecretKey:    os.Getenv("DYNAMODB_SECRET_ACCESS_KEY"),
		SessionToken: os.Getenv("DYNAMODB_SESSION_TOKEN"),
	}
	if mode == modeLocal {
		if config.Endpoint == "" {
			config.Endpoint = "http://localhost:4566"
		}
		if config.AccessKeyID == "" {
			config.AccessKeyID = "test"
		}
		if config.SecretKey == "" {
			config.SecretKey = "test"
		}
	}
	return config, nil
}

// NewDynamoDBClient creates a client using only the DynamoDB settings. The
// client does not make a request until an operation is invoked.
func NewDynamoDBClient(ctx context.Context, settings DynamoDBConfig) (*dynamodb.Client, error) {
	if ctx == nil {
		return nil, fmt.Errorf("context must not be nil")
	}
	if settings.Mode != modeLocal && settings.Mode != modeAWS {
		return nil, fmt.Errorf("unsupported DynamoDB mode %q", settings.Mode)
	}

	loadOptions := []func(*awsconfig.LoadOptions) error{awsconfig.WithRegion(settings.Region)}
	if settings.Mode == modeLocal {
		loadOptions = append(loadOptions, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(settings.AccessKeyID, settings.SecretKey, settings.SessionToken),
		))
	}
	cfg, err := awsconfig.LoadDefaultConfig(ctx, loadOptions...)
	if err != nil {
		return nil, fmt.Errorf("load AWS configuration: %w", err)
	}

	return dynamodb.NewFromConfig(cfg, func(options *dynamodb.Options) {
		if settings.Endpoint != "" {
			options.BaseEndpoint = aws.String(settings.Endpoint)
		}
	}), nil
}

package awsconfig

import (
	"context"
	"testing"
)

func TestLoadDynamoDBConfigDefaultsToLocalStack(t *testing.T) {
	t.Setenv("DYNAMODB_MODE", "")
	t.Setenv("DYNAMODB_ENDPOINT", "")
	t.Setenv("DYNAMODB_ACCESS_KEY_ID", "")
	t.Setenv("DYNAMODB_SECRET_ACCESS_KEY", "")

	got, err := LoadDynamoDBConfig()
	if err != nil {
		t.Fatalf("LoadDynamoDBConfig() error = %v", err)
	}
	if got.Mode != modeLocal || got.Endpoint != "http://localhost:4566" {
		t.Fatalf("unexpected local config: %+v", got)
	}
	if got.AccessKeyID != "test" || got.SecretKey != "test" {
		t.Fatalf("unexpected local credentials: %+v", got)
	}
}

func TestLoadDynamoDBConfigSupportsIndependentAWSSettings(t *testing.T) {
	t.Setenv("DYNAMODB_MODE", "aws")
	t.Setenv("DYNAMODB_REGION", "eu-west-1")
	t.Setenv("DYNAMODB_ENDPOINT", "")
	t.Setenv("DYNAMODB_ACCESS_KEY_ID", "aws-key")
	t.Setenv("DYNAMODB_SECRET_ACCESS_KEY", "aws-secret")

	got, err := LoadDynamoDBConfig()
	if err != nil {
		t.Fatalf("LoadDynamoDBConfig() error = %v", err)
	}
	if got.Mode != modeAWS || got.Region != "eu-west-1" || got.Endpoint != "" {
		t.Fatalf("unexpected AWS config: %+v", got)
	}
}

func TestNewDynamoDBClientDoesNotMakeARequest(t *testing.T) {
	client, err := NewDynamoDBClient(context.Background(), DynamoDBConfig{
		Mode:        modeLocal,
		Region:      "us-east-1",
		Endpoint:    "http://127.0.0.1:4566",
		AccessKeyID: "test",
		SecretKey:   "test",
	})
	if err != nil {
		t.Fatalf("NewDynamoDBClient() error = %v", err)
	}
	if client == nil {
		t.Fatal("NewDynamoDBClient() returned nil client")
	}
}

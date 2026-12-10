//go:build integration

package testutil

import (
	"context"
	"testing"
)

func TestDynamoDBConnectivity(t *testing.T) {
	client, err := NewDynamoDBIntegrationClient(context.Background())
	if err != nil {
		t.Skip(err)
	}
	if _, err := client.ListTables(context.Background(), nil); err != nil {
		t.Fatalf("ListTables() error = %v", err)
	}
}

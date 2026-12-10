package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/sunnytran/alexandria2/backend/internal/awsconfig"
	"github.com/sunnytran/alexandria2/backend/internal/boards"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Printf("seed boards: %v", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	tableName := strings.TrimSpace(os.Getenv("BOARDS_TABLE_NAME"))
	if tableName == "" {
		return fmt.Errorf("BOARDS_TABLE_NAME must be set")
	}

	settings, err := awsconfig.LoadDynamoDBConfig()
	if err != nil {
		return fmt.Errorf("load DynamoDB settings: %w", err)
	}
	client, err := awsconfig.NewDynamoDBClient(ctx, settings)
	if err != nil {
		return fmt.Errorf("create DynamoDB client: %w", err)
	}
	return boards.Seed(ctx, client, tableName)
}

package main

import (
	"context"
	"log"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/sunnytran/alexandria2/backend/internal/awsconfig"
	"github.com/sunnytran/alexandria2/backend/internal/boards"
)

func main() {
	settings, err := awsconfig.LoadDynamoDBConfig()
	if err != nil {
		log.Fatalf("load DynamoDB settings: %v", err)
	}
	client, err := awsconfig.NewDynamoDBClient(context.Background(), settings)
	if err != nil {
		log.Fatalf("create DynamoDB client: %v", err)
	}
	lambda.Start(boards.NewHandler(client).HandleRequest)
}

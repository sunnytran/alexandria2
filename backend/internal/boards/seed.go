package boards

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// seedRecords mirrors the board names used by the frontend mock data in the
// DynamoDB persistence representation.
var seedRecords = []boardItem{
	{BoardID: "anime", BoardName: "anime"},
	{BoardID: "video-games", BoardName: "video games"},
	{BoardID: "technology", BoardName: "technology"},
	{BoardID: "television", BoardName: "television"},
	{BoardID: "music", BoardName: "music"},
	{BoardID: "literature", BoardName: "literature"},
	{BoardID: "fitness", BoardName: "fitness"},
	{BoardID: "politics", BoardName: "politics"},
	{BoardID: "paranormal", BoardName: "paranormal"},
}

type dynamoDBAPI interface {
	PutItem(context.Context, *dynamodb.PutItemInput, ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
	GetItem(context.Context, *dynamodb.GetItemInput, ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
}

// Seed writes all board records without overwriting existing records. An
// existing record is successful only when its board_name matches the seed.
func Seed(ctx context.Context, client dynamoDBAPI, tableName string) error {
	if ctx == nil {
		return errors.New("context must not be nil")
	}
	if client == nil {
		return errors.New("DynamoDB client must not be nil")
	}
	if tableName == "" {
		return errors.New("table name must not be empty")
	}

	for _, board := range seedRecords {
		key := map[string]types.AttributeValue{
			"board_id": &types.AttributeValueMemberS{Value: board.BoardID},
		}
		_, err := client.PutItem(ctx, &dynamodb.PutItemInput{
			TableName:           aws.String(tableName),
			Item:                map[string]types.AttributeValue{"board_id": &types.AttributeValueMemberS{Value: board.BoardID}, "board_name": &types.AttributeValueMemberS{Value: board.BoardName}},
			ConditionExpression: aws.String("attribute_not_exists(board_id)"),
		})
		if err == nil {
			continue
		}

		var conditionalErr *types.ConditionalCheckFailedException
		if !errors.As(err, &conditionalErr) {
			return fmt.Errorf("seed board %q: put item: %w", board.BoardID, err)
		}

		existing, getErr := client.GetItem(ctx, &dynamodb.GetItemInput{
			TableName: aws.String(tableName),
			Key:       key,
		})
		if getErr != nil {
			return fmt.Errorf("seed board %q: read existing item: %w", board.BoardID, getErr)
		}
		if existing.Item == nil {
			return fmt.Errorf("seed board %q: conditional write failed but no existing item was found", board.BoardID)
		}

		name, ok := existing.Item["board_name"].(*types.AttributeValueMemberS)
		if !ok || name.Value != board.BoardName {
			return fmt.Errorf("seed board %q: existing record conflicts with board_name %q", board.BoardID, attributeValueString(existing.Item["board_name"]))
		}
	}

	return nil
}

func attributeValueString(value types.AttributeValue) string {
	if stringValue, ok := value.(*types.AttributeValueMemberS); ok {
		return stringValue.Value
	}
	return "<non-string>"
}

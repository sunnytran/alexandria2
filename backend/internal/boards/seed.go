package boards

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Board is a deterministic seed record for the Boards table.
type Board struct {
	ID   string
	Name string
}

// SeedRecords mirrors the board names used by the frontend mock data.
var SeedRecords = []Board{
	{ID: "anime", Name: "anime"},
	{ID: "video-games", Name: "video games"},
	{ID: "technology", Name: "technology"},
	{ID: "television", Name: "television"},
	{ID: "music", Name: "music"},
	{ID: "literature", Name: "literature"},
	{ID: "fitness", Name: "fitness"},
	{ID: "politics", Name: "politics"},
	{ID: "paranormal", Name: "paranormal"},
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

	for _, board := range SeedRecords {
		key := map[string]types.AttributeValue{
			"board_id": &types.AttributeValueMemberS{Value: board.ID},
		}
		_, err := client.PutItem(ctx, &dynamodb.PutItemInput{
			TableName:           aws.String(tableName),
			Item:                map[string]types.AttributeValue{"board_id": &types.AttributeValueMemberS{Value: board.ID}, "board_name": &types.AttributeValueMemberS{Value: board.Name}},
			ConditionExpression: aws.String("attribute_not_exists(board_id)"),
		})
		if err == nil {
			continue
		}

		var conditionalErr *types.ConditionalCheckFailedException
		if !errors.As(err, &conditionalErr) {
			return fmt.Errorf("seed board %q: put item: %w", board.ID, err)
		}

		existing, getErr := client.GetItem(ctx, &dynamodb.GetItemInput{
			TableName: aws.String(tableName),
			Key:       key,
		})
		if getErr != nil {
			return fmt.Errorf("seed board %q: read existing item: %w", board.ID, getErr)
		}
		if existing.Item == nil {
			return fmt.Errorf("seed board %q: conditional write failed but no existing item was found", board.ID)
		}

		name, ok := existing.Item["board_name"].(*types.AttributeValueMemberS)
		if !ok || name.Value != board.Name {
			return fmt.Errorf("seed board %q: existing record conflicts with board_name %q", board.ID, attributeValueString(existing.Item["board_name"]))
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

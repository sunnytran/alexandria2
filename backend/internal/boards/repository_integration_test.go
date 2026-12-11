//go:build integration

package boards

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/sunnytran/alexandria2/backend/internal/testutil"
)

func TestDynamoDBBoardRepository(t *testing.T) {
	ctx := context.Background()
	client, err := testutil.NewDynamoDBIntegrationClient(ctx)
	if err != nil {
		t.Skip(err)
	}

	tableName := fmt.Sprintf("BoardsRetrieveBehavior%d", time.Now().UnixNano())
	_, err = client.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String(tableName),
		AttributeDefinitions: []types.AttributeDefinition{{
			AttributeName: aws.String("board_id"),
			AttributeType: types.ScalarAttributeTypeS,
		}},
		KeySchema: []types.KeySchemaElement{{
			AttributeName: aws.String("board_id"),
			KeyType:       types.KeyTypeHash,
		}},
		BillingMode: types.BillingModePayPerRequest,
	})
	if err != nil {
		t.Fatalf("CreateTable() error = %v", err)
	}
	t.Cleanup(func() {
		_, _ = client.DeleteTable(context.Background(), &dynamodb.DeleteTableInput{TableName: aws.String(tableName)})
	})

	for _, board := range makeBoards(0, 101) {
		_, err := client.PutItem(ctx, &dynamodb.PutItemInput{
			TableName: aws.String(tableName),
			Item: map[string]types.AttributeValue{
				"board_id":   &types.AttributeValueMemberS{Value: board.BoardID},
				"board_name": &types.AttributeValueMemberS{Value: board.BoardName},
			},
		})
		if err != nil {
			t.Fatalf("PutItem(%q) error = %v", board.BoardID, err)
		}
	}

	got, err := NewDynamoDBBoardRepository(client, tableName).ListBoards(ctx)
	if err != nil {
		t.Fatalf("ListBoards() error = %v", err)
	}
	if len(got) != 101 {
		t.Fatalf("ListBoards() returned %d boards, want 101", len(got))
	}

	seen := make(map[string]string, len(got))
	for _, board := range got {
		seen[board.BoardID] = board.BoardName
	}
	for _, want := range makeBoards(0, 101) {
		if seen[want.BoardID] != want.BoardName {
			t.Errorf("board %q = %q, want %q", want.BoardID, seen[want.BoardID], want.BoardName)
		}
	}
}

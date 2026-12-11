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

	repository := NewDynamoDBBoardRepository(client, tableName)
	firstPage, err := repository.ListBoards(ctx, 100, "")
	if err != nil {
		t.Fatalf("ListBoards() first page error = %v", err)
	}
	if len(firstPage.Boards) != 100 {
		t.Fatalf("ListBoards() first page returned %d boards, want 100", len(firstPage.Boards))
	}
	if firstPage.NextPageToken == "" {
		t.Fatal("ListBoards() first page returned no continuation token")
	}

	secondPage, err := repository.ListBoards(ctx, 100, firstPage.NextPageToken)
	if err != nil {
		t.Fatalf("ListBoards() second page error = %v", err)
	}
	if len(secondPage.Boards) != 1 {
		t.Fatalf("ListBoards() second page returned %d boards, want 1", len(secondPage.Boards))
	}
	if secondPage.NextPageToken != "" {
		t.Fatalf("ListBoards() final page returned continuation token %q", secondPage.NextPageToken)
	}

	got := append(firstPage.Boards, secondPage.Boards...)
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

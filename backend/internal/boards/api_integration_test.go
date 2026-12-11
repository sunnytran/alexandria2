//go:build integration

package boards

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/sunnytran/alexandria2/backend/internal/testutil"
)

func TestBoardsAPIIntegration(t *testing.T) {
	ctx := context.Background()
	client, err := testutil.NewDynamoDBIntegrationClient(ctx)
	if err != nil {
		t.Skip(err)
	}

	tests := []struct {
		name   string
		boards []Board
		test   func(*testing.T, *BoardsAPI, *dynamodb.Client, string)
	}{
		{
			name: "multiple boards",
			boards: []Board{
				{BoardID: "music", BoardName: "Music"},
				{BoardID: "technology", BoardName: "Technology"},
				{BoardID: "politics", BoardName: "Politics"},
			},
			test: func(t *testing.T, api *BoardsAPI, _ *dynamodb.Client, _ string) {
				response := api.ListBoards(ctx, 100, "")
				page := requireSuccessPage(t, response)
				if len(page.Boards) != 3 {
					t.Fatalf("got %d boards, want 3", len(page.Boards))
				}
				assertBoards(t, page.Boards, []Board{
					{BoardID: "music", BoardName: "Music"},
					{BoardID: "technology", BoardName: "Technology"},
					{BoardID: "politics", BoardName: "Politics"},
				})
			},
		},
		{
			name:   "single board",
			boards: []Board{{BoardID: "music", BoardName: "Music"}},
			test: func(t *testing.T, api *BoardsAPI, _ *dynamodb.Client, _ string) {
				page := requireSuccessPage(t, api.ListBoards(ctx, 100, ""))
				if len(page.Boards) != 1 || page.Boards[0].BoardID != "music" || page.Boards[0].BoardName != "Music" {
					t.Fatalf("boards = %#v, want one Music board", page.Boards)
				}
			},
		},
		{
			name: "empty table",
			test: func(t *testing.T, api *BoardsAPI, _ *dynamodb.Client, _ string) {
				page := requireSuccessPage(t, api.ListBoards(ctx, 100, ""))
				if page.Boards == nil || len(page.Boards) != 0 || page.NextPageToken != nil {
					t.Fatalf("page = %#v, want an empty final page", page)
				}
			},
		},
		{
			name:   "multiple scan pages",
			boards: makeBoards(0, 101),
			test: func(t *testing.T, api *BoardsAPI, _ *dynamodb.Client, _ string) {
				seen := make(map[string]string)
				token := ""
				for {
					page := requireSuccessPage(t, api.ListBoards(ctx, 100, token))
					for _, board := range page.Boards {
						if _, exists := seen[board.BoardID]; exists {
							t.Fatalf("board %q returned more than once", board.BoardID)
						}
						seen[board.BoardID] = board.BoardName
					}
					if page.NextPageToken == nil {
						break
					}
					token = *page.NextPageToken
				}
				if len(seen) != 101 {
					t.Fatalf("got %d boards, want 101", len(seen))
				}
				for _, board := range makeBoards(0, 101) {
					if seen[board.BoardID] != board.BoardName {
						t.Errorf("board %q = %q, want %q", board.BoardID, seen[board.BoardID], board.BoardName)
					}
				}
			},
		},
		{
			name:   "updated data",
			boards: []Board{{BoardID: "music", BoardName: "Music"}},
			test: func(t *testing.T, api *BoardsAPI, client *dynamodb.Client, tableName string) {
				first := requireSuccessPage(t, api.ListBoards(ctx, 100, ""))
				if len(first.Boards) != 1 {
					t.Fatalf("initial boards = %#v, want one board", first.Boards)
				}
				putBoard(t, ctx, client, tableName, Board{BoardID: "technology", BoardName: "Technology"})
				second := requireSuccessPage(t, api.ListBoards(ctx, 100, ""))
				if len(second.Boards) != 2 {
					t.Fatalf("updated boards = %#v, want two boards", second.Boards)
				}
				assertBoards(t, second.Boards, []Board{
					{BoardID: "music", BoardName: "Music"},
					{BoardID: "technology", BoardName: "Technology"},
				})
			},
		},
		{
			name: "retrieval failure",
			test: func(t *testing.T, api *BoardsAPI, _ *dynamodb.Client, _ string) {
				response := api.ListBoards(ctx, 100, "")
				if response.StatusCode != 500 || response.ContentType != "application/json" {
					t.Fatalf("response = %#v, want HTTP 500 JSON", response)
				}
				if string(response.Body) != `{"error":"internal_server_error"}` {
					t.Fatalf("body = %s, want sanitized internal error", response.Body)
				}
			},
		},
		{
			name:   "cancelled context",
			boards: []Board{{BoardID: "music", BoardName: "Music"}},
			test: func(t *testing.T, _ *BoardsAPI, _ *dynamodb.Client, tableName string) {
				cancelled, cancel := context.WithCancel(ctx)
				cancel()
				response := NewBoardsAPI(NewDynamoDBBoardRepository(client, tableName)).ListBoards(cancelled, 100, "")
				if response.StatusCode != 500 || response.ContentType != "application/json" || string(response.Body) != `{"error":"internal_server_error"}` {
					t.Fatalf("response = %#v, want sanitized HTTP 500 JSON", response)
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tableName := fmt.Sprintf("BoardsAPIIntegration%d", time.Now().UnixNano())
			if test.name == "retrieval failure" {
				tableName += "Missing"
			} else {
				createBoardsTable(t, ctx, client, tableName)
				for _, board := range test.boards {
					putBoard(t, ctx, client, tableName, board)
				}
				t.Cleanup(func() {
					_, _ = client.DeleteTable(context.Background(), &dynamodb.DeleteTableInput{TableName: aws.String(tableName)})
				})
			}

			repository := NewDynamoDBBoardRepository(client, tableName)
			test.test(t, NewBoardsAPI(repository), client, tableName)
		})
	}
}

func createBoardsTable(t *testing.T, ctx context.Context, client *dynamodb.Client, tableName string) {
	t.Helper()
	_, err := client.CreateTable(ctx, &dynamodb.CreateTableInput{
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
		t.Fatalf("CreateTable(%q) error = %v", tableName, err)
	}
}

func putBoard(t *testing.T, ctx context.Context, client *dynamodb.Client, tableName string, board Board) {
	t.Helper()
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

func requireSuccessPage(t *testing.T, response APIResponse) boardsPageResponse {
	t.Helper()
	if response.StatusCode != 200 || response.ContentType != "application/json" {
		t.Fatalf("response = %#v, want HTTP 200 JSON", response)
	}
	var page boardsPageResponse
	if err := json.Unmarshal(response.Body, &page); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	return page
}

func assertBoards(t *testing.T, got []boardResponse, want []Board) {
	t.Helper()
	seen := make(map[string]string, len(got))
	for _, board := range got {
		seen[board.BoardID] = board.BoardName
	}
	if len(seen) != len(want) {
		t.Fatalf("got %d unique boards, want %d: %#v", len(seen), len(want), got)
	}
	for _, board := range want {
		if seen[board.BoardID] != board.BoardName {
			t.Errorf("board %q = %q, want %q", board.BoardID, seen[board.BoardID], board.BoardName)
		}
	}
}

package boards

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type scanPage struct {
	items            []map[string]types.AttributeValue
	lastEvaluatedKey map[string]types.AttributeValue
	err              error
}

type scanDynamoDBFake struct {
	pages  []scanPage
	calls  int
	inputs []*dynamodb.ScanInput
}

func (f *scanDynamoDBFake) Scan(ctx context.Context, input *dynamodb.ScanInput, _ ...func(*dynamodb.Options)) (*dynamodb.ScanOutput, error) {
	f.inputs = append(f.inputs, input)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if f.calls >= len(f.pages) {
		return nil, errors.New("unexpected scan call")
	}
	page := f.pages[f.calls]
	f.calls++
	if page.err != nil {
		return nil, page.err
	}
	return &dynamodb.ScanOutput{Items: page.items, LastEvaluatedKey: page.lastEvaluatedKey}, nil
}

func TestDynamoDBBoardRepositoryListBoards(t *testing.T) {
	tests := []struct {
		name      string
		pages     []scanPage
		limit     int
		pageToken string
		want      []Board
		wantNext  bool
		wantErr   string
		cancelled bool
	}{
		{
			name:     "first page",
			pages:    []scanPage{{items: boardItems(Board{BoardID: "anime", BoardName: "Anime"}, Board{BoardID: "music", BoardName: "Music"}), lastEvaluatedKey: boardItems(Board{BoardID: "music", BoardName: "Music"})[0]}},
			limit:    2,
			want:     []Board{{BoardID: "anime", BoardName: "Anime"}, {BoardID: "music", BoardName: "Music"}},
			wantNext: true,
		},
		{
			name:  "single board",
			pages: []scanPage{{items: boardItems(Board{BoardID: "anime", BoardName: "Anime"})}},
			limit: 20,
			want:  []Board{{BoardID: "anime", BoardName: "Anime"}},
		},
		{
			name:  "empty table",
			pages: []scanPage{{}},
			limit: 20,
			want:  []Board{},
		},
		{
			name:      "continuation page",
			pages:     []scanPage{{items: boardItems(Board{BoardID: "technology", BoardName: "Technology"})}},
			limit:     20,
			pageToken: mustPageToken(t, "music"),
			want:      []Board{{BoardID: "technology", BoardName: "Technology"}},
		},
		{
			name:    "retrieval failure",
			pages:   []scanPage{{err: errors.New("table does not exist")}},
			limit:   20,
			wantErr: "scan boards: table does not exist",
		},
		{
			name:      "cancelled context",
			pages:     []scanPage{{items: boardItems(Board{BoardID: "anime", BoardName: "Anime"})}},
			limit:     20,
			wantErr:   "scan boards: context canceled",
			cancelled: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := &scanDynamoDBFake{pages: test.pages}
			repository := &DynamoDBBoardRepository{client: fake, tableName: "Boards-test"}
			ctx := context.Background()
			if test.cancelled {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}

			got, err := repository.ListBoards(ctx, test.limit, test.pageToken)
			if test.wantErr == "" {
				if err != nil {
					t.Fatalf("ListBoards() error = %v", err)
				}
				if !reflect.DeepEqual(sortedBoards(got.Boards), sortedBoards(test.want)) {
					t.Fatalf("ListBoards().Boards = %#v, want %#v", got.Boards, test.want)
				}
				if got.Boards == nil {
					t.Fatal("ListBoards() returned nil slice, want non-nil empty or populated slice")
				}
				if got.NextPageToken == "" && test.wantNext {
					t.Fatal("ListBoards() returned no continuation token")
				}
				if got.NextPageToken != "" && !test.wantNext {
					t.Fatalf("ListBoards() returned unexpected continuation token %q", got.NextPageToken)
				}
			} else {
				if err == nil || err.Error() != test.wantErr {
					t.Fatalf("ListBoards() error = %v, want %q", err, test.wantErr)
				}
				if got.Boards != nil || got.NextPageToken != "" {
					t.Fatalf("ListBoards() = %#v, want empty page on error", got)
				}
			}

			if len(fake.inputs) != 1 {
				t.Fatalf("Scan() calls = %d, want 1", len(fake.inputs))
			}
			if fake.inputs[0].Limit == nil || int(*fake.inputs[0].Limit) != test.limit {
				t.Fatalf("Scan() limit = %v, want %d", fake.inputs[0].Limit, test.limit)
			}
			if test.pageToken != "" && fake.inputs[0].ExclusiveStartKey == nil {
				t.Fatal("Scan() ExclusiveStartKey = nil, want continuation key")
			}
			if test.pageToken == "" && fake.inputs[0].ExclusiveStartKey != nil {
				t.Fatal("Scan() ExclusiveStartKey is set for first page")
			}
		})
	}
}

func TestDynamoDBBoardRepositoryListBoardsRejectsInvalidRepository(t *testing.T) {
	tests := []struct {
		name       string
		repository *DynamoDBBoardRepository
		want       string
	}{
		{name: "nil repository", repository: nil, want: "DynamoDB client must not be nil"},
		{name: "nil client", repository: &DynamoDBBoardRepository{tableName: "Boards"}, want: "DynamoDB client must not be nil"},
		{name: "empty table", repository: &DynamoDBBoardRepository{client: &scanDynamoDBFake{}, tableName: ""}, want: "table name must not be empty"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := test.repository.ListBoards(context.Background(), 20, "")
			if err == nil || err.Error() != test.want {
				t.Fatalf("ListBoards() error = %v, want %q", err, test.want)
			}
		})
	}
}

func mustPageToken(t *testing.T, boardID string) string {
	t.Helper()
	token, err := encodePageToken(boardItems(Board{BoardID: boardID})[0])
	if err != nil {
		t.Fatalf("encodePageToken() error = %v", err)
	}
	return token
}

func boardItems(boards ...Board) []map[string]types.AttributeValue {
	items := make([]map[string]types.AttributeValue, 0, len(boards))
	for _, board := range boards {
		items = append(items, map[string]types.AttributeValue{
			"board_id":   &types.AttributeValueMemberS{Value: board.BoardID},
			"board_name": &types.AttributeValueMemberS{Value: board.BoardName},
		})
	}
	return items
}

func makeBoards(start, end int) []Board {
	boards := make([]Board, 0, end-start)
	for index := start; index < end; index++ {
		boards = append(boards, Board{BoardID: fmt.Sprintf("board-%03d", index), BoardName: fmt.Sprintf("Board %03d", index)})
	}
	return boards
}

func sortedBoards(boards []Board) []Board {
	sorted := append([]Board(nil), boards...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].BoardID < sorted[j].BoardID })
	return sorted
}

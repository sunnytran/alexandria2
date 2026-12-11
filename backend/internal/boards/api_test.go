package boards

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

type boardPageRepositoryFake struct {
	page       BoardPage
	err        error
	calls      int
	gotLimit   int
	gotToken   string
	gotContext context.Context
}

func (f *boardPageRepositoryFake) ListBoards(ctx context.Context, limit int, pageToken string) (BoardPage, error) {
	f.calls++
	f.gotContext = ctx
	f.gotLimit = limit
	f.gotToken = pageToken
	return f.page, f.err
}

func TestBoardsAPIListBoards(t *testing.T) {
	ctx := context.WithValue(context.Background(), struct{}{}, "request")
	pageToken := "next-token"
	fake := &boardPageRepositoryFake{page: BoardPage{
		Boards:        []Board{{BoardID: "music", BoardName: "Music"}},
		NextPageToken: pageToken,
	}}
	api := NewBoardsAPI(fake)

	response := api.ListBoards(ctx, 10, "prior-token")
	if response.StatusCode != 200 || response.ContentType != "application/json" {
		t.Fatalf("ListBoards() response = %#v", response)
	}
	var body boardsPageResponse
	if err := json.Unmarshal(response.Body, &body); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	wantBoards := []boardResponse{{BoardID: "music", BoardName: "Music"}}
	if !reflect.DeepEqual(body.Boards, wantBoards) || body.NextPageToken == nil || *body.NextPageToken != pageToken {
		t.Fatalf("response body = %#v", body)
	}
	if fake.calls != 1 || fake.gotLimit != 10 || fake.gotToken != "prior-token" || fake.gotContext != ctx {
		t.Fatalf("repository call = calls:%d limit:%d token:%q context:%v", fake.calls, fake.gotLimit, fake.gotToken, fake.gotContext)
	}
}

func TestBoardsAPIListBoardsDefaultsAndNormalizesEmpty(t *testing.T) {
	fake := &boardPageRepositoryFake{page: BoardPage{}}
	response := NewBoardsAPI(fake).ListBoards(context.Background(), 0, "")
	if response.StatusCode != 200 {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	var body boardsPageResponse
	if err := json.Unmarshal(response.Body, &body); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if body.Boards == nil || len(body.Boards) != 0 || body.NextPageToken != nil {
		t.Fatalf("response body = %#v", body)
	}
	if fake.gotLimit != DefaultPageSize {
		t.Fatalf("default limit = %d, want %d", fake.gotLimit, DefaultPageSize)
	}
}

func TestBoardsAPIListBoardsErrorsAreSanitized(t *testing.T) {
	fake := &boardPageRepositoryFake{page: BoardPage{Boards: []Board{{BoardID: "secret"}}}, err: errors.New("DynamoDB table secret details")}
	response := NewBoardsAPI(fake).ListBoards(context.Background(), 20, "")
	if response.StatusCode != 500 || string(response.Body) != `{"error":"internal_server_error"}` {
		t.Fatalf("response = %#v", response)
	}
}

func TestBoardsAPIListBoardsRejectsInvalidLimit(t *testing.T) {
	fake := &boardPageRepositoryFake{}
	response := NewBoardsAPI(fake).ListBoards(context.Background(), MaxPageSize+1, "")
	if response.StatusCode != 400 || string(response.Body) != `{"error":"invalid_request"}` {
		t.Fatalf("response = %#v", response)
	}
	if fake.calls != 0 {
		t.Fatalf("repository calls = %d, want 0", fake.calls)
	}
}

func TestBoardsAPIListBoardsRejectsInvalidToken(t *testing.T) {
	fake := &boardPageRepositoryFake{err: ErrInvalidPageToken}
	response := NewBoardsAPI(fake).ListBoards(context.Background(), 20, "bad-token")
	if response.StatusCode != 400 || string(response.Body) != `{"error":"invalid_request"}` {
		t.Fatalf("response = %#v", response)
	}
}

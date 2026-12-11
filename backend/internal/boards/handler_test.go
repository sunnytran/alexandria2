package boards

import (
	"context"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

func TestHandlerTranslatesPaginationQuery(t *testing.T) {
	fake := &boardPageRepositoryFake{page: BoardPage{Boards: []Board{{BoardID: "music", BoardName: "Music"}}}}
	handler := NewHandlerWithRepository(fake)
	response, err := handler.HandleRequest(context.Background(), events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"limit": "7", "page_token": "opaque"},
	})
	if err != nil {
		t.Fatalf("HandleRequest() error = %v", err)
	}
	if response.StatusCode != 200 || response.Headers["Content-Type"] != "application/json" {
		t.Fatalf("response = %#v", response)
	}
	if fake.gotLimit != 7 || fake.gotToken != "opaque" {
		t.Fatalf("repository request = limit:%d token:%q", fake.gotLimit, fake.gotToken)
	}
}

func TestHandlerRejectsMalformedLimit(t *testing.T) {
	fake := &boardPageRepositoryFake{}
	response, err := NewHandlerWithRepository(fake).HandleRequest(context.Background(), events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"limit": "not-a-number"},
	})
	if err != nil {
		t.Fatalf("HandleRequest() error = %v", err)
	}
	if response.StatusCode != 400 || fake.calls != 0 {
		t.Fatalf("response = %#v, repository calls = %d", response, fake.calls)
	}
}

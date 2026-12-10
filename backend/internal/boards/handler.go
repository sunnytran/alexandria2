package boards

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

// Handler is the Boards Lambda boundary. API behavior will be added in a later
// slice; the dependency is accepted here so wiring remains explicit.
type Handler struct {
	dynamo *dynamodb.Client
}

func NewHandler(dynamo *dynamodb.Client) Handler {
	return Handler{dynamo: dynamo}
}

func (h Handler) HandleRequest(_ context.Context, _ events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	return events.APIGatewayV2HTTPResponse{StatusCode: 501}, nil
}

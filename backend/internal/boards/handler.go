package boards

import (
	"context"
	"os"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

// Handler is the Boards Lambda boundary. API behavior will be added in a later
// slice; the dependency is accepted here so wiring remains explicit.
type Handler struct {
	api *BoardsAPI
}

func NewHandler(dynamo *dynamodb.Client) Handler {
	return NewHandlerWithRepository(NewDynamoDBBoardRepository(dynamo, os.Getenv("BOARDS_TABLE_NAME")))
}

func NewHandlerWithRepository(repository BoardRepository) Handler {
	return Handler{api: NewBoardsAPI(repository)}
}

func (h Handler) HandleRequest(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	limit := 0
	if rawLimit := request.QueryStringParameters["limit"]; rawLimit != "" {
		parsedLimit, err := strconv.Atoi(rawLimit)
		if err != nil {
			limit = -1
		} else {
			limit = parsedLimit
		}
	}
	response := h.api.ListBoards(ctx, limit, request.QueryStringParameters["page_token"])
	return events.APIGatewayV2HTTPResponse{
		StatusCode: response.StatusCode,
		Headers:    map[string]string{"Content-Type": response.ContentType},
		Body:       string(response.Body),
	}, nil
}

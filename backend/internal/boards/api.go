package boards

import (
	"context"
	"encoding/json"
	"errors"
)

type APIResponse struct {
	StatusCode  int
	Body        []byte
	ContentType string
}

type BoardsAPI struct {
	repository BoardRepository
}

func NewBoardsAPI(repository BoardRepository) *BoardsAPI {
	return &BoardsAPI{repository: repository}
}

type boardResponse struct {
	BoardID   string `json:"board_id"`
	BoardName string `json:"board_name"`
}

type boardsPageResponse struct {
	Boards        []boardResponse `json:"boards"`
	NextPageToken *string         `json:"next_page_token"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (api *BoardsAPI) ListBoards(ctx context.Context, limit int, pageToken string) APIResponse {
	if limit == 0 {
		limit = DefaultPageSize
	}
	if limit < 0 || limit > MaxPageSize {
		return jsonAPIResponse(400, errorResponse{Error: "invalid_request"})
	}

	page, err := api.repository.ListBoards(ctx, limit, pageToken)
	if err != nil {
		if errors.Is(err, ErrInvalidPageToken) {
			return jsonAPIResponse(400, errorResponse{Error: "invalid_request"})
		}
		return jsonAPIResponse(500, errorResponse{Error: "internal_server_error"})
	}

	boards := page.Boards
	if boards == nil {
		boards = []Board{}
	}
	var nextPageToken *string
	if page.NextPageToken != "" {
		nextPageToken = &page.NextPageToken
	}
	responses := make([]boardResponse, 0, len(boards))
	for _, board := range boards {
		responses = append(responses, boardResponse{BoardID: board.BoardID, BoardName: board.BoardName})
	}
	return jsonAPIResponse(200, boardsPageResponse{Boards: responses, NextPageToken: nextPageToken})
}

func jsonAPIResponse(statusCode int, value any) APIResponse {
	body, err := json.Marshal(value)
	if err != nil {
		return APIResponse{StatusCode: 500, Body: []byte(`{"error":"internal_server_error"}`), ContentType: "application/json"}
	}
	return APIResponse{StatusCode: statusCode, Body: body, ContentType: "application/json"}
}

package boards

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// BoardRepository retrieves boards without exposing the persistence
// implementation to callers.
type BoardRepository interface {
	// ListBoards returns one page of boards. The page token is opaque to callers
	// and must be returned unchanged when requesting the next page.
	ListBoards(ctx context.Context, limit int, pageToken string) (BoardPage, error)
}

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

var ErrInvalidPageToken = errors.New("invalid page token")

type BoardPage struct {
	Boards        []Board
	NextPageToken string
}

type dynamoDBScanAPI interface {
	Scan(context.Context, *dynamodb.ScanInput, ...func(*dynamodb.Options)) (*dynamodb.ScanOutput, error)
}

// DynamoDBBoardRepository retrieves boards from a DynamoDB table.
type DynamoDBBoardRepository struct {
	client    dynamoDBScanAPI
	tableName string
}

// NewDynamoDBBoardRepository creates a repository backed by DynamoDB.
func NewDynamoDBBoardRepository(client *dynamodb.Client, tableName string) *DynamoDBBoardRepository {
	return &DynamoDBBoardRepository{client: client, tableName: tableName}
}

func (r *DynamoDBBoardRepository) ListBoards(ctx context.Context, limit int, pageToken string) (BoardPage, error) {
	if ctx == nil {
		return BoardPage{}, errors.New("context must not be nil")
	}
	if r == nil || r.client == nil {
		return BoardPage{}, errors.New("DynamoDB client must not be nil")
	}
	if r.tableName == "" {
		return BoardPage{}, errors.New("table name must not be empty")
	}
	if limit <= 0 || limit > MaxPageSize {
		return BoardPage{}, fmt.Errorf("page size must be between 1 and %d", MaxPageSize)
	}

	input := &dynamodb.ScanInput{
		TableName: aws.String(r.tableName),
		Limit:     aws.Int32(int32(limit)),
	}
	if pageToken != "" {
		startKey, err := decodePageToken(pageToken)
		if err != nil {
			return BoardPage{}, fmt.Errorf("%w: %v", ErrInvalidPageToken, err)
		}
		input.ExclusiveStartKey = startKey
	}

	page, err := r.client.Scan(ctx, input)
	if err != nil {
		return BoardPage{}, fmt.Errorf("scan boards: %w", err)
	}

	items := make([]boardItem, 0, len(page.Items))
	if err := attributevalue.UnmarshalListOfMaps(page.Items, &items); err != nil {
		return BoardPage{}, fmt.Errorf("unmarshal boards: %w", err)
	}
	boards := make([]Board, 0, len(items))
	for _, item := range items {
		boards = append(boards, boardFromItem(item))
	}

	nextPageToken, err := encodePageToken(page.LastEvaluatedKey)
	if err != nil {
		return BoardPage{}, fmt.Errorf("encode page token: %w", err)
	}
	return BoardPage{Boards: boards, NextPageToken: nextPageToken}, nil
}

type boardPageToken struct {
	BoardID string `json:"board_id"`
}

func encodePageToken(key map[string]types.AttributeValue) (string, error) {
	if len(key) == 0 {
		return "", nil
	}
	value, ok := key["board_id"].(*types.AttributeValueMemberS)
	if !ok || value.Value == "" {
		return "", errors.New("missing board_id continuation key")
	}
	payload, err := json.Marshal(boardPageToken{BoardID: value.Value})
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(payload), nil
}

func decodePageToken(token string) (map[string]types.AttributeValue, error) {
	payload, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, errors.New("invalid encoding")
	}
	var pageToken boardPageToken
	if err := json.Unmarshal(payload, &pageToken); err != nil || pageToken.BoardID == "" {
		return nil, errors.New("invalid token")
	}
	return map[string]types.AttributeValue{
		"board_id": &types.AttributeValueMemberS{Value: pageToken.BoardID},
	}, nil
}

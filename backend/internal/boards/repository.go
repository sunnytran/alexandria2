package boards

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

// BoardRepository retrieves boards without exposing the persistence
// implementation to callers.
type BoardRepository interface {
	// ListBoards returns all boards as one result. Pagination is not exposed to
	// callers; implementations must consume any backing-store pages internally.
	// It returns an empty slice and a nil error when no boards exist, and it must
	// not return partial results with an error. The context controls cancellation
	// and deadlines for retrieval.
	ListBoards(ctx context.Context) ([]Board, error)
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

func (r *DynamoDBBoardRepository) ListBoards(ctx context.Context) ([]Board, error) {
	if ctx == nil {
		return nil, errors.New("context must not be nil")
	}
	if r == nil || r.client == nil {
		return nil, errors.New("DynamoDB client must not be nil")
	}
	if r.tableName == "" {
		return nil, errors.New("table name must not be empty")
	}

	boards := make([]Board, 0)
	paginator := dynamodb.NewScanPaginator(r.client, &dynamodb.ScanInput{
		TableName: aws.String(r.tableName),
	}, func(options *dynamodb.ScanPaginatorOptions) {
		options.Limit = 100
	})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("scan boards: %w", err)
		}

		var pageBoards []Board
		if err := attributevalue.UnmarshalListOfMaps(page.Items, &pageBoards); err != nil {
			return nil, fmt.Errorf("unmarshal boards: %w", err)
		}
		boards = append(boards, pageBoards...)
	}

	return boards, nil
}

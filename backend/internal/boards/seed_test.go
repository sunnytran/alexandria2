package boards

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type seedDynamoDBFake struct {
	items    map[string]map[string]types.AttributeValue
	putCalls int
}

func (f *seedDynamoDBFake) PutItem(_ context.Context, input *dynamodb.PutItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
	f.putCalls++
	id := input.Item["board_id"].(*types.AttributeValueMemberS).Value
	if _, exists := f.items[id]; exists {
		return nil, &types.ConditionalCheckFailedException{}
	}
	f.items[id] = input.Item
	return &dynamodb.PutItemOutput{}, nil
}

func (f *seedDynamoDBFake) GetItem(_ context.Context, input *dynamodb.GetItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
	id := input.Key["board_id"].(*types.AttributeValueMemberS).Value
	return &dynamodb.GetItemOutput{Item: f.items[id]}, nil
}

func TestSeedIsIdempotent(t *testing.T) {
	fake := &seedDynamoDBFake{items: make(map[string]map[string]types.AttributeValue)}

	if err := Seed(context.Background(), fake, "Boards"); err != nil {
		t.Fatalf("first Seed() error = %v", err)
	}
	if err := Seed(context.Background(), fake, "Boards"); err != nil {
		t.Fatalf("second Seed() error = %v", err)
	}

	if len(fake.items) != len(seedRecords) {
		t.Fatalf("seeded %d records, want %d", len(fake.items), len(seedRecords))
	}
	if fake.putCalls != len(seedRecords)*2 {
		t.Fatalf("PutItem() called %d times, want %d", fake.putCalls, len(seedRecords)*2)
	}
}

func TestSeedRejectsConflictingRecord(t *testing.T) {
	fake := &seedDynamoDBFake{items: map[string]map[string]types.AttributeValue{
		"anime": {
			"board_id":   &types.AttributeValueMemberS{Value: "anime"},
			"board_name": &types.AttributeValueMemberS{Value: "different name"},
		},
	}}

	if err := Seed(context.Background(), fake, "Boards"); err == nil {
		t.Fatal("Seed() error = nil, want conflict error")
	}
}

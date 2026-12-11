package boards

import (
	"reflect"
	"testing"
)

func TestBoardIsFreeOfLayerSerializationTags(t *testing.T) {
	typeOfBoard := reflect.TypeOf(Board{})

	for _, name := range []string{"BoardID", "BoardName"} {
		field, ok := typeOfBoard.FieldByName(name)
		if !ok {
			t.Fatalf("Board field %q not found", name)
		}
		if field.Tag != "" {
			t.Errorf("%s tags = %q, want no serialization tags", name, field.Tag)
		}
		if field.Type.Kind() != reflect.String {
			t.Errorf("%s type = %s, want string", name, field.Type)
		}
	}
}

func TestLayerModelsHaveOwnSerializationTags(t *testing.T) {
	itemID, _ := reflect.TypeOf(boardItem{}).FieldByName("BoardID")
	responseID, _ := reflect.TypeOf(boardResponse{}).FieldByName("BoardID")
	if itemID.Tag.Get("dynamodbav") != "board_id" || itemID.Tag.Get("json") != "" {
		t.Fatalf("boardItem tags = %q, want only dynamodbav", itemID.Tag)
	}
	if responseID.Tag.Get("json") != "board_id" || responseID.Tag.Get("dynamodbav") != "" {
		t.Fatalf("boardResponse tags = %q, want only json", responseID.Tag)
	}
}

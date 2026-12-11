package boards

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestBoardSchemaTags(t *testing.T) {
	typeOfBoard := reflect.TypeOf(Board{})

	tests := []struct {
		field     string
		dynamoTag string
		jsonTag   string
	}{
		{field: "BoardID", dynamoTag: "board_id", jsonTag: "board_id"},
		{field: "BoardName", dynamoTag: "board_name", jsonTag: "board_name"},
	}

	for _, test := range tests {
		field, ok := typeOfBoard.FieldByName(test.field)
		if !ok {
			t.Fatalf("Board field %q not found", test.field)
		}
		if got := field.Tag.Get("dynamodbav"); got != test.dynamoTag {
			t.Errorf("%s dynamodbav tag = %q, want %q", test.field, got, test.dynamoTag)
		}
		if got := field.Tag.Get("json"); got != test.jsonTag {
			t.Errorf("%s json tag = %q, want %q", test.field, got, test.jsonTag)
		}
		if field.Type.Kind() != reflect.String {
			t.Errorf("%s type = %s, want string", test.field, field.Type)
		}
	}
}

func TestBoardJSONRepresentation(t *testing.T) {
	got, err := json.Marshal(Board{BoardID: "music", BoardName: "Music"})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	const want = `{"board_id":"music","board_name":"Music"}`
	if string(got) != want {
		t.Errorf("JSON = %s, want %s", got, want)
	}
}
